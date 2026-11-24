package cdn

import (
	"bytes"
	"context"
	"errors"
	"io"
	"math"
	"net/http"
	"net/url"
	"reflect"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/golemwx/frame/internal/coreport"
)

// borrowedWriter 记录下载写入及错误关闭行为
type borrowedWriter struct {
	bytes.Buffer      // 小型测试下载目标
	closed       bool // 是否调用 Close
}

// Close 记录关闭行为
func (w *borrowedWriter) Close() error { w.closed = true; return nil }

// TestDownloadRoutes 验证各资源路由、查询参数和借用目标所有权
func TestDownloadRoutes(t *testing.T) {
	for _, kind := range []coreport.MediaType{coreport.MediaImage, coreport.MediaVideo, coreport.MediaVideoCover, coreport.MediaFile} {
		for _, withSize := range []bool{false, true} {
			t.Run(string(kind)+map[bool]string{false: "/自动大小", true: "/指定大小"}[withSize], func(t *testing.T) {
				params := coreport.DownloadParams{Type: kind, FileID: "file /+?&", AESKey: "key +/=&", Name: "资料.json"}
				want := url.Values{"id": {params.FileID}, "key": {params.AESKey}, "name": {params.Name}}
				if withSize {
					params.Size = math.MaxUint64
					want.Set("size", "18446744073709551615")
				}
				client := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
					if r.Method != "GET" || r.URL.Path != "/api/cdn/download/"+string(kind) || !reflect.DeepEqual(r.URL.Query(), want) {
						t.Errorf("请求=%s %s", r.Method, r.URL)
					}
					// JSON 文件是合法附件，不能误判为错误外壳
					w.Header().Set("Content-Type", "application/json")
					w.Header().Set("Content-Disposition", `attachment; filename="data.json"`)
					_, _ = io.WriteString(w, `{"media":true}`)
				})
				var target borrowedWriter
				if err := client.DownloadTo(context.Background(), params, &target); err != nil || target.String() != `{"media":true}` || target.closed {
					t.Fatalf("内容=%s err=%v closed=%v", target.String(), err, target.closed)
				}
			})
		}
	}
}

// TestDownloadInvalid 验证未知类型和空目标不会发起下载
func TestDownloadInvalid(t *testing.T) {
	calls := 0
	client := newTestClient(t, func(w http.ResponseWriter, r *http.Request) { calls++ })
	cases := []struct {
		name   string             // 场景名称
		kind   coreport.MediaType // 资源类型
		target io.Writer          // 目标
	}{
		{"未知类型", "unknown", io.Discard},
		{"空目标", coreport.MediaImage, nil},
	}
	for _, tt := range cases {
		t.Run(tt.name, func(t *testing.T) {
			err := client.DownloadTo(context.Background(), coreport.DownloadParams{Type: tt.kind}, tt.target)
			got, ok := errors.AsType[*coreport.Error](err)
			if !ok || got.Kind != coreport.ErrorInvalidArgument {
				t.Fatalf("err=%v", err)
			}
		})
	}
	if calls != 0 {
		t.Errorf("无效参数请求 %d 次", calls)
	}
}

// TestDownloadFailures 验证流前 JSON 错误和流中截断，不把部分内容当成功
func TestDownloadFailures(t *testing.T) {
	cases := []struct {
		name        string             // 场景名称
		status      int                // HTTP 状态
		contentType string             // 响应类型
		body        string             // 响应体
		truncated   bool               // 是否截断
		kind        coreport.ErrorKind // 预期错误
	}{
		{"外壳业务失败", 200, "application/json", `{"code":-9,"message":"failed"}`, false, coreport.ErrorBusiness},
		{"畸形JSON", 200, "application/json", `{`, false, coreport.ErrorMalformedResponse},
		{"非媒体成功外壳", 200, "application/json", `{"code":0,"data":{}}`, false, coreport.ErrorMalformedResponse},
		{"鉴权失败", 401, "application/json", `{"code":401,"message":"denied"}`, false, coreport.ErrorUnauthorized},
		{"截断", 200, "application/octet-stream", "partial", true, coreport.ErrorTransport},
	}
	for _, tt := range cases {
		t.Run(tt.name, func(t *testing.T) {
			calls := 0
			client := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
				calls++
				w.Header().Set("Content-Type", tt.contentType)
				if tt.truncated {
					w.Header().Set("Content-Length", "100")
				}
				w.WriteHeader(tt.status)
				_, _ = io.WriteString(w, tt.body)
			})
			var target borrowedWriter
			err := client.DownloadTo(context.Background(), coreport.DownloadParams{Type: coreport.MediaFile}, &target)
			got, ok := errors.AsType[*coreport.Error](err)
			if !ok || got.Kind != tt.kind || calls != 1 || target.closed {
				t.Fatalf("err=%v calls=%d closed=%v", err, calls, target.closed)
			}
			if tt.truncated {
				if target.String() != "partial" || !errors.Is(err, io.ErrUnexpectedEOF) {
					t.Fatalf("内容=%q err=%v", target.String(), err)
				}
			} else if target.Len() != 0 {
				t.Fatalf("错误内容泄漏到下载目标=%q", target.String())
			}
		})
	}
}

