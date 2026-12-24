package official

import (
	"context"

	"github.com/golemwx/frame/internal/host"
	"github.com/golemwx/frame/internal/util"
	officialtype "github.com/golemwx/sdk/types/official"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

// Follow 关注公众号并保留 Core 返回的用户名
func (service *Service) Follow(ctx context.Context, username string) (*officialtype.VerifyResult, error) {
	if err := service.ready(ctx); err != nil {
		return nil, err
	}

	result, err := service.core.Follow(ctx, username)
	if err != nil {
		return nil, host.StatusError(err)
	}
	if err := checkBase(result.BaseResponse); err != nil {
		return nil, err
	}
	return &officialtype.VerifyResult{Username: util.DerefOr(result.Username, "")}, nil
}

// Quit 取消关注公众号并保留操作日志
func (service *Service) Quit(ctx context.Context, username string) (*officialtype.OperateResult, error) {
	if err := service.ready(ctx); err != nil {
		return nil, err
	}

	result, err := service.core.Quit(ctx, username)
	if err != nil {
		return nil, host.StatusError(err)
	}
	if result.Code == nil {
		return nil, status.Error(codes.Internal, "Core 取消关注响应缺少业务状态")
	}
	if *result.Code != 0 {
		return nil, status.Error(codes.Unknown, "Core 取消关注公众号失败")
	}
	if result.Result == nil || len(result.Result.Codes) != 1 {
		return nil, status.Error(codes.Internal, "Core 取消关注响应缺少操作结果")
	}
	if err := checkCount(result.Result.Count, len(result.Result.Codes)); err != nil {
		return nil, err
	}
	if result.Result.Codes[0] != 0 {
		return nil, status.Error(codes.Unknown, "Core 取消关注公众号失败")
	}

	var messages []*officialtype.OperateError
	if result.Result.Messages != nil {
		messages = make([]*officialtype.OperateError, len(result.Result.Messages))
		for index, message := range result.Result.Messages {
			if message == nil {
				return nil, status.Error(codes.Internal, "Core 取消关注响应包含空错误信息")
			}
			messages[index] = &officialtype.OperateError{
				Title:   util.DerefOr(message.Title, ""),
				Content: util.DerefOr(message.Content, ""),
			}
		}
	}
	return &officialtype.OperateResult{
		Code:     *result.Code,
		Count:    util.DerefOr(result.Result.Count, uint32(0)),
		Codes:    append([]int32(nil), result.Result.Codes...),
		Messages: messages,
	}, nil
}
