package miniapp

import (
	"context"

	"github.com/golemwx/frame/internal/coreport"
	"github.com/golemwx/frame/internal/host"
	"github.com/golemwx/frame/internal/util"
	sdkminiapp "github.com/golemwx/sdk/business/miniapp"
	miniapptype "github.com/golemwx/sdk/types/miniapp"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

var _ sdkminiapp.Ability = (*Service)(nil)

// JSLogin 获取小程序 JS 登录信息
func (service *Service) JSLogin(ctx context.Context, appID string) (*miniapptype.JSLoginResult, error) {
	if err := service.ready(ctx); err != nil {
		return nil, err
	}
	if err := requireText(appID, "小程序标识"); err != nil {
		return nil, err
	}

	result, err := service.core.JSLogin(ctx, appID)
	if err != nil {
		return nil, host.StatusError(err)
	}
	if err := checkBase(result.BaseResponse); err != nil {
		return nil, err
	}
	if err := checkMiniappResult(result.JSAPIResult); err != nil {
		return nil, err
	}
	return convertJSLoginResult(result), nil
}

// QrcodeAuthLogin 使用二维码授权小程序
func (service *Service) QrcodeAuthLogin(ctx context.Context, uuid string) (string, error) {
	if err := service.ready(ctx); err != nil {
		return "", err
	}
	if err := requireText(uuid, "二维码标识"); err != nil {
		return "", err
	}

	result, err := service.core.QrcodeAuthLogin(ctx, uuid)
	if err != nil {
		return "", host.StatusError(err)
	}
	if err := requireResultText(result, "Core 未返回小程序二维码授权结果"); err != nil {
		return "", err
	}
	return result, nil
}

// GetRuntimeSession 获取小程序运行时会话
func (service *Service) GetRuntimeSession(ctx context.Context, appID string) (*miniapptype.RuntimeSession, error) {
	if err := service.ready(ctx); err != nil {
		return nil, err
	}
	if err := requireText(appID, "小程序标识"); err != nil {
		return nil, err
	}

	result, err := service.core.GetRuntimeSession(ctx, appID)
	if err != nil {
		return nil, host.StatusError(err)
	}
	if err := checkBase(result.BaseResponse); err != nil {
		return nil, err
	}
	return &miniapptype.RuntimeSession{
		SessionID: util.DerefOr(result.SessionID, ""),
		Expire:    util.DerefOr(result.Expire, uint32(0)),
	}, nil
}

// GetSessionQRCode 获取运行时支付二维码
func (service *Service) GetSessionQRCode(ctx context.Context, params *miniapptype.SessionQRCodeParams) (string, error) {
	if err := service.ready(ctx); err != nil {
		return "", err
	}
	if params == nil {
		return "", status.Error(codes.InvalidArgument, "小程序支付二维码参数不能为空")
	}
	for _, field := range []struct {
		value string // 待检查字段值
		name  string // 字段中文名称
	}{
		{value: params.AppID, name: "小程序标识"},
		{value: params.SessionID, name: "运行时会话标识"},
		{value: params.Timestamp, name: "签名时间"},
		{value: params.NonceStr, name: "签名随机串"},
		{value: params.Package, name: "支付包参数"},
		{value: params.PaySign, name: "支付签名"},
	} {
		if err := requireText(field.value, field.name); err != nil {
			return "", err
		}
	}

	result, err := service.core.GetSessionQRCode(ctx, coreport.MiniappSessionQRCodeParams{
		AppID:     params.AppID,
		SessionID: params.SessionID,
		Timestamp: params.Timestamp,
		NonceStr:  params.NonceStr,
		Package:   params.Package,
		PaySign:   params.PaySign,
	})
	if err != nil {
		return "", host.StatusError(err)
	}
	if err := requireResultText(result, "Core 未返回小程序支付二维码"); err != nil {
		return "", err
	}
	return result, nil
}

// OauthSdkApp 确认第三方 SDK 授权
func (service *Service) OauthSdkApp(ctx context.Context, params *miniapptype.OauthSdkAppParams) (*miniapptype.SDKAuthResult, error) {
	if err := service.ready(ctx); err != nil {
		return nil, err
	}
	if params == nil {
		return nil, status.Error(codes.InvalidArgument, "小程序 SDK 授权参数不能为空")
	}
	if err := requireText(params.AppID, "小程序标识"); err != nil {
		return nil, err
	}
	if params.AvatarID < 0 {
		return nil, status.Error(codes.InvalidArgument, "头像标识不能为负数")
	}

	result, err := service.core.OauthSdkApp(ctx, coreport.MiniappOauthSdkAppParams{
		AppID:       params.AppID,
		AvatarID:    params.AvatarID,
		State:       params.State,
		PackageName: params.PackageName,
	})
	if err != nil {
		return nil, host.StatusError(err)
	}
	if err := checkBase(result.BaseResponse); err != nil {
		return nil, err
	}
	return &miniapptype.SDKAuthResult{
		RedirectURL:            util.DerefOr(result.RedirectURL, ""),
		Token:                  util.DerefOr(result.Token, ""),
		UserConfirmRedirectURL: util.DerefOr(result.UserConfirmRedirectURL, ""),
		UserConfirmWording:     util.DerefOr(result.UserConfirmWording, ""),
	}, nil
}

// ThirdAppGrant 发起第三方应用授权
func (service *Service) ThirdAppGrant(ctx context.Context, params *miniapptype.ThirdAppGrantParams) (string, error) {
	if err := service.ready(ctx); err != nil {
		return "", err
	}
	if params == nil {
		return "", status.Error(codes.InvalidArgument, "小程序第三方应用授权参数不能为空")
	}
	if err := requireText(params.AppID, "小程序标识"); err != nil {
		return "", err
	}
	if err := requireText(params.URL, "授权地址"); err != nil {
		return "", err
	}

	result, err := service.core.ThirdAppGrant(ctx, coreport.MiniappThirdAppGrantParams{
		AppID: params.AppID,
		URL:   params.URL,
	})
	if err != nil {
		return "", host.StatusError(err)
	}
	if err := requireResultText(result, "Core 未返回第三方应用授权结果"); err != nil {
		return "", err
	}
	return result, nil
}
