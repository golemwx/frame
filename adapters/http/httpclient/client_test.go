package httpclient

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/golemwx/frame/internal/coreport"
)

// newTestClient 启动测试服务并创建指向它的客户端
func newTestClient(t *testing.T, handler http.HandlerFunc) *Client {
	t.Helper()

	server := httptest.NewServer(handler)
	t.Cleanup(server.Close)

	client, err := New(Options{BaseURL: server.URL, Token: "secret"})
	if err != nil {
		t.Fatalf("创建客户端失败: %v", err)
	}

	return client
}

// requireError 断言错误为指定类别的 coreport 错误并返回它
func requireError(t *testing.T, err error, kind coreport.ErrorKind) *coreport.Error {
	t.Helper()

	typed, ok := errors.AsType[*coreport.Error](err)
	if !ok {
		t.Fatalf("期望 coreport 错误，实际为 %v", err)
	}
	if typed.Kind != kind {
		t.Fatalf("错误类别 = %q，期望 %q，错误: %v", typed.Kind, kind, err)
	}

	return typed
}

// writeJSON 写出一段 JSON 响应
func writeJSON(w http.ResponseWriter, status int, body string) {
	w.Header().Set("Content-Type", "application/json; charset=UTF-8")
	w.WriteHeader(status)
	_, _ = io.WriteString(w, body)
}

// TestNewRejectsInvalidBaseURL 验证非法 Core 地址在创建时被拒绝
func TestNewRejectsInvalidBaseURL(t *testing.T) {
	for _, baseURL := range []string{
		"",
		"127.0.0.1:8080",
		"ftp://127.0.0.1",
		"http://",
		"http://127.0.0.1?x=1",
		"http://127.0.0.1#frag",
		"http://user:pass@127.0.0.1",
	} {
		if _, err := New(Options{BaseURL: baseURL}); err == nil {
			t.Errorf("地址 %q 应当被拒绝", baseURL)
		} else {
			requireError(t, err, coreport.ErrorInvalidArgument)
		}
	}
}

// TestDoJSONSendsRequest 验证方法、基础路径、路径转义、查询、请求体和鉴权头
func TestDoJSONSendsRequest(t *testing.T) {
	type payload struct {
		Name string `json:"name"` // 请求体字段
	}
	type result struct {
		ID uint64 `json:"id"` // 超出 float64 精度的整数
	}

	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		// 基础路径不能丢失，动态段的转义必须原样到达
		if r.Method != http.MethodPut || r.URL.EscapedPath() != "/core/v1/api/contact/a%2Fb%20c" {
			t.Errorf("请求行 = %s %s", r.Method, r.URL.EscapedPath())
		}
		if got := r.URL.Query().Get("key"); got != "a b&c" {
			t.Errorf("查询参数 = %q", got)
		}
		if got := r.Header.Get("Authorization"); got != "Bearer secret" {
			t.Errorf("鉴权头 = %q", got)
		}
		if got := r.Header.Get("Content-Type"); got != "application/json" {
			t.Errorf("内容类型 = %q", got)
		}

		var body payload
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil || body.Name != "golem" {
			t.Errorf("请求体 = %+v, %v", body, err)
		}

		writeJSON(w, http.StatusOK, `{"code":0,"message":"success","data":{"id":18446744073709551615}}`)
	}))
	defer server.Close()

	client, err := New(Options{BaseURL: server.URL + "/core/v1/", Token: "secret"})
	if err != nil {
		t.Fatalf("创建客户端失败: %v", err)
	}

	var got result
	path := "/api/contact/" + url.PathEscape("a/b c")
	query := url.Values{"key": {"a b&c"}}
	if err := client.DoJSON(context.Background(), http.MethodPut, path, query, payload{Name: "golem"}, &got); err != nil {
		t.Fatalf("请求失败: %v", err)
	}
	if got.ID != 18446744073709551615 {
		t.Fatalf("ID = %d，大整数发生了精度损失", got.ID)
	}
}

