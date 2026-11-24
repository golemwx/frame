package chatroom

import (
	"github.com/golemwx/frame/adapters/http/httpclient"
	"github.com/golemwx/frame/internal/coreport"
)

var _ coreport.Chatroom = (*Client)(nil)

// Client 接入群操作，不维护缓存或决定添加与邀请分支
type Client struct {
	client *httpclient.Client // 共享 HTTP 客户端
}

// New 构造群能力客户端
func New(client *httpclient.Client) *Client { return &Client{client: client} }
