package user

import (
	"context"

	"github.com/golemwx/frame/internal/host"
	usertype "github.com/golemwx/sdk/types/user"
)

// SetPrivacy 设置当前账号隐私项并转换操作结果
func (service *Service) SetPrivacy(ctx context.Context, function, value int32) (*usertype.OperateResult, error) {
	if err := service.ready(ctx); err != nil {
		return nil, err
	}

	result, err := service.core.SetPrivacy(ctx, function, value)
	if err != nil {
		return nil, host.StatusError(err)
	}
	return convertOperateResult(result)
}

// SetAlias 设置当前账号微信号并检查基础业务状态
func (service *Service) SetAlias(ctx context.Context, alias string) (*usertype.SetResult, error) {
	if err := service.ready(ctx); err != nil {
		return nil, err
	}

	result, err := service.core.SetAlias(ctx, alias)
	if err != nil {
		return nil, host.StatusError(err)
	}
	if err := checkBase(result.BaseResponse); err != nil {
		return nil, err
	}
	return &usertype.SetResult{}, nil
}
