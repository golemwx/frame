package miniapp

import (
	"context"

	"github.com/golemwx/frame/internal/coreport"
)

// JSLogin 获取小程序 JS 授权信息
func (c *Client) JSLogin(ctx context.Context, appID string) (coreport.MiniappJSLoginResult, error) {
	var raw coreport.MiniappJSLoginResult
	err := c.post(ctx, "login/js", appRequest{AppID: appID}, &raw, appID)
	return raw, responseError("JSLogin", err, raw.BaseResponse, raw.JSAPIResult)
}

// QrcodeAuthLogin 确认小程序二维码登录，不触发账号登录事件
func (c *Client) QrcodeAuthLogin(ctx context.Context, uuid string) (string, error) {
	var result string
	err := c.post(ctx, "login/qrcode", qrcodeRequest{UUID: uuid}, &result, uuid)
	return result, err
}

// OauthSdkApp 提交一次第三方 SDK 授权，零头像标识有效
func (c *Client) OauthSdkApp(ctx context.Context, params coreport.MiniappOauthSdkAppParams) (coreport.MiniappSDKOAuthAuthorizeConfirmResult, error) {
	if params.AvatarID < 0 {
		return coreport.MiniappSDKOAuthAuthorizeConfirmResult{}, invalid("OauthSdkApp", "头像标识不能为负数")
	}
	var raw coreport.MiniappSDKOAuthAuthorizeConfirmResult
	body := oauthRequest{AppID: params.AppID, AvatarID: params.AvatarID, State: params.State, PackageName: params.PackageName}
	err := c.post(ctx, "oauth/sdk", body, &raw, params.AppID)
	return raw, responseError("OauthSdkApp", err, raw.BaseResponse, nil)
}

// ThirdAppGrant 获取第三方应用授权返回的原始字符串
func (c *Client) ThirdAppGrant(ctx context.Context, params coreport.MiniappThirdAppGrantParams) (string, error) {
	var result string
	err := c.post(ctx, "oauth/third", thirdGrantRequest{AppID: params.AppID, URL: params.URL}, &result, params.AppID, params.URL)
	return result, err
}
