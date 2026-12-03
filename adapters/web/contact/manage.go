package contact

import (
	"context"
	"net/http"
	"net/url"

	"github.com/golemwx/frame/internal/coreport"
)

// SendRequest 提交申请，不把受理当成好友关系成立
func (c *Client) SendRequest(ctx context.Context, params coreport.FriendRequest) (coreport.ContactOperationResult, error) {
	body := friendRequest{V1: params.V1, V2: params.V2, Content: params.Content, Scene: params.Scene}
	return c.verify(ctx, "/api/contact/friend-requests", body)
}

// PassVerify 通过验证，不切换到申请路由
func (c *Client) PassVerify(ctx context.Context, params coreport.FriendVerification) (coreport.ContactOperationResult, error) {
	body := friendVerification{V1: params.V1, V2: params.V2, Scene: params.Scene}
	return c.verify(ctx, "/api/contact/friend-verify", body)
}

// verify 执行单次验证操作并保留基础响应
func (c *Client) verify(ctx context.Context, path string, body any) (coreport.ContactOperationResult, error) {
	var data coreport.ContactOperationData
	if err := c.client.DoJSON(ctx, http.MethodPost, path, nil, body, &data); err != nil {
		return coreport.ContactOperationResult{}, err
	}
	result := coreport.ContactOperationResult{Raw: &data, Result: BaseResult(data.BaseResponse)}
	if data.Username != nil {
		result.Username = *data.Username
	}
	return result, nil
}

// SetRemark 设置备注，明确空字符串也发送
func (c *Client) SetRemark(ctx context.Context, username, remark string) (coreport.OperationResult, error) {
	return c.operate(ctx, http.MethodPut, "/api/contact/remark", remarkRequest{Username: username, Remark: &remark})
}

// Blacklist 根据明确布尔值选用加入或移除路由
func (c *Client) Blacklist(ctx context.Context, username string, enabled bool) (coreport.OperationResult, error) {
	method := http.MethodDelete
	if enabled {
		method = http.MethodPost
	}
	return c.operate(ctx, method, "/api/contact/blacklist/"+url.PathEscape(username), nil)
}

// Delete 只删除指定路径用户名
func (c *Client) Delete(ctx context.Context, username string) (coreport.OperationResult, error) {
	return c.operate(ctx, http.MethodDelete, "/api/contact/"+url.PathEscape(username), nil)
}

// operate 保留操作日志中的整体与逐项状态，不自动重发
func (c *Client) operate(ctx context.Context, method, path string, body any) (coreport.OperationResult, error) {
	var data coreport.OperateData
	if err := c.client.DoJSON(ctx, method, path, nil, body, &data); err != nil {
		return coreport.OperationResult{}, err
	}
	return OperateResult(&data), nil
}
