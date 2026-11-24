package message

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

const resourceTimeout = 15 * time.Second // URL 资源读取的最大期限

// contextReader 在每次读取前检查调用期限，不关闭借用来源
type contextReader struct {
	ctx    context.Context // 本次调用期限
	source io.Reader       // 借用的原始流
}

// Read 传播取消并读取原始数据
func (reader *contextReader) Read(target []byte) (int, error) {
	if err := reader.ctx.Err(); err != nil {
		return 0, err
	}
	return reader.source.Read(target)
}

// openSource 优先借用 Reader，否则在独立资源期限内打开 URL
func openSource(ctx context.Context, source coreport.UploadSource) (io.ReadCloser, func(), error) {
	if err := ctx.Err(); err != nil {
		return nil, nil, callError("message.source", err)
	}
	if source.Reader != nil {
		return io.NopCloser(&contextReader{ctx: ctx, source: source.Reader}), func() {}, nil
	}
	address, err := url.Parse(source.URL)
	if err != nil || address.Host == "" || (address.Scheme != "http" && address.Scheme != "https") || address.User != nil {
		return nil, nil, &coreport.Error{Operation: "message.source", Kind: coreport.ErrorInvalidArgument, Message: "需要 Reader 或绝对 HTTP/HTTPS 来源地址", Cause: err}
	}
	resourceCtx, cancel := context.WithTimeout(ctx, resourceTimeout)
	request, err := http.NewRequestWithContext(resourceCtx, http.MethodGet, address.String(), nil)
	if err != nil {
		cancel()
		return nil, nil, callError("message.source", err)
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
		return nil, nil, callError("message.source", err)
	}
	cleanup := func() { _ = response.Body.Close(); cancel() }
	if response.StatusCode < 200 || response.StatusCode >= 300 {
		cleanup()
		return nil, nil, &coreport.Error{Operation: "message.source", Kind: coreport.ErrorTransport, HTTPStatus: response.StatusCode, Message: "资源服务器返回非成功状态", Cause: errors.New(response.Status)}
	}
	return io.NopCloser(&contextReader{ctx: resourceCtx, source: response.Body}), cleanup, nil
}

// sourceName 保留显式文件名并从 URL 路径提取默认名称
func sourceName(source coreport.UploadSource) string {
	if source.Name != "" {
		return source.Name
	}
	if source.Reader != nil {
		return ""
	}
	address, err := url.Parse(source.URL)
	if err != nil {
		return ""
	}
	name := path.Base(address.Path)
	if name == "/" || name == "." {
		return ""
	}
	return name
}
