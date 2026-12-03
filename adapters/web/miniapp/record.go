package miniapp

import (
	"context"
	"net/http"

	"github.com/golemwx/frame/internal/coreport"
)

// GetRecord 获取收藏和历史记录，不附加小程序标识
func (c *Client) GetRecord(ctx context.Context) (coreport.MiniappGetUsageRecordResult, error) {
	var raw coreport.MiniappGetUsageRecordResult
	err := c.client.DoJSON(ctx, http.MethodGet, "/api/miniapp/record", nil, nil, &raw)
	return raw, responseError("GetRecord", err, raw.BaseResponse, raw.Result)
}

// AddRecord 添加一次使用记录，成功不要求 data
func (c *Client) AddRecord(ctx context.Context, username string) error {
	return c.post(ctx, "record", recordRequest{Username: username}, nil, username)
}

// GetUserOpenID 查询业务用户原始资料
func (c *Client) GetUserOpenID(ctx context.Context, appID, username string) (coreport.MiniappBizJSAPIGetUserOpenIDResult, error) {
	var raw coreport.MiniappBizJSAPIGetUserOpenIDResult
	err := c.post(ctx, "openid", openIDRequest{AppID: appID, Username: username}, &raw, appID, username)
	return raw, responseError("GetUserOpenID", err, raw.BaseResponse, nil)
}