// failingWriter 始终返回调用方目标错误
type failingWriter struct {
	err error // 写入失败原因
}

// Write 返回测试指定的目标失败
func (w failingWriter) Write(data []byte) (int, error) { return 0, w.err }

// TestDownloadWriterFailure 验证写入失败可通过 errors.Is 识别且不重试
func TestDownloadWriterFailure(t *testing.T) {
	failure := errors.New("target failed")
	calls := 0
	client := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		calls++
		w.Header().Set("Content-Type", "application/octet-stream")
		_, _ = io.WriteString(w, "media")
	})
	err := client.DownloadTo(context.Background(), coreport.DownloadParams{Type: coreport.MediaImage}, failingWriter{failure})
	if !errors.Is(err, failure) || calls != 1 {
		t.Fatalf("err=%v calls=%d", err, calls)
	}
}

// streamWriter 不缓存内容并在第一次写入时通知服务器
type streamWriter struct {
	first    sync.Once          // 首次写入通知
	received chan struct{}      // 已收到首块数据
	count    int                // 累计写入长度
	maxWrite int                // 单次写入最大长度
	cancel   context.CancelFunc // 可选的中途取消
}

// Write 统计写入并触发首块通知或取消
func (w *streamWriter) Write(data []byte) (int, error) {
	w.first.Do(func() {
		if w.received != nil {
			close(w.received)
		}
		if w.cancel != nil {
			w.cancel()
		}
	})
	w.count += len(data)
	w.maxWrite = max(w.maxWrite, len(data))
	return len(data), nil
}

// TestDownloadStreaming 验证收到首块时就写入调用方目标，不整片缓存大文件
func TestDownloadStreaming(t *testing.T) {
	received := make(chan struct{})
	const chunks = 128          // 流式写出的块数
	const chunkSize = 64 * 1024 // 单个响应数据块大小
	client := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/octet-stream")
		_, _ = io.WriteString(w, strings.Repeat("x", chunkSize))
		w.(http.Flusher).Flush()
		select {
		case <-received:
		case <-r.Context().Done():
			return
		}
		for range chunks - 1 {
			if _, err := io.WriteString(w, strings.Repeat("x", chunkSize)); err != nil {
				return
			}
		}
	})
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	target := &streamWriter{received: received}
	err := client.DownloadTo(ctx, coreport.DownloadParams{Type: coreport.MediaVideo}, target)
	if err != nil || target.count != chunks*chunkSize || target.maxWrite >= chunks*chunkSize {
		t.Fatalf("err=%v bytes=%d max=%d", err, target.count, target.maxWrite)
	}
}

// TestDownloadCanceled 验证流中取消关闭请求并返回取消错误
func TestDownloadCanceled(t *testing.T) {
	ended := make(chan struct{})
	client := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		defer close(ended)
		w.Header().Set("Content-Type", "application/octet-stream")
		_, _ = io.WriteString(w, "first")
		w.(http.Flusher).Flush()
		<-r.Context().Done()
	})
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	target := &streamWriter{cancel: cancel}
	err := client.DownloadTo(ctx, coreport.DownloadParams{Type: coreport.MediaVideo}, target)
	typed, ok := errors.AsType[*coreport.Error](err)
	if !ok || typed.Kind != coreport.ErrorCanceled || !errors.Is(err, context.Canceled) || target.count == 0 {
		t.Fatalf("err=%v bytes=%d", err, target.count)
	}
	select {
	case <-ended:
	case <-time.After(time.Second):
		t.Fatal("取消后服务器请求未结束")
	}
}
