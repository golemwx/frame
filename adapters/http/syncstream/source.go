package syncstream

import (
	"context"
	"io"
	"log/slog"
	"net/http"
	"sync"
	"sync/atomic"
	"time"

	"github.com/golemwx/frame/adapters/http/httpclient"
	"github.com/golemwx/frame/internal/coreport"
)

const (
	// pathSync Core 消息同步 SSE 的路径
	pathSync = "/api/message/sync"
	// operationSync 同步流错误中使用的操作名
	operationSync = http.MethodGet + " " + pathSync
)

var _ coreport.SyncSource = (*Source)(nil)

// Options 同步源的可选依赖
type Options struct {
	Logger *slog.Logger // 诊断日志器，空值丢弃日志
}

// Source 从 Core 消息 SSE 接收同步数据，断线后自行重连
type Source struct {
	client *httpclient.Client // 共享的 Core HTTP 客户端
	login  coreport.Login     // 订阅前确认在线和账号的登录状态查询
	logger *slog.Logger       // 诊断日志器

	idleTimeout time.Duration // 网络读取空闲期限
	retryMin    time.Duration // 起始退避，也是等待在线的复查间隔
	retryMax    time.Duration // 退避上限

	mu      sync.Mutex // 保护 account
	account string     // 本次 Frame 运行绑定的账号，空值表示尚未绑定
}

// New 创建同步源，策略时长使用包内固定值
func New(client *httpclient.Client, login coreport.Login, options Options) *Source {
	logger := options.Logger
	if logger == nil {
		logger = slog.New(slog.DiscardHandler)
	}

	return &Source{
		client:      client,
		login:       login,
		logger:      logger,
		idleTimeout: streamIdleTimeout,
		retryMin:    reconnectMin,
		retryMax:    reconnectMax,
	}
}

// Start 启动一个监督任务接收同步数据，返回可重复、可并发调用的停止函数
func (s *Source) Start(ctx context.Context, sink coreport.SyncSink) (func() error, error) {
	if sink == nil {
		return nil, &coreport.Error{
			Operation: operationSync,
			Kind:      coreport.ErrorInvalidArgument,
			Message:   "同步数据接收方为空",
		}
	}

	// 先准备取消路径，状态核查和订阅都在监督任务中等待
	sourceCtx, cancel := context.WithCancel(ctx)
	run := &session{source: s, ctx: sourceCtx, sink: sink, done: make(chan struct{})}

	go run.supervise()

	return func() error {
		cancel()
		<-run.done

		return run.err
	}, nil
}

// bind 绑定或核对本次运行的账号，账号变化返回 false
func (s *Source) bind(username string) bool {
	s.mu.Lock()
	defer s.mu.Unlock()

	if s.account == "" {
		s.account = username
	}

	return s.account == username
}

// session 一次 Start 对应的监督任务状态，字段只由监督任务读写
type session struct {
	source *Source              // 所属同步源
	ctx    context.Context      // 源上下文，取消后解除读流、退避和接收方等待
	sink   coreport.SyncSink    // 同步数据接收方
	done   chan struct{}        // 监督任务退出信号
	err    error                // 监督任务的终止原因，done 关闭前写入
	status coreport.LoginStatus // 上次记录的登录状态，用于避免重复日志
}

// supervise 循环核查状态、订阅并在断线后退避，直到源取消或账号变化
func (r *session) supervise() {
	defer close(r.done)

	retry := backoff{min: r.source.retryMin, max: r.source.retryMax}
	for r.ctx.Err() == nil {
		delay, err := r.attempt(&retry)
		if err != nil {
			r.err = err
			r.source.logger.Error("同步源停止接入", "error", err)

			return
		}

		if !sleep(r.ctx, delay) {
			return
		}
	}
}

