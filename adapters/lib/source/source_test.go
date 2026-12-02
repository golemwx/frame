package source

import (
	"context"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"sync/atomic"
	"testing"

	"github.com/golemwx/frame/internal/coreport"
)

type ownedReader struct {
	closed atomic.Bool
}

// Read 提供固定的借用数据
func (reader *ownedReader) Read(target []byte) (int, error) { return copy(target, "payload"), io.EOF }

// Close 记录来源是否被关闭
func (reader *ownedReader) Close() error { reader.closed.Store(true); return nil }

// TestOpenSourceReaderOwnership 验证 Reader 优先、被取消及 Core Close 均不影响来源所有权
func TestOpenSourceReaderOwnership(t *testing.T) {
	reader := &ownedReader{}
	requestCount := 0
	server := httptest.NewServer(http.HandlerFunc(func(writer http.ResponseWriter, request *http.Request) { requestCount++ }))
	defer server.Close()
	opened, cleanup, err := Open(context.Background(), "test.source", coreport.UploadSource{Reader: reader, URL: server.URL})
	if err != nil {
		t.Fatal(err)
	}
	data, err := io.ReadAll(opened)
	if err != nil || string(data) != "payload" {
		t.Fatalf("借用读取失败: %q %v", data, err)
	}
	_ = opened.Close()
	cleanup()
	if reader.closed.Load() || requestCount != 0 {
		t.Fatal("关闭了借用来源或意外读取 URL")
	}
	ctx, cancel := context.WithCancel(context.Background())
	opened, cleanup, err = Open(ctx, "test.source", coreport.UploadSource{Reader: reader})
	if err != nil {
		t.Fatal(err)
	}
	cancel()
	_, err = opened.Read(make([]byte, 1))
	if !errors.Is(err, context.Canceled) {
		t.Fatalf("取消原因未保留: %v", err)
	}
	cleanup()
}

// TestOpenSourceURLStatusAndRedirect 验证普通重定向与无 Core 鉴权资源请求
func TestOpenSourceURLStatusAndRedirect(t *testing.T) {
	var authorization atomic.Bool
	target := httptest.NewServer(http.HandlerFunc(func(writer http.ResponseWriter, request *http.Request) {
		authorization.Store(request.Header.Get("Authorization") != "" || request.Header.Get("Cookie") != "")
		_, _ = writer.Write([]byte("url-data"))
	}))
	defer target.Close()
	redirect := httptest.NewServer(http.HandlerFunc(func(writer http.ResponseWriter, request *http.Request) {
		http.Redirect(writer, request, target.URL, http.StatusTemporaryRedirect)
	}))
	defer redirect.Close()
	reader, cleanup, err := Open(context.Background(), "test.source", coreport.UploadSource{URL: redirect.URL})
	if err != nil {
		t.Fatal(err)
	}
	data, err := io.ReadAll(reader)
	if err != nil {
		t.Fatal(err)
	}
	cleanup()
	if string(data) != "url-data" || authorization.Load() {
		t.Fatal("资源读取数据或鉴权边界错误")
	}
	failed := httptest.NewServer(http.HandlerFunc(func(writer http.ResponseWriter, request *http.Request) { writer.WriteHeader(http.StatusUnauthorized) }))
	defer failed.Close()
	_, _, err = Open(context.Background(), "test.source", coreport.UploadSource{URL: failed.URL})
	result, ok := errors.AsType[*coreport.Error](err)
	if !ok || result.HTTPStatus != http.StatusUnauthorized {
		t.Fatalf("来源 HTTP 状态未保留: %v", err)
	}
}
