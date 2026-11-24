package plugins

import (
	"context"
	"errors"
	"testing"
	"time"

	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

// TestManagementGate 验证等待取消、pending 拒绝及入口登记成对释放
func TestManagementGate(t *testing.T) {
	manager := newManagerTestManager(t)
	if err := manager.acquire(t.Context(), "plugin"); status.Code(err) != codes.FailedPrecondition {
		t.Fatalf("启动前应拒绝目标管理: %v", err)
	}
	manager.started = true
	if err := manager.acquire(t.Context(), ""); err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithCancel(t.Context())
	cancel()
	if err := manager.acquire(ctx, ""); !errors.Is(err, context.Canceled) {
		t.Fatalf("占用中的入口应可取消等待: %v", err)
	}
	if !manager.managing || len(manager.controlGate) != 1 {
		t.Fatal("取消等待不能释放其他管理流程的入口")
	}
	manager.release()
	manager.plugins["pending"] = &plugin{pending: true}
	if err := manager.acquire(t.Context(), "pending"); status.Code(err) != codes.FailedPrecondition {
		t.Fatalf("pending 应立即拒绝: %v", err)
	}
	if manager.managing || len(manager.controlGate) != 0 {
		t.Fatal("拒绝 pending 后入口不能残留占有")
	}
}

// TestControlBudget 验证单次预算、调用方更早期限及已取消时不发送调用
func TestControlBudget(t *testing.T) {
	manager := newManagerTestManager(t)
	ctx, cancel := context.WithTimeout(t.Context(), time.Second)
	defer cancel()
	deadline, _ := ctx.Deadline()
	expected := errors.New("调用失败")
	err := manager.control(ctx, func(request context.Context) error {
		actual, ok := request.Deadline()
		if !ok || !actual.Equal(deadline) {
			t.Fatal("单次预算未保留调用方更早的期限")
		}
		return expected
	})
	if !errors.Is(err, expected) {
		t.Fatalf("控制调用应保留错误: %v", err)
	}
	err = manager.control(t.Context(), func(request context.Context) error {
		deadline, ok := request.Deadline()
		if !ok || time.Until(deadline) > controlTimeout || time.Until(deadline) < controlTimeout-time.Second {
			t.Fatal("未设置固定单次预算")
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	cancel()
	if err := manager.control(ctx, func(context.Context) error { t.Fatal("已取消时不能发送控制调用"); return nil }); !errors.Is(err, context.Canceled) {
		t.Fatalf("应返回取消错误: %v", err)
	}
}
