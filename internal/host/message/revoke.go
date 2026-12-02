package message

import (
	"context"

	"github.com/golemwx/frame/internal/host"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

// Revoke 直接撤回指定接收者的有效消息 ID，不查询发送历史
func (service *Service) Revoke(ctx context.Context, receiver string, id uint64) error {
	if err := service.ready(ctx); err != nil {
		return err
	}
	if receiver == "" || id == 0 {
		return status.Error(codes.InvalidArgument, "接收者和正数消息 ID 均为必需项")
	}
	result, err := service.core.Revoke(ctx, receiver, id, 0, 0)
	if err != nil {
		return host.StatusError(err)
	}
	if result.Raw == nil || result.Raw.BaseResponse == nil || result.Raw.BaseResponse.Code == nil {
		return status.Error(codes.Internal, "Core 撤回响应缺少业务状态")
	}
	if *result.Raw.BaseResponse.Code != 0 || result.Result.Code != 0 {
		return status.Error(codes.Unknown, "Core 撤回消息失败")
	}
	return nil
}
