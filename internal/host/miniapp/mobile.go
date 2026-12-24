package miniapp

import (
	"context"

	"github.com/golemwx/frame/internal/host"
	"github.com/golemwx/frame/internal/util"
	miniapptype "github.com/golemwx/sdk/types/miniapp"
)

// SendVerifyCode 发送手机号验证码
func (service *Service) SendVerifyCode(ctx context.Context, appID, mobile string, operate int32) (*miniapptype.VerifyCodeSent, error) {
	if err := service.ready(ctx); err != nil {
		return nil, err
	}
	if err := requireText(appID, "小程序标识"); err != nil {
		return nil, err
	}
	if err := requireText(mobile, "手机号"); err != nil {
		return nil, err
	}
	if err := checkMobileOperate(operate); err != nil {
		return nil, err
	}

	result, err := service.core.SendVerifyCode(ctx, appID, mobile, int(operate))
	if err != nil {
		return nil, host.StatusError(err)
	}
	if err := checkBase(result.BaseResponse); err != nil {
		return nil, err
	}
	if err := checkUnsignedStatus(result.Status); err != nil {
		return nil, err
	}
	return &miniapptype.VerifyCodeSent{Status: util.DerefOr(result.Status, uint32(0))}, nil
}

// CheckVerifyCode 校验手机号验证码
func (service *Service) CheckVerifyCode(ctx context.Context, appID, mobile, code string, operate int32) (*miniapptype.VerifyCodeResult, error) {
	if err := service.ready(ctx); err != nil {
		return nil, err
	}
	if err := requireText(appID, "小程序标识"); err != nil {
		return nil, err
	}
	if err := requireText(mobile, "手机号"); err != nil {
		return nil, err
	}
	if err := requireText(code, "验证码"); err != nil {
		return nil, err
	}
	if err := checkMobileOperate(operate); err != nil {
		return nil, err
	}

	result, err := service.core.CheckVerifyCode(ctx, appID, mobile, code, int(operate))
	if err != nil {
		return nil, host.StatusError(err)
	}
	if err := checkBase(result.BaseResponse); err != nil {
		return nil, err
	}
	if err := checkSignedStatus(result.Status); err != nil {
		return nil, err
	}
	return convertVerifyCodeResult(result), nil
}

// GetAllMobile 获取小程序可见手机号
func (service *Service) GetAllMobile(ctx context.Context, appID string) ([]*miniapptype.PhoneItem, error) {
	if err := service.ready(ctx); err != nil {
		return nil, err
	}
	if err := requireText(appID, "小程序标识"); err != nil {
		return nil, err
	}

	result, err := service.core.GetAllMobile(ctx, appID)
	if err != nil {
		return nil, host.StatusError(err)
	}
	return convertPhoneItems(result), nil
}

// AddMobile 绑定小程序手机号
func (service *Service) AddMobile(ctx context.Context, appID, mobile, code string) (*miniapptype.VerifyCodeResult, error) {
	if err := service.ready(ctx); err != nil {
		return nil, err
	}
	if err := requireText(appID, "小程序标识"); err != nil {
		return nil, err
	}
	if err := requireText(mobile, "手机号"); err != nil {
		return nil, err
	}
	if err := requireText(code, "验证码"); err != nil {
		return nil, err
	}

	result, err := service.core.AddMobile(ctx, appID, mobile, code)
	if err != nil {
		return nil, host.StatusError(err)
	}
	if err := checkBase(result.BaseResponse); err != nil {
		return nil, err
	}
	if err := checkSignedStatus(result.Status); err != nil {
		return nil, err
	}
	return convertVerifyCodeResult(result), nil
}

// DelMobile 解绑小程序手机号
func (service *Service) DelMobile(ctx context.Context, appID, mobile string) error {
	if err := service.ready(ctx); err != nil {
		return err
	}
	if err := requireText(appID, "小程序标识"); err != nil {
		return err
	}
	if err := requireText(mobile, "手机号"); err != nil {
		return err
	}

	if err := service.core.DelMobile(ctx, appID, mobile); err != nil {
		return host.StatusError(err)
	}
	return nil
}