// attempt 执行一轮状态核查和订阅，返回下一轮前的等待时长；返回错误表示不可恢复
func (r *session) attempt(retry *backoff) (time.Duration, error) {
	logger := r.source.logger

	state, err := r.source.login.Status(r.ctx)
	if r.ctx.Err() != nil {
		return 0, nil
	}
	if err != nil {
		delay := retry.next()
		logger.Warn("查询 Core 登录状态失败", "error", err, "retry_after", delay)

		return delay, nil
	}

	// 未在线或未确认账号时只等待，不触发登录，也不累加退避
	if state.Status != coreport.LoginOnline || state.Account == nil || state.Account.Username == "" {
		if r.status != state.Status {
			r.status = state.Status
			logger.Info("等待 Core 在线后订阅同步流", "status", string(state.Status))
		}

		return r.source.retryMin, nil
	}
	r.status = state.Status

	if !r.source.bind(state.Account.Username) {
		return 0, &coreport.Error{
			Operation: operationSync,
			Kind:      coreport.ErrorUnsupported,
			Message:   "Core 登录账号已变化，同一次运行不支持继续接入，需重启 Frame",
		}
	}

	healthy, err := r.stream()
	if r.ctx.Err() != nil {
		return 0, nil
	}

	// 连接确认健康后退避回到起点
	if healthy {
		retry.reset()
	}

	delay := retry.next()
	logger.Warn("同步流中断，等待重连", "error", err, "retry_after", delay)

	return delay, nil
}

// stream 订阅一次同步流并投递数据直到流结束；healthy 表示收到过 connected、心跳或数据
func (r *session) stream() (healthy bool, err error) {
	connCtx, cancel := context.WithCancel(r.ctx)
	defer cancel()

	// 空闲计时覆盖等待响应头和读取正文，到期后取消本次连接
	var idle atomic.Bool
	timer := time.AfterFunc(r.source.idleTimeout, func() {
		idle.Store(true)
		cancel()
	})
	defer timer.Stop()

	response, err := r.source.client.OpenStream(connCtx, pathSync, nil)
	if err != nil {
		return false, r.streamError(&idle, err)
	}
	defer func() { _ = response.Body.Close() }()

	body := &activityReader{reader: response.Body, touch: func() { timer.Reset(r.source.idleTimeout) }}
	reader := httpclient.NewFrameReader(body)

	for {
		frame, err := reader.Next()
		if err != nil {
			if idle.Load() {
				return healthy, r.streamError(&idle, err)
			}

			return healthy, httpclient.StreamError(r.ctx, operationSync, err)
		}

		if !healthy {
			healthy = true
			r.source.logger.InfoContext(r.ctx, "Core 消息同步流已连接")
		}
		if frame.Comment || frame.Event != frameMessage {
			continue
		}

		event, ok := r.decode(frame.Data)
		if !ok {
			continue
		}

		// 等待接收方属于 Frame 背压，不计入网络空闲
		timer.Stop()
		err = r.sink(r.ctx, event)
		timer.Reset(r.source.idleTimeout)

		if err != nil {
			if r.ctx.Err() != nil {
				return healthy, err
			}

			r.source.logger.Error("同步数据未被接收", "kind", string(event.Kind), "error", err)
		}
	}
}

// streamError 把空闲超时与其他订阅失败区分开
func (r *session) streamError(idle *atomic.Bool, err error) error {
	if idle.Load() && r.ctx.Err() == nil {
		return &coreport.Error{
			Operation: operationSync,
			Kind:      coreport.ErrorDeadline,
			Message:   "同步流空闲超时",
			Cause:     context.DeadlineExceeded,
		}
	}

	return err
}

// decode 把一帧数据转换为入站事件；格式错误只记录 topic 和原因并跳过该帧
func (r *session) decode(data string) (coreport.Event, bool) {
	logger := r.source.logger

	push, err := parsePush(data)
	if err != nil {
		logger.Warn("同步数据格式错误，已跳过", "source", operationSync, "reason", describe(err))
		return coreport.Event{}, false
	}

	event, ok, err := convert(push)
	if err != nil {
		logger.Warn("同步数据格式错误，已跳过", "source", operationSync, "kind", push.Type, "reason", describe(err))
		return coreport.Event{}, false
	}
	if !ok && push.Type != topicInit {
		logger.Debug("忽略未识别的同步数据", "source", operationSync, "kind", push.Type)
	}

	return event, ok
}

// activityReader 在每次读到数据时通知网络活动
type activityReader struct {
	reader io.Reader // 被包装的响应体
	touch  func()    // 读到数据时调用
}

// Read 读取数据并在有数据时重置空闲计时
func (a *activityReader) Read(buffer []byte) (int, error) {
	count, err := a.reader.Read(buffer)
	if count > 0 {
		a.touch()
	}

	return count, err
}
