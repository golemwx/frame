package httpclient

import (
	"bytes"
	"context"
	"errors"
	"io"
	"net/http"
	"net/url"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/golemwx/frame/internal/coreport"
)

// trackedSource 记录读取次数和是否被关闭的数据来源
type trackedSource struct {
	reader io.Reader    // 实际数据
	reads  atomic.Int64 // 读取次数
	closed atomic.Bool  // 是否被关闭
}

// Read 读取数据并计数
func (s *trackedSource) Read(buffer []byte) (int, error) {
	s.reads.Add(1)
	return s.reader.Read(buffer)
}

// Close 记录来源被关闭
func (s *trackedSource) Close() error {
	s.closed.Store(true)
	return nil
}

// endless 永不结束的数据来源
type endless struct{}

// Read 始终填满缓冲区
func (endless) Read(buffer []byte) (int, error) {
	return len(buffer), nil
}

// failingWriter 始终写入失败的下载目标
type failingWriter struct{}

// Write 返回固定错误
func (failingWriter) Write([]byte) (int, error) {
	return 0, errors.New("磁盘已满")
}

// TestUploadSendsMultipart 验证字段、文件分片、文件名和内容类型，且不关闭借用的来源
func TestUploadSendsMultipart(t *testing.T) {
	client := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost || r.URL.Path != "/api/cdn/upload/video" {
			t.Errorf("请求行 = %s %s", r.Method, r.URL.Path)
		}
		if got := r.Header.Get("Authorization"); got != "Bearer secret" {
			t.Errorf("鉴权头 = %q", got)
		}
		if err := r.ParseMultipartForm(1 << 20); err != nil {
			t.Errorf("解析表单失败: %v", err)
			return
		}

		if got := r.MultipartForm.Value["to"]; len(got) != 2 || got[0] != "a" || got[1] != "b" {
			t.Errorf("重复字段 = %v", got)
		}
		if got := r.FormValue("thumb_url"); got != "https://example.com/t.jpg" {
			t.Errorf("thumb_url = %q", got)
		}

		video := r.MultipartForm.File["video_file"]
		if len(video) != 1 || video[0].Filename != `视频 "1".mp4` || video[0].Header.Get("Content-Type") != "video/mp4" {
			t.Errorf("视频分片 = %+v", video)
			return
		}
		file, err := video[0].Open()
		if err != nil {
			t.Errorf("打开分片失败: %v", err)
			return
		}
		defer func() { _ = file.Close() }()
		if content, _ := io.ReadAll(file); string(content) != "video-bytes" {
			t.Errorf("视频内容 = %q", content)
		}

		// 未提供文件名和内容类型时使用缺省值
		images := r.MultipartForm.File["images"]
		if len(images) != 2 || images[0].Filename != "images" || images[0].Header.Get("Content-Type") != "application/octet-stream" {
			t.Errorf("图片分片 = %+v", images)
		}

		writeJSON(w, http.StatusOK, `{"code":0,"message":"success","data":{"file_id":"f1"}}`)
	})

	source := &trackedSource{reader: strings.NewReader("video-bytes")}
	fields := url.Values{"to": {"a", "b"}, "thumb_url": {"https://example.com/t.jpg"}}
	files := []Part{
		{Field: "video_file", Name: `视频 "1".mp4`, ContentType: "video/mp4", Reader: source},
		{Field: "images", Reader: strings.NewReader("1")},
		{Field: "images", Reader: strings.NewReader("2")},
	}

	var got struct {
		FileID string `json:"file_id"` // 响应数据
	}
	if err := client.Upload(context.Background(), http.MethodPost, "/api/cdn/upload/video", fields, files, &got); err != nil {
		t.Fatalf("上传失败: %v", err)
	}
	if got.FileID != "f1" {
		t.Fatalf("响应数据 = %+v", got)
	}
	if source.closed.Load() {
		t.Fatalf("客户端不应关闭借用的数据来源")
	}
}

// TestUploadWithoutFiles 验证没有文件分片时仍发送合法表单
func TestUploadWithoutFiles(t *testing.T) {
	client := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		if err := r.ParseMultipartForm(1 << 20); err != nil {
			t.Errorf("解析表单失败: %v", err)
		}
		if got := r.FormValue("url"); got != "https://example.com/a.png" {
			t.Errorf("url = %q", got)
		}

		writeJSON(w, http.StatusOK, `{"code":-1,"message":"上传失败"}`)
	})

	fields := url.Values{"url": {"https://example.com/a.png"}}
	err := client.Upload(context.Background(), http.MethodPost, "/api/cdn/upload/image", fields, nil, nil)
	typed := requireError(t, err, coreport.ErrorBusiness)
	if typed.Message != "上传失败" {
		t.Fatalf("错误 = %+v", typed)
	}
}

