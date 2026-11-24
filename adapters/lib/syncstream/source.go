package syncstream

import (
	"context"
	"errors"
	"log/slog"
	"sync"

	coresync "github.com/golemwx/core/service/sync"
	"github.com/golemwx/frame/internal/coreport"
)

// Source 在启动 Core 前登记唯一同步回调
type Source struct {
	mu        sync.Mutex                                  // 保护本源的订阅登记
	active    bool                                        // 是否仍持有本轮订阅
	logger    *slog.Logger                                // 不记录原始 payload 的诊断日志
	subscribe func(coresync.EventHandler) (func(), error) // Core 订阅入口
}

// subscription 管理准入、在途回调和停止所有权
type subscription struct {
	mu          sync.Mutex     // 保护关闭准入与登记在途
	closing     bool           // 停止后拒绝迟到回调
	inFlight    sync.WaitGroup // 本源已接纳的回调
	once        sync.Once      // 同一轮注销只执行一次
	unsubscribe func()         // Core 的注销与排空入口
}

// New 创建同步源，不提前启动 Core
func New(logger *slog.Logger) *Source {
	if logger == nil {
		logger = slog.Default()
	}
	return &Source{logger: logger, subscribe: coresync.Subscribe}
}

var _ coreport.SyncSource = (*Source)(nil)

// Start 同步登记回调，满入口时在当前回调等待至消费或取消
func (source *Source) Start(ctx context.Context, sink coreport.SyncSink) (func() error, error) {
	if err := ctx.Err(); err != nil {
		return nil, callError("syncstream.Start", err)
	}
	if sink == nil {
		return nil, &coreport.Error{Operation: "syncstream.Start", Kind: coreport.ErrorInvalidArgument, Message: "同步接收函数不能为空"}
	}
	source.mu.Lock()
	defer source.mu.Unlock()
	if source.active {
		return nil, &coreport.Error{Operation: "syncstream.Start", Kind: coreport.ErrorNotReady, Message: "同步源仍持有订阅"}
	}
	runCtx, cancel := context.WithCancel(ctx)
	run := &subscription{}
	unsubscribe, err := source.subscribe(func(event coresync.Event) {
		run.mu.Lock()
		if run.closing || runCtx.Err() != nil {
			run.mu.Unlock()
			return
		}
		run.inFlight.Add(1)
		run.mu.Unlock()
		defer run.inFlight.Done()
		converted, err := convertEvent(event)
		if err == nil {
			err = sink(runCtx, converted)
		}
		if err != nil && !errors.Is(err, context.Canceled) && !errors.Is(err, context.DeadlineExceeded) {
			source.logger.ErrorContext(runCtx, "同步事件接入失败", "kind", string(event.Kind), "error", err)
		}
	})
	if err != nil {
		cancel()
		return nil, callError("syncstream.Start", err)
	}
	run.unsubscribe = unsubscribe
	source.active = true
	stop := func() error {
		run.once.Do(func() {
			run.mu.Lock()
			run.closing = true
			run.mu.Unlock()
			cancel()
			run.unsubscribe()
			run.inFlight.Wait()
			source.mu.Lock()
			source.active = false
			source.mu.Unlock()
		})
		return nil
	}
	return stop, nil
}