// TestDoJSONOmitsEmptyTokenAndBody 验证空 Token 不发鉴权头、空请求体不发内容类型
func TestDoJSONOmitsEmptyTokenAndBody(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if _, ok := r.Header["Authorization"]; ok {
			t.Errorf("空 Token 不应发送鉴权头")
		}
		if _, ok := r.Header["Content-Type"]; ok {
			t.Errorf("无请求体不应发送内容类型")
		}

		// 成功且无数据时 Core 省略 data
		writeJSON(w, http.StatusOK, `{"code":0,"message":"success"}`)
	}))
	defer server.Close()

	client, err := New(Options{BaseURL: server.URL})
	if err != nil {
		t.Fatalf("创建客户端失败: %v", err)
	}
	if err := client.DoJSON(context.Background(), http.MethodDelete, "/api/login", nil, nil, nil); err != nil {
		t.Fatalf("请求失败: %v", err)
	}
}

// TestDoJSONRejectsInvalidPath 验证非法路径不会发出请求
func TestDoJSONRejectsInvalidPath(t *testing.T) {
	client := newTestClient(t, func(http.ResponseWriter, *http.Request) {
		t.Errorf("非法路径不应到达服务端")
	})

	for _, path := range []string{"api/login", "/api/login?x=1", "/api/../admin", "/api/./login", "/api/%zz"} {
		err := client.DoJSON(context.Background(), http.MethodGet, path, nil, nil, nil)
		requireError(t, err, coreport.ErrorInvalidArgument)
	}
}

// TestDoJSONUnauthorizedEmptyBody 验证 401 空响应体转换成鉴权错误
func TestDoJSONUnauthorizedEmptyBody(t *testing.T) {
	client := newTestClient(t, func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusUnauthorized)
	})

	err := client.DoJSON(context.Background(), http.MethodGet, "/api/contact", nil, nil, nil)
	typed := requireError(t, err, coreport.ErrorUnauthorized)
	if typed.HTTPStatus != http.StatusUnauthorized || typed.Operation != "GET /api/contact" {
		t.Fatalf("错误 = %+v", typed)
	}
}

// TestDoJSONStatusErrors 验证非 2xx 状态的类别以及错误体的限长解析
func TestDoJSONStatusErrors(t *testing.T) {
	cases := []struct {
		name    string             // 用例名称
		status  int                // 服务端状态码
		body    string             // 服务端响应体
		kind    coreport.ErrorKind // 期望错误类别
		code    int64              // 期望业务码
		message string             // 期望提示
	}{
		{name: "400 带外壳", status: 400, body: `{"code":-1,"message":"参数错误"}`, kind: coreport.ErrorInvalidArgument, code: -1, message: "参数错误"},
		{name: "403", status: 403, kind: coreport.ErrorUnauthorized, message: "Core 返回 HTTP 状态 403"},
		{name: "503 纯文本不回显", status: 503, body: "未启用 sse 推送渠道", kind: coreport.ErrorNotReady, message: "Core 返回 HTTP 状态 503"},
		{name: "500 超长错误体", status: 500, body: strings.Repeat("x", errorBodyLimit+10), kind: coreport.ErrorTransport, message: "Core 返回 HTTP 状态 500"},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			client := newTestClient(t, func(w http.ResponseWriter, _ *http.Request) {
				w.WriteHeader(tc.status)
				_, _ = io.WriteString(w, tc.body)
			})

			err := client.DoJSON(context.Background(), http.MethodGet, "/api/contact", nil, nil, nil)
			typed := requireError(t, err, tc.kind)
			if typed.HTTPStatus != tc.status || typed.Code != tc.code || typed.Message != tc.message {
				t.Fatalf("错误 = %+v", typed)
			}
		})
	}
}

// TestDoJSONBusinessError 验证 HTTP 200 的非零业务码转换成业务错误
func TestDoJSONBusinessError(t *testing.T) {
	client := newTestClient(t, func(w http.ResponseWriter, _ *http.Request) {
		writeJSON(w, http.StatusOK, `{"code":-1,"message":"没登录呢~","data":{"id":1}}`)
	})

	var got struct {
		ID int `json:"id"` // 失败时不应被写入
	}
	err := client.DoJSON(context.Background(), http.MethodGet, "/api/contact", nil, nil, &got)
	typed := requireError(t, err, coreport.ErrorBusiness)
	if typed.Code != -1 || typed.Message != "没登录呢~" || typed.HTTPStatus != http.StatusOK {
		t.Fatalf("错误 = %+v", typed)
	}
	if got.ID != 0 {
		t.Fatalf("业务失败时不应解码 data")
	}
}

