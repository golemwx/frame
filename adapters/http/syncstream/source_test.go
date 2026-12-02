package syncstream

import (
	"bytes"
	"context"
	"errors"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/golemwx/frame/adapters/http/httpclient"
	"github.com/golemwx/frame/internal/coreport"
)

// waitLimit 测试等待异步结果的上限
const waitLimit = 5 * time.Second

// fakeLogin 按调用次数返回预设登录状态
type fakeLogin struct {
	mu    sync.Mutex                                  // 保护 calls
	calls int                                         // Status 已被调用的次数
	state func(call int) (coreport.LoginState, error) // 按次数生成状态，次数从 1 开始
}

// Status 返回当前调用次数对应的登录状态
func (f *fakeLogin) Status(context.Context) (coreport.LoginState, error) {
	f.mu.Lock()
	f.calls++
	call := f.calls
	f.mu.Unlock()

	return f.state(call)
}

// Run 同步源不应触发登录
func (f *fakeLogin) Run(context.Context, coreport.LoginSink) error {
	return errors.New("同步源不应触发登录")
}

// Logout 同步源不应触发登出
func (f *fakeLogin) Logout(context.Context) error {
	return errors.New("同步源不应触发登出")
}

// count 返回 Status 已被调用的次数
func (f *fakeLogin) count() int {
	f.mu.Lock()
	defer f.mu.Unlock()

	return f.calls
}

// online 生成指定账号的在线状态
func online(username string) coreport.LoginState {
	return coreport.LoginState{
		Status:  coreport.LoginOnline,
		Account: &coreport.ContactData{Username: username},
	}
}

// alwaysOnline 生成始终在线的登录状态查询
func alwaysOnline() *fakeLogin {
	return &fakeLogin{state: func(int) (coreport.LoginState, error) { return online("wxid_me"), nil }}
}

// lockedBuffer 可并发写入的日志缓冲
type lockedBuffer struct {
	mu     sync.Mutex   // 保护 buffer
	buffer bytes.Buffer // 已写入的日志
}

// Write 追加日志内容
func (b *lockedBuffer) Write(data []byte) (int, error) {
	b.mu.Lock()
	defer b.mu.Unlock()

	return b.buffer.Write(data)
}

// String 返回已写入的日志
func (b *lockedBuffer) String() string {
	b.mu.Lock()
	defer b.mu.Unlock()

	return b.buffer.String()
}

// newSource 创建指向测试服务的同步源，并缩短策略时长
func newSource(t *testing.T, handler http.HandlerFunc, login coreport.Login) (*Source, *lockedBuffer) {
	t.Helper()

	server := httptest.NewServer(handler)
	t.Cleanup(func() {
		// 先断开仍在读流的连接，避免关闭服务时等待
		server.CloseClientConnections()
		server.Close()
	})

	client, err := httpclient.New(httpclient.Options{BaseURL: server.URL, Token: "secret"})
	if err != nil {
		t.Fatalf("创建客户端失败: %v", err)
	}

	logs := &lockedBuffer{}
	logger := slog.New(slog.NewTextHandler(logs, &slog.HandlerOptions{Level: slog.LevelDebug}))

	source := New(client, login, Options{Logger: logger})
	source.idleTimeout = waitLimit
	source.retryMin = 5 * time.Millisecond
	source.retryMax = 20 * time.Millisecond

	return source, logs
}

// openStream 写出 SSE 响应头，返回逐段写出并刷新的函数
func openStream(t *testing.T, w http.ResponseWriter) func(text string) {
	t.Helper()

	flusher, ok := w.(http.Flusher)
	if !ok {
		t.Error("测试服务不支持刷新")
		return func(string) {}
	}

	w.Header().Set("Content-Type", "text/event-stream")
	w.WriteHeader(http.StatusOK)
	flusher.Flush()

	return func(text string) {
		_, _ = io.WriteString(w, text)
		flusher.Flush()
	}
}

// messageFrame 生成携带指定新消息 ID 的默认 message 帧
func messageFrame(newID string) string {
	return `data: {"type":"sync::new_message","data":{"new_id":` + newID +
		`,"sender":{"value":"wxid_a"},"content":{"value":"hi"}}}` + "\n\n"
}

// collector 收集同步源投递的事件
type collector struct {
	events chan coreport.Event // 已投递的事件
}

// newCollector 创建带缓冲的事件收集器
func newCollector() *collector {
	return &collector{events: make(chan coreport.Event, 64)}
}

// sink 把事件放入收集器
func (c *collector) sink(_ context.Context, event coreport.Event) error {
	c.events <- event
	return nil
}

