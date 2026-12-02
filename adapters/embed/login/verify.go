package login

import (
	"context"
	"crypto/rand"
	"errors"
	"net"
	"net/http"
	"strings"
	"sync"
	"time"

	"github.com/golemwx/core/service/verify/slider"
)

const (
	automaticVerifyTimeout    = 30 * time.Second // 自动设备验证尝试预算
	verificationHeaderTimeout = 5 * time.Second  // 本地验证页读取请求头的预算
	maxVerificationBody       = 1 << 20          // 人工验证单次请求体的最大字节数
)

// startVerification 共用 Core 验证会话，自动失败后提供本地人工页面
func startVerification(ctx context.Context, address string) (func() error, string, error) {
	verification, err := slider.NewVerification(ctx, address)
	if err != nil {
		return nil, "", err
	}
	automaticCtx, cancel := context.WithTimeout(ctx, automaticVerifyTimeout)
	err = verification.TryAutomatic(automaticCtx)
	cancel()
	if err == nil {
		return nil, "", nil
	}
	if err := ctx.Err(); err != nil {
		return nil, "", err
	}
	return serveVerification(ctx, verification)
}

// serveVerification 仅在本机监听，关闭时撤销页面并等待服务退出
func serveVerification(ctx context.Context, verification *slider.Verification) (func() error, string, error) {
	listener, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		return nil, "", err
	}
	runCtx, cancel := context.WithCancel(ctx)
	prefix := "/verify/" + rand.Text()
	handler := http.HandlerFunc(func(writer http.ResponseWriter, request *http.Request) {
		writer.Header().Set("Cache-Control", "no-store")
		writer.Header().Set("Referrer-Policy", "no-referrer")
		if request.URL.Path == prefix || request.URL.Path == prefix+"/" {
			if request.Method != http.MethodGet {
				writer.WriteHeader(http.StatusMethodNotAllowed)
				return
			}
			page, err := verification.Page(request.Context(), prefix)
			if err != nil {
				http.Error(writer, "加载验证页面失败", http.StatusBadGateway)
				return
			}
			writer.Header().Set("Content-Type", "text/html; charset=utf-8")
			_, _ = writer.Write(page)
			return
		}
		if !strings.HasPrefix(request.URL.Path, prefix+"/") {
			http.NotFound(writer, request)
			return
		}
		request.Body = http.MaxBytesReader(writer, request.Body, maxVerificationBody)
		response, err := verification.Forward(request.Context(), strings.TrimPrefix(request.URL.Path, prefix), request.URL.RawQuery, request.Method, request.Header.Get("Content-Type"), request.Body)
		if err != nil {
			http.Error(writer, "验证请求失败", http.StatusBadGateway)
			return
		}
		data, contentType, err := slider.ReadManualResponse(response)
		if err != nil {
			http.Error(writer, "读取验证结果失败", http.StatusBadGateway)
			return
		}
		writer.Header().Set("Content-Type", contentType)
		writer.WriteHeader(response.StatusCode)
		_, _ = writer.Write(data)
	})
	server := &http.Server{Handler: handler, ReadHeaderTimeout: verificationHeaderTimeout, BaseContext: func(net.Listener) context.Context { return runCtx }}
	done := make(chan error, 1)
	go func() { done <- server.Serve(listener) }()
	stopOnCancel := context.AfterFunc(runCtx, func() { _ = server.Close() })
	var once sync.Once
	var stopError error
	stop := func() error {
		once.Do(func() {
			cancel()
			stopOnCancel()
			closeError := server.Close()
			serveError := <-done
			if errors.Is(serveError, http.ErrServerClosed) {
				serveError = nil
			}
			stopError = errors.Join(closeError, serveError)
		})
		return stopError
	}
	return stop, "http://" + listener.Addr().String() + prefix + "?" + verification.PageQuery(), nil
}
