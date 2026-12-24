package official

import (
	"context"
	"errors"
	"fmt"
	"reflect"
	"strings"
	"testing"
	"time"

	"github.com/golemwx/frame/internal/coreport"
	contacttype "github.com/golemwx/sdk/types/contact"
	officialtype "github.com/golemwx/sdk/types/official"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

// TestNewRejectsNilAndTypedNil 验证构造时拒绝空依赖、typed-nil 及缺失字段
func TestNewRejectsNilAndTypedNil(t *testing.T) {
	core := &officialCore{}
	state := &officialState{ready: true}
	if _, err := New(Dependencies{}); status.Code(err) != codes.InvalidArgument {
		t.Fatalf("New(empty) error = %v, want InvalidArgument", err)
	}
	if _, err := New(Dependencies{Core: core}); status.Code(err) != codes.InvalidArgument {
		t.Fatalf("New(missing state) error = %v, want InvalidArgument", err)
	}
	if _, err := New(Dependencies{State: state}); status.Code(err) != codes.InvalidArgument {
		t.Fatalf("New(missing core) error = %v, want InvalidArgument", err)
	}
	var nilCore *officialCore
	if _, err := New(Dependencies{Core: nilCore, State: state}); status.Code(err) != codes.InvalidArgument {
		t.Fatalf("New(typed-nil core) error = %v, want InvalidArgument", err)
	}
	var nilState *officialState
	if _, err := New(Dependencies{Core: core, State: nilState}); status.Code(err) != codes.InvalidArgument {
		t.Fatalf("New(typed-nil state) error = %v, want InvalidArgument", err)
	}
	if _, err := New(Dependencies{Core: core, State: state}); err != nil {
		t.Fatalf("New(valid) error = %v", err)
	}
}

// TestReadinessAndContext 验证未就绪、空上下文、取消和期限均不调用 Core
func TestReadinessAndContext(t *testing.T) {
	core := &officialCore{}
	state := &officialState{ready: false}
	service, err := New(Dependencies{Core: core, State: state})
	if err != nil {
		t.Fatal(err)
	}
	calls := officialTestCalls(service)

	for _, test := range calls {
		if err := test.call(t.Context()); status.Code(err) != codes.FailedPrecondition {
			t.Fatalf("%s(unready) error = %v, want FailedPrecondition", test.name, err)
		}
	}
	if core.calls != 0 {
		t.Fatalf("未就绪时调用了 Core %d 次", core.calls)
	}

	state.ready = true
	if _, err := service.Follow(nil, "gh_official"); status.Code(err) != codes.InvalidArgument {
		t.Fatalf("Follow(nil ctx) error = %v, want InvalidArgument", err)
	}
	canceled, cancel := context.WithCancel(t.Context())
	cancel()
	for _, test := range calls {
		if err := test.call(canceled); status.Code(err) != codes.Canceled {
			t.Fatalf("%s(canceled) error = %v, want Canceled", test.name, err)
		}
	}
	deadline, stopDeadline := context.WithDeadline(t.Context(), time.Now().Add(-time.Second))
	defer stopDeadline()
	for _, test := range calls {
		if err := test.call(deadline); status.Code(err) != codes.DeadlineExceeded {
			t.Fatalf("%s(deadline) error = %v, want DeadlineExceeded", test.name, err)
		}
	}
	if core.calls != 0 {
		t.Fatalf("上下文不可用时调用了 Core %d 次", core.calls)
	}
}

// TestOfficialMappings 验证七项 SDK 能力的参数、上下文与结果字段映射
func TestOfficialMappings(t *testing.T) {
	type contextKey struct{}
	ctx := context.WithValue(t.Context(), contextKey{}, "probe")
	assertContext := func(got context.Context) {
		t.Helper()
		if got == nil || got.Value(contextKey{}) != "probe" {
			t.Fatal("Core 调用未透传调用上下文")
		}
	}

	quitSourceCodes := []int32{0}
	verifyInfoSource := []string{"info-1", "info-2"}
	domainPathSource := []string{"path-1"}
	scopeSource := [][]byte{{0, 255}, {}, nil}
	core := &officialCore{
		follow: func(gotCtx context.Context, username string) (coreport.OfficialVerifyUserResult, error) {
			assertContext(gotCtx)
			if username != "gh_official" {
				t.Fatalf("Follow username = %q", username)
			}
			return coreport.OfficialVerifyUserResult{
				BaseResponse: officialBase(0),
				Username:     officialPointer("gh_official"),
			}, nil
		},
		quit: func(gotCtx context.Context, username string) (coreport.OfficialOperateResult, error) {
			assertContext(gotCtx)
			if username != "gh_official" {
				t.Fatalf("Quit username = %q", username)
			}
			return coreport.OfficialOperateResult{
				Code: officialPointer(int32(0)),
				Result: &coreport.OperateDetails{
					Count: officialPointer(uint32(1)),
					Codes: quitSourceCodes,
					Messages: []*coreport.OperateErrorMessage{{
						Title: nil, Content: officialPointer("已取消关注"),
					}},
				},
			}, nil
		},
		mpGetA8Key: func(gotCtx context.Context, url string) (coreport.OfficialGetA8KeyResult, error) {
			assertContext(gotCtx)
			if url != "https://mp.weixin.qq.com/s/article" {
				t.Fatalf("MpGetA8Key url = %q", url)
			}
			return coreport.OfficialGetA8KeyResult{
				BaseResponse:   officialBase(0),
				FullURL:        officialPointer("https://mp.weixin.qq.com/s/full"),
				A8Key:          officialPointer("a8-key"),
				ActionCode:     officialPointer("action"),
				Title:          officialPointer("标题"),
				Content:        officialPointer("正文"),
				GeneralControl: &coreport.UInt32Value{Value: 7},
				JSAPIPermission: &coreport.OfficialJSAPIPermission{
					Value1: officialPointer(uint32(1)),
					Value2: officialPointer(uint32(2)),
					Value3: officialPointer(uint32(3)),
					Value4: officialPointer(uint32(4)),
				},
				UserName:        officialPointer("gh_official"),
				ShareURL:        officialPointer("https://mp.weixin.qq.com/s/share"),
				ScopeCount:      officialPointer(uint32(1)),
				ScopeList:       []*coreport.OfficialScopeInfo{officialTestScope()},
				AntispamTicket:  officialPointer("ticket"),
				SSID:            officialPointer("ssid"),
				MID:             officialPointer("mid"),
				DeepLink:        &coreport.UInt64Value{Value: 9},
				HTTPHeaderCount: officialPointer(uint32(1)),
				HTTPHeaderList: []*coreport.OfficialHTTPHeader{{
					Key: officialPointer("X-Key"), Value: officialPointer("value"),
				}},
				Wording:     officialPointer("文案"),
				Avatar:      officialPointer("https://avatar.invalid"),
				MenuWording: officialPointer("菜单"),
			}, nil
		},
		jsapiPreVerify: func(
			gotCtx context.Context,
			params coreport.OfficialJSAPIPreVerifyParams,
		) (coreport.OfficialJSAPIPreVerifyResult, error) {
			assertContext(gotCtx)
			expected := coreport.OfficialJSAPIPreVerifyParams{
				URL: "https://example.invalid/page", AppID: "app-id",
				JSAPIList: []string{"chooseImage", "scanQRCode"}, Timestamp: "1700000000",
				NonceString: "nonce", Signature: "signature", SignatureMethod: "sha1",
				Scene: ^uint32(0), SourceAppID: "source-app",
				TagNameList: [][]byte{{0, 255}, {}, nil},
			}
			if !reflect.DeepEqual(params, expected) {
				t.Fatalf("JSAPIPreVerify params = %+v, want %+v", params, expected)
			}
			return coreport.OfficialJSAPIPreVerifyResult{
				BaseResponse: officialBase(0),
				JSAPIResult: &coreport.OfficialJSAPIResult{
					Code: officialPointer(int32(0)), Error: officialPointer(""), Json: officialPointer("{}"),
				},
				VerifyInfoList: verifyInfoSource,
				DomainPathList: domainPathSource,
				AppAvatarURL:   officialPointer("https://app-avatar.invalid"),
				AppNickname:    officialPointer("应用昵称"),
			}, nil
		},
		oauthAuthorize: func(
			gotCtx context.Context,
			params coreport.OfficialOAuthParams,
		) (coreport.OfficialOauthAuthorizeResult, error) {
			assertContext(gotCtx)
			expected := coreport.OfficialOAuthParams{
				URL: "https://example.invalid/callback", AppID: "app-id",
				Scope: "snsapi_userinfo", State: "state-value", BizUsername: "gh_official",
			}
			if params != expected {
				t.Fatalf("OauthAuthorize params = %+v, want %+v", params, expected)
			}
			return coreport.OfficialOauthAuthorizeResult{
				BaseResponse:            officialBase(0),
				ScopeList:               scopeSource,
				AppName:                 officialPointer(""),
				AppIconURL:              officialPointer("https://icon.invalid"),
				RedirectURL:             officialPointer("https://redirect.invalid"),
				IsRecentHasAuth:         officialPointer(true),
				IsSilentAuth:            officialPointer(false),
				IsCallServerWhenConfirm: nil,
			}, nil
		},
		readArticle: func(gotCtx context.Context, url string) (coreport.OfficialArticleResult, error) {
			assertContext(gotCtx)
			if url != "https://mp.weixin.qq.com/s/read" {
				t.Fatalf("ReadArticle url = %q", url)
			}
			return coreport.OfficialArticleResult{ResponseBody: `{"ret":0}`}, nil
		},
		likeArticle: func(gotCtx context.Context, url string) (coreport.OfficialArticleResult, error) {
			assertContext(gotCtx)
			if url != "https://mp.weixin.qq.com/s/like" {
				t.Fatalf("LikeArticle url = %q", url)
			}
			return coreport.OfficialArticleResult{ResponseBody: ""}, nil
		},
	}
	service := officialTestService(t, core)

	followed, err := service.Follow(ctx, "gh_official")
	if err != nil || followed.GetUsername() != "gh_official" {
		t.Fatalf("Follow() = (%v, %v)", followed, err)
	}
	quit, err := service.Quit(ctx, "gh_official")
	if err != nil || quit.GetCode() != 0 || quit.GetCount() != 1 || !reflect.DeepEqual(quit.GetCodes(), []int32{0}) {
		t.Fatalf("Quit() = (%v, %v)", quit, err)
	}
	if len(quit.GetMessages()) != 1 || quit.GetMessages()[0].GetTitle() != "" || quit.GetMessages()[0].GetContent() != "已取消关注" {
		t.Fatalf("Quit messages = %+v", quit.GetMessages())
	}
	quit.Codes[0] = 8
	if quitSourceCodes[0] != 0 {
		t.Fatal("Quit 返回码与 Core 响应共享底层切片")
	}

	a8Key, err := service.MpGetA8Key(ctx, "https://mp.weixin.qq.com/s/article")
	if err != nil {
		t.Fatal(err)
	}
	if a8Key.GetFullURL() != "https://mp.weixin.qq.com/s/full" ||
		a8Key.GetA8Key() != "a8-key" ||
		a8Key.GetActionCode() != "action" ||
		a8Key.GetTitle() != "标题" ||
		a8Key.GetContent() != "正文" ||
		a8Key.GetUsername() != "gh_official" ||
		a8Key.GetShareURL() != "https://mp.weixin.qq.com/s/share" ||
		a8Key.GetAntispamTicket() != "ticket" ||
		a8Key.GetSsid() != "ssid" ||
		a8Key.GetMid() != "mid" ||
		a8Key.GetWording() != "文案" ||
		a8Key.GetAvatar() != "https://avatar.invalid" ||
		a8Key.GetMenuWording() != "菜单" {
		t.Fatalf("A8Key 标量字段映射错误: %+v", a8Key)
	}
	permission := a8Key.GetJsapiPermission()
	if permission == nil || permission.GetValue1() != 1 || permission.GetValue2() != 2 ||
		permission.GetValue3() != 3 || permission.GetValue4() != 4 {
		t.Fatalf("A8Key JSAPI 权限映射错误: %+v", permission)
	}
	if len(a8Key.GetScopes()) != 1 {
		t.Fatalf("A8Key scopes = %+v", a8Key.GetScopes())
	}
	scope := a8Key.GetScopes()[0]
	if scope.GetScope() != "snsapi_base" || scope.GetStatus() != 1 ||
		scope.GetDescription() != "基础授权" || !reflect.DeepEqual(scope.GetApis(), []string{"api-1", "api-2"}) {
		t.Fatalf("A8Key scope 映射错误: %+v", scope)
	}
	if len(a8Key.GetHTTPHeaders()) != 1 ||
		a8Key.GetHTTPHeaders()[0].GetKey() != "X-Key" ||
		a8Key.GetHTTPHeaders()[0].GetValue() != "value" {
		t.Fatalf("A8Key HTTP headers = %+v", a8Key.GetHTTPHeaders())
	}

	jsapi, err := service.JSAPIPreVerify(ctx, &officialtype.JSAPIPreVerifyParams{
		URL: "https://example.invalid/page", AppID: "app-id",
		JsapiList: []string{"chooseImage", "scanQRCode"}, Timestamp: "1700000000",
		NonceString: "nonce", Signature: "signature", SignatureMethod: "sha1",
		Scene: ^uint32(0), SourceAppID: "source-app",
		TagNames: [][]byte{{0, 255}, {}, nil},
	})
	if err != nil {
		t.Fatal(err)
	}
	if jsapi.GetJsapiResult() == nil || jsapi.GetJsapiResult().GetCode() != 0 ||
		jsapi.GetJsapiResult().GetError() != "" || jsapi.GetJsapiResult().GetJSON() != "{}" ||
		!reflect.DeepEqual(jsapi.GetVerifyInfoList(), verifyInfoSource) ||
		!reflect.DeepEqual(jsapi.GetDomainPathList(), domainPathSource) ||
		jsapi.GetAppAvatarURL() != "https://app-avatar.invalid" ||
		jsapi.GetAppNickname() != "应用昵称" {
		t.Fatalf("JSAPIPreVerify() = %+v", jsapi)
	}
	jsapi.VerifyInfoList[0] = "mutated"
	if verifyInfoSource[0] != "info-1" {
		t.Fatal("JSAPI 字符串列表与 Core 响应共享底层数组")
	}

	oauth, err := service.OauthAuthorize(ctx, &officialtype.OAuthParams{
		URL: "https://example.invalid/callback", AppID: "app-id",
		Scope: "snsapi_userinfo", State: "state-value", BizUsername: "gh_official",
	})
	if err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(oauth.GetScopeList(), [][]byte{{0, 255}, {}, nil}) ||
		oauth.GetAppName() != "" ||
		oauth.GetAppIconURL() != "https://icon.invalid" ||
		oauth.GetRedirectURL() != "https://redirect.invalid" ||
		!oauth.GetIsRecentHasAuth() ||
		oauth.GetIsSilentAuth() ||
		oauth.GetIsCallServerWhenConfirm() {
		t.Fatalf("OauthAuthorize() = %+v", oauth)
	}
	oauth.ScopeList[0][0] = 9
	if scopeSource[0][0] != 0 {
		t.Fatal("OAuth scope 字节与 Core 响应共享底层数组")
	}

	article, err := service.ReadArticle(ctx, "https://mp.weixin.qq.com/s/read")
	if err != nil || article.GetResponseBody() != `{"ret":0}` {
		t.Fatalf("ReadArticle() = (%v, %v)", article, err)
	}
	liked, err := service.LikeArticle(ctx, "https://mp.weixin.qq.com/s/like")
	if err != nil || liked.GetResponseBody() != "" {
		t.Fatalf("LikeArticle() = (%v, %v)", liked, err)
	}
}

// TestOfficialRejectsInvalidAndMalformedResults 验证空参数、缺失状态与无效结果不会伪装成功
func TestOfficialRejectsInvalidAndMalformedResults(t *testing.T) {
	core := &officialCore{}
	service := officialTestService(t, core)

	if _, err := service.JSAPIPreVerify(t.Context(), nil); status.Code(err) != codes.InvalidArgument {
		t.Fatalf("JSAPIPreVerify(nil) error = %v, want InvalidArgument", err)
	}
	if _, err := service.OauthAuthorize(t.Context(), nil); status.Code(err) != codes.InvalidArgument {
		t.Fatalf("OauthAuthorize(nil) error = %v, want InvalidArgument", err)
	}
	if core.calls != 0 {
		t.Fatalf("空参数仍调用了 Core %d 次", core.calls)
	}

	t.Run("关注缺失或失败状态", func(t *testing.T) {
		core := &officialCore{}
		service := officialTestService(t, core)
		for _, test := range []struct {
			name   string
			result coreport.OfficialVerifyUserResult
			want   codes.Code
		}{
			{name: "缺少基础响应", result: coreport.OfficialVerifyUserResult{}, want: codes.Internal},
			{name: "缺少基础码", result: coreport.OfficialVerifyUserResult{BaseResponse: &coreport.BaseResponseData{}}, want: codes.Internal},
			{name: "业务失败", result: coreport.OfficialVerifyUserResult{BaseResponse: officialBase(4)}, want: codes.Unknown},
		} {
			t.Run(test.name, func(t *testing.T) {
				core.follow = func(context.Context, string) (coreport.OfficialVerifyUserResult, error) {
					return test.result, nil
				}
				_, err := service.Follow(t.Context(), "gh")
				officialWantCode(t, err, test.want)
			})
		}
		core.follow = func(context.Context, string) (coreport.OfficialVerifyUserResult, error) {
			return coreport.OfficialVerifyUserResult{BaseResponse: officialBase(0)}, nil
		}
		result, err := service.Follow(t.Context(), "gh")
		if err != nil || result.GetUsername() != "" {
			t.Fatalf("Follow(optional username) = (%v, %v)", result, err)
		}
	})

	t.Run("取关缺失或失败结果", func(t *testing.T) {
		core := &officialCore{}
		service := officialTestService(t, core)
		for _, test := range []struct {
			name   string
			result coreport.OfficialOperateResult
			want   codes.Code
		}{
			{name: "缺少状态码", result: coreport.OfficialOperateResult{}, want: codes.Internal},
			{name: "顶层失败", result: coreport.OfficialOperateResult{Code: officialPointer(int32(2))}, want: codes.Unknown},
			{
				name: "缺少操作结果", want: codes.Internal,
				result: coreport.OfficialOperateResult{Code: officialPointer(int32(0))},
			},
			{
				name:   "缺少逐项结果",
				want:   codes.Internal,
				result: coreport.OfficialOperateResult{Code: officialPointer(int32(0)), Result: &coreport.OperateDetails{}},
			},
			{
				name: "数量不一致", want: codes.Internal,
				result: coreport.OfficialOperateResult{
					Code:   officialPointer(int32(0)),
					Result: &coreport.OperateDetails{Count: officialPointer(uint32(2)), Codes: []int32{0}},
				},
			},
			{
				name: "逐项失败", want: codes.Unknown,
				result: coreport.OfficialOperateResult{
					Code:   officialPointer(int32(0)),
					Result: &coreport.OperateDetails{Count: officialPointer(uint32(1)), Codes: []int32{-3}},
				},
			},
			{
				name: "错误信息含空项", want: codes.Internal,
				result: coreport.OfficialOperateResult{
					Code: officialPointer(int32(0)),
					Result: &coreport.OperateDetails{
						Count: officialPointer(uint32(1)), Codes: []int32{0},
						Messages: []*coreport.OperateErrorMessage{nil},
					},
				},
			},
		} {
			t.Run(test.name, func(t *testing.T) {
				core.quit = func(context.Context, string) (coreport.OfficialOperateResult, error) {
					return test.result, nil
				}
				_, err := service.Quit(t.Context(), "gh")
				officialWantCode(t, err, test.want)
			})
		}
		core.quit = func(context.Context, string) (coreport.OfficialOperateResult, error) {
			return coreport.OfficialOperateResult{
				Code: officialPointer(int32(0)),
				Result: &coreport.OperateDetails{
					Codes: []int32{0},
				},
			}, nil
		}
		result, err := service.Quit(t.Context(), "gh")
		if err != nil || result.GetCount() != 0 || result.GetMessages() != nil {
			t.Fatalf("Quit(optional fields) = (%v, %v)", result, err)
		}
	})

	t.Run("A8Key 缺失或畸形结果", func(t *testing.T) {
		core := &officialCore{}
		service := officialTestService(t, core)
		valid := func() coreport.OfficialGetA8KeyResult {
			return coreport.OfficialGetA8KeyResult{
				BaseResponse:    officialBase(0),
				ScopeCount:      officialPointer(uint32(1)),
				ScopeList:       []*coreport.OfficialScopeInfo{officialTestScope()},
				HTTPHeaderCount: officialPointer(uint32(1)),
				HTTPHeaderList:  []*coreport.OfficialHTTPHeader{{Key: officialPointer("X"), Value: officialPointer("Y")}},
			}
		}
		cases := []struct {
			name   string
			mutate func(*coreport.OfficialGetA8KeyResult)
			want   codes.Code
		}{
			{name: "缺少基础响应", want: codes.Internal, mutate: func(result *coreport.OfficialGetA8KeyResult) { result.BaseResponse = nil }},
			{name: "业务失败", want: codes.Unknown, mutate: func(result *coreport.OfficialGetA8KeyResult) { result.BaseResponse = officialBase(-2) }},
			{name: "范围数量不一致", want: codes.Internal, mutate: func(result *coreport.OfficialGetA8KeyResult) { result.ScopeCount = officialPointer(uint32(2)) }},
			{name: "范围含空项", want: codes.Internal, mutate: func(result *coreport.OfficialGetA8KeyResult) { result.ScopeList = []*coreport.OfficialScopeInfo{nil} }},
			{name: "API 数量不一致", want: codes.Internal, mutate: func(result *coreport.OfficialGetA8KeyResult) {
				result.ScopeList[0].APICount = officialPointer(uint32(3))
			}},
			{name: "API 含空项", want: codes.Internal, mutate: func(result *coreport.OfficialGetA8KeyResult) {
				result.ScopeList[0].APICount = officialPointer(uint32(1))
				result.ScopeList[0].APIList = []*coreport.StringValue{nil}
			}},
			{name: "请求头数量不一致", want: codes.Internal, mutate: func(result *coreport.OfficialGetA8KeyResult) {
				result.HTTPHeaderCount = officialPointer(uint32(2))
			}},
			{name: "请求头含空项", want: codes.Internal, mutate: func(result *coreport.OfficialGetA8KeyResult) {
				result.HTTPHeaderList = []*coreport.OfficialHTTPHeader{nil}
			}},
		}
		for _, test := range cases {
			t.Run(test.name, func(t *testing.T) {
				result := valid()
				test.mutate(&result)
				core.mpGetA8Key = func(context.Context, string) (coreport.OfficialGetA8KeyResult, error) {
					return result, nil
				}
				_, err := service.MpGetA8Key(t.Context(), "https://example.invalid")
				officialWantCode(t, err, test.want)
			})
		}
		core.mpGetA8Key = func(context.Context, string) (coreport.OfficialGetA8KeyResult, error) {
			return coreport.OfficialGetA8KeyResult{
				BaseResponse: officialBase(0),
				ScopeList:    []*coreport.OfficialScopeInfo{{Scope: officialPointer("snsapi_base")}},
			}, nil
		}
		result, err := service.MpGetA8Key(t.Context(), "https://example.invalid")
		if err != nil || len(result.GetScopes()) != 1 || result.GetScopes()[0].GetApis() != nil {
			t.Fatalf("MpGetA8Key(optional lists) = (%v, %v)", result, err)
		}
	})

	t.Run("JSAPI 缺失或失败状态", func(t *testing.T) {
		core := &officialCore{}
		service := officialTestService(t, core)
		for _, test := range []struct {
			name   string
			result coreport.OfficialJSAPIPreVerifyResult
			want   codes.Code
		}{
			{name: "缺少基础响应", result: coreport.OfficialJSAPIPreVerifyResult{}, want: codes.Internal},
			{name: "基础业务失败", result: coreport.OfficialJSAPIPreVerifyResult{BaseResponse: officialBase(1)}, want: codes.Unknown},
			{
				name: "JSAPI 业务失败", want: codes.Unknown,
				result: coreport.OfficialJSAPIPreVerifyResult{
					BaseResponse: officialBase(0),
					JSAPIResult:  &coreport.OfficialJSAPIResult{Code: officialPointer(int32(-4))},
				},
			},
		} {
			t.Run(test.name, func(t *testing.T) {
				core.jsapiPreVerify = func(
					context.Context,
					coreport.OfficialJSAPIPreVerifyParams,
				) (coreport.OfficialJSAPIPreVerifyResult, error) {
					return test.result, nil
				}
				_, err := service.JSAPIPreVerify(t.Context(), &officialtype.JSAPIPreVerifyParams{})
				officialWantCode(t, err, test.want)
			})
		}
		core.jsapiPreVerify = func(
			context.Context,
			coreport.OfficialJSAPIPreVerifyParams,
		) (coreport.OfficialJSAPIPreVerifyResult, error) {
			return coreport.OfficialJSAPIPreVerifyResult{BaseResponse: officialBase(0)}, nil
		}
		result, err := service.JSAPIPreVerify(t.Context(), &officialtype.JSAPIPreVerifyParams{})
		if err != nil || result.GetJsapiResult() != nil || result.GetVerifyInfoList() != nil {
			t.Fatalf("JSAPIPreVerify(optional result) = (%v, %v)", result, err)
		}
	})

	t.Run("OAuth 缺失或失败状态", func(t *testing.T) {
		core := &officialCore{}
		service := officialTestService(t, core)
		for _, test := range []struct {
			name   string
			result coreport.OfficialOauthAuthorizeResult
			want   codes.Code
		}{
			{name: "缺少基础响应", result: coreport.OfficialOauthAuthorizeResult{}, want: codes.Internal},
			{name: "业务失败", result: coreport.OfficialOauthAuthorizeResult{BaseResponse: officialBase(5)}, want: codes.Unknown},
		} {
			t.Run(test.name, func(t *testing.T) {
				core.oauthAuthorize = func(
					context.Context,
					coreport.OfficialOAuthParams,
				) (coreport.OfficialOauthAuthorizeResult, error) {
					return test.result, nil
				}
				_, err := service.OauthAuthorize(t.Context(), &officialtype.OAuthParams{})
				officialWantCode(t, err, test.want)
			})
		}
	})
}

// TestOfficialPropagatesCoreErrors 验证七项能力均通过 host.StatusError 转换底层错误
func TestOfficialPropagatesCoreErrors(t *testing.T) {
	secret := "private-token"
	core := &officialCore{}
	service := officialTestService(t, core)

	for _, test := range []struct {
		name string
		err  error
		want codes.Code
	}{
		{name: "取消", err: context.Canceled, want: codes.Canceled},
		{name: "期限", err: fmt.Errorf("wrapped: %w", context.DeadlineExceeded), want: codes.DeadlineExceeded},
		{name: "传输", err: &coreport.Error{Kind: coreport.ErrorTransport, Cause: errors.New(secret)}, want: codes.Unavailable},
		{name: "认证", err: &coreport.Error{Kind: coreport.ErrorUnauthorized, Message: secret}, want: codes.Unauthenticated},
		{name: "参数", err: &coreport.Error{Kind: coreport.ErrorInvalidArgument, Message: secret}, want: codes.InvalidArgument},
		{name: "业务", err: &coreport.Error{Kind: coreport.ErrorBusiness, Code: 9, Message: secret}, want: codes.Unknown},
	} {
		t.Run(test.name, func(t *testing.T) {
			core.follow = func(context.Context, string) (coreport.OfficialVerifyUserResult, error) {
				return coreport.OfficialVerifyUserResult{}, test.err
			}
			_, err := service.Follow(t.Context(), "gh")
			officialWantCode(t, err, test.want)
			if strings.Contains(err.Error(), secret) {
				t.Fatal("Follow 错误泄漏了 Core 私有信息")
			}
		})
	}

	errorCalls := []struct {
		name string
		call func() error
	}{
		{name: "Follow", call: func() error {
			_, err := service.Follow(t.Context(), "gh")
			return err
		}},
		{name: "Quit", call: func() error {
			_, err := service.Quit(t.Context(), "gh")
			return err
		}},
		{name: "MpGetA8Key", call: func() error {
			_, err := service.MpGetA8Key(t.Context(), "https://example.invalid")
			return err
		}},
		{name: "JSAPIPreVerify", call: func() error {
			_, err := service.JSAPIPreVerify(t.Context(), &officialtype.JSAPIPreVerifyParams{})
			return err
		}},
		{name: "OauthAuthorize", call: func() error {
			_, err := service.OauthAuthorize(t.Context(), &officialtype.OAuthParams{})
			return err
		}},
		{name: "ReadArticle", call: func() error {
			_, err := service.ReadArticle(t.Context(), "https://example.invalid")
			return err
		}},
		{name: "LikeArticle", call: func() error {
			_, err := service.LikeArticle(t.Context(), "https://example.invalid")
			return err
		}},
	}
	businessErr := &coreport.Error{Kind: coreport.ErrorBusiness, Code: 3, Message: secret}
	core.follow = func(context.Context, string) (coreport.OfficialVerifyUserResult, error) {
		return coreport.OfficialVerifyUserResult{}, businessErr
	}
	core.quit = func(context.Context, string) (coreport.OfficialOperateResult, error) {
		return coreport.OfficialOperateResult{}, businessErr
	}
	core.mpGetA8Key = func(context.Context, string) (coreport.OfficialGetA8KeyResult, error) {
		return coreport.OfficialGetA8KeyResult{}, businessErr
	}
	core.jsapiPreVerify = func(
		context.Context,
		coreport.OfficialJSAPIPreVerifyParams,
	) (coreport.OfficialJSAPIPreVerifyResult, error) {
		return coreport.OfficialJSAPIPreVerifyResult{}, businessErr
	}
	core.oauthAuthorize = func(
		context.Context,
		coreport.OfficialOAuthParams,
	) (coreport.OfficialOauthAuthorizeResult, error) {
		return coreport.OfficialOauthAuthorizeResult{}, businessErr
	}
	core.readArticle = func(context.Context, string) (coreport.OfficialArticleResult, error) {
		return coreport.OfficialArticleResult{}, businessErr
	}
	core.likeArticle = func(context.Context, string) (coreport.OfficialArticleResult, error) {
		return coreport.OfficialArticleResult{}, businessErr
	}
	for _, test := range errorCalls {
		t.Run(test.name, func(t *testing.T) {
			err := test.call()
			officialWantCode(t, err, codes.Unknown)
			if strings.Contains(err.Error(), secret) {
				t.Fatal("错误泄漏了 Core 私有信息")
			}
		})
	}
}

// TestOfficialDelegatesBusinessParameters 验证普通业务参数由 Core 判定且不被 Host 提前拒绝
func TestOfficialDelegatesBusinessParameters(t *testing.T) {
	businessErr := &coreport.Error{Kind: coreport.ErrorBusiness, Code: -1}
	core := &officialCore{
		follow: func(_ context.Context, username string) (coreport.OfficialVerifyUserResult, error) {
			if username != " " {
				t.Fatalf("Follow username = %q", username)
			}
			return coreport.OfficialVerifyUserResult{}, businessErr
		},
		quit: func(_ context.Context, username string) (coreport.OfficialOperateResult, error) {
			if username != "" {
				t.Fatalf("Quit username = %q", username)
			}
			return coreport.OfficialOperateResult{}, businessErr
		},
		mpGetA8Key: func(_ context.Context, url string) (coreport.OfficialGetA8KeyResult, error) {
			if url != "" {
				t.Fatalf("MpGetA8Key url = %q", url)
			}
			return coreport.OfficialGetA8KeyResult{}, businessErr
		},
		readArticle: func(_ context.Context, url string) (coreport.OfficialArticleResult, error) {
			if url != " " {
				t.Fatalf("ReadArticle url = %q", url)
			}
			return coreport.OfficialArticleResult{}, businessErr
		},
		likeArticle: func(_ context.Context, url string) (coreport.OfficialArticleResult, error) {
			if url != " " {
				t.Fatalf("LikeArticle url = %q", url)
			}
			return coreport.OfficialArticleResult{}, businessErr
		},
	}
	service := officialTestService(t, core)
	calls := []struct {
		name string
		call func() error
	}{
		{name: "Follow", call: func() error { _, err := service.Follow(t.Context(), " "); return err }},
		{name: "Quit", call: func() error { _, err := service.Quit(t.Context(), ""); return err }},
		{name: "MpGetA8Key", call: func() error { _, err := service.MpGetA8Key(t.Context(), ""); return err }},
		{name: "ReadArticle", call: func() error { _, err := service.ReadArticle(t.Context(), " "); return err }},
		{name: "LikeArticle", call: func() error { _, err := service.LikeArticle(t.Context(), " "); return err }},
	}
	for _, test := range calls {
		t.Run(test.name, func(t *testing.T) {
			officialWantCode(t, test.call(), codes.Unknown)
		})
	}
}

type officialCore struct {
	calls          int
	follow         func(context.Context, string) (coreport.OfficialVerifyUserResult, error)
	quit           func(context.Context, string) (coreport.OfficialOperateResult, error)
	mpGetA8Key     func(context.Context, string) (coreport.OfficialGetA8KeyResult, error)
	jsapiPreVerify func(context.Context, coreport.OfficialJSAPIPreVerifyParams) (coreport.OfficialJSAPIPreVerifyResult, error)
	oauthAuthorize func(context.Context, coreport.OfficialOAuthParams) (coreport.OfficialOauthAuthorizeResult, error)
	readArticle    func(context.Context, string) (coreport.OfficialArticleResult, error)
	likeArticle    func(context.Context, string) (coreport.OfficialArticleResult, error)
}

// Follow 返回配置的人工关注结果
func (core *officialCore) Follow(ctx context.Context, username string) (coreport.OfficialVerifyUserResult, error) {
	core.calls++
	if core.follow != nil {
		return core.follow(ctx, username)
	}
	return coreport.OfficialVerifyUserResult{}, nil
}

// Quit 返回配置的人工取关结果
func (core *officialCore) Quit(ctx context.Context, username string) (coreport.OfficialOperateResult, error) {
	core.calls++
	if core.quit != nil {
		return core.quit(ctx, username)
	}
	return coreport.OfficialOperateResult{}, nil
}

// MpGetA8Key 返回配置的人工 A8Key 结果
func (core *officialCore) MpGetA8Key(ctx context.Context, url string) (coreport.OfficialGetA8KeyResult, error) {
	core.calls++
	if core.mpGetA8Key != nil {
		return core.mpGetA8Key(ctx, url)
	}
	return coreport.OfficialGetA8KeyResult{}, nil
}

// JSAPIPreVerify 返回配置的人工 JSAPI 预验证结果
func (core *officialCore) JSAPIPreVerify(
	ctx context.Context,
	params coreport.OfficialJSAPIPreVerifyParams,
) (coreport.OfficialJSAPIPreVerifyResult, error) {
	core.calls++
	if core.jsapiPreVerify != nil {
		return core.jsapiPreVerify(ctx, params)
	}
	return coreport.OfficialJSAPIPreVerifyResult{}, nil
}

// OauthAuthorize 返回配置的人工 OAuth 授权结果
func (core *officialCore) OauthAuthorize(
	ctx context.Context,
	params coreport.OfficialOAuthParams,
) (coreport.OfficialOauthAuthorizeResult, error) {
	core.calls++
	if core.oauthAuthorize != nil {
		return core.oauthAuthorize(ctx, params)
	}
	return coreport.OfficialOauthAuthorizeResult{}, nil
}

// ReadArticle 返回配置的人工文章阅读结果
func (core *officialCore) ReadArticle(ctx context.Context, url string) (coreport.OfficialArticleResult, error) {
	core.calls++
	if core.readArticle != nil {
		return core.readArticle(ctx, url)
	}
	return coreport.OfficialArticleResult{}, nil
}

// LikeArticle 返回配置的人工文章点赞结果
func (core *officialCore) LikeArticle(ctx context.Context, url string) (coreport.OfficialArticleResult, error) {
	core.calls++
	if core.likeArticle != nil {
		return core.likeArticle(ctx, url)
	}
	return coreport.OfficialArticleResult{}, nil
}

type officialState struct {
	ready bool
}

// Account 返回人工运行账号
func (*officialState) Account() (*contacttype.Contact, error) {
	return &contacttype.Contact{Username: "self"}, nil
}

// Ready 返回当前测试指定的业务状态
func (state *officialState) Ready() bool { return state.ready }

// officialTestService 创建已构造的公众号测试服务
func officialTestService(t *testing.T, core *officialCore) *Service {
	t.Helper()
	service, err := New(Dependencies{Core: core, State: &officialState{ready: true}})
	if err != nil {
		t.Fatal(err)
	}
	return service
}

// officialTestCalls 返回七项公众号能力的错误返回包装
func officialTestCalls(service *Service) []struct {
	name string
	call func(context.Context) error
} {
	return []struct {
		name string
		call func(context.Context) error
	}{
		{name: "Follow", call: func(ctx context.Context) error {
			_, err := service.Follow(ctx, "gh")
			return err
		}},
		{name: "Quit", call: func(ctx context.Context) error {
			_, err := service.Quit(ctx, "gh")
			return err
		}},
		{name: "MpGetA8Key", call: func(ctx context.Context) error {
			_, err := service.MpGetA8Key(ctx, "https://example.invalid")
			return err
		}},
		{name: "JSAPIPreVerify", call: func(ctx context.Context) error {
			_, err := service.JSAPIPreVerify(ctx, &officialtype.JSAPIPreVerifyParams{})
			return err
		}},
		{name: "OauthAuthorize", call: func(ctx context.Context) error {
			_, err := service.OauthAuthorize(ctx, &officialtype.OAuthParams{})
			return err
		}},
		{name: "ReadArticle", call: func(ctx context.Context) error {
			_, err := service.ReadArticle(ctx, "https://example.invalid")
			return err
		}},
		{name: "LikeArticle", call: func(ctx context.Context) error {
			_, err := service.LikeArticle(ctx, "https://example.invalid")
			return err
		}},
	}
}

// officialTestScope 创建包含完整字段的人工 A8Key 授权范围
func officialTestScope() *coreport.OfficialScopeInfo {
	return &coreport.OfficialScopeInfo{
		Scope:            officialPointer("snsapi_base"),
		ScopeStatus:      officialPointer(uint32(1)),
		ScopeDescription: officialPointer("基础授权"),
		APICount:         officialPointer(uint32(2)),
		APIList: []*coreport.StringValue{
			{Value: "api-1"},
			{Value: "api-2"},
		},
	}
}

// officialBase 创建指定业务码的基础响应
func officialBase(code int32) *coreport.BaseResponseData {
	return &coreport.BaseResponseData{Code: officialPointer(code)}
}

// officialWantCode 断言错误包含预期 gRPC 状态码
func officialWantCode(t *testing.T, err error, want codes.Code) {
	t.Helper()
	if status.Code(err) != want {
		t.Fatalf("error = %v, want code %s", err, want)
	}
}

// officialPointer 创建测试值指针
func officialPointer[T any](value T) *T { return &value }