// next 等待下一条事件
func (c *collector) next(t *testing.T) coreport.Event {
	t.Helper()

	select {
	case event := <-c.events:
		return event
	case <-time.After(waitLimit):
		t.Fatal("等待同步事件超时")
		return coreport.Event{}
	}
}

// nextID 等待下一条新消息并返回其 NewID
func (c *collector) nextID(t *testing.T) uint64 {
	t.Helper()

	event := c.next(t)
	if event.Kind != coreport.EventNewMessage || event.Message == nil {
		t.Fatalf("期望新消息事件: %+v", event)
	}

	return event.Message.NewID
}

// requireNone 确认短时间内没有更多事件
func (c *collector) requireNone(t *testing.T) {
	t.Helper()

	select {
	case event := <-c.events:
		t.Fatalf("不应再有事件: %+v", event)
	case <-time.After(50 * time.Millisecond):
	}
}

// start 启动同步源并在测试结束时停止
func start(t *testing.T, source *Source, sink coreport.SyncSink) func() error {
	t.Helper()

	stop, err := source.Start(context.Background(), sink)
	if err != nil {
		t.Fatalf("启动同步源失败: %v", err)
	}
	t.Cleanup(func() { _ = stop() })

	return stop
}

// waitFor 轮询直到条件成立
func waitFor(t *testing.T, what string, condition func() bool) {
	t.Helper()

	deadline := time.Now().Add(waitLimit)
	for !condition() {
		if time.Now().After(deadline) {
			t.Fatalf("等待超时: %s", what)
		}

		time.Sleep(2 * time.Millisecond)
	}
}

// TestStartDeliversFrames 验证初注释、心跳、CRLF、多行和拆分帧，以及请求方法、路径和鉴权
func TestStartDeliversFrames(t *testing.T) {
	var requests atomic.Int32

	source, logs := newSource(t, func(w http.ResponseWriter, r *http.Request) {
		requests.Add(1)

		if r.Method != http.MethodGet || r.URL.Path != "/api/message/sync" {
			t.Errorf("请求不符: %s %s", r.Method, r.URL.Path)
		}
		if r.Header.Get("Authorization") != "Bearer secret" || r.Header.Get("Accept") != "text/event-stream" {
			t.Errorf("请求头不符: %v", r.Header)
		}

		write := openStream(t, w)
		write(": connected\n\n")
		write(messageFrame("9223372036854775807"))
		write(": ping\n\n")

		// CRLF 行结束，且 JSON 分成两行 data
		write("data: {\"type\":\"sync::new_message\",\r\ndata: \"data\":{\"new_id\":2,\"sender\":{\"value\":\"wxid_a\"}}}\r\n\r\n")

		// 一帧拆成多次网络写入，并夹带未知字段
		frame := "id: 9\nretry: 100\n" + messageFrame("3")
		for index := range len(frame) {
			write(frame[index : index+1])
		}

		// 非默认事件名不是同步数据
		write("event: other\n" + messageFrame("4"))
		write(messageFrame("5"))

		<-r.Context().Done()
	}, alwaysOnline())

	events := newCollector()
	start(t, source, events.sink)

	for _, want := range []uint64{9223372036854775807, 2, 3, 5} {
		if got := events.nextID(t); got != want {
			t.Fatalf("消息 ID 为 %d，期望 %d", got, want)
		}
	}

	events.requireNone(t)
	if requests.Load() != 1 {
		t.Fatalf("健康的流不应重连: %d", requests.Load())
	}
	if output := logs.String(); strings.Count(output, "Core 消息同步流已连接") != 1 {
		t.Fatalf("握手和心跳应只记录一次连接成功: %s", output)
	}
}

// TestStartSkipsInitAndBadFrames 验证初始化聚合、未识别 topic 和坏帧被跳过，连接保持且日志不含载荷
func TestStartSkipsInitAndBadFrames(t *testing.T) {
	const secret = "私密正文"

	var requests atomic.Int32

	source, logs := newSource(t, func(w http.ResponseWriter, r *http.Request) {
		requests.Add(1)

		write := openStream(t, w)
		write(": connected\n\n")
		write(`data: {"type":"init","data":{"messages":[{"new_id":100,"sender":{"value":"wxid_a"}}]}}` + "\n\n")
		write(`data: {"type":"sync::future","data":{"text":"` + secret + `"}}` + "\n\n")
		write(`data: {"type":"sync::new_message","data":{"content":{"value":"` + secret + `"}}}` + "\n\n")
		write(`data: not json ` + secret + "\n\n")
		write(`data: {"type":"sync::new_message","data":{"new_id":1.5,"sender":{"value":"` + secret + `"}}}` + "\n\n")
		write(messageFrame("6"))

		<-r.Context().Done()
	}, alwaysOnline())

	events := newCollector()
	start(t, source, events.sink)

	if got := events.nextID(t); got != 6 {
		t.Fatalf("只应投递有效消息: %d", got)
	}

	events.requireNone(t)
	if requests.Load() != 1 {
		t.Fatalf("坏帧不应触发重连: %d", requests.Load())
	}

	output := logs.String()
	if strings.Contains(output, secret) {
		t.Fatalf("日志泄露了载荷内容: %s", output)
	}
	if !strings.Contains(output, "sync::new_message") || !strings.Contains(output, "缺少必要身份字段") {
		t.Fatalf("日志缺少种类或原因: %s", output)
	}
	if !strings.Contains(output, "sync::future") {
		t.Fatalf("日志缺少未识别的种类: %s", output)
	}
}

