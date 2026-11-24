package chatroom

import (
	"context"
	"net/http"
	"net/url"

	"github.com/golemwx/frame/adapters/http/contact"
	"github.com/golemwx/frame/internal/coreport"
)

// SetName 提交名称修改
func (c *Client) SetName(ctx context.Context, room, name string) (coreport.OperationResult, error) {
	return c.operate(ctx, http.MethodPut, "/api/chatroom/name", nameRequest{Chatroom: room, Name: name})
}

// SetRemark 保留空备注清除动作
func (c *Client) SetRemark(ctx context.Context, room, remark string) (coreport.OperationResult, error) {
	return c.operate(ctx, http.MethodPut, "/api/chatroom/remark", remarkRequest{Chatroom: room, Remark: &remark})
}

// SetAnnouncement 显式发送内容和查询版本，不猜测下一版本
func (c *Client) SetAnnouncement(ctx context.Context, room, content string, infoVersion uint32) (coreport.OperationResult, error) {
	return c.baseOperation(ctx, http.MethodPut, "/api/chatroom/announcement", announcementRequest{Chatroom: room, Content: &content, InfoVersion: &infoVersion})
}

// SetDisplayName 保留明确空群昵称
func (c *Client) SetDisplayName(ctx context.Context, room, displayName string) (coreport.OperationResult, error) {
	return c.operate(ctx, http.MethodPut, "/api/chatroom/display-name", displayNameRequest{Chatroom: room, DisplayName: &displayName})
}

// SetSavedToContacts 显式发送是否保存，不丢弃 false
func (c *Client) SetSavedToContacts(ctx context.Context, room string, enabled bool) (coreport.OperationResult, error) {
	return c.operate(ctx, http.MethodPut, "/api/chatroom/saved-to-contacts", savedRequest{Chatroom: room, Enabled: &enabled})
}

// Quit 仅调用退群路由，不替换为联系人删除
func (c *Client) Quit(ctx context.Context, room string) (coreport.OperationResult, error) {
	return c.operate(ctx, http.MethodDelete, "/api/chatroom/"+url.PathEscape(room), nil)
}

// operate 保留操作日志及内部各返回码
func (c *Client) operate(ctx context.Context, method, path string, body any) (coreport.OperationResult, error) {
	var data coreport.OperateData
	if err := c.client.DoJSON(ctx, method, path, nil, body, &data); err != nil {
		return coreport.OperationResult{}, err
	}
	return contact.OperateResult(&data), nil
}
