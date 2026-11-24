package contact

import "github.com/golemwx/frame/adapters/http/httpclient"
import "github.com/golemwx/frame/internal/coreport"

var _ coreport.Contact = (*Client)(nil)

// Client 接入 Core 联系人能力，不维护联系人缓存
type Client struct {
	client *httpclient.Client // 共享 HTTP 客户端
}

// New 构造联系人客户端
func New(client *httpclient.Client) *Client { return &Client{client: client} }
