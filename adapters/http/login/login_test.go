package login

import (
	"context"
	"encoding/base64"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/golemwx/frame/adapters/http/httpclient"
	"github.com/golemwx/frame/internal/coreport"
)

// onlineStatus 登录成功后状态接口返回的在线响应
const onlineStatus = `{"code":0,"message":"成功","data":{"user":{"uin":1,"username":"wxid_me","nickname":"阿祖","alias":"azu"},` +
	`"status":"在线","login":"2026-11-23 10:00:00","refresh":"2026-11-23 10:05:00"}}`

// newLogin 启动测试 Core 并创建登录接入
func newLogin(t *testing.T, handler http.HandlerFunc) *Client {
	t.Helper()

	server := httptest.NewServer(handler)
	t.Cleanup(server.Close)

	client, err := httpclient.New(httpclient.Options{BaseURL: server.URL, Token: "secret"})
	if err != nil {
		t.Fatalf("创建客户端失败: %v", err)
	}

	return New(client)
}

// requireError 断言错误为指定类别的 coreport 错误并返回它
func requireError(t *testing.T, err error, kind coreport.ErrorKind) *coreport.Error {
	t.Helper()

	typed, ok := errors.AsType[*coreport.Error](err)
	if !ok {
		t.Fatalf("期望 coreport 错误，实际为 %v", err)
	}
	if typed.Kind != kind {
		t.Fatalf("错误类别 = %s，期望 %s: %v", typed.Kind, kind, err)
	}

	return typed
}

// writeJSON 写出 JSON 响应
func writeJSON(w http.ResponseWriter, body string) {
	w.Header().Set("Content-Type", "application/json")
	_, _ = w.Write([]byte(body))
}

// streamHandler 构造测试 Core：登录流依次写出给定事件后结束，状态接口返回 status
func streamHandler(t *testing.T, status string, events ...string) http.HandlerFunc {
	t.Helper()

	return func(w http.ResponseWriter, r *http.Request) {
		switch r.Method + " " + r.URL.Path {
		case "GET /api/login":
			if got := r.Header.Get("Authorization"); got != "Bearer secret" {
				t.Errorf("认证头 = %q", got)
			}

			w.Header().Set("Content-Type", "text/event-stream")
			w.WriteHeader(http.StatusOK)
			for _, event := range events {
				_, _ = fmt.Fprint(w, event)
				w.(http.Flusher).Flush()
			}

		case "GET /api/login/status":
			writeJSON(w, status)

		default:
			t.Errorf("意外请求 %s %s", r.Method, r.URL.Path)
		}
	}
}

// event 构造一条 Core 登录 SSE 事件
func event(name string, data string) string {
	return "event: " + name + "\ndata: " + data + "\n\n"
}

// collect 返回记录全部通知的接收方
func collect(notices *[]coreport.LoginNotice) coreport.LoginSink {
	return func(_ context.Context, notice coreport.LoginNotice) error {
		*notices = append(*notices, notice)
		return nil
	}
}

// TestStatus 验证状态、账号和时间的转换
func TestStatus(t *testing.T) {
	login := newLogin(t, func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet || r.URL.Path != "/api/login/status" {
			t.Errorf("请求 = %s %s", r.Method, r.URL.Path)
		}
		writeJSON(w, onlineStatus)
	})

	state, err := login.Status(t.Context())
	if err != nil {
		t.Fatalf("查询状态失败: %v", err)
	}

	if state.Status != coreport.LoginOnline {
		t.Fatalf("状态 = %s", state.Status)
	}
	if state.Account == nil || state.Account.Username != "wxid_me" ||
		*state.Account.Nickname != "阿祖" || *state.Account.Alias != "azu" {
		t.Fatalf("账号 = %+v", state.Account)
	}

	// 时间按本地时区解析
	want := time.Date(2026, 11, 23, 10, 0, 0, 0, time.Local)
	if state.LoginAt == nil || !state.LoginAt.Equal(want) {
		t.Fatalf("登录时间 = %v", state.LoginAt)
	}
	if state.UpdatedAt == nil || !state.UpdatedAt.Equal(want.Add(5*time.Minute)) {
		t.Fatalf("更新时间 = %v", state.UpdatedAt)
	}
}

