package user

import (
	"github.com/golemwx/frame/adapters/http/httpclient"
	"github.com/golemwx/frame/internal/coreport"
)

var _ coreport.User = (*Client)(nil)

// Client 接入当前账号的 HTTP 能力，不缓存敏感资料
type Client struct {
	client *httpclient.Client // 共享 HTTP 客户端
}

// New 创建当前账号客户端
func New(client *httpclient.Client) *Client {
	return &Client{client: client}
}