// TestStartWaitsUntilOnline 验证未在线或状态查询失败时不订阅也不触发登录
func TestStartWaitsUntilOnline(t *testing.T) {
	var requests atomic.Int32

	login := &fakeLogin{state: func(call int) (coreport.LoginState, error) {
		switch call {
		case 1:
			return coreport.LoginState{Status: coreport.LoginUnknown}, errors.New("状态查询失败")
		case 2:
			return coreport.LoginState{Status: coreport.LoginUnLoggedIn}, nil
		case 3:
			return coreport.LoginState{Status: coreport.LoginLoggedIn, Account: &coreport.ContactData{Username: "wxid_me"}}, nil
		case 4:
			return coreport.LoginState{Status: coreport.LoginOffline, Account: &coreport.ContactData{Username: "wxid_me"}}, nil
		case 5:
			// 在线但未确认账号时仍不订阅
			return coreport.LoginState{Status: coreport.LoginOnline}, nil
		default:
			return online("wxid_me"), nil
		}
	}}

	source, _ := newSource(t, func(w http.ResponseWriter, r *http.Request) {
		requests.Add(1)

		if calls := login.count(); calls < 6 {
			t.Errorf("第 %d 次状态查询后就订阅了", calls)
		}

		write := openStream(t, w)
		write(": connected\n\n" + messageFrame("1"))

		<-r.Context().Done()
	}, login)

	events := newCollector()
	start(t, source, events.sink)

	if got := events.nextID(t); got != 1 {
		t.Fatalf("消息 ID 不符: %d", got)
	}
	if requests.Load() != 1 {
		t.Fatalf("订阅次数不符: %d", requests.Load())
	}
}

// TestStartReconnects 验证 200 JSON 错误、503、Core 重启后的重连，且重连后不重放
func TestStartReconnects(t *testing.T) {
	var requests atomic.Int32

	source, _ := newSource(t, func(w http.ResponseWriter, r *http.Request) {
		switch requests.Add(1) {
		case 1:
			// 登录检查失败时 Core 返回 200 JSON，不是成功的流
			w.Header().Set("Content-Type", "application/json")
			_, _ = io.WriteString(w, `{"code":-1,"message":"没登录呢~"}`)
		case 2:
			// sse 渠道关闭
			http.Error(w, "sse disabled", http.StatusServiceUnavailable)
		case 3:
			// 发出一条后连接结束，模拟 Core 重启
			write := openStream(t, w)
			write(": connected\n\n" + messageFrame("1"))
		case 4:
			// 半帧后断开，未终止的帧不能投递
			write := openStream(t, w)
			write(": connected\n\n" + `data: {"type":"sync::new_message","data":{"new_id":99,`)
		default:
			write := openStream(t, w)
			write(": connected\n\n" + messageFrame("2"))

			<-r.Context().Done()
		}
	}, alwaysOnline())

	events := newCollector()
	start(t, source, events.sink)

	for _, want := range []uint64{1, 2} {
		if got := events.nextID(t); got != want {
			t.Fatalf("消息 ID 为 %d，期望 %d", got, want)
		}
	}

	events.requireNone(t)
	if requests.Load() != 5 {
		t.Fatalf("订阅次数不符: %d", requests.Load())
	}
}

