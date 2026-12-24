package miniapp

import (
	"context"
	"encoding/json"

	"github.com/golemwx/frame/internal/host"
	miniapptype "github.com/golemwx/sdk/types/miniapp"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

// OperateWxData 操作小程序数据
func (service *Service) OperateWxData(ctx context.Context, appID string, data []byte, operate int32) (*miniapptype.JSOperateResult, error) {
	if err := service.ready(ctx); err != nil {
		return nil, err
	}
	if err := requireText(appID, "小程序标识"); err != nil {
		return nil, err
	}
	if err := validateData(data); err != nil {
		return nil, err
	}
	if operate < 0 {
		return nil, status.Error(codes.InvalidArgument, "操作值不能为负数")
	}

	result, err := service.core.OperateWxData(ctx, appID, json.RawMessage(data), operate)
	if err != nil {
		return nil, host.StatusError(err)
	}
	if err := checkBase(result.BaseResponse); err != nil {
		return nil, err
	}
	if err := checkMiniappResult(result.JSAPIResult); err != nil {
		return nil, err
	}
	return convertJSOperateResult(result), nil
}

// CloudCallFunction 调用小程序云函数
func (service *Service) CloudCallFunction(ctx context.Context, appID string, data []byte) (*miniapptype.JSOperateResult, error) {
	if err := service.ready(ctx); err != nil {
		return nil, err
	}
	if err := requireText(appID, "小程序标识"); err != nil {
		return nil, err
	}
	if err := validateData(data); err != nil {
		return nil, err
	}

	result, err := service.core.CloudCallFunction(ctx, appID, json.RawMessage(data))
	if err != nil {
		return nil, host.StatusError(err)
	}
	if err := checkBase(result.BaseResponse); err != nil {
		return nil, err
	}
	if err := checkMiniappResult(result.JSAPIResult); err != nil {
		return nil, err
	}
	return convertJSOperateResult(result), nil
}
