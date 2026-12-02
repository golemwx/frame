package util

import (
	"context"
	"testing"
	"time"

	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

// TestIsNil 验证普通值和接口封装的空值保持相同判定
func TestIsNil(t *testing.T) {
	var pointer *int
	var values []string
	for _, test := range []struct {
		name  string // 用例名称
		value any    // 待检查的值
		want  bool   // 是否为空
	}{
		{name: "空接口", want: true},
		{name: "空指针", value: pointer, want: true},
		{name: "空切片", value: values, want: true},
		{name: "零值", value: 0},
		{name: "非空指针", value: new(int)},
		{name: "已分配空切片", value: []string{}},
	} {
		t.Run(test.name, func(t *testing.T) {
			if got := IsNil(test.value); got != test.want {
				t.Fatalf("IsNil() = %v，期望 %v", got, test.want)
			}
		})
	}
}

// TestCheckReady 验证上下文错误优先于未就绪，并保持公共错误分类
func TestCheckReady(t *testing.T) {
	canceled, cancel := context.WithCancel(t.Context())
	cancel()
	expired, stop := context.WithDeadline(t.Context(), time.Unix(0, 0))
	defer stop()
	for _, test := range []struct {
		name  string          // 用例名称
		ctx   context.Context // 本次调用上下文
		ready bool            // 当前就绪状态
		code  codes.Code      // 预期错误分类
	}{
		{name: "空上下文", code: codes.InvalidArgument},
		{name: "已取消", ctx: canceled, code: codes.Canceled},
		{name: "已过期", ctx: expired, code: codes.DeadlineExceeded},
		{name: "未就绪", ctx: t.Context(), code: codes.FailedPrecondition},
		{name: "已就绪", ctx: t.Context(), ready: true, code: codes.OK},
	} {
		t.Run(test.name, func(t *testing.T) {
			if got := status.Code(CheckReady(test.ctx, test.ready)); got != test.code {
				t.Fatalf("CheckReady() = %v，期望 %v", got, test.code)
			}
		})
	}
}