// TestUploadRejectsInvalidPart 验证缺少字段名或来源的分片在发送前被拒绝
func TestUploadRejectsInvalidPart(t *testing.T) {
	client := newTestClient(t, func(http.ResponseWriter, *http.Request) {
		t.Errorf("非法分片不应到达服务端")
	})

	for _, part := range []Part{{Field: "file"}, {Reader: strings.NewReader("x")}} {
		err := client.Upload(context.Background(), http.MethodPost, "/api/cdn/upload/file", nil, []Part{part}, nil)
		requireError(t, err, coreport.ErrorInvalidArgument)
	}
}

// TestUploadSourceFailure 验证数据来源读取失败被归为参数错误
func TestUploadSourceFailure(t *testing.T) {
	client := newTestClient(t, func(_ http.ResponseWriter, r *http.Request) {
		_, _ = io.Copy(io.Discard, r.Body)
	})

	broken := errors.New("来源损坏")
	source := io.MultiReader(strings.NewReader("head"), iotestErrReader{err: broken})
	files := []Part{{Field: "file", Reader: source}}

	err := client.Upload(context.Background(), http.MethodPost, "/api/cdn/upload/file", nil, files, nil)
	typed := requireError(t, err, coreport.ErrorInvalidArgument)
	if !errors.Is(typed, broken) {
		t.Fatalf("应保留来源错误: %v", typed)
	}
}

// iotestErrReader 始终返回指定错误的数据来源
type iotestErrReader struct {
	err error // 固定返回的错误
}

// Read 返回固定错误
func (r iotestErrReader) Read([]byte) (int, error) {
	return 0, r.err
}

// TestUploadCanceled 验证取消后上传及时返回，且返回后不再读取借用的来源
func TestUploadCanceled(t *testing.T) {
	started := make(chan struct{})
	client := newTestClient(t, func(_ http.ResponseWriter, r *http.Request) {
		close(started)
		// 持续消费请求体直到客户端断开
		_, _ = io.Copy(io.Discard, r.Body)
	})

	ctx, cancel := context.WithCancel(context.Background())
	go func() {
		<-started
		cancel()
	}()

	source := &trackedSource{reader: endless{}}
	files := []Part{{Field: "file", Reader: source}}

	err := client.Upload(ctx, http.MethodPost, "/api/cdn/upload/file", nil, files, nil)
	requireError(t, err, coreport.ErrorCanceled)

	// 写协程必须已经退出，之后读取次数不再变化
	reads := source.reads.Load()
	time.Sleep(50 * time.Millisecond)
	if after := source.reads.Load(); after != reads {
		t.Fatalf("返回后仍在读取数据来源: %d -> %d", reads, after)
	}
}

// TestDownloadToStreamsBody 验证下载内容直接写入目标并携带查询参数
func TestDownloadToStreamsBody(t *testing.T) {
	content := bytes.Repeat([]byte("golem"), 100_000)
	client := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/api/cdn/download/file" || r.URL.Query().Get("id") != "f1" {
			t.Errorf("请求 = %s?%s", r.URL.Path, r.URL.RawQuery)
		}
		if got := r.Header.Get("Authorization"); got != "Bearer secret" {
			t.Errorf("鉴权头 = %q", got)
		}

		w.Header().Set("Content-Type", "application/zip")
		w.Header().Set("Content-Disposition", `attachment; filename="a.zip"`)
		_, _ = w.Write(content)
	})

	var target bytes.Buffer
	query := url.Values{"id": {"f1"}}
	if err := client.DownloadTo(context.Background(), "/api/cdn/download/file", query, &target); err != nil {
		t.Fatalf("下载失败: %v", err)
	}
	if !bytes.Equal(target.Bytes(), content) {
		t.Fatalf("下载内容长度 = %d，期望 %d", target.Len(), len(content))
	}
}

// TestDownloadToJSONErrorNotWritten 验证首字节前的 JSON 错误不会写入目标
func TestDownloadToJSONErrorNotWritten(t *testing.T) {
	client := newTestClient(t, func(w http.ResponseWriter, _ *http.Request) {
		writeJSON(w, http.StatusOK, `{"code":-1,"message":"资源已过期"}`)
	})

	var target bytes.Buffer
	err := client.DownloadTo(context.Background(), "/api/cdn/download/image", nil, &target)
	typed := requireError(t, err, coreport.ErrorBusiness)
	if typed.Message != "资源已过期" {
		t.Fatalf("错误 = %+v", typed)
	}
	if target.Len() != 0 {
		t.Fatalf("错误外壳被写入了目标: %q", target.String())
	}
}

