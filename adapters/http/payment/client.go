package payment

import (
	"github.com/golemwx/frame/adapters/http/httpclient"
	"github.com/golemwx/frame/internal/coreport"
)

var _ coreport.Payment = (*Client)(nil)

// Client 接入支付能力，不维护交易状态或重试写请求
type Client struct {
	client *httpclient.Client // 共享 HTTP 客户端
}

// New 创建支付客户端
func New(client *httpclient.Client) *Client {
	return &Client{client: client}
}
