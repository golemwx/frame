package lifecycle

import (
	"context"
	"errors"
	core "github.com/golemwx/core"
	"sync/atomic"
	"testing"
)

// TestStopCancelsAndWaitsForStart 验证取消 Core 启动等待后再调用真实停止
func TestStopCancelsAndWaitsForStart(t *testing.T) {
	var stopped atomic.Int32
	started := make(chan struct{})
	controller := &Controller{start: func(ctx context.Context, _ core.Option) error { close(started); <-ctx.Done(); return nil }, stop: func() error { stopped.Add(1); return nil }}
	go func() { _ = controller.Start(context.Background()) }()
	<-started
	if err := controller.Stop(); err != nil {
		t.Fatal(err)
	}
	if stopped.Load() != 1 {
		t.Fatalf("Core stop 次数错误: %d", stopped.Load())
	}
	if err := controller.Stop(); err != nil || stopped.Load() != 1 {
		t.Fatalf("重复 stop 不幂等: %v", err)
	}
}

// TestStopReturnsCoreFailure 验证 Core 收尾错误不能被隐藏
func TestStopReturnsCoreFailure(t *testing.T) {
	failure := errors.New("Core stop failed")
	controller := &Controller{start: func(context.Context, core.Option) error { return nil }, stop: func() error { return failure }}
	if err := controller.Start(context.Background()); err != nil {
		t.Fatal(err)
	}
	if err := controller.Stop(); !errors.Is(err, failure) {
		t.Fatalf("Core 停止错误丢失: %v", err)
	}
}