// TestStatusValues 验证各状态取值的映射，以及空账号和空时间保持缺失
func TestStatusValues(t *testing.T) {
	cases := map[string]coreport.LoginStatus{
		"未登录": coreport.LoginUnLoggedIn,
		"已登录": coreport.LoginLoggedIn,
		"离线":  coreport.LoginOffline,
		"在线":  coreport.LoginOnline,
	}

	for raw, want := range cases {
		t.Run(raw, func(t *testing.T) {
			login := newLogin(t, func(w http.ResponseWriter, _ *http.Request) {
				writeJSON(w, `{"code":0,"data":{"user":{},"status":"`+raw+`","login":"","refresh":""}}`)
			})

			state, err := login.Status(t.Context())
			if err != nil {
				t.Fatalf("查询状态失败: %v", err)
			}
			if state.Status != want {
				t.Fatalf("状态 = %s，期望 %s", state.Status, want)
			}
			if state.Account != nil || state.LoginAt != nil || state.UpdatedAt != nil {
				t.Fatalf("空资料不应被填充: %+v", state)
			}
		})
	}
}

// TestStatusRejectsUnknown 验证未识别的状态和时间不会被当成在线
func TestStatusRejectsUnknown(t *testing.T) {
	cases := map[string]string{
		"未知状态": `{"code":0,"data":{"user":{"username":"wxid_me"},"status":"休眠","login":"","refresh":""}}`,
		"缺少状态": `{"code":0,"data":{"user":null,"login":"","refresh":""}}`,
		"时间无效": `{"code":0,"data":{"user":{},"status":"在线","login":"昨天","refresh":""}}`,
	}

	for name, body := range cases {
		t.Run(name, func(t *testing.T) {
			login := newLogin(t, func(w http.ResponseWriter, _ *http.Request) { writeJSON(w, body) })

			state, err := login.Status(t.Context())
			requireError(t, err, coreport.ErrorMalformedResponse)
			if state.Status != coreport.LoginUnknown {
				t.Fatalf("状态 = %s，期望 unknown", state.Status)
			}
		})
	}
}

// TestStatusBusinessError 验证状态接口的业务失败被原样报告
func TestStatusBusinessError(t *testing.T) {
	login := newLogin(t, func(w http.ResponseWriter, _ *http.Request) {
		writeJSON(w, `{"code":-1,"message":"内部错误"}`)
	})

	state, err := login.Status(t.Context())
	if typed := requireError(t, err, coreport.ErrorBusiness); typed.Code != -1 || typed.Message != "内部错误" {
		t.Fatalf("错误 = %+v", typed)
	}
	if state.Status != coreport.LoginUnknown {
		t.Fatalf("状态 = %s", state.Status)
	}
}

// TestRunSuccess 验证二维码、多次状态和登录成功的完整流程，confirmed 不会提前成功
func TestRunSuccess(t *testing.T) {
	login := newLogin(t, streamHandler(t, onlineStatus,
		event("qrcode", "https://login.weixin.qq.com/x/abc"),
		event("status", "pending"),
		event("status", "scanned"),
		event("status", "confirmed"),
		event("login", "success"),
	))

	var notices []coreport.LoginNotice
	if err := login.Run(t.Context(), collect(&notices)); err != nil {
		t.Fatalf("登录失败: %v", err)
	}

	if len(notices) != 5 {
		t.Fatalf("通知数量 = %d: %+v", len(notices), notices)
	}

	// 微信地址只能作为地址，不能伪装成图片字节
	if first := notices[0]; first.Kind != coreport.LoginQRCode ||
		first.QRCodeURL != "https://login.weixin.qq.com/x/abc" || first.QRCode != nil {
		t.Fatalf("二维码通知 = %+v", first)
	}

	statuses := []coreport.LoginScanStatus{coreport.ScanPending, coreport.ScanScanned, coreport.ScanConfirmed}
	for index, want := range statuses {
		if got := notices[index+1]; got.Kind != coreport.LoginScanState || got.ScanStatus != want {
			t.Fatalf("第 %d 个状态通知 = %+v", index, got)
		}
	}

	if last := notices[4]; last.Kind != coreport.LoginCompleted ||
		last.Account == nil || last.Account.Username != "wxid_me" {
		t.Fatalf("完成通知 = %+v", last)
	}
}

