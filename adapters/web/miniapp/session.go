package miniapp

import (
	"context"

	"github.com/golemwx/frame/internal/coreport"
)

// GetRuntimeSession 获取小程序运行时会话
func (c *Client) GetRuntimeSession(ctx context.Context, appID string) (coreport.MiniappGetRuntimeSessionResult, error) {
	var raw coreport.MiniappGetRuntimeSessionResult
	err := c.post(ctx, "session/runtime", appRequest{AppID: appID}, &raw, appID)
	return raw, responseError("GetRuntimeSession", err, raw.BaseResponse, nil)
}

// GetSessionQRCode 保留所有支付签名字段原文
func (c *Client) GetSessionQRCode(ctx context.Context, params coreport.MiniappSessionQRCodeParams) (string, error) {
	body := sessionQRCodeRequest{AppID: params.AppID, SessionID: params.SessionID, Timestamp: params.Timestamp, Nonce: params.NonceStr, Package: params.Package, PaySign: params.PaySign}
	var result string
	err := c.post(ctx, "session/qrcode", body, &result, params.AppID, params.SessionID, params.Timestamp, params.NonceStr, params.Package, params.PaySign)
	return result, err
}
