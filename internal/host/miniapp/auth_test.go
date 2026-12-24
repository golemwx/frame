package miniapp

import (
	"context"
	"testing"

	"github.com/golemwx/frame/internal/coreport"
	miniapptype "github.com/golemwx/sdk/types/miniapp"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

// TestAuthMappings 验证登录、运行时会话和授权方法的参数与结果映射
func TestAuthMappings(t *testing.T) {
	ctx := miniappTestContext(t.Context())

	t.Run("JSLogin", func(t *testing.T) {
		core := &miniappCore{jsLogin: func(ctx context.Context, appID string) (coreport.MiniappJSLoginResult, error) {
			requireMiniappContext(t, ctx)
			if appID != "app" {
				t.Fatalf("JSLogin appID = %q", appID)
			}
			return coreport.MiniappJSLoginResult{
				BaseResponse: miniappBase(0),
				JSAPIResult:  &coreport.MiniappResult{Code: 0},
				Code:         miniappString("login-code"),
				ScopeInfo: &coreport.MiniappScopeInfo{
					Scope:           miniappString("scope"),
					Description:     miniappString("描述"),
					AuthState:       miniappInt32(2),
					ExtendDesc:      miniappString("扩展描述"),
					AuthDescription: miniappString("授权描述"),
				},
				AppName:       miniappString("应用"),
				AppIcon:       miniappString("https://example.invalid/icon.png"),
				OpenID:        miniappString("openid"),
				SessionKey:    miniappString("session-key"),
				SessionTicket: miniappString("session-ticket"),
				Lifespan:      miniappInt32(-1),
				State:         miniappString("state"),
				Signature:     miniappString("signature"),
			}, nil
		}}
		result, err := newMiniappService(t, core, true).JSLogin(ctx, "app")
		if err != nil {
			t.Fatalf("JSLogin() error = %v", err)
		}
		if result.GetCode() != "login-code" || result.GetOpenID() != "openid" || result.GetSessionKey() != "session-key" ||
			result.GetSessionTicket() != "session-ticket" || result.GetLifespan() != -1 || result.GetState() != "state" ||
			result.GetSignature() != "signature" || result.GetAppName() != "应用" || result.GetAppIcon() != "https://example.invalid/icon.png" {
			t.Fatalf("JSLogin() = %+v", result)
		}
		if result.GetJsapiResult() == nil || result.GetScopeInfo() == nil || result.GetScopeInfo().GetAuthState() != 2 ||
			result.GetScopeInfo().GetExtendDesc() != "扩展描述" || result.GetScopeInfo().GetAuthDescription() != "授权描述" {
			t.Fatalf("JSLogin() 嵌套字段 = %+v", result)
		}
	})

	t.Run("QrcodeAuthLogin", func(t *testing.T) {
		core := &miniappCore{qrcodeAuthLogin: func(ctx context.Context, uuid string) (string, error) {
			requireMiniappContext(t, ctx)
			if uuid != "uuid" {
				t.Fatalf("QrcodeAuthLogin uuid = %q", uuid)
			}
			return "qrcode-code", nil
		}}
		result, err := newMiniappService(t, core, true).QrcodeAuthLogin(ctx, "uuid")
		if err != nil || result != "qrcode-code" {
			t.Fatalf("QrcodeAuthLogin() = (%q, %v)", result, err)
		}
	})

	t.Run("GetRuntimeSession", func(t *testing.T) {
		core := &miniappCore{runtimeSession: func(ctx context.Context, appID string) (coreport.MiniappGetRuntimeSessionResult, error) {
			requireMiniappContext(t, ctx)
			if appID != "app" {
				t.Fatalf("GetRuntimeSession appID = %q", appID)
			}
			return coreport.MiniappGetRuntimeSessionResult{
				BaseResponse: miniappBase(0), SessionID: miniappString("runtime-session"), Expire: miniappUint32(600),
			}, nil
		}}
		result, err := newMiniappService(t, core, true).GetRuntimeSession(ctx, "app")
		if err != nil || result.GetSessionID() != "runtime-session" || result.GetExpire() != 600 {
			t.Fatalf("GetRuntimeSession() = (%+v, %v)", result, err)
		}
	})

	t.Run("GetSessionQRCode", func(t *testing.T) {
		core := &miniappCore{sessionQRCode: func(ctx context.Context, params coreport.MiniappSessionQRCodeParams) (string, error) {
			requireMiniappContext(t, ctx)
			if params != (coreport.MiniappSessionQRCodeParams{
				AppID: "app", SessionID: "session", Timestamp: "timestamp", NonceStr: "nonce", Package: "package", PaySign: "sign",
			}) {
				t.Fatalf("GetSessionQRCode params = %+v", params)
			}
			return "https://example.invalid/qr", nil
		}}
		result, err := newMiniappService(t, core, true).GetSessionQRCode(ctx, &miniapptype.SessionQRCodeParams{
			AppID: "app", SessionID: "session", Timestamp: "timestamp", NonceStr: "nonce", Package: "package", PaySign: "sign",
		})
		if err != nil || result != "https://example.invalid/qr" {
			t.Fatalf("GetSessionQRCode() = (%q, %v)", result, err)
		}
	})

	t.Run("OauthSdkApp", func(t *testing.T) {
		core := &miniappCore{oauthSdkApp: func(ctx context.Context, params coreport.MiniappOauthSdkAppParams) (coreport.MiniappSDKOAuthAuthorizeConfirmResult, error) {
			requireMiniappContext(t, ctx)
			if params != (coreport.MiniappOauthSdkAppParams{AppID: "app", AvatarID: 0, State: "state", PackageName: "package"}) {
				t.Fatalf("OauthSdkApp params = %+v", params)
			}
			return coreport.MiniappSDKOAuthAuthorizeConfirmResult{
				BaseResponse:           miniappBase(0),
				RedirectURL:            miniappString("https://example.invalid/redirect"),
				Token:                  miniappString("token"),
				UserConfirmRedirectURL: miniappString("https://example.invalid/confirm"),
				UserConfirmWording:     miniappString("请确认"),
			}, nil
		}}
		result, err := newMiniappService(t, core, true).OauthSdkApp(ctx, &miniapptype.OauthSdkAppParams{
			AppID: "app", AvatarID: 0, State: "state", PackageName: "package",
		})
		if err != nil || result.GetRedirectURL() != "https://example.invalid/redirect" || result.GetToken() != "token" ||
			result.GetUserConfirmRedirectURL() != "https://example.invalid/confirm" || result.GetUserConfirmWording() != "请确认" {
			t.Fatalf("OauthSdkApp() = (%+v, %v)", result, err)
		}
	})

	t.Run("ThirdAppGrant", func(t *testing.T) {
		core := &miniappCore{thirdAppGrant: func(ctx context.Context, params coreport.MiniappThirdAppGrantParams) (string, error) {
			requireMiniappContext(t, ctx)
			if params != (coreport.MiniappThirdAppGrantParams{AppID: "app", URL: "https://example.invalid/auth"}) {
				t.Fatalf("ThirdAppGrant params = %+v", params)
			}
			return "grant-code", nil
		}}
		result, err := newMiniappService(t, core, true).ThirdAppGrant(ctx, &miniapptype.ThirdAppGrantParams{
			AppID: "app", URL: "https://example.invalid/auth",
		})
		if err != nil || result != "grant-code" {
			t.Fatalf("ThirdAppGrant() = (%q, %v)", result, err)
		}
	})
}

// TestAuthRejectsInvalidArguments 验证登录与授权参数在调用 Core 前检查
func TestAuthRejectsInvalidArguments(t *testing.T) {
	core := &miniappCore{}
	service := newMiniappService(t, core, true)
	ctx := t.Context()
	for _, test := range []struct {
		name string       // 用例名称
		call func() error // 业务调用
	}{
		{name: "JSLogin 空应用", call: func() error { _, err := service.JSLogin(ctx, " "); return err }},
		{name: "QrcodeAuthLogin 空标识", call: func() error { _, err := service.QrcodeAuthLogin(ctx, ""); return err }},
		{name: "GetRuntimeSession 空应用", call: func() error { _, err := service.GetRuntimeSession(ctx, ""); return err }},
		{name: "GetSessionQRCode 空参数", call: func() error { _, err := service.GetSessionQRCode(ctx, nil); return err }},
		{name: "GetSessionQRCode 空会话", call: func() error {
			_, err := service.GetSessionQRCode(ctx, &miniapptype.SessionQRCodeParams{AppID: "app"})
			return err
		}},
		{name: "OauthSdkApp 空参数", call: func() error { _, err := service.OauthSdkApp(ctx, nil); return err }},
		{name: "OauthSdkApp 空应用", call: func() error {
			_, err := service.OauthSdkApp(ctx, &miniapptype.OauthSdkAppParams{})
			return err
		}},
		{name: "OauthSdkApp 负头像", call: func() error {
			_, err := service.OauthSdkApp(ctx, &miniapptype.OauthSdkAppParams{AppID: "app", AvatarID: -1})
			return err
		}},
		{name: "ThirdAppGrant 空参数", call: func() error { _, err := service.ThirdAppGrant(ctx, nil); return err }},
		{name: "ThirdAppGrant 空应用", call: func() error {
			_, err := service.ThirdAppGrant(ctx, &miniapptype.ThirdAppGrantParams{URL: "https://example.invalid/auth"})
			return err
		}},
		{name: "ThirdAppGrant 空地址", call: func() error {
			_, err := service.ThirdAppGrant(ctx, &miniapptype.ThirdAppGrantParams{AppID: "app"})
			return err
		}},
	} {
		t.Run(test.name, func(t *testing.T) {
			if err := test.call(); status.Code(err) != codes.InvalidArgument {
				t.Fatalf("参数错误 = %v, want InvalidArgument", err)
			}
		})
	}
	if core.calls != 0 {
		t.Fatalf("无效参数调用了 Core %d 次", core.calls)
	}
}

// TestAuthRejectsMalformedResults 验证业务失败、缺失状态和空结果不会伪装为成功
func TestAuthRejectsMalformedResults(t *testing.T) {
	ctx := t.Context()
	for _, test := range []struct {
		name  string               // 用例名称
		setup func(*miniappCore)   // 配置 Core 响应
		call  func(*Service) error // 业务调用
		want  codes.Code           // 预期状态码
	}{
		{
			name: "JSLogin 基础状态缺失",
			setup: func(core *miniappCore) {
				core.jsLogin = func(context.Context, string) (coreport.MiniappJSLoginResult, error) {
					return coreport.MiniappJSLoginResult{}, nil
				}
			},
			call: func(service *Service) error { _, err := service.JSLogin(ctx, "app"); return err },
			want: codes.Internal,
		},
		{
			name: "JSLogin 基础业务失败",
			setup: func(core *miniappCore) {
				core.jsLogin = func(context.Context, string) (coreport.MiniappJSLoginResult, error) {
					return coreport.MiniappJSLoginResult{BaseResponse: miniappBase(5)}, nil
				}
			},
			call: func(service *Service) error { _, err := service.JSLogin(ctx, "app"); return err },
			want: codes.Unknown,
		},
		{
			name: "JSLogin 内层业务失败",
			setup: func(core *miniappCore) {
				core.jsLogin = func(context.Context, string) (coreport.MiniappJSLoginResult, error) {
					return coreport.MiniappJSLoginResult{
						BaseResponse: miniappBase(0), JSAPIResult: &coreport.MiniappResult{Code: 3, Error: "private"},
					}, nil
				}
			},
			call: func(service *Service) error { _, err := service.JSLogin(ctx, "app"); return err },
			want: codes.Unknown,
		},
		{
			name: "QrcodeAuthLogin 空结果",
			setup: func(core *miniappCore) {
				core.qrcodeAuthLogin = func(context.Context, string) (string, error) { return "", nil }
			},
			call: func(service *Service) error { _, err := service.QrcodeAuthLogin(ctx, "uuid"); return err },
			want: codes.Internal,
		},
		{
			name: "GetRuntimeSession 基础状态缺失",
			setup: func(core *miniappCore) {
				core.runtimeSession = func(context.Context, string) (coreport.MiniappGetRuntimeSessionResult, error) {
					return coreport.MiniappGetRuntimeSessionResult{}, nil
				}
			},
			call: func(service *Service) error { _, err := service.GetRuntimeSession(ctx, "app"); return err },
			want: codes.Internal,
		},
		{
			name: "GetSessionQRCode 空结果",
			setup: func(core *miniappCore) {
				core.sessionQRCode = func(context.Context, coreport.MiniappSessionQRCodeParams) (string, error) { return "", nil }
			},
			call: func(service *Service) error {
				_, err := service.GetSessionQRCode(ctx, &miniapptype.SessionQRCodeParams{
					AppID: "app", SessionID: "session", Timestamp: "timestamp", NonceStr: "nonce", Package: "package", PaySign: "sign",
				})
				return err
			},
			want: codes.Internal,
		},
		{
			name: "OauthSdkApp 基础状态缺失",
			setup: func(core *miniappCore) {
				core.oauthSdkApp = func(context.Context, coreport.MiniappOauthSdkAppParams) (coreport.MiniappSDKOAuthAuthorizeConfirmResult, error) {
					return coreport.MiniappSDKOAuthAuthorizeConfirmResult{}, nil
				}
			},
			call: func(service *Service) error {
				_, err := service.OauthSdkApp(ctx, &miniapptype.OauthSdkAppParams{AppID: "app"})
				return err
			},
			want: codes.Internal,
		},
		{
			name: "ThirdAppGrant 空结果",
			setup: func(core *miniappCore) {
				core.thirdAppGrant = func(context.Context, coreport.MiniappThirdAppGrantParams) (string, error) { return "", nil }
			},
			call: func(service *Service) error {
				_, err := service.ThirdAppGrant(ctx, &miniapptype.ThirdAppGrantParams{AppID: "app", URL: "https://example.invalid/auth"})
				return err
			},
			want: codes.Internal,
		},
	} {
		t.Run(test.name, func(t *testing.T) {
			core := &miniappCore{}
			test.setup(core)
			service := newMiniappService(t, core, true)
			if err := test.call(service); status.Code(err) != test.want {
				t.Fatalf("错误 = %v, want %s", err, test.want)
			}
		})
	}
}
