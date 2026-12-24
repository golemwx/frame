package miniapp

import (
	"context"
	"fmt"
	"strings"
	"testing"
	"time"

	"github.com/golemwx/frame/internal/coreport"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

// TestNewRejectsNilDependencies 验证普通 nil 与 typed nil 依赖都被拒绝
func TestNewRejectsNilDependencies(t *testing.T) {
	var typedNilCore *miniappCore
	var typedNilState *miniappState
	for _, test := range []struct {
		name string       // 用例名称
		deps Dependencies // 构造依赖
	}{
		{name: "空依赖"},
		{name: "typed nil Core", deps: Dependencies{Core: typedNilCore, State: &miniappState{ready: true}}},
		{name: "typed nil State", deps: Dependencies{Core: &miniappCore{}, State: typedNilState}},
	} {
		t.Run(test.name, func(t *testing.T) {
			service, err := New(test.deps)
			if service != nil || status.Code(err) != codes.InvalidArgument {
				t.Fatalf("New() = (%v, %v), want nil and InvalidArgument", service, err)
			}
		})
	}
}

// TestMethodsRequireReadyAndContext 验证十九项方法在未就绪、取消和超期时不调用 Core
func TestMethodsRequireReadyAndContext(t *testing.T) {
	core := &miniappCore{}
	state := &miniappState{ready: false}
	service, err := New(Dependencies{Core: core, State: state})
	if err != nil {
		t.Fatal(err)
	}

	for _, call := range miniappCalls(service) {
		t.Run("未就绪/"+call.name, func(t *testing.T) {
			if err := call.call(t.Context()); status.Code(err) != codes.FailedPrecondition {
				t.Fatalf("未就绪错误 = %v, want FailedPrecondition", err)
			}
		})
	}
	if core.calls != 0 {
		t.Fatalf("未就绪时调用了 Core %d 次", core.calls)
	}

	state.ready = true
	canceled, cancel := context.WithCancel(t.Context())
	cancel()
	for _, call := range miniappCalls(service) {
		t.Run("取消/"+call.name, func(t *testing.T) {
			if err := call.call(canceled); status.Code(err) != codes.Canceled {
				t.Fatalf("取消错误 = %v, want Canceled", err)
			}
		})
	}
	if core.calls != 0 {
		t.Fatalf("取消时调用了 Core %d 次", core.calls)
	}

	expired, cancelExpired := context.WithDeadline(t.Context(), time.Now().Add(-time.Second))
	defer cancelExpired()
	for _, call := range miniappCalls(service) {
		t.Run("超期/"+call.name, func(t *testing.T) {
			if err := call.call(expired); status.Code(err) != codes.DeadlineExceeded {
				t.Fatalf("超期错误 = %v, want DeadlineExceeded", err)
			}
		})
	}
	if core.calls != 0 {
		t.Fatalf("超期时调用了 Core %d 次", core.calls)
	}
}

// TestMethodsMapCoreErrors 验证十九项方法都将 Core 错误交给统一状态转换
func TestMethodsMapCoreErrors(t *testing.T) {
	for _, test := range []struct {
		name   string     // 用例名称
		err    error      // Core 注入错误
		want   codes.Code // 预期状态码
		secret string     // 不得泄露的私有信息
	}{
		{name: "认证失败", err: &coreport.Error{Kind: coreport.ErrorUnauthorized, Message: "private"}, want: codes.Unauthenticated, secret: "private"},
		{name: "业务失败", err: &coreport.Error{Kind: coreport.ErrorBusiness, Code: 9, Message: "private"}, want: codes.Unknown, secret: "private"},
		{name: "期限透传", err: fmt.Errorf("wrapped: %w", context.DeadlineExceeded), want: codes.DeadlineExceeded},
	} {
		t.Run(test.name, func(t *testing.T) {
			core := &miniappCore{}
			setMiniappCoreError(core, test.err)
			service := newMiniappService(t, core, true)
			calls := miniappCalls(service)
			for _, call := range calls {
				t.Run(call.name, func(t *testing.T) {
					err := call.call(t.Context())
					if status.Code(err) != test.want {
						t.Fatalf("错误 = %v, want %s", err, test.want)
					}
					if test.secret != "" && strings.Contains(err.Error(), test.secret) {
						t.Fatal("错误信息泄露了 Core 私有内容")
					}
				})
			}
			if core.calls != len(calls) {
				t.Fatalf("Core 调用次数 = %d, want %d", core.calls, len(calls))
			}
		})
	}
}
