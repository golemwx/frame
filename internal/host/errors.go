package host

import (
	"context"
	"errors"

	"github.com/golemwx/frame/internal/coreport"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

// StatusError 将 Core 错误转换为插件可见的 gRPC 状态
// 未识别的业务码和底层错误只返回通用说明，不向插件泄漏 Core 细节
func StatusError(err error) error {
	if err == nil {
		return nil
	}

	if errors.Is(err, context.Canceled) {
		return status.Error(codes.Canceled, "操作已取消")
	}
	if errors.Is(err, context.DeadlineExceeded) {
		return status.Error(codes.DeadlineExceeded, "操作超过期限")
	}

	var coreErr *coreport.Error
	if errors.As(err, &coreErr) && coreErr != nil {
		code, message := coreStatus(coreErr.Kind)
		return status.Error(code, message)
	}

	if grpcStatus, ok := status.FromError(err); ok {
		return grpcStatus.Err()
	}

	return status.Error(codes.Internal, "宿主业务调用失败")
}

// coreStatus 按 Core 错误类别选择公共状态
func coreStatus(kind coreport.ErrorKind) (codes.Code, string) {
	switch kind {
	case coreport.ErrorCanceled:
		return codes.Canceled, "操作已取消"
	case coreport.ErrorDeadline:
		return codes.DeadlineExceeded, "操作超过期限"
	case coreport.ErrorTransport:
		return codes.Unavailable, "Core 暂时不可用"
	case coreport.ErrorUnauthorized:
		return codes.Unauthenticated, "Core 认证失败"
	case coreport.ErrorNotReady:
		return codes.FailedPrecondition, "Core 尚未就绪"
	case coreport.ErrorInvalidArgument:
		return codes.InvalidArgument, "Core 拒绝了无效参数"
	case coreport.ErrorBusiness:
		return codes.Unknown, "Core 业务操作失败"
	case coreport.ErrorMalformedResponse:
		return codes.Internal, "Core 返回了无法识别的结果"
	case coreport.ErrorUnsupported:
		return codes.Unimplemented, "当前 Core 接入方式不支持此操作"
	default:
		return codes.Internal, "Core 调用失败"
	}
}
