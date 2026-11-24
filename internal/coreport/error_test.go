package coreport

import (
	"context"
	"errors"
	"fmt"
	"testing"
)

// TestErrorChain 验证包装后仍能识别取消、期限以及 Core 业务错误
func TestErrorChain(t *testing.T) {
	for _, tc := range []struct {
		name  string
		kind  ErrorKind
		cause error
	}{
		{name: "canceled", kind: ErrorCanceled, cause: context.Canceled},
		{name: "deadline", kind: ErrorDeadline, cause: context.DeadlineExceeded},
	} {
		t.Run(tc.name, func(t *testing.T) {
			original := &Error{
				Operation: "message.send",
				Kind:      tc.kind,
				Cause:     fmt.Errorf("request: %w", tc.cause),
			}
			err := fmt.Errorf("host: %w", original)
			if !errors.Is(err, tc.cause) {
				t.Fatalf("底层原因丢失: %v", err)
			}

			got, ok := errors.AsType[*Error](err)
			if !ok || got != original || got.Kind != tc.kind {
				t.Fatalf("Core 错误类型或分类丢失: %v", err)
			}
		})
	}

	original := &Error{
		Operation:  "contact.detail",
		Kind:       ErrorBusiness,
		HTTPStatus: 200,
		Code:       -44,
		Message:    "需要朋友验证",
	}
	got, ok := errors.AsType[*Error](fmt.Errorf("query: %w", original))
	if !ok || got.HTTPStatus != 200 || got.Code != -44 || got.Kind != ErrorBusiness {
		t.Fatalf("HTTP 成功状态与业务失败未独立保留: %+v", got)
	}
}

// TestErrorText 验证显式说明和底层错误的展示优先级
func TestErrorText(t *testing.T) {
	for _, tc := range []struct {
		name string
		err  *Error
		want string
	}{
		{
			name: "explicit message",
			err:  &Error{Operation: "login", Message: "登录失败", Cause: context.Canceled},
			want: "login: 登录失败",
		},
		{
			name: "cause fallback",
			err:  &Error{Operation: "login", Cause: context.Canceled},
			want: "login: context canceled",
		},
		{name: "message only", err: &Error{Message: "拒绝请求"}, want: "拒绝请求"},
		{name: "zero value", err: &Error{}, want: "core call failed"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			if got := tc.err.Error(); got != tc.want {
				t.Fatalf("Error() = %q，期望 %q", got, tc.want)
			}
		})
	}
}
