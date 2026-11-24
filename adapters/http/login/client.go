package login

import (
	"context"
	"net/http"

	"github.com/golemwx/frame/adapters/http/httpclient"
	"github.com/golemwx/frame/internal/coreport"
)

const (
	pathLogin  = "/api/login"        // 扫码登录流和登出共用的路径
	pathStatus = "/api/login/status" // 登录状态查询路径
)

// 编译期确认实现 coreport.Login
var _ coreport.Login = (*Client)(nil)

// Client 通过 Core HTTP 接口实现登录状态、扫码登录和登出
type Client struct {
	client *httpclient.Client // 共享的 Core HTTP 客户端
}

// New 创建登录接入
func New(client *httpclient.Client) *Client {
	return &Client{client: client}
}

// Logout 主动结束当前登录会话
func (c *Client) Logout(ctx context.Context) error {
	return c.client.DoJSON(ctx, http.MethodDelete, pathLogin, nil, nil, nil)
}