// TestDownloadToJSONAttachment 验证下载 JSON 文件时不被误判成错误外壳
func TestDownloadToJSONAttachment(t *testing.T) {
	client := newTestClient(t, func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.Header().Set("Content-Disposition", `attachment; filename="a.json"`)
		_, _ = io.WriteString(w, `{"code":-1,"message":"这是文件内容"}`)
	})

	var target bytes.Buffer
	if err := client.DownloadTo(context.Background(), "/api/cdn/download/file", nil, &target); err != nil {
		t.Fatalf("下载失败: %v", err)
	}
	if target.String() != `{"code":-1,"message":"这是文件内容"}` {
		t.Fatalf("下载内容 = %q", target.String())
	}
}

// TestDownloadToEmptyResponse 验证没有下载标头的空响应不能被当成成功
func TestDownloadToEmptyResponse(t *testing.T) {
	for _, tc := range []struct {
		name       string // 场景名称
		status     int    // HTTP 状态
		attachment bool   // 是否明确声明为空附件
	}{
		{name: "空响应", status: http.StatusOK},
		{name: "无内容", status: http.StatusNoContent},
		{name: "空附件", status: http.StatusOK, attachment: true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			client := newTestClient(t, func(w http.ResponseWriter, _ *http.Request) {
				if tc.attachment {
					w.Header().Set("Content-Disposition", `attachment; filename="empty.txt"`)
				}
				w.WriteHeader(tc.status)
			})
			var target bytes.Buffer
			err := client.DownloadTo(t.Context(), "/api/cdn/download/file", nil, &target)
			if tc.attachment {
				if err != nil {
					t.Fatalf("合法空附件被拒绝: %v", err)
				}
			} else {
				failure := requireError(t, err, coreport.ErrorMalformedResponse)
				if failure.HTTPStatus != tc.status {
					t.Errorf("HTTP 状态为 %d，期望 %d", failure.HTTPStatus, tc.status)
				}
			}
			if target.Len() != 0 {
				t.Errorf("空响应不应写入目标")
			}
		})
	}
}

// TestDownloadToStatusError 验证非 2xx 状态不写入目标
func TestDownloadToStatusError(t *testing.T) {
	client := newTestClient(t, func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusUnauthorized)
	})

	var target bytes.Buffer
	err := client.DownloadTo(context.Background(), "/api/cdn/download/file", nil, &target)
	requireError(t, err, coreport.ErrorUnauthorized)
	if target.Len() != 0 {
		t.Fatalf("失败时不应写入目标")
	}
}

// TestDownloadToTruncated 验证流中途截断时返回复制错误
func TestDownloadToTruncated(t *testing.T) {
	client := newTestClient(t, func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/octet-stream")
		w.Header().Set("Content-Disposition", "attachment")
		w.Header().Set("Content-Length", "100")
		_, _ = io.WriteString(w, "partial")
		w.(http.Flusher).Flush()

		// 与 Core 一致，流中失败直接中断连接
		panic(http.ErrAbortHandler)
	})

	var target bytes.Buffer
	err := client.DownloadTo(context.Background(), "/api/cdn/download/file", nil, &target)
	typed := requireError(t, err, coreport.ErrorTransport)
	if typed.HTTPStatus != http.StatusOK {
		t.Fatalf("错误 = %+v", typed)
	}
	if target.String() != "partial" {
		t.Fatalf("已到达的内容 = %q", target.String())
	}
}

// TestDownloadToTargetFailure 验证目标写入失败被报告且保留原始错误
func TestDownloadToTargetFailure(t *testing.T) {
	client := newTestClient(t, func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/octet-stream")
		_, _ = io.WriteString(w, "content")
	})

	err := client.DownloadTo(context.Background(), "/api/cdn/download/file", nil, failingWriter{})
	typed := requireError(t, err, coreport.ErrorTransport)
	if typed.Message != "下载内容写入目标失败" || typed.Cause == nil {
		t.Fatalf("错误 = %+v", typed)
	}

	err = client.DownloadTo(context.Background(), "/api/cdn/download/file", nil, nil)
	requireError(t, err, coreport.ErrorInvalidArgument)
}