// TestDoJSONMalformedResponse 验证外壳或 data 不合约定时返回格式错误
func TestDoJSONMalformedResponse(t *testing.T) {
	type result struct {
		Count uint32 `json:"count"` // 用于触发整数溢出
	}

	cases := map[string]string{
		"不是 JSON":     `<html>`,
		"缺少 code":     `{"message":"success","data":{}}`,
		"code 类型错误":   `{"code":"0","data":{}}`,
		"缺少 data":     `{"code":0,"message":"success"}`,
		"data 为 null": `{"code":0,"data":null}`,
		"data 类型不符":   `{"code":0,"data":[1]}`,
		"整数溢出":        `{"code":0,"data":{"count":4294967296}}`,
		"负数写入无符号":     `{"code":0,"data":{"count":-1}}`,
	}

	for name, body := range cases {
		t.Run(name, func(t *testing.T) {
			client := newTestClient(t, func(w http.ResponseWriter, _ *http.Request) {
				writeJSON(w, http.StatusOK, body)
			})

			var got result
			err := client.DoJSON(context.Background(), http.MethodGet, "/api/contact", nil, nil, &got)
			requireError(t, err, coreport.ErrorMalformedResponse)
		})
	}
}

// TestDoJSONNullData 验证 data 为 null 时只有可空目标被接受
func TestDoJSONNullData(t *testing.T) {
	client := newTestClient(t, func(w http.ResponseWriter, _ *http.Request) {
		writeJSON(w, http.StatusOK, `{"code":0,"message":"success","data":null}`)
	})

	list := []string{"旧值"}
	if err := client.DoJSON(context.Background(), http.MethodGet, "/api/contact", nil, nil, &list); err != nil {
		t.Fatalf("切片目标应接受 null: %v", err)
	}

	var pointer *struct{}
	if err := client.DoJSON(context.Background(), http.MethodGet, "/api/contact", nil, nil, &pointer); err != nil {
		t.Fatalf("指针目标应接受 null: %v", err)
	}

	var text string
	err := client.DoJSON(context.Background(), http.MethodGet, "/api/contact", nil, nil, &text)
	requireError(t, err, coreport.ErrorMalformedResponse)
}

// TestDoJSONWithTimeout 验证自定义请求期限及调用方更早期限
func TestDoJSONWithTimeout(t *testing.T) {
	t.Run("自定义期限允许较长处理", func(t *testing.T) {
		client := newTestClient(t, func(w http.ResponseWriter, _ *http.Request) {
			time.Sleep(40 * time.Millisecond)
			writeJSON(w, http.StatusOK, `{"code":0}`)
		})

		if err := client.DoJSONWithTimeout(context.Background(), 100*time.Millisecond, http.MethodGet, "/api/contact", nil, nil, nil); err != nil {
			t.Fatalf("自定义期限内的请求失败: %v", err)
		}
	})

	t.Run("自定义期限超时", func(t *testing.T) {
		client := newTestClient(t, func(_ http.ResponseWriter, r *http.Request) {
			<-r.Context().Done()
		})

		err := client.DoJSONWithTimeout(context.Background(), 20*time.Millisecond, http.MethodGet, "/api/contact", nil, nil, nil)
		requireError(t, err, coreport.ErrorDeadline)
	})

	t.Run("调用方更早期限优先", func(t *testing.T) {
		client := newTestClient(t, func(_ http.ResponseWriter, r *http.Request) {
			<-r.Context().Done()
		})
		ctx, cancel := context.WithTimeout(context.Background(), 20*time.Millisecond)
		defer cancel()

		err := client.DoJSONWithTimeout(ctx, time.Second, http.MethodGet, "/api/contact", nil, nil, nil)
		requireError(t, err, coreport.ErrorDeadline)
	})

	t.Run("拒绝非正期限", func(t *testing.T) {
		client := newTestClient(t, func(http.ResponseWriter, *http.Request) {
			t.Fatal("无效期限不应发送请求")
		})

		err := client.DoJSONWithTimeout(context.Background(), 0, http.MethodGet, "/api/contact", nil, nil, nil)
		requireError(t, err, coreport.ErrorInvalidArgument)
	})
}

