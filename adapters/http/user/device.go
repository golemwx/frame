package user

import (
	"context"
	"net/http"
	"net/url"

	"github.com/golemwx/frame/internal/coreport"
)

// GetSafetyInfo 获取安全设备列表，不缓存或记录敏感资料
func (c *Client) GetSafetyInfo(ctx context.Context) (coreport.UserGetSafetyInfoResult, error) {
	var result coreport.UserGetSafetyInfoResult
	if err := c.client.DoJSON(ctx, http.MethodGet, "/api/user/safety/devices", nil, nil, &result); err != nil {
		return result, err
	}
	return result, checkBase("user.GetSafetyInfo", result.BaseResponse)
}

// DelSafeDevice 通过查询参数删除安全设备，而非发送 JSON 请求体
func (c *Client) DelSafeDevice(ctx context.Context, uuid string) (coreport.UserDeleteSafeDeviceResult, error) {
	query := url.Values{"uuid": {uuid}}
	var result coreport.UserDeleteSafeDeviceResult
	if err := c.client.DoJSON(ctx, http.MethodDelete, "/api/user/safety/devices", query, nil, &result); err != nil {
		return result, err
	}
	return result, checkBase("user.DelSafeDevice", result.BaseResponse)
}
