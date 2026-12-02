package lifecycle

import (
	"context"
	"sync"

	core "github.com/golemwx/core"
	"github.com/golemwx/frame/internal/coreport"
)

// Controller 管理一个嵌入 Core 的真实启停
type Controller struct {
	mu     sync.Mutex                               // 保护单轮生命周期登记
	option core.Option                              // 仅留在 Embed 内的 Core 注入参数
	start  func(context.Context, core.Option) error // Core 启动入口
	stop   func() error                             // Core 同步停止入口
	run    *execution                               // 当前唯一启动轮次
}

// execution 保留停止期间的启动完成信号及汇总结果
type execution struct {
	cancel context.CancelFunc // 解除 Core 初始化和运行等待
	ready  chan struct{}      // 启动调用已返回
	once   sync.Once          // 停止只执行一次
	err    error              // 停止返回的实际错误
}

// New 保存入口提供的 Core 参数，不访问设备或会话文件
func New(option core.Option) *Controller {
	return &Controller{option: option, start: core.Start, stop: core.Stop}
}

var _ coreport.Lifecycle = (*Controller)(nil)

// Start 启动唯一 Core 实例，完成不代表账号已经在线
func (controller *Controller) Start(ctx context.Context) error {
	if err := ctx.Err(); err != nil {
		return callError("lifecycle.Start", err)
	}
	controller.mu.Lock()
	if controller.run != nil {
		controller.mu.Unlock()
		return &coreport.Error{Operation: "lifecycle.Start", Kind: coreport.ErrorNotReady, Message: "Core 已启动或本轮已结束"}
	}
	runCtx, cancel := context.WithCancel(ctx)
	run := &execution{cancel: cancel, ready: make(chan struct{})}
	controller.run = run
	controller.mu.Unlock()
	err := controller.start(runCtx, controller.option)
	if err != nil {
		cancel()
	}
	close(run.ready)
	return callError("lifecycle.Start", err)
}

// Stop 取消初始化并等待 Core 的真实收尾，可并发重复调用
func (controller *Controller) Stop() error {
	controller.mu.Lock()
	run := controller.run
	controller.mu.Unlock()
	if run == nil {
		return nil
	}
	run.once.Do(func() {
		run.cancel()
		<-run.ready
		run.err = callError("lifecycle.Stop", controller.stop())
	})
	return run.err
}