// TestRunConfirmedIsNotSuccess 验证只收到 confirmed 就断流时不算登录成功
func TestRunConfirmedIsNotSuccess(t *testing.T) {
	login := newLogin(t, streamHandler(t, onlineStatus,
		event("qrcode", "https://login.weixin.qq.com/x/abc"),
		event("status", "confirmed"),
	))

	var notices []coreport.LoginNotice
	err := login.Run(t.Context(), collect(&notices))

	requireError(t, err, coreport.ErrorTransport)
	for _, notice := range notices {
		if notice.Kind == coreport.LoginCompleted {
			t.Fatal("confirmed 不应产生完成通知")
		}
	}
}

// TestRunVerification 验证需要验证时保持连接，验证地址走独立字段，随后登录成功
func TestRunVerification(t *testing.T) {
	login := newLogin(t, streamHandler(t, onlineStatus,
		": keep\n\n",
		event("qrcode", "https://login.weixin.qq.com/x/abc"),
		event("status", "device_verify"),
		event("login", "need verify"),
		event("local_verify", "waiting"),
		event("verify_error", "自动验证未完成"),
		event("verify_url", "http://core/api/login/verify/tok?x=1"),
		event("future", "ignored"),
		event("status", "confirmed"),
		event("login", "success"),
	))

	var notices []coreport.LoginNotice
	if err := login.Run(t.Context(), collect(&notices)); err != nil {
		t.Fatalf("登录失败: %v", err)
	}

	want := []coreport.LoginNotice{
		{Kind: coreport.LoginQRCode, QRCodeURL: "https://login.weixin.qq.com/x/abc"},
		{Kind: coreport.LoginScanState, ScanStatus: coreport.ScanDeviceVerify},
		{Kind: coreport.LoginVerification},
		{Kind: coreport.LoginVerification, Message: "waiting"},
		{Kind: coreport.LoginVerification, Message: "自动验证未完成"},
		{Kind: coreport.LoginVerification, VerifyURL: "http://core/api/login/verify/tok?x=1"},
		{Kind: coreport.LoginScanState, ScanStatus: coreport.ScanConfirmed},
	}
	if len(notices) != len(want)+1 {
		t.Fatalf("通知数量 = %d: %+v", len(notices), notices)
	}
	for index, expected := range want {
		got := notices[index]
		if got.Kind != expected.Kind || got.QRCodeURL != expected.QRCodeURL || got.ScanStatus != expected.ScanStatus ||
			got.VerifyURL != expected.VerifyURL || got.Message != expected.Message || got.QRCode != nil {
			t.Fatalf("第 %d 个通知 = %+v，期望 %+v", index, got, expected)
		}
	}
	if notices[len(want)].Kind != coreport.LoginCompleted {
		t.Fatalf("最后通知 = %+v", notices[len(want)])
	}
}