// TestStartChecksAccountOnReconnect 验证每次重连前核查账号，账号变化后停止接入并由 stop 报告
func TestStartChecksAccountOnReconnect(t *testing.T) {
	var requests atomic.Int32

	login := &fakeLogin{state: func(call int) (coreport.LoginState, error) {
		if call == 1 {
			return online("wxid_me"), nil
		}

		return online("wxid_other"), nil
	}}

	source, _ := newSource(t, func(w http.ResponseWriter, r *http.Request) {
		requests.Add(1)

		write := openStream(t, w)
		write(": connected\n\n" + messageFrame("1"))
	}, login)

	events := newCollector()
	stop := start(t, source, events.sink)

	if got := events.nextID(t); got != 1 {
		t.Fatalf("消息 ID 不符: %d", got)
	}

	waitFor(t, "账号变化后的状态核查", func() bool { return login.count() >= 2 })

	err := stop()
	failure, ok := errors.AsType[*coreport.Error](err)
	if !ok || failure.Kind != coreport.ErrorUnsupported {
		t.Fatalf("期望账号变化错误: %v", err)
	}
	if requests.Load() != 1 {
		t.Fatalf("账号变化后不应再订阅: %d", requests.Load())
	}

	// 同一个源再次启动仍拒绝变化后的账号
	again, err := source.Start(context.Background(), events.sink)
	if err != nil {
		t.Fatalf("再次启动失败: %v", err)
	}

	waitFor(t, "再次启动后的状态核查", func() bool { return login.count() >= 3 })

	if _, ok := errors.AsType[*coreport.Error](again()); !ok {
		t.Fatal("再次启动应继续拒绝变化后的账号")
	}
	if requests.Load() != 1 {
		t.Fatalf("再次启动后不应订阅: %d", requests.Load())
	}
}

// TestStartReconnectsOnIdle 验证连接无任何读取活动超过空闲期限后重连
func TestStartReconnectsOnIdle(t *testing.T) {
	var requests atomic.Int32

	source, logs := newSource(t, func(w http.ResponseWriter, r *http.Request) {
		write := openStream(t, w)
		write(": connected\n\n")

		// 第一条连接保持沉默，之后的连接正常投递
		if requests.Add(1) > 1 {
			write(messageFrame("1"))
		}

		<-r.Context().Done()
	}, alwaysOnline())
	source.idleTimeout = 60 * time.Millisecond

	events := newCollector()
	start(t, source, events.sink)

	if got := events.nextID(t); got != 1 {
		t.Fatalf("消息 ID 不符: %d", got)
	}
	if !strings.Contains(logs.String(), "同步流空闲超时") {
		t.Fatalf("日志缺少空闲超时原因: %s", logs.String())
	}
}

// TestStartKeepsStreamOnHeartbeat 验证心跳重置空闲判断
func TestStartKeepsStreamOnHeartbeat(t *testing.T) {
	var requests atomic.Int32

	source, _ := newSource(t, func(w http.ResponseWriter, r *http.Request) {
		requests.Add(1)

		write := openStream(t, w)
		write(": connected\n\n")

		// 心跳间隔短于空闲期限，总时长远超空闲期限
		for range 12 {
			time.Sleep(25 * time.Millisecond)
			write(": ping\n\n")
		}
		write(messageFrame("1"))

		<-r.Context().Done()
	}, alwaysOnline())
	source.idleTimeout = 100 * time.Millisecond

	events := newCollector()
	start(t, source, events.sink)

	if got := events.nextID(t); got != 1 {
		t.Fatalf("消息 ID 不符: %d", got)
	}
	if requests.Load() != 1 {
		t.Fatalf("有心跳的流不应重连: %d", requests.Load())
	}
}

// TestStartIgnoresBackpressureAsIdle 验证等待接收方的时间不计入网络空闲
func TestStartIgnoresBackpressureAsIdle(t *testing.T) {
	var requests atomic.Int32

	source, _ := newSource(t, func(w http.ResponseWriter, r *http.Request) {
		requests.Add(1)

		write := openStream(t, w)
		write(": connected\n\n" + messageFrame("1") + messageFrame("2"))

		// 之后持续心跳，保证网络本身不空闲
		ticker := time.NewTicker(20 * time.Millisecond)
		defer ticker.Stop()

		for {
			select {
			case <-r.Context().Done():
				return
			case <-ticker.C:
				write(": ping\n\n")
			}
		}
	}, alwaysOnline())
	source.idleTimeout = 80 * time.Millisecond

	events := newCollector()

	var first atomic.Bool
	start(t, source, func(ctx context.Context, event coreport.Event) error {
		// 第一条事件占用远超空闲期限的时间
		if first.CompareAndSwap(false, true) {
			time.Sleep(4 * source.idleTimeout)
		}

		return events.sink(ctx, event)
	})

	for _, want := range []uint64{1, 2} {
		if got := events.nextID(t); got != want {
			t.Fatalf("消息 ID 为 %d，期望 %d", got, want)
		}
	}
	if requests.Load() != 1 {
		t.Fatalf("背压不应导致重连: %d", requests.Load())
	}
}

