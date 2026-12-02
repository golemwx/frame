package events

import (
	"context"
	"errors"
	"sync"
	"testing"
	"time"

	eventtype "github.com/golemwx/sdk/types/event"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

// TestPublish 验证事件参数检查、有限容量和可取消背压
func TestPublish(t *testing.T) {
	dispatcher, err := New(Options{})
	if err != nil {
		t.Fatal(err)
	}
	if err := dispatcher.Publish(context.Background(), nil); status.Code(err) != codes.InvalidArgument {
		t.Fatalf("空事件错误码 = %v，期望 InvalidArgument", status.Code(err))
	}
	if err := dispatcher.Publish(context.Background(), &eventtype.Event{ID: "missing-topic"}); status.Code(err) != codes.InvalidArgument {
		t.Fatalf("缺少主题错误码 = %v，期望 InvalidArgument", status.Code(err))
	}
	for i := 0; i < queueCapacity; i++ {
		if err := dispatcher.Publish(context.Background(), &eventtype.Event{ID: "event", Topic: "test"}); err != nil {
			t.Fatalf("填充队列失败: %v", err)
		}
	}

	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	err = dispatcher.Publish(ctx, &eventtype.Event{ID: "cancelled", Topic: "test"})
	if !errors.Is(err, context.Canceled) {
		t.Fatalf("已取消发布错误 = %v，期望 context.Canceled", err)
	}
}

// TestCloseInput 验证停止接纳会唤醒发布者并等待安全关闭队列
func TestCloseInput(t *testing.T) {
	dispatcher, err := New(Options{})
	if err != nil {
		t.Fatal(err)
	}
	if err := dispatcher.Bind(testRoutes{}, testSessions{}, &testCommands{}); err != nil {
		t.Fatal(err)
	}
	for i := 0; i < queueCapacity; i++ {
		if err := dispatcher.Publish(context.Background(), &eventtype.Event{ID: "queued", Topic: "test"}); err != nil {
			t.Fatal(err)
		}
	}
	if err := dispatcher.Drain(context.Background()); status.Code(err) != codes.FailedPrecondition {
		t.Fatalf("关闭输入前排空错误码 = %v，期望 FailedPrecondition", status.Code(err))
	}

	publisherDone := make(chan error, 1)
	go func() {
		publisherDone <- dispatcher.Publish(context.Background(), &eventtype.Event{ID: "waiting", Topic: "test"})
	}()

	closedCtx, cancel := context.WithCancel(context.Background())
	cancel()
	if err := dispatcher.CloseInput(closedCtx); !errors.Is(err, context.Canceled) {
		t.Fatalf("取消关闭等待错误 = %v，期望 context.Canceled", err)
	}
	if err := dispatcher.CloseInput(context.Background()); err != nil {
		t.Fatalf("等待关闭流程结束失败: %v", err)
	}
	select {
	case err := <-publisherDone:
		if status.Code(err) != codes.FailedPrecondition {
			t.Fatalf("关闭期间发布错误码 = %v，期望 FailedPrecondition", status.Code(err))
		}
	case <-time.After(3 * time.Second):
		t.Fatal("等待容量的发布者未被输入关闭唤醒")
	}
	if err := dispatcher.Publish(context.Background(), &eventtype.Event{ID: "late", Topic: "test"}); status.Code(err) != codes.FailedPrecondition {
		t.Fatalf("关闭后发布错误码 = %v，期望 FailedPrecondition", status.Code(err))
	}
	drainCtx, cancelDrain := context.WithCancel(context.Background())
	cancelDrain()
	if err := dispatcher.Drain(drainCtx); !errors.Is(err, context.Canceled) {
		t.Fatalf("Run 前取消排空错误 = %v，期望 context.Canceled", err)
	}

	runDone := make(chan error, 1)
	go func() { runDone <- dispatcher.Run(context.Background()) }()
	if err := dispatcher.Drain(context.Background()); err != nil {
		t.Fatalf("已接纳事件排空失败: %v", err)
	}
	if err := <-runDone; err != nil {
		t.Fatalf("关闭队列后 Run 错误: %v", err)
	}
}

// TestConcurrentPublishAndCloseInput 验证关闭与多发布者并发时安全停止接纳
func TestConcurrentPublishAndCloseInput(t *testing.T) {
	dispatcher, err := New(Options{})
	if err != nil {
		t.Fatal(err)
	}
	if err := dispatcher.Bind(testRoutes{}, testSessions{}, &testCommands{}); err != nil {
		t.Fatal(err)
	}

	var publishers sync.WaitGroup
	for range queueCapacity * 2 {
		publishers.Add(1)
		go func() {
			defer publishers.Done()
			err := dispatcher.Publish(context.Background(), &eventtype.Event{ID: "parallel", Topic: "test"})
			if err != nil && status.Code(err) != codes.FailedPrecondition {
				t.Errorf("并发发布返回意外错误: %v", err)
			}
		}()
	}
	if err := dispatcher.CloseInput(context.Background()); err != nil {
		t.Fatalf("并发关闭输入失败: %v", err)
	}
	publishers.Wait()
	if got := len(dispatcher.queue); got > queueCapacity {
		t.Fatalf("关闭后队列长度 = %d，超过容量 %d", got, queueCapacity)
	}

	runDone := make(chan error, 1)
	go func() { runDone <- dispatcher.Run(context.Background()) }()
	if err := dispatcher.Drain(context.Background()); err != nil {
		t.Fatalf("并发发布事件排空失败: %v", err)
	}
	if err := <-runDone; err != nil {
		t.Fatalf("并发关闭后的 Run 返回错误: %v", err)
	}
}
