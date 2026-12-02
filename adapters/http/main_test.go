package main

import (
	"context"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"testing"
	"time"

	sdkframe "github.com/golemwx/sdk/frame"
)

// TestRunAcquiresFrameInstanceLock 验证入口在读取配置前取得 Frame 单例锁
func TestRunAcquiresFrameInstanceLock(t *testing.T) {
	lock, err := sdkframe.AcquireInstanceLock()
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = lock.Close() }()

	err = run(t.Context(), nil)
	if err == nil || !strings.Contains(err.Error(), "获取 Frame 单例锁") {
		t.Fatalf("已有 Frame 实例时入口应在读取配置前退出: %v", err)
	}
}

// TestRunConnectsApplication 验证默认 HTTP 入口读取通讯录、订阅 SSE 并可取消退出
func TestRunConnectsApplication(t *testing.T) {
	t.Chdir(t.TempDir())
	if err := os.WriteFile("http.bak", []byte("[core.http]\ntoken = 'test-token'\n[logging]\noutput = 'console'\n"), 0o600); err != nil {
		t.Fatal(err)
	}

	requests := make(chan string, 4)
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet || r.Header.Get("Authorization") != "Bearer test-token" {
			t.Errorf("Core 请求的方法或鉴权错误: %s %s", r.Method, r.URL.Path)
			w.WriteHeader(http.StatusUnauthorized)
			return
		}
		switch r.URL.Path {
		case "/api/login/status":
			_, _ = io.WriteString(w, `{"code":0,"data":{"status":"在线","user":{"username":"self"}}}`)
			return
		case "/api/contact":
			_, _ = io.WriteString(w, `{"code":0,"data":[]}`)
		case "/api/message/sync":
			w.Header().Set("Content-Type", "text/event-stream")
			_, _ = io.WriteString(w, "event: connected\ndata: ok\n\n")
			if err := http.NewResponseController(w).Flush(); err != nil {
				t.Errorf("发送 SSE 握手失败: %v", err)
				return
			}
		default:
			t.Errorf("收到未期望的 Core 请求: %s", r.URL.Path)
			w.WriteHeader(http.StatusNotFound)
			return
		}
		select {
		case requests <- r.URL.Path:
		default:
		}
		if r.URL.Path == "/api/message/sync" {
			<-r.Context().Done()
		}
	}))
	defer server.Close()

	ctx, cancel := context.WithTimeout(t.Context(), 5*time.Second)
	defer cancel()
	done := make(chan error, 1)
	go func() {
		done <- run(ctx, []string{"-config", "http.bak", "-core-url", server.URL})
	}()

	pending := map[string]bool{"/api/contact": true, "/api/message/sync": true}
	for len(pending) != 0 {
		select {
		case path := <-requests:
			delete(pending, path)
		case err := <-done:
			t.Fatalf("完成 Core 接线前提前退出: %v", err)
		case <-ctx.Done():
			t.Fatalf("未收到 Core 请求: %v", pending)
		}
	}
	cancel()
	select {
	case err := <-done:
		if err != nil {
			t.Fatalf("正常停止 HTTP 应用失败: %v", err)
		}
	case <-time.After(5 * time.Second):
		t.Fatal("取消后 HTTP 应用未退出")
	}
}

// TestRunStartsLoginWhenUnloggedIn 验证默认 HTTP 入口在未登录时打开扫码 SSE 而不订阅消息
func TestRunStartsLoginWhenUnloggedIn(t *testing.T) {
	t.Chdir(t.TempDir())
	if err := os.WriteFile("http.bak", []byte("[core.http]\ntoken = 'test-token'\n[logging]\noutput = 'console'\n"), 0o600); err != nil {
		t.Fatal(err)
	}

	loginStarted := make(chan struct{}, 1)
	loginClosed := make(chan struct{}, 1)
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet || r.Header.Get("Authorization") != "Bearer test-token" {
			t.Errorf("Core 请求的方法或鉴权错误: %s %s", r.Method, r.URL.Path)
			w.WriteHeader(http.StatusUnauthorized)
			return
		}
		switch r.URL.Path {
		case "/api/login/status":
			_, _ = io.WriteString(w, `{"code":0,"data":{"status":"未登录"}}`)
		case "/api/login":
			w.Header().Set("Content-Type", "text/event-stream")
			_, _ = io.WriteString(w, "event: qrcode\ndata: https://example.invalid/qr\n\n")
			if err := http.NewResponseController(w).Flush(); err != nil {
				t.Errorf("发送测试二维码失败: %v", err)
				return
			}
			select {
			case loginStarted <- struct{}{}:
			default:
			}
			<-r.Context().Done()
			select {
			case loginClosed <- struct{}{}:
			default:
			}
		default:
			t.Errorf("未登录时不应请求 %s", r.URL.Path)
			w.WriteHeader(http.StatusNotFound)
		}
	}))
	defer server.Close()
	defer server.CloseClientConnections()

	ctx, cancel := context.WithTimeout(t.Context(), 5*time.Second)
	defer cancel()
	done := make(chan error, 1)
	go func() { done <- run(ctx, []string{"-config", "http.bak", "-core-url", server.URL}) }()
	select {
	case <-loginStarted:
	case err := <-done:
		t.Fatalf("扫码前 HTTP 应用退出: %v", err)
	case <-ctx.Done():
		t.Fatal("未登录时没有发起扫码请求")
	}

	cancel()
	select {
	case err := <-done:
		if err != nil {
			t.Fatalf("停止扫码失败: %v", err)
		}
	case <-time.After(5 * time.Second):
		t.Fatal("取消扫码后 HTTP 应用未退出")
	}
	select {
	case <-loginClosed:
	case <-time.After(5 * time.Second):
		t.Fatal("取消后 Core 的登录 SSE 未断开")
	}
}
