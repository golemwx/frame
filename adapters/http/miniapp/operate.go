package miniapp

import (
	"context"
	"encoding/json"

	"github.com/golemwx/frame/internal/coreport"
)

// OperateWxData 发送原始 JSON 载荷，不将其转换为 Base64
func (c *Client) OperateWxData(ctx context.Context, appID string, data json.RawMessage, operate int32) (coreport.MiniappJSOperateResult, error) {
	if operate < 0 || !json.Valid(data) {
		return coreport.MiniappJSOperateResult{}, invalid("OperateWxData", "数据必须为有效 JSON 且操作值不能为负数")
	}
	var raw coreport.MiniappJSOperateResult
	err := c.post(ctx, "operate", operateRequest{AppID: appID, Data: data, Operate: operate}, &raw, appID)
	return raw, responseError("OperateWxData", err, raw.BaseResponse, raw.JSAPIResult)
}

// CloudCallFunction 将云函数参数作为原始 JSON 发送
func (c *Client) CloudCallFunction(ctx context.Context, appID string, data json.RawMessage) (coreport.MiniappJSOperateResult, error) {
	if !json.Valid(data) {
		return coreport.MiniappJSOperateResult{}, invalid("CloudCallFunction", "数据必须为有效 JSON")
	}
	var raw coreport.MiniappJSOperateResult
	err := c.post(ctx, "cloud/function", cloudRequest{AppID: appID, Data: data}, &raw, appID)
	return raw, responseError("CloudCallFunction", err, raw.BaseResponse, raw.JSAPIResult)
}
