package official

import (
	"github.com/golemwx/frame/adapters/http/httpclient"
	"github.com/golemwx/frame/internal/coreport"
)

var _ coreport.Official = (*Client)(nil)

// Client 接入公众号能力，不重试授权或文章操作
type Client struct {
	client *httpclient.Client // 共享 HTTP 客户端
}

// New 创建公众号客户端
func New(client *httpclient.Client) *Client {
	return &Client{client: client}
}
