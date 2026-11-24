package moments

import (
	"net/http"

	"github.com/golemwx/frame/adapters/http/httpclient"
	"github.com/golemwx/frame/internal/coreport"
)

var _ coreport.Moments = (*Client)(nil)

// Client 接入朋友圈 HTTP 能力，不维护缓存或后台同步任务
type Client struct {
	client *httpclient.Client // 共享传输客户端
}

// New 创建朋友圈客户端
func New(client *httpclient.Client) *Client { return &Client{client: client} }

// invalid 生成可识别的朋友圈参数错误
func invalid(operation, message string) error {
	return &coreport.Error{Operation: "moments." + operation, Kind: coreport.ErrorInvalidArgument, Message: message}
}

// responseError 检查协议基础返回码，逐项操作码仍交给调用方
func responseError(operation string, err error, response *coreport.BaseResponseData) error {
	if err != nil {
		return err
	}
	if response == nil || response.Code == nil || *response.Code == 0 {
		return nil
	}
	message := "Core 朋友圈操作失败"
	if response.Message != nil {
		message = response.Message.Value
	}
	return &coreport.Error{Operation: "moments." + operation, Kind: coreport.ErrorBusiness, HTTPStatus: http.StatusOK, Code: int64(*response.Code), Message: message}
}
