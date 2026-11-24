package official

import (
	"context"
	"errors"
	"io"
	"net/http"
	"sync/atomic"
	"testing"

	"github.com/golemwx/frame/internal/coreport"
)

// TestWriteTransportFailures 验证真实读取中断和 HTTP 失败均不会重放文章操作
func TestWriteTransportFailures(t *testing.T) {
	cases := []struct {
		name      string             // 用例名称
		status    int                // HTTP 状态
		truncated bool               // 是否人为截断响应正文
		kind      coreport.ErrorKind // 预期错误类别
	}{
		{"响应读取中断", http.StatusOK, true, coreport.ErrorTransport},
		{"HTTP未授权", http.StatusUnauthorized, false, coreport.ErrorUnauthorized},
		{"HTTP不可用", http.StatusServiceUnavailable, false, coreport.ErrorNotReady},
	}
	for _, test := range cases {
		t.Run(test.name, func(t *testing.T) {
			var calls atomic.Int32
			client := testClient(t, func(w http.ResponseWriter, r *http.Request) {
				calls.Add(1)
				_, _ = io.Copy(io.Discard, r.Body)
				if test.truncated {
					w.Header().Set("Content-Length", "1000")
				}
				w.WriteHeader(test.status)
				_, _ = io.WriteString(w, `{"code":0,"data":{"response_body":""}}`)
			})
			_, err := client.ReadArticle(context.Background(), "https://example.invalid/article")
			failure, ok := errors.AsType[*coreport.Error](err)
			if !ok || failure.Kind != test.kind {
				t.Fatalf("错误分类不符: %v", err)
			}
			if calls.Load() != 1 {
				t.Errorf("文章操作被重放: %d", calls.Load())
			}
		})
	}
}

// TestCanceledContext 验证已取消的上下文不会发送公众号操作
func TestCanceledContext(t *testing.T) {
	var calls atomic.Int32
	client := testClient(t, func(w http.ResponseWriter, r *http.Request) { calls.Add(1) })
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	_, err := client.Follow(ctx, "gh_test")
	failure, ok := errors.AsType[*coreport.Error](err)
	if !ok || failure.Kind != coreport.ErrorCanceled || !errors.Is(err, context.Canceled) {
		t.Fatalf("取消信号丢失: %v", err)
	}
	if calls.Load() != 0 {
		t.Errorf("取消后仍发送请求: %d", calls.Load())
	}
}