// TestDoJSONContextEnd 验证调用方取消和超时分别转换成对应类别
func TestDoJSONContextEnd(t *testing.T) {
	client := newTestClient(t, func(_ http.ResponseWriter, r *http.Request) {
		// 一直挂起到客户端放弃
		<-r.Context().Done()
	})

	deadline, cancelDeadline := context.WithTimeout(context.Background(), 50*time.Millisecond)
	defer cancelDeadline()
	err := client.DoJSON(deadline, http.MethodGet, "/api/contact", nil, nil, nil)
	requireError(t, err, coreport.ErrorDeadline)

	canceled, cancel := context.WithCancel(context.Background())
	time.AfterFunc(50*time.Millisecond, cancel)
	err = client.DoJSON(canceled, http.MethodGet, "/api/contact", nil, nil, nil)
	typed := requireError(t, err, coreport.ErrorCanceled)
	if !errors.Is(typed, context.Canceled) {
		t.Fatalf("取消错误应保留 context.Canceled: %v", typed)
	}
}

// TestWriteRequestsSentOnce 验证写请求失败后不会自动重试
func TestWriteRequestsSentOnce(t *testing.T) {
	var attempts atomic.Int32
	client := newTestClient(t, func(w http.ResponseWriter, _ *http.Request) {
		attempts.Add(1)
		w.WriteHeader(http.StatusInternalServerError)
	})

	body := map[string]string{"to": "wxid_a"}
	if err := client.DoJSON(context.Background(), http.MethodPost, "/api/message/text", nil, body, nil); err == nil {
		t.Fatalf("期望请求失败")
	}

	files := []Part{{Field: "file", Reader: strings.NewReader("data")}}
	if err := client.Upload(context.Background(), http.MethodPost, "/api/cdn/upload/file", nil, files, nil); err == nil {
		t.Fatalf("期望上传失败")
	}

	if got := attempts.Load(); got != 2 {
		t.Fatalf("服务端收到 %d 次请求，期望每个写请求各 1 次", got)
	}
}

// TestRedirectToOtherHostNotFollowed 验证跨主机重定向不被跟随，鉴权头不会外泄
func TestRedirectToOtherHostNotFollowed(t *testing.T) {
	var leaked atomic.Int32
	other := httptest.NewServer(http.HandlerFunc(func(http.ResponseWriter, *http.Request) {
		leaked.Add(1)
	}))
	defer other.Close()

	client := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		http.Redirect(w, r, other.URL+"/steal", http.StatusFound)
	})

	err := client.DoJSON(context.Background(), http.MethodGet, "/api/contact", nil, nil, nil)
	typed := requireError(t, err, coreport.ErrorTransport)
	if typed.HTTPStatus != http.StatusFound {
		t.Fatalf("HTTP 状态 = %d", typed.HTTPStatus)
	}
	if leaked.Load() != 0 {
		t.Fatalf("请求被带到了其他主机")
	}
}

// TestRedirectToSameHostFollowed 验证同主机重定向仍被跟随
func TestRedirectToSameHostFollowed(t *testing.T) {
	client := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/api/old" {
			http.Redirect(w, r, "/api/new", http.StatusFound)
			return
		}
		if got := r.Header.Get("Authorization"); got != "Bearer secret" {
			t.Errorf("同主机重定向后的鉴权头 = %q", got)
		}

		writeJSON(w, http.StatusOK, `{"code":0,"message":"success"}`)
	})

	if err := client.DoJSON(context.Background(), http.MethodGet, "/api/old", nil, nil, nil); err != nil {
		t.Fatalf("请求失败: %v", err)
	}
}

// TestWriteRedirectNotFollowed 验证写请求遇到重定向不会重发或转换为读取
func TestWriteRedirectNotFollowed(t *testing.T) {
	for _, status := range []int{301, 302, 303, 307, 308} {
		t.Run(http.StatusText(status), func(t *testing.T) {
			var calls atomic.Int32
			client := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
				calls.Add(1)
				http.Redirect(w, r, "/api/other", status)
			})
			err := client.DoJSON(context.Background(), http.MethodPost, "/api/message/text", nil, struct{}{}, nil)
			got := requireError(t, err, coreport.ErrorTransport)
			if got.HTTPStatus != status || calls.Load() != 1 {
				t.Fatalf("错误=%v，请求次数=%d", got, calls.Load())
			}
		})
	}
}

