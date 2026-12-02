package login

import (
	"context"
	"encoding/base64"
	"errors"
	"testing"
	"time"

	basev3 "github.com/golemwx/core/proto/generate/base/v3"
	loginv3 "github.com/golemwx/core/proto/generate/login/v3"
	service "github.com/golemwx/core/service/login"
	"github.com/golemwx/core/session"
	"github.com/golemwx/core/transport"
	"github.com/golemwx/frame/internal/coreport"
)

// TestLoginStateAndQRCode 验证登录中间态、二维码原始字节和错误编码
func TestLoginStateAndQRCode(t *testing.T) {
	state := projectState(session.LoginState{Status: session.LoggedIn, User: session.UserInfo{Username: "user"}})
	if state.Status != coreport.LoginLoggedIn || state.Status == coreport.LoginOnline || state.Account == nil {
		t.Fatalf("账号状态映射错误: %+v", state)
	}
	dataURL := "data:image/png;base64," + base64.StdEncoding.EncodeToString([]byte{0, 255, 1})
	notice, err := qrNotice(&service.QRCodeResult{Data: dataURL, Url: "weixin://qr/example"})
	if err != nil || string(notice.QRCode) != string([]byte{0, 255, 1}) || notice.QRCodeURL != "weixin://qr/example" {
		t.Fatalf("二维码转换错误: %+v %v", notice, err)
	}
	_, err = qrNotice(&service.QRCodeResult{Data: "data:image/png;base64,%%%"})
	if _, ok := errors.AsType[*coreport.Error](err); !ok {
		t.Fatalf("无效图片编码未拒绝: %v", err)
	}
}

// TestAuthenticateRedirects 验证 -301 只触发有上限的 Core 连接重定向
func TestAuthenticateRedirects(t *testing.T) {
	count := 0
	err := authenticateWith(context.Background(), "uuid", func(context.Context, string) (*loginv3.UnifyAuthResponse, error) {
		count++
		code := int32(-301)
		if count == 3 {
			code = 0
		}
		return &loginv3.UnifyAuthResponse{BaseResponse: &basev3.BaseResponse{Code: &code}}, nil
	}, func(*loginv3.UnifyAuthResponse) error { return nil })
	if err != nil || count != 3 {
		t.Fatalf("重定向重试错误: count=%d err=%v", count, err)
	}
	count = 0
	err = authenticateWith(context.Background(), "uuid", func(context.Context, string) (*loginv3.UnifyAuthResponse, error) {
		count++
		code := int32(-301)
		return &loginv3.UnifyAuthResponse{BaseResponse: &basev3.BaseResponse{Code: &code}}, nil
	}, func(*loginv3.UnifyAuthResponse) error { return nil })
	if count != maxRedirects+1 {
		t.Fatalf("重定向限制错误: %d", count)
	}
	if _, ok := errors.AsType[*coreport.Error](err); !ok {
		t.Fatalf("重定向溢出未分类: %v", err)
	}
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	if err := authenticateWith(ctx, "uuid", nil, nil); !errors.Is(err, context.Canceled) {
		t.Fatalf("取消原因丢失: %v", err)
	}
}

// TestConfirmedLoginFailureDoesNotReportCompletion 验证许可失败不能伪报登录成功
func TestConfirmedLoginFailureDoesNotReportCompletion(t *testing.T) {
	state := session.LoginState{Status: session.UnLoggedIn}
	authenticated := false
	adapter := New()
	adapter.interval = time.Millisecond
	adapter.backend = backend{
		state: func() session.LoginState { return state },
		getQR: func(context.Context) (*service.QRCodeResult, error) {
			return &service.QRCodeResult{UUID: "uuid", ExpiredTime: 30}, nil
		},
		checkQR: func(context.Context, string) (*service.CheckResult, error) {
			return &service.CheckResult{UUID: "uuid", Status: service.StatusConfirmed, Username: "unauthorized"}, nil
		},
		login:     func(context.Context, string) error { authenticated = true; return nil },
		authorize: func(context.Context, string) error { return errors.New("许可拒绝") },
		logout:    func(context.Context) error { return nil },
	}
	var completed bool
	err := adapter.Run(context.Background(), func(_ context.Context, notice coreport.LoginNotice) error {
		completed = completed || notice.Kind == coreport.LoginCompleted
		return nil
	})
	if err == nil || authenticated || completed {
		t.Fatalf("许可失败伪报登录完成: err=%v authenticated=%t completed=%t", err, authenticated, completed)
	}
}

// TestCoreLoginBusinessError 验证包装后的 Core 认证业务错误保留 -301
func TestCoreLoginBusinessError(t *testing.T) {
	count := 0
	err := authenticateWith(context.Background(), "uuid", func(context.Context, string) (*loginv3.UnifyAuthResponse, error) {
		count++
		if count == 1 {
			code := int32(-301)
			return &loginv3.UnifyAuthResponse{BaseResponse: &basev3.BaseResponse{Code: &code}}, transport.ResponseError{Code: -301, Message: "redirect"}
		}
		code := int32(0)
		return &loginv3.UnifyAuthResponse{BaseResponse: &basev3.BaseResponse{Code: &code}}, nil
	}, func(*loginv3.UnifyAuthResponse) error { return nil })
	if err != nil || count != 2 {
		t.Fatalf("认证重定向分支错误: %d %v", count, err)
	}
}