// TestRunEndsRound 验证过期、取消和流内错误结束本轮并报告原因
func TestRunEndsRound(t *testing.T) {
	cases := []struct {
		name    string
		events  []string
		kind    coreport.ErrorKind
		message string
		last    coreport.LoginScanStatus
	}{
		{"二维码过期", []string{event("qrcode", "u"), event("status", "timeout")}, coreport.ErrorBusiness, "二维码已过期", coreport.ScanTimeout},
		{"扫码取消", []string{event("qrcode", "u"), event("status", "canceled")}, coreport.ErrorBusiness, "扫码已取消", coreport.ScanCanceled},
		{"首个事件即错误", []string{event("error", "只支持单账号，不能再登录了哦~")}, coreport.ErrorBusiness, "只支持单账号，不能再登录了哦~", ""},
		{"流程中错误", []string{event("qrcode", "u"), event("status", "confirmed"), event("error", "登录失败")}, coreport.ErrorBusiness, "登录失败", coreport.ScanConfirmed},
		{"同网络验证失败", []string{event("qrcode", "u"), event("local_verify_error", "验证被拒绝")}, coreport.ErrorBusiness, "验证被拒绝", ""},
		{"静默断流", []string{event("qrcode", "u")}, coreport.ErrorTransport, "Core 流已结束", ""},
		{"半帧断流", []string{event("qrcode", "u"), "event: login\ndata: success\n"}, coreport.ErrorTransport, "Core 流已结束", ""},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			login := newLogin(t, streamHandler(t, onlineStatus, tc.events...))

			var notices []coreport.LoginNotice
			err := login.Run(t.Context(), collect(&notices))

			typed := requireError(t, err, tc.kind)
			if typed.Message != tc.message {
				t.Fatalf("错误说明 = %q，期望 %q", typed.Message, tc.message)
			}

			var last coreport.LoginScanStatus
			for _, notice := range notices {
				if notice.Kind == coreport.LoginCompleted {
					t.Fatal("失败的流程不应产生完成通知")
				}
				if notice.Kind == coreport.LoginScanState {
					last = notice.ScanStatus
				}
			}
			if last != tc.last {
				t.Fatalf("最后扫码状态 = %q，期望 %q", last, tc.last)
			}
		})
	}
}

// TestRunRejectsNonStream 验证 HTTP 200 的 JSON 错误不会被当成登录流
func TestRunRejectsNonStream(t *testing.T) {
	login := newLogin(t, func(w http.ResponseWriter, _ *http.Request) {
		writeJSON(w, `{"code":-1,"message":"没登录呢~"}`)
	})

	called := false
	err := login.Run(t.Context(), func(context.Context, coreport.LoginNotice) error {
		called = true
		return nil
	})

	if typed := requireError(t, err, coreport.ErrorBusiness); typed.Message != "没登录呢~" || typed.HTTPStatus != http.StatusOK {
		t.Fatalf("错误 = %+v", typed)
	}
	if called {
		t.Fatal("JSON 错误不应产生通知")
	}
}

// TestRunUnauthorized 验证认证失败按状态码报告
func TestRunUnauthorized(t *testing.T) {
	login := newLogin(t, func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusUnauthorized)
	})

	err := login.Run(t.Context(), func(context.Context, coreport.LoginNotice) error { return nil })
	requireError(t, err, coreport.ErrorUnauthorized)
}

// TestRunSuccessRequiresAccount 验证登录成功后状态未确认账号时不报告完成
func TestRunSuccessRequiresAccount(t *testing.T) {
	cases := map[string]string{
		"仍未登录": `{"code":0,"data":{"user":{},"status":"未登录","login":"","refresh":""}}`,
		"没有账号": `{"code":0,"data":{"user":{},"status":"在线","login":"","refresh":""}}`,
		"状态失败": `{"code":-1,"message":"内部错误"}`,
	}

	for name, status := range cases {
		t.Run(name, func(t *testing.T) {
			login := newLogin(t, streamHandler(t, status, event("qrcode", "u"), event("login", "success")))

			var notices []coreport.LoginNotice
			if err := login.Run(t.Context(), collect(&notices)); err == nil {
				t.Fatal("未确认账号时不应返回成功")
			}
			if len(notices) != 1 || notices[0].Kind != coreport.LoginQRCode {
				t.Fatalf("通知 = %+v", notices)
			}
		})
	}
}

// TestRunLoggedInCompletes 验证认证中间态和离线也视为登录流程完成，在线由 app 继续确认
func TestRunLoggedInCompletes(t *testing.T) {
	for _, raw := range []string{"已登录", "离线"} {
		t.Run(raw, func(t *testing.T) {
			status := `{"code":0,"data":{"user":{"username":"wxid_me"},"status":"` + raw + `","login":"","refresh":""}}`
			login := newLogin(t, streamHandler(t, status, event("login", "success")))

			var notices []coreport.LoginNotice
			if err := login.Run(t.Context(), collect(&notices)); err != nil {
				t.Fatalf("登录失败: %v", err)
			}
			if len(notices) != 1 || notices[0].Kind != coreport.LoginCompleted {
				t.Fatalf("通知 = %+v", notices)
			}
		})
	}
}

