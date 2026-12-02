package host

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"testing"

	"github.com/golemwx/frame/internal/coreport"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

// TestStatusError 验证错误分类与私有信息隐藏
func TestStatusError(t *testing.T) {
	tests := []struct {
		name   string     // 用例名称
		err    error      // 测试注入错误
		want   codes.Code // 预期错误状态
		secret string     // 不得公开的私有信息
	}{
		{name: "nil", want: codes.OK},
		{name: "wrapped context cancellation", err: fmt.Errorf("wrapped: %w", context.Canceled), want: codes.Canceled},
		{name: "canceled", err: &coreport.Error{Kind: coreport.ErrorCanceled}, want: codes.Canceled},
		{name: "wrapped context deadline", err: fmt.Errorf("wrapped: %w", context.DeadlineExceeded), want: codes.DeadlineExceeded},
		{name: "deadline", err: &coreport.Error{Kind: coreport.ErrorDeadline}, want: codes.DeadlineExceeded},
		{name: "transport", err: &coreport.Error{Kind: coreport.ErrorTransport}, want: codes.Unavailable},
		{name: "unauthorized", err: &coreport.Error{Kind: coreport.ErrorUnauthorized}, want: codes.Unauthenticated},
		{name: "not ready", err: &coreport.Error{Kind: coreport.ErrorNotReady}, want: codes.FailedPrecondition},
		{name: "invalid argument", err: &coreport.Error{Kind: coreport.ErrorInvalidArgument}, want: codes.InvalidArgument},
		{name: "business", err: &coreport.Error{Kind: coreport.ErrorBusiness, Code: 404, Message: "private token"}, want: codes.Unknown, secret: "private token"},
		{name: "malformed response", err: &coreport.Error{Kind: coreport.ErrorMalformedResponse}, want: codes.Internal},
		{name: "unsupported", err: &coreport.Error{Kind: coreport.ErrorUnsupported}, want: codes.Unimplemented},
		{name: "unknown Core error", err: &coreport.Error{}, want: codes.Internal},
		{name: "existing status", err: status.Error(codes.PermissionDenied, "permission denied"), want: codes.PermissionDenied},
		{name: "unknown error", err: errors.New("private token"), want: codes.Internal, secret: "private token"},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			got := StatusError(test.err)
			if status.Code(got) != test.want {
				t.Fatalf("StatusError() code = %s, want %s", status.Code(got), test.want)
			}

			if test.err == nil {
				if got != nil {
					t.Fatalf("StatusError(nil) = %v, want nil", got)
				}
				return
			}

			if test.secret != "" {
				if strings.Contains(got.Error(), test.secret) {
					t.Fatal("StatusError leaked a private error message")
				}
			}
		})
	}
}
