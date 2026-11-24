package httpclient

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"net/url"
	"time"

	"github.com/golemwx/frame/internal/coreport"
)

const (
	// mimeJSON 是 Core 普通接口使用的内容类型
	mimeJSON = "application/json"
	// mimeEventStream 是 Core SSE 接口使用的内容类型
	mimeEventStream = "text/event-stream"
)

// DoJSON 发送一次 JSON 请求并把成功外壳中的 data 解码到 result
//
// body 为 nil 时不发送请求体，result 为 nil 时只检查外壳业务码
func (c *Client) DoJSON(ctx context.Context, method, path string, query url.Values, body any, result any) error {
	return c.DoJSONWithTimeout(ctx, requestTimeout, method, path, query, body, result)
}

// DoJSONWithTimeout 发送一次 JSON 请求并使用指定的最长请求期限
//
// 调用方 context 中更早的取消或期限仍然优先
func (c *Client) DoJSONWithTimeout(ctx context.Context, timeout time.Duration, method, path string, query url.Values, body any, result any) error {
	operation := method + " " + path
	if timeout <= 0 {
		return &coreport.Error{Operation: operation, Kind: coreport.ErrorInvalidArgument, Message: "请求期限必须大于零"}
	}

	var payload io.Reader
	if body != nil {
		encoded, err := json.Marshal(body)
		if err != nil {
			return &coreport.Error{Operation: operation, Kind: coreport.ErrorInvalidArgument, Message: "请求体编码失败", Cause: err}
		}
		payload = bytes.NewReader(encoded)
	}

	ctx, cancel := context.WithTimeout(ctx, timeout)
	defer cancel()

	request, err := c.newRequest(ctx, operation, method, path, query, payload)
	if err != nil {
		return err
	}
	request.Header.Set("Accept", mimeJSON)
	if body != nil {
		request.Header.Set("Content-Type", mimeJSON)
	}

	response, err := c.httpClient.Do(request)
	if err != nil {
		return transportError(ctx, operation, err)
	}
	defer func() { _ = response.Body.Close() }()

	return decodeResponse(ctx, operation, response, result)
}

// OpenStream 建立一条 SSE 长流并把响应 Body 的关闭所有权交给调用方
//
// 流的期限只由调用方 context 决定，200 但不是事件流的响应按错误外壳处理
func (c *Client) OpenStream(ctx context.Context, path string, query url.Values) (*http.Response, error) {
	operation := http.MethodGet + " " + path

	request, err := c.newRequest(ctx, operation, http.MethodGet, path, query, nil)
	if err != nil {
		return nil, err
	}
	request.Header.Set("Accept", mimeEventStream)
	request.Header.Set("Cache-Control", "no-cache")

	response, err := c.httpClient.Do(request)
	if err != nil {
		return nil, transportError(ctx, operation, err)
	}

	if err := statusError(operation, response); err != nil {
		_ = response.Body.Close()
		return nil, err
	}
	if !hasMediaType(response.Header, mimeEventStream) {
		// Core 在未登录或渠道关闭时用 200 JSON 外壳报告失败
		err := nonStreamError(ctx, operation, response)
		_ = response.Body.Close()
		return nil, err
	}

	return response, nil
}

// newRequest 建立带鉴权头的 Core 请求
func (c *Client) newRequest(ctx context.Context, operation, method, path string, query url.Values, body io.Reader) (*http.Request, error) {
	target, err := c.resolve(path, query)
	if err != nil {
		return nil, &coreport.Error{Operation: operation, Kind: coreport.ErrorInvalidArgument, Message: err.Error(), Cause: err}
	}

	request, err := http.NewRequestWithContext(ctx, method, target.String(), body)
	if err != nil {
		return nil, &coreport.Error{Operation: operation, Kind: coreport.ErrorInvalidArgument, Message: "请求创建失败", Cause: err}
	}
	if c.token != "" {
		request.Header.Set("Authorization", "Bearer "+c.token)
	}

	return request, nil
}

// transportError 把请求执行或读取失败转换成 coreport 错误
func transportError(ctx context.Context, operation string, err error) error {
	kind, message := coreport.ErrorTransport, "Core 请求失败"
	switch {
	case errors.Is(err, context.DeadlineExceeded) || errors.Is(ctx.Err(), context.DeadlineExceeded):
		kind, message = coreport.ErrorDeadline, "Core 请求超时"
	case errors.Is(err, context.Canceled) || errors.Is(ctx.Err(), context.Canceled):
		kind, message = coreport.ErrorCanceled, "Core 请求已取消"
	}

	// url.Error 会带上完整地址，这里只保留底层原因
	if wrapped, ok := errors.AsType[*url.Error](err); ok {
		err = wrapped.Err
	}

	return &coreport.Error{Operation: operation, Kind: kind, Message: message + ": " + err.Error(), Cause: err}
}
