package message

import (
	"context"
	"errors"
	"io"
	"math"
	"net/http"
	"strings"
	"testing"
	"time"

	"github.com/golemwx/frame/adapters/http/httpclient"
	"github.com/golemwx/frame/internal/coreport"
)

// TestVoiceOperations 验证二进制下载和字符串识别使用不同响应处理
func TestVoiceOperations(t *testing.T) {
	t.Run("下载", func(t *testing.T) {
		client := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
			if r.Method != "GET" || r.URL.Path != "/api/message/download/voice" || r.URL.Query().Get("id") != "18446744073709551615" || r.URL.Query().Get("new_id") != "9007199254740993" || r.URL.Query().Get("size") != "4294967295" {
				t.Errorf("请求=%s %s", r.Method, r.URL)
			}
			w.Header().Set("Content-Type", "application/octet-stream")
			_, _ = w.Write([]byte{0, 1, 2, 255})
		})
		body, err := client.DownloadVoice(context.Background(), coreport.VoiceDownloadParams{ID: math.MaxUint64, NewID: 9007199254740993, Size: math.MaxUint32})
		if err != nil || string(body) != string([]byte{0, 1, 2, 255}) {
			t.Fatalf("body=%v err=%v", body, err)
		}
	})
	for _, text := range []string{"", "识别内容"} {
		t.Run("识别/"+text, func(t *testing.T) {
			client := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
				if r.Method != "GET" || r.URL.Path != "/api/message/transcribe/voice" || r.URL.Query().Get("id") != "4294967295" || r.URL.Query().Get("new_id") != "18446744073709551615" || r.URL.Query().Get("size") != "123" || r.URL.Query().Get("format") != "4" {
					t.Errorf("请求=%s %s", r.Method, r.URL)
				}
				if r.ContentLength > 0 {
					t.Error("GET 不应有 body")
				}
				_, _ = io.WriteString(w, `{"code":0,"data":"`+text+`"}`)
			})
			got, err := client.TranscribeVoice(context.Background(), coreport.VoiceTranscribeParams{ID: math.MaxUint32, NewID: math.MaxUint64, Size: 123, Format: 4})
			if err != nil || got != text {
				t.Fatalf("text=%q err=%v", got, err)
			}
		})
	}
}

// voiceRoundTripper 直接检查发送前的请求期限，避免为两分钟预算测试实际等待
type voiceRoundTripper func(*http.Request) (*http.Response, error)

// RoundTrip 执行测试提供的请求检查
func (transport voiceRoundTripper) RoundTrip(request *http.Request) (*http.Response, error) {
	return transport(request)
}

// TestTranscribeVoiceDeadline 验证转写期限不会被普通请求预算截断且保留更早的调用方期限
func TestTranscribeVoiceDeadline(t *testing.T) {
	for _, earlier := range []bool{false, true} {
		t.Run(map[bool]string{false: "两分钟预算", true: "调用方更早期限"}[earlier], func(t *testing.T) {
			ctx := t.Context()
			if earlier {
				var cancel context.CancelFunc
				ctx, cancel = context.WithTimeout(ctx, time.Second)
				defer cancel()
			}

			calls := 0
			transport := voiceRoundTripper(func(request *http.Request) (*http.Response, error) {
				calls++
				deadline, ok := request.Context().Deadline()
				if !ok {
					t.Error("转写请求缺少期限")
				} else if earlier {
					parent, _ := ctx.Deadline()
					if !deadline.Equal(parent) {
						t.Errorf("调用方期限被覆盖: got=%v want=%v", deadline, parent)
					}
				} else if remaining := time.Until(deadline); remaining < 119*time.Second || remaining > 2*time.Minute {
					t.Errorf("转写预算不是两分钟: %v", remaining)
				}

				return &http.Response{StatusCode: http.StatusOK, Header: make(http.Header), Body: io.NopCloser(strings.NewReader(`{"code":0,"data":"识别完成"}`))}, nil
			})
			client, err := httpclient.New(httpclient.Options{BaseURL: "http://core.invalid", Client: &http.Client{Transport: transport}})
			if err != nil {
				t.Fatal(err)
			}
			text, err := New(client).TranscribeVoice(ctx, coreport.VoiceTranscribeParams{ID: 1, Size: 1})
			if err != nil || text != "识别完成" || calls != 1 {
				t.Fatalf("转写结果错误: text=%q calls=%d err=%v", text, calls, err)
			}
		})
	}
}

// TestVoiceDownloadFailure 验证语音 JSON 错误和截断不会变成成功音频
func TestVoiceDownloadFailure(t *testing.T) {
	for _, jsonError := range []bool{true, false} {
		t.Run(map[bool]string{true: "JSON错误", false: "截断"}[jsonError], func(t *testing.T) {
			client := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
				if jsonError {
					w.Header().Set("Content-Type", "application/json")
					_, _ = io.WriteString(w, `{"code":-8,"message":"failed"}`)
				} else {
					w.Header().Set("Content-Type", "application/octet-stream")
					w.Header().Set("Content-Length", "100")
					_, _ = io.WriteString(w, "partial")
				}
			})
			body, err := client.DownloadVoice(context.Background(), coreport.VoiceDownloadParams{ID: 1, Size: 1})
			got, ok := errors.AsType[*coreport.Error](err)
			want := coreport.ErrorTransport
			if jsonError {
				want = coreport.ErrorBusiness
			}
			if !ok || got.Kind != want || body != nil {
				t.Fatalf("body=%v err=%v", body, err)
			}
		})
	}
}