// TestRedirectNeverDowngrades 验证同主机不同协议的跳转不携带鉴权
func TestRedirectNeverDowngrades(t *testing.T) {
	base, err := url.Parse("https://core.example")
	if err != nil {
		t.Fatal(err)
	}
	target, err := http.NewRequest(http.MethodGet, "http://core.example/api/contact", nil)
	if err != nil {
		t.Fatal(err)
	}
	original, err := http.NewRequest(http.MethodGet, base.String(), nil)
	if err != nil {
		t.Fatal(err)
	}
	if err := sameHostRedirect(base, nil)(target, []*http.Request{original}); !errors.Is(err, http.ErrUseLastResponse) {
		t.Fatalf("不应跟随降级跳转: %v", err)
	}
}

// TestOpenStreamReturnsEstablishedStream 验证成功时返回可持续读取的事件流
func TestOpenStreamReturnsEstablishedStream(t *testing.T) {
	client := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		if got := r.Header.Get("Accept"); got != "text/event-stream" {
			t.Errorf("Accept = %q", got)
		}
		if got := r.Header.Get("Authorization"); got != "Bearer secret" {
			t.Errorf("鉴权头 = %q", got)
		}

		w.Header().Set("Content-Type", "text/event-stream;charset=utf-8")
		_, _ = io.WriteString(w, ": connected\n\n")
		w.(http.Flusher).Flush()

		// 保持连接直到客户端关闭
		<-r.Context().Done()
	})

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	response, err := client.OpenStream(ctx, "/api/message/sync", nil)
	if err != nil {
		t.Fatalf("建立流失败: %v", err)
	}
	defer func() { _ = response.Body.Close() }()

	buffer := make([]byte, len(": connected\n\n"))
	if _, err := io.ReadFull(response.Body, buffer); err != nil || string(buffer) != ": connected\n\n" {
		t.Fatalf("首帧 = %q, %v", buffer, err)
	}

	// 取消调用方 context 后读取必须结束
	cancel()
	if _, err := io.ReadAll(response.Body); err == nil {
		t.Fatalf("取消后读取应当失败")
	}
}

// TestOpenStreamRejectsNonStream 验证 200 JSON、非流内容和错误状态不被当成健康流
func TestOpenStreamRejectsNonStream(t *testing.T) {
	cases := []struct {
		name        string             // 用例名称
		status      int                // 服务端状态码
		contentType string             // 服务端内容类型
		body        string             // 服务端响应体
		kind        coreport.ErrorKind // 期望错误类别
		message     string             // 期望提示
	}{
		{name: "200 业务失败", status: 200, contentType: "application/json", body: `{"code":-1,"message":"没登录呢~"}`, kind: coreport.ErrorBusiness, message: "没登录呢~"},
		{name: "200 成功外壳", status: 200, contentType: "application/json", body: `{"code":0,"message":"success"}`, kind: coreport.ErrorMalformedResponse, message: "Core 未返回预期的流式内容"},
		{name: "200 非 JSON", status: 200, contentType: "text/html", body: `<html>`, kind: coreport.ErrorMalformedResponse, message: "Core 未返回预期的流式内容"},
		{name: "503 渠道关闭", status: 503, contentType: "text/plain", body: "未启用 sse 推送渠道", kind: coreport.ErrorNotReady, message: "Core 返回 HTTP 状态 503"},
		{name: "401 空体", status: 401, kind: coreport.ErrorUnauthorized, message: "Core 返回 HTTP 状态 401"},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			client := newTestClient(t, func(w http.ResponseWriter, _ *http.Request) {
				if tc.contentType != "" {
					w.Header().Set("Content-Type", tc.contentType)
				}
				w.WriteHeader(tc.status)
				_, _ = io.WriteString(w, tc.body)
			})

			response, err := client.OpenStream(context.Background(), "/api/message/sync", nil)
			if response != nil {
				_ = response.Body.Close()
				t.Fatalf("失败时不应返回响应")
			}

			typed := requireError(t, err, tc.kind)
			if typed.HTTPStatus != tc.status || typed.Message != tc.message {
				t.Fatalf("错误 = %+v", typed)
			}
		})
	}
}
