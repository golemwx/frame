package events

import (
	"context"
	"log/slog"
	"reflect"
	"sync"

	"github.com/golemwx/frame/internal/plugins"
	eventtype "github.com/golemwx/sdk/types/event"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

// Options 持有事件分发器的可选基础依赖
type Options struct {
	Logger *slog.Logger // 结构化日志，空值使用默认日志
}

// Routes 提供当前已启用插件的只读订阅路由
type Routes interface {
	// Observers 返回匹配主题的观察路由
	Observers(topic string) []plugins.Route
	// Consumers 返回按有效优先级和 ID 排序的消费路由
	Consumers(topic string) []plugins.Route
}

// SessionLookup 查询 SDK 当前有效会话租约
type SessionLookup interface {
	// SessionHolder 返回目标当前有效的租约持有者
	SessionHolder(target string) string
}

// CommandHandler 识别并执行唯一的主命令处理路径
type CommandHandler interface {
	// Handle 返回事件是否已被识别为命令
	Handle(ctx context.Context, event *eventtype.Event) (bool, error)
}

// Dispatcher 使用唯一有界队列并发处理 SDK 事件
type Dispatcher struct {
	logger *slog.Logger          // 分发边界日志
	queue  chan *eventtype.Event // 唯一事件队列

	inputClosed chan struct{} // 停止接纳信号，唤醒正在等待容量的发布者
	inputDone   chan struct{} // 发布者退出且队列关闭完成
	runDone     chan struct{} // 唯一分发循环结束
	publishers  sync.WaitGroup

	mu           sync.Mutex // 保护绑定、启动和输入关闭状态
	routes       Routes
	sessions     SessionLookup
	commands     CommandHandler
	bound        bool
	started      bool
	inputClosing bool
	runErr       error
}

// New 创建唯一有界队列，不隐式创建事件输入来源
func New(options Options) (*Dispatcher, error) {
	logger := options.Logger
	if logger == nil {
		logger = slog.Default()
	}

	return &Dispatcher{
		logger:      logger,
		queue:       make(chan *eventtype.Event, queueCapacity),
		inputClosed: make(chan struct{}),
		inputDone:   make(chan struct{}),
		runDone:     make(chan struct{}),
	}, nil
}

// Bind 在 Run 前一次性绑定路由、会话租约和命令处理依赖
func (dispatcher *Dispatcher) Bind(routes Routes, sessions SessionLookup, commands CommandHandler) error {
	if dispatcher == nil {
		return status.Error(codes.InvalidArgument, "事件分发器不能为空")
	}
	if isNilDependency(routes) || isNilDependency(sessions) || isNilDependency(commands) {
		return status.Error(codes.InvalidArgument, "事件分发依赖不能为空")
	}

	dispatcher.mu.Lock()
	defer dispatcher.mu.Unlock()
	if dispatcher.started {
		return status.Error(codes.FailedPrecondition, "事件分发器已启动")
	}
	if dispatcher.bound {
		return status.Error(codes.FailedPrecondition, "事件分发依赖只能绑定一次")
	}
	dispatcher.routes = routes
	dispatcher.sessions = sessions
	dispatcher.commands = commands
	dispatcher.bound = true
	return nil
}

// Run 启动唯一分发循环，并在返回前等待所有在途分支结束
func (dispatcher *Dispatcher) Run(ctx context.Context) error {
	if dispatcher == nil || ctx == nil {
		return status.Error(codes.InvalidArgument, "事件分发器和运行上下文不能为空")
	}

	dispatcher.mu.Lock()
	if !dispatcher.bound {
		dispatcher.mu.Unlock()
		return status.Error(codes.FailedPrecondition, "事件分发器尚未绑定依赖")
	}
	if dispatcher.started {
		dispatcher.mu.Unlock()
		return status.Error(codes.FailedPrecondition, "事件分发器只能启动一次")
	}
	if err := ctx.Err(); err != nil {
		dispatcher.mu.Unlock()
		return err
	}
	dispatcher.started = true
	routes, sessions, commands := dispatcher.routes, dispatcher.sessions, dispatcher.commands
	dispatcher.mu.Unlock()

	runCtx, cancel := context.WithCancel(ctx)
	defer cancel()

	var events sync.WaitGroup
	finish := func(err error) error {
		if err != nil {
			cancel()
		}
		events.Wait()
		cancel()
		dispatcher.mu.Lock()
		dispatcher.runErr = err
		close(dispatcher.runDone)
		dispatcher.mu.Unlock()
		return err
	}

	semaphore := make(chan struct{}, maxInflight)
	for {
		if runCtx.Err() != nil {
			return finish(runCtx.Err())
		}
		select {
		case semaphore <- struct{}{}:
		case <-runCtx.Done():
			return finish(runCtx.Err())
		}

		if runCtx.Err() != nil {
			<-semaphore
			return finish(runCtx.Err())
		}
		select {
		case event, ok := <-dispatcher.queue:
			if !ok {
				<-semaphore
				if err := runCtx.Err(); err != nil {
					return finish(err)
				}
				return finish(nil)
			}
			if err := runCtx.Err(); err != nil {
				<-semaphore
				return finish(err)
			}
			events.Add(1)
			go func(event *eventtype.Event) {
				defer events.Done()
				defer func() { <-semaphore }()
				dispatcher.process(runCtx, event, routes, sessions, commands)
			}(event)
		case <-runCtx.Done():
			<-semaphore
			return finish(runCtx.Err())
		}
	}
}

// isNilDependency 识别普通 nil 和接口中封装的 nil 指针
func isNilDependency(dependency any) bool {
	if dependency == nil {
		return true
	}
	value := reflect.ValueOf(dependency)
	switch value.Kind() {
	case reflect.Chan, reflect.Func, reflect.Interface, reflect.Map, reflect.Pointer, reflect.Slice:
		return value.IsNil()
	default:
		return false
	}
}
