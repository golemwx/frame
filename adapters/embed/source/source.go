// Package source 统一 Embed 媒体来源的读取与关闭约定
package source

import (
	"context"
	"errors"
	"io"
	"net/http"
	"net/url"
	"path"
	"time"

	"github.com/golemwx/frame/internal/coreport"
)

// resourceTimeout 是 URL 来源读取的固定期限
const resourceTimeout = 15 * time.Second

// contextReader 读取前检查取消，不关闭借用的原始流
type contextReader struct {
	ctx    context.Context // 本次读取期限
	reader io.Reader       // 借用的数据来源
}

// Read 检查本次读取是否已取消
func (reader contextReader) Read(target []byte) (int, error) {
	if err := reader.ctx.Err(); err != nil {
		return 0, err
	}
	return reader.reader.Read(target)
}

// Open 优先借用 Reader，否则打开 URL；返回的清理函数仅关闭本次持有的资源
func Open(ctx context.Context, operation string, input coreport.UploadSource) (io.ReadCloser, func(), error) {
	if err := ctx.Err(); err != nil {
		return nil, nil, sourceError(operation, err)
	}
	if input.Reader != nil {
		return io.NopCloser(contextReader{ctx: ctx, reader: input.Reader}), func() {}, nil
	}
	address, err := url.Parse(input.URL)
	if err != nil || address.Host == "" || (address.Scheme != "http" && address.Scheme != "https") || address.User != nil {
		return nil, nil, &coreport.Error{
			Operation: operation, Kind: coreport.ErrorInvalidArgument,
			Message: "需要 Reader 或绝对 HTTP/HTTPS 来源地址", Cause: err,
		}
	}
	resourceCtx, cancel := context.WithTimeout(ctx, resourceTimeout)
	request, err := http.NewRequestWithContext(resourceCtx, http.MethodGet, address.String(), nil)
	if err != nil {
		cancel()
		return nil, nil, sourceError(operation, err)
	}
	client := &http.Client{CheckRedirect: func(request *http.Request, via []*http.Request) error {
		if (request.URL.Scheme != "http" && request.URL.Scheme != "https") || request.URL.User != nil || len(via) >= 10 {
			return errors.New("资源重定向目标无效或超过限制")
		}
		request.Header.Del("Authorization")
		request.Header.Del("Cookie")
		request.Header.Del("Proxy-Authorization")
		return nil
	}}
	response, err := client.Do(request)
	if err != nil {
		cancel()
		return nil, nil, sourceError(operation, err)
	}
	cleanup := func() {
		_ = response.Body.Close()
		cancel()
	}
	if response.StatusCode < 200 || response.StatusCode >= 300 {
		cleanup()
		return nil, nil, &coreport.Error{
			Operation: operation, Kind: coreport.ErrorTransport, HTTPStatus: response.StatusCode,
			Message: "资源服务器返回非成功状态", Cause: errors.New(response.Status),
		}
	}
	return io.NopCloser(contextReader{ctx: resourceCtx, reader: response.Body}), cleanup, nil
}

// Name 优先使用显式文件名，其次从 URL 路径取得名称
func Name(input coreport.UploadSource) string {
	if input.Name != "" {
		return input.Name
	}
	if input.Reader != nil {
		return ""
	}
	address, err := url.Parse(input.URL)
	if err != nil {
		return ""
	}
	name := path.Base(address.Path)
	if name == "/" || name == "." {
		return ""
	}
	return name
}

// sourceError 保留资源读取失败及其取消分类
func sourceError(operation string, err error) error {
	kind := coreport.ErrorTransport
	if errors.Is(err, context.Canceled) {
		kind = coreport.ErrorCanceled
	} else if errors.Is(err, context.DeadlineExceeded) {
		kind = coreport.ErrorDeadline
	}
	return &coreport.Error{Operation: operation, Kind: kind, Cause: err}
}