// TestStopReleasesBlockedSink 验证入口满时 stop 解除接收方等待，并可重复、并发调用
func TestStopReleasesBlockedSink(t *testing.T) {
	closed := make(chan struct{})

	source, _ := newSource(t, func(w http.ResponseWriter, r *http.Request) {
		write := openStream(t, w)
		write(": connected\n\n" + messageFrame("1") + messageFrame("2"))

		<-r.Context().Done()
		close(closed)
	}, alwaysOnline())

	entered := make(chan struct{})

	var calls atomic.Int32
	stop, err := source.Start(context.Background(), func(ctx context.Context, _ coreport.Event) error {
		// 模拟满入口：一直等到源被取消
		if calls.Add(1) == 1 {
			close(entered)
		}
		<-ctx.Done()

		return ctx.Err()
	})
	if err != nil {
		t.Fatalf("启动同步源失败: %v", err)
	}

	select {
	case <-entered:
	case <-time.After(waitLimit):
		t.Fatal("接收方未被调用")
	}

	// 并发与重复 stop 都应返回 nil
	var group sync.WaitGroup
	for range 4 {
		group.Go(func() {
			if err := stop(); err != nil {
				t.Errorf("stop 返回错误: %v", err)
			}
		})
	}
	group.Wait()

	if err := stop(); err != nil {
		t.Fatalf("重复 stop 返回错误: %v", err)
	}

	select {
	case <-closed:
	case <-time.After(waitLimit):
		t.Fatal("stop 后流连接未关闭")
	}
	if calls.Load() != 1 {
		t.Fatalf("stop 后不应继续投递: %d", calls.Load())
	}
}

// TestStopDuringWait 验证 stop 解除等待在线和退避等待，父上下文取消同样结束监督任务
func TestStopDuringWait(t *testing.T) {
	login := &fakeLogin{state: func(int) (coreport.LoginState, error) {
		return coreport.LoginState{Status: coreport.LoginOffline}, nil
	}}

	source, _ := newSource(t, func(http.ResponseWriter, *http.Request) {
		t.Error("离线时不应订阅")
	}, login)
	source.retryMin = time.Hour

	stop, err := source.Start(context.Background(), newCollector().sink)
	if err != nil {
		t.Fatalf("启动同步源失败: %v", err)
	}

	waitFor(t, "首次状态核查", func() bool { return login.count() >= 1 })

	if err := stop(); err != nil {
		t.Fatalf("stop 返回错误: %v", err)
	}

	// 父上下文取消后 stop 仍可调用并立即返回
	ctx, cancel := context.WithCancel(context.Background())
	stop, err = source.Start(ctx, newCollector().sink)
	if err != nil {
		t.Fatalf("启动同步源失败: %v", err)
	}

	cancel()
	if err := stop(); err != nil {
		t.Fatalf("父上下文取消后 stop 返回错误: %v", err)
	}
}

// TestStartContinuesAfterSinkError 验证接收方的非取消错误只记录，不中断后续投递
func TestStartContinuesAfterSinkError(t *testing.T) {
	var requests atomic.Int32

	source, logs := newSource(t, func(w http.ResponseWriter, r *http.Request) {
		requests.Add(1)

		write := openStream(t, w)
		write(": connected\n\n" + messageFrame("1") + messageFrame("2"))

		<-r.Context().Done()
	}, alwaysOnline())

	events := newCollector()
	start(t, source, func(ctx context.Context, event coreport.Event) error {
		if event.Message.NewID == 1 {
			return errors.New("入口已关闭")
		}

		return events.sink(ctx, event)
	})

	if got := events.nextID(t); got != 2 {
		t.Fatalf("消息 ID 不符: %d", got)
	}
	if requests.Load() != 1 {
		t.Fatalf("接收方错误不应导致重连: %d", requests.Load())
	}
	if !strings.Contains(logs.String(), "同步数据未被接收") {
		t.Fatalf("日志缺少接收失败记录: %s", logs.String())
	}
}

// TestStartRejectsNilSink 验证空接收方被拒绝
func TestStartRejectsNilSink(t *testing.T) {
	source, _ := newSource(t, func(http.ResponseWriter, *http.Request) {}, alwaysOnline())

	stop, err := source.Start(context.Background(), nil)
	if stop != nil {
		t.Fatal("失败时不应返回 stop")
	}

	failure, ok := errors.AsType[*coreport.Error](err)
	if !ok || failure.Kind != coreport.ErrorInvalidArgument {
		t.Fatalf("期望参数错误: %v", err)
	}
}
