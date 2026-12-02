package util

import (
	"context"
	"errors"
	"reflect"

	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

// IsNil 判断普通空接口及其封装的空指针等值
func IsNil(value any) bool {
	if value == nil {
		return true
	}
	reflected := reflect.ValueOf(value)
	switch reflected.Kind() {
	case reflect.Chan, reflect.Func, reflect.Interface, reflect.Map, reflect.Pointer, reflect.Slice, reflect.UnsafePointer:
		return reflected.IsNil()
	default:
		return false
	}
}

// CheckReady 检查上下文与当前业务就绪状态，不持有应用状态
func CheckReady(ctx context.Context, ready bool) error {
	if ctx == nil {
		return status.Error(codes.InvalidArgument, "调用上下文不能为空")
	}
	if err := ctx.Err(); err != nil {
		if errors.Is(err, context.DeadlineExceeded) {
			return status.Error(codes.DeadlineExceeded, "操作超过期限")
		}
		return status.Error(codes.Canceled, "操作已取消")
	}
	if !ready {
		return status.Error(codes.FailedPrecondition, "微信业务尚未就绪")
	}
	return nil
}
