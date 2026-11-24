package official

import (
	"context"
	"net/http"
	"net/url"

	"github.com/golemwx/frame/internal/coreport"
)

// Follow 通过转义后的用户名路径关注公众号
func (c *Client) Follow(ctx context.Context, username string) (coreport.OfficialVerifyUserResult, error) {
	path := "/api/official/" + url.PathEscape(username)
	var result coreport.OfficialVerifyUserResult
	if err := c.client.DoJSON(ctx, http.MethodPost, path, nil, nil, &result); err != nil {
		return result, err
	}
	return result, checkBase("official.Follow", result.BaseResponse)
}

// Quit 取消关注公众号并保留逐项操作结果
func (c *Client) Quit(ctx context.Context, username string) (coreport.OfficialOperateResult, error) {
	path := "/api/official/" + url.PathEscape(username)
	var result coreport.OfficialOperateResult
	if err := c.client.DoJSON(ctx, http.MethodDelete, path, nil, nil, &result); err != nil {
		return result, err
	}
	return result, checkOperate("official.Quit", result)
}
