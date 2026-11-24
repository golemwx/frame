package miniapp

import (
	"context"
	"net/http"

	"github.com/golemwx/frame/internal/coreport"
)

// SendVerifyCode 发送一次手机号验证码，零操作值不省略
func (c *Client) SendVerifyCode(ctx context.Context, appID, mobile string, operate int) (coreport.MiniappPostVerifyCodeResult, error) {
	if operate != 0 && operate != 1 {
		return coreport.MiniappPostVerifyCodeResult{}, invalid("SendVerifyCode", "手机号操作值必须为零或一")
	}
	var raw coreport.MiniappPostVerifyCodeResult
	err := c.post(ctx, "mobile/send-code", verifyRequest{AppID: appID, Mobile: mobile, Operate: operate}, &raw, appID, mobile)
	err = responseError("SendVerifyCode", err, raw.BaseResponse, nil)
	if err == nil && raw.Status != nil && *raw.Status != 0 {
		err = businessError("SendVerifyCode", int64(*raw.Status), "发送手机号验证码失败")
	}
	return raw, err
}

// CheckVerifyCode 检查手机号验证码并保留原始返回字段
func (c *Client) CheckVerifyCode(ctx context.Context, appID, mobile, code string, operate int) (coreport.MiniappCheckVerifyCodeResult, error) {
	if operate != 0 && operate != 1 {
		return coreport.MiniappCheckVerifyCodeResult{}, invalid("CheckVerifyCode", "手机号操作值必须为零或一")
	}
	var raw coreport.MiniappCheckVerifyCodeResult
	err := c.post(ctx, "mobile/check-code", checkCodeRequest{AppID: appID, Mobile: mobile, Code: code, Operate: operate}, &raw, appID, mobile, code)
	return raw, checkCodeError("CheckVerifyCode", err, raw)
}

// GetAllMobile 获取手机号列表并按实际 JSON 字段转换
func (c *Client) GetAllMobile(ctx context.Context, appID string) ([]coreport.MiniappPhoneItem, error) {
	var raw []phoneResponse
	if err := c.getApp(ctx, "mobile", appID, &raw); err != nil {
		return nil, err
	}
	if raw == nil {
		return nil, nil
	}
	result := make([]coreport.MiniappPhoneItem, len(raw))
	for i, item := range raw {
		result[i] = coreport.MiniappPhoneItem{Mobile: item.Mobile, ShowMobile: item.ShowMobile, NeedAuth: item.NeedAuth, AllowSendSMS: item.AllowSendSMS, EncryptedData: item.EncryptedData, IV: item.IV, IsWechat: item.IsWechat, IsCheck: item.IsCheck}
	}
	return result, nil
}

// AddMobile 校验验证码并绑定手机号
func (c *Client) AddMobile(ctx context.Context, appID, mobile, code string) (coreport.MiniappCheckVerifyCodeResult, error) {
	var raw coreport.MiniappCheckVerifyCodeResult
	err := c.post(ctx, "mobile", addMobileRequest{AppID: appID, Mobile: mobile, Code: code}, &raw, appID, mobile, code)
	return raw, checkCodeError("AddMobile", err, raw)
}

// DelMobile 以 JSON 请求体解绑手机号，成功不要求 data
func (c *Client) DelMobile(ctx context.Context, appID, mobile string) error {
	if err := validate("DelMobile", appID, mobile); err != nil {
		return err
	}
	return c.client.DoJSON(ctx, http.MethodDelete, "/api/miniapp/mobile", nil, mobileRequest{AppID: appID, Mobile: mobile}, nil)
}

// checkCodeError 检查验证码状态，同时保留全部响应供调用方诊断
func checkCodeError(operation string, err error, raw coreport.MiniappCheckVerifyCodeResult) error {
	if err = responseError(operation, err, raw.BaseResponse, nil); err != nil {
		return err
	}
	if raw.Status != nil && *raw.Status != 0 {
		return businessError(operation, int64(*raw.Status), "校验手机号验证码失败")
	}
	return nil
}
