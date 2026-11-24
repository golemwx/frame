package login

import (
	"context"
	"encoding/base64"
	"errors"
	"strings"

	"github.com/golemwx/core/mmtls/long"
	"github.com/golemwx/core/mmtls/short"
	loginv3 "github.com/golemwx/core/proto/generate/login/v3"
	service "github.com/golemwx/core/service/login"
	"github.com/golemwx/core/session"
	"github.com/golemwx/core/transport"
	"github.com/golemwx/frame/internal/coreport"
)

const maxRedirects = 3 // 单轮认证允许的主机重定向上限

// projectState 只转换会话公开快照，不读取认证凭据
func projectState(source session.LoginState) coreport.LoginState {
	result := coreport.LoginState{Status: coreport.LoginUnknown, LoginAt: source.LoginAt, UpdatedAt: source.UpdatedAt}
	switch source.Status {
	case session.UnLoggedIn:
		result.Status = coreport.LoginUnLoggedIn
	case session.LoggedIn:
		result.Status = coreport.LoginLoggedIn
	case session.Offline:
		result.Status = coreport.LoginOffline
	case session.Online:
		result.Status = coreport.LoginOnline
	}
	if source.User.Username != "" {
		result.Account = &coreport.ContactData{Username: source.User.Username, Nickname: new(source.User.Nickname), Alias: new(source.User.Alias), BigAvatarURL: new(source.User.Avatar)}
	}
	return result
}

// qrNotice 将 Base64 或 data URL 解码为真正图片字节
func qrNotice(source *service.QRCodeResult) (coreport.LoginNotice, error) {
	result := coreport.LoginNotice{Kind: coreport.LoginQRCode, QRCodeURL: source.Url}
	if source.Data == "" {
		return result, nil
	}
	encoded := source.Data
	if strings.HasPrefix(encoded, "data:") {
		header, content, found := strings.Cut(encoded, ",")
		if !found || !strings.HasSuffix(header, ";base64") {
			return result, malformed("login.qrcode")
		}
		encoded = content
	}
	image, err := base64.StdEncoding.DecodeString(encoded)
	if err != nil {
		return result, &coreport.Error{Operation: "login.qrcode", Kind: coreport.ErrorMalformedResponse, Message: "二维码图片编码无效", Cause: err}
	}
	result.QRCode = image
	return result, nil
}

// authenticate 认证并按 Core 公共连接入口应用主机重定向
func authenticate(ctx context.Context, uuid string) error {
	return authenticateWith(ctx, uuid, service.Login, redirectHosts)
}

// authenticateWith 为单轮认证设置有限重定向，不重试其他业务失败
func authenticateWith(ctx context.Context, uuid string, login func(context.Context, string) (*loginv3.UnifyAuthResponse, error), redirect func(*loginv3.UnifyAuthResponse) error) error {
	for attempt := 0; attempt <= maxRedirects; attempt++ {
		if err := ctx.Err(); err != nil {
			return err
		}
		response, err := login(ctx, uuid)
		failure, responseError := errors.AsType[transport.ResponseError](err)
		if err != nil && (!responseError || failure.Code != -301) {
			return err
		}
		if response == nil || response.BaseResponse == nil || response.BaseResponse.Code == nil {
			return malformed("login.Login")
		}
		if response.BaseResponse.GetCode() != -301 {
			if err != nil {
				return err
			}
			if response.BaseResponse.GetCode() != 0 {
				return transport.ResponseError{Mod: "login.Login", Code: response.BaseResponse.GetCode(), Message: response.BaseResponse.GetMessage().GetValue()}
			}
			return nil
		}
		if attempt == maxRedirects {
			return &coreport.Error{Operation: "login.redirect", Kind: coreport.ErrorBusiness, Code: -301, Message: "认证主机重定向次数超限"}
		}
		if err := redirect(response); err != nil {
			return err
		}
	}
	return malformed("login.Login")
}

// redirectHosts 更新 Core 连接主机并检查短连接刷新结果
func redirectHosts(response *loginv3.UnifyAuthResponse) error {
	var longHost, shortHost string
	for _, host := range response.GetNetworkResult().GetHostList().GetList() {
		switch host.GetOrigin() {
		case "long.weixin.qq.com":
			if longHost == "" {
				longHost = host.GetRedirect()
			}
		case "short.weixin.qq.com":
			if shortHost == "" {
				shortHost = host.GetRedirect()
			}
		}
	}
	if longHost == "" && shortHost == "" {
		return malformed("login.redirect")
	}
	current := session.Get()
	if current == nil {
		return &coreport.Error{Operation: "login.redirect", Kind: coreport.ErrorNotReady, Message: "Core 会话尚未初始化"}
	}
	if err := session.Update(current, func(account *session.Session) {
		if longHost != "" {
			account.Connection.LongHost = longHost
		}
		if shortHost != "" {
			account.Connection.ShortHost = shortHost
		}
	}); err != nil {
		return err
	}
	if longHost != "" {
		long.SetHost(longHost)
	}
	if shortHost != "" {
		short.SetHost(shortHost)
		return short.Refresh()
	}
	return nil
}
