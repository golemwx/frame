package miniapp

import (
	"context"
	"net/http"
	"net/url"
	"strings"

	"github.com/golemwx/frame/adapters/http/httpclient"
	"github.com/golemwx/frame/internal/coreport"
)

var _ coreport.Miniapp = (*Client)(nil)

// Client 接入小程序 HTTP 能力，不重试授权或验证操作
type Client struct {
	client *httpclient.Client // 共享传输客户端
}

// New 创建小程序客户端
func New(client *httpclient.Client) *Client { return &Client{client: client} }

// post 校验必填字符串后发送一次 JSON 请求
func (c *Client) post(ctx context.Context, path string, body, result any, required ...string) error {
	if err := validate(path, required...); err != nil {
		return err
	}
	return c.client.DoJSON(ctx, http.MethodPost, "/api/miniapp/"+path, nil, body, result)
}

// getApp 将小程序标识仅放入查询参数
func (c *Client) getApp(ctx context.Context, path, appID string, result any) error {
	if err := validate(path, appID); err != nil {
		return err
	}
	return c.client.DoJSON(ctx, http.MethodGet, "/api/miniapp/"+path, url.Values{"app_id": {appID}}, nil, result)
}

// validate 检查必填值，不静默修改签名或授权参数
func validate(operation string, values ...string) error {
	for _, value := range values {
		if strings.TrimSpace(value) == "" {
			return invalid(operation, "必填参数不能为空")
		}
	}
	return nil
}

// invalid 生成可识别的小程序参数错误
func invalid(operation, message string) error {
	return &coreport.Error{Operation: "miniapp." + operation, Kind: coreport.ErrorInvalidArgument, Message: message}
}

// responseError 保留传输错误并检查基础及 JSAPI 业务返回码
func responseError(operation string, err error, base *coreport.BaseResponseData, inner *coreport.MiniappResult) error {
	if err != nil {
		return err
	}
	if base != nil && base.Code != nil && *base.Code != 0 {
		message := "Core 小程序操作失败"
		if base.Message != nil {
			message = base.Message.Value
		}
		return businessError(operation, int64(*base.Code), message)
	}
	if inner != nil && inner.Code != 0 {
		return businessError(operation, int64(inner.Code), inner.Error)
	}
	return nil
}

// businessError 生成保留原始状态值的业务错误
func businessError(operation string, code int64, message string) error {
	return &coreport.Error{Operation: "miniapp." + operation, Kind: coreport.ErrorBusiness, HTTPStatus: http.StatusOK, Code: code, Message: message}
}