// TestRunCancel 验证登录上下文取消后流程退出并关闭连接
func TestRunCancel(t *testing.T) {
	var closed atomic.Bool
	released := make(chan struct{})

	login := newLogin(t, func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/event-stream")
		_, _ = fmt.Fprint(w, event("qrcode", "u"))
		w.(http.Flusher).Flush()

		// 保持连接直到客户端断开
		<-r.Context().Done()
		closed.Store(true)
		close(released)
	})

	ctx, cancel := context.WithCancel(t.Context())
	err := login.Run(ctx, func(context.Context, coreport.LoginNotice) error {
		cancel()
		return nil
	})

	requireError(t, err, coreport.ErrorCanceled)

	select {
	case <-released:
	case <-time.After(5 * time.Second):
		t.Fatal("取消后连接没有关闭")
	}
	if !closed.Load() {
		t.Fatal("服务端未观察到断开")
	}
}

// TestRunSinkError 验证接收方失败会结束流程，上下文已取消时统一报告取消
func TestRunSinkError(t *testing.T) {
	failure := errors.New("展示二维码失败")
	login := newLogin(t, streamHandler(t, onlineStatus, event("qrcode", "u"), event("login", "success")))

	err := login.Run(t.Context(), func(context.Context, coreport.LoginNotice) error { return failure })
	if !errors.Is(err, failure) {
		t.Fatalf("错误 = %v，期望接收方错误", err)
	}

	// 接收方因上下文取消而返回时不暴露其内部错误
	ctx, cancel := context.WithCancel(t.Context())
	err = login.Run(ctx, func(ctx context.Context, _ coreport.LoginNotice) error {
		cancel()
		<-ctx.Done()
		return failure
	})
	requireError(t, err, coreport.ErrorCanceled)
}

// TestRunNilSink 验证空接收方被拒绝且不发起请求
func TestRunNilSink(t *testing.T) {
	login := newLogin(t, func(http.ResponseWriter, *http.Request) {
		t.Error("空接收方不应发起请求")
	})

	requireError(t, login.Run(t.Context(), nil), coreport.ErrorInvalidArgument)
}

// TestQRCodeNotice 验证只有真实图片的 data URL 才填充图片字节
func TestQRCodeNotice(t *testing.T) {
	png := []byte("\x89PNG\r\n\x1a\n\x00\x00\x00\rIHDR")
	dataURL := "data:image/png;base64," + base64.StdEncoding.EncodeToString(png)

	notice := qrcodeNotice(dataURL)
	if string(notice.QRCode) != string(png) || notice.QRCodeURL != "" {
		t.Fatalf("图片 data URL 通知 = %+v", notice)
	}

	// 不是图片或无法解码的内容一律只作为地址
	for _, data := range []string{
		"https://login.weixin.qq.com/x/abc",
		"data:image/png;base64," + base64.StdEncoding.EncodeToString([]byte("不是图片")),
		"data:image/png;base64,***",
		"data:text/plain;base64," + base64.StdEncoding.EncodeToString(png),
		base64.StdEncoding.EncodeToString(png),
	} {
		notice := qrcodeNotice(data)
		if notice.QRCode != nil || notice.QRCodeURL != data {
			t.Fatalf("%s 的通知 = %+v", strings.SplitN(data, ",", 2)[0], notice)
		}
	}
}

// TestLogout 验证登出的方法、路径和业务失败
func TestLogout(t *testing.T) {
	failed := false
	login := newLogin(t, func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodDelete || r.URL.Path != "/api/login" {
			t.Errorf("请求 = %s %s", r.Method, r.URL.Path)
		}
		if failed {
			writeJSON(w, `{"code":-1,"message":"还没登录呢~"}`)
			return
		}
		writeJSON(w, `{"code":0,"message":"成功","data":"ok"}`)
	})

	if err := login.Logout(t.Context()); err != nil {
		t.Fatalf("登出失败: %v", err)
	}

	failed = true
	if typed := requireError(t, login.Logout(t.Context()), coreport.ErrorBusiness); typed.Message != "还没登录呢~" {
		t.Fatalf("错误 = %+v", typed)
	}
}
