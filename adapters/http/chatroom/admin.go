package chatroom

import (
	"context"
	"net/http"

	"github.com/golemwx/frame/adapters/http/contact"
	"github.com/golemwx/frame/internal/coreport"
)

// AddAdmins 提交添加管理员，不编造逐项成功
func (c *Client) AddAdmins(ctx context.Context, room string, usernames []string) (coreport.OperationResult, error) {
	return c.baseOperation(ctx, http.MethodPost, "/api/chatroom/admins", memberRequest{Chatroom: room, Usernames: usernames})
}

// RemoveAdmins 提交移除管理员
func (c *Client) RemoveAdmins(ctx context.Context, room string, usernames []string) (coreport.OperationResult, error) {
	return c.baseOperation(ctx, http.MethodDelete, "/api/chatroom/admins", memberRequest{Chatroom: room, Usernames: usernames})
}

// TransferOwner 指定接收群主身份的成员
func (c *Client) TransferOwner(ctx context.Context, room, username string) (coreport.OperationResult, error) {
	return c.baseOperation(ctx, http.MethodPut, "/api/chatroom/owner", ownerRequest{Chatroom: room, Username: username})
}

// baseOperation 接入仅有基础响应的操作
func (c *Client) baseOperation(ctx context.Context, method, path string, body any) (coreport.OperationResult, error) {
	var data baseData
	if err := c.client.DoJSON(ctx, method, path, nil, body, &data); err != nil {
		return coreport.OperationResult{}, err
	}
	return contact.BaseResult(data.BaseResponse), nil
}
