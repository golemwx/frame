package miniapp

import (
	"context"
	"encoding/json"
	"testing"

	"github.com/golemwx/frame/internal/coreport"
	contacttype "github.com/golemwx/sdk/types/contact"
	miniapptype "github.com/golemwx/sdk/types/miniapp"
)

// miniappContextToken 是测试上下文的固定标记值
const miniappContextToken = "miniapp-context-token"

// miniappContextKey 是测试上下文的私有键类型
type miniappContextKey struct{}

// miniappTestContext 创建携带测试标记的调用上下文
func miniappTestContext(parent context.Context) context.Context {
	return context.WithValue(parent, miniappContextKey{}, miniappContextToken)
}

// requireMiniappContext 验证 Core 收到同一个调用上下文
func requireMiniappContext(t *testing.T, ctx context.Context) {
	t.Helper()
	if ctx == nil || ctx.Value(miniappContextKey{}) != miniappContextToken {
		t.Fatal("Core 调用未透传调用上下文")
	}
}

// miniappCore 提供人工 Core 小程序响应
type miniappCore struct {
	calls           int                                                                                                              // 调用次数
	jsLogin         func(context.Context, string) (coreport.MiniappJSLoginResult, error)                                             // JS 登录回调
	qrcodeAuthLogin func(context.Context, string) (string, error)                                                                    // 二维码授权回调
	runtimeSession  func(context.Context, string) (coreport.MiniappGetRuntimeSessionResult, error)                                   // 运行时会话回调
	sessionQRCode   func(context.Context, coreport.MiniappSessionQRCodeParams) (string, error)                                       // 支付二维码回调
	operateWxData   func(context.Context, string, json.RawMessage, int32) (coreport.MiniappJSOperateResult, error)                   // 数据操作回调
	cloudCall       func(context.Context, string, json.RawMessage) (coreport.MiniappJSOperateResult, error)                          // 云函数回调
	sendVerifyCode  func(context.Context, string, string, int) (coreport.MiniappPostVerifyCodeResult, error)                         // 发送验证码回调
	checkVerifyCode func(context.Context, string, string, string, int) (coreport.MiniappCheckVerifyCodeResult, error)                // 校验验证码回调
	getAllMobile    func(context.Context, string) ([]coreport.MiniappPhoneItem, error)                                               // 手机号列表回调
	addMobile       func(context.Context, string, string, string) (coreport.MiniappCheckVerifyCodeResult, error)                     // 绑定手机号回调
	delMobile       func(context.Context, string, string) error                                                                      // 解绑手机号回调
	randomAvatar    func(context.Context, string) (coreport.MiniappOAuthGetRandomAvatarResult, error)                                // 随机头像回调
	addAvatar       func(context.Context, string, string, string) error                                                              // 设置头像回调
	uploadAvatar    func(context.Context, string, coreport.UploadSource) (coreport.MiniappOAuthAddAvatarImageResult, error)          // 上传头像回调
	getRecord       func(context.Context) (coreport.MiniappGetUsageRecordResult, error)                                              // 使用记录回调
	addRecord       func(context.Context, string) error                                                                              // 添加记录回调
	getUserOpenID   func(context.Context, string, string) (coreport.MiniappBizJSAPIGetUserOpenIDResult, error)                       // OpenID 回调
	oauthSdkApp     func(context.Context, coreport.MiniappOauthSdkAppParams) (coreport.MiniappSDKOAuthAuthorizeConfirmResult, error) // SDK 授权回调
	thirdAppGrant   func(context.Context, coreport.MiniappThirdAppGrantParams) (string, error)                                       // 第三方授权回调
}

var _ coreport.Miniapp = (*miniappCore)(nil)

// JSLogin 执行 JS 登录测试回调
func (core *miniappCore) JSLogin(ctx context.Context, appID string) (coreport.MiniappJSLoginResult, error) {
	core.calls++
	if core.jsLogin != nil {
		return core.jsLogin(ctx, appID)
	}
	return coreport.MiniappJSLoginResult{}, nil
}

// QrcodeAuthLogin 执行二维码授权测试回调
func (core *miniappCore) QrcodeAuthLogin(ctx context.Context, uuid string) (string, error) {
	core.calls++
	if core.qrcodeAuthLogin != nil {
		return core.qrcodeAuthLogin(ctx, uuid)
	}
	return "", nil
}

// GetRuntimeSession 执行运行时会话测试回调
func (core *miniappCore) GetRuntimeSession(ctx context.Context, appID string) (coreport.MiniappGetRuntimeSessionResult, error) {
	core.calls++
	if core.runtimeSession != nil {
		return core.runtimeSession(ctx, appID)
	}
	return coreport.MiniappGetRuntimeSessionResult{}, nil
}

// GetSessionQRCode 执行支付二维码测试回调
func (core *miniappCore) GetSessionQRCode(ctx context.Context, params coreport.MiniappSessionQRCodeParams) (string, error) {
	core.calls++
	if core.sessionQRCode != nil {
		return core.sessionQRCode(ctx, params)
	}
	return "", nil
}

// OperateWxData 执行小程序数据操作测试回调
func (core *miniappCore) OperateWxData(ctx context.Context, appID string, data json.RawMessage, operate int32) (coreport.MiniappJSOperateResult, error) {
	core.calls++
	if core.operateWxData != nil {
		return core.operateWxData(ctx, appID, data, operate)
	}
	return coreport.MiniappJSOperateResult{}, nil
}

// CloudCallFunction 执行小程序云函数测试回调
func (core *miniappCore) CloudCallFunction(ctx context.Context, appID string, data json.RawMessage) (coreport.MiniappJSOperateResult, error) {
	core.calls++
	if core.cloudCall != nil {
		return core.cloudCall(ctx, appID, data)
	}
	return coreport.MiniappJSOperateResult{}, nil
}

// SendVerifyCode 执行发送验证码测试回调
func (core *miniappCore) SendVerifyCode(ctx context.Context, appID, mobile string, operate int) (coreport.MiniappPostVerifyCodeResult, error) {
	core.calls++
	if core.sendVerifyCode != nil {
		return core.sendVerifyCode(ctx, appID, mobile, operate)
	}
	return coreport.MiniappPostVerifyCodeResult{}, nil
}

// CheckVerifyCode 执行校验验证码测试回调
func (core *miniappCore) CheckVerifyCode(ctx context.Context, appID, mobile, code string, operate int) (coreport.MiniappCheckVerifyCodeResult, error) {
	core.calls++
	if core.checkVerifyCode != nil {
		return core.checkVerifyCode(ctx, appID, mobile, code, operate)
	}
	return coreport.MiniappCheckVerifyCodeResult{}, nil
}

// GetAllMobile 执行手机号列表测试回调
func (core *miniappCore) GetAllMobile(ctx context.Context, appID string) ([]coreport.MiniappPhoneItem, error) {
	core.calls++
	if core.getAllMobile != nil {
		return core.getAllMobile(ctx, appID)
	}
	return nil, nil
}

// AddMobile 执行绑定手机号测试回调
func (core *miniappCore) AddMobile(ctx context.Context, appID, mobile, code string) (coreport.MiniappCheckVerifyCodeResult, error) {
	core.calls++
	if core.addMobile != nil {
		return core.addMobile(ctx, appID, mobile, code)
	}
	return coreport.MiniappCheckVerifyCodeResult{}, nil
}

// DelMobile 执行解绑手机号测试回调
func (core *miniappCore) DelMobile(ctx context.Context, appID, mobile string) error {
	core.calls++
	if core.delMobile != nil {
		return core.delMobile(ctx, appID, mobile)
	}
	return nil
}

// GetRandomAvatar 执行随机头像测试回调
func (core *miniappCore) GetRandomAvatar(ctx context.Context, appID string) (coreport.MiniappOAuthGetRandomAvatarResult, error) {
	core.calls++
	if core.randomAvatar != nil {
		return core.randomAvatar(ctx, appID)
	}
	return coreport.MiniappOAuthGetRandomAvatarResult{}, nil
}

// AddAvatar 执行设置头像测试回调
func (core *miniappCore) AddAvatar(ctx context.Context, appID, nickname, fileKey string) error {
	core.calls++
	if core.addAvatar != nil {
		return core.addAvatar(ctx, appID, nickname, fileKey)
	}
	return nil
}

// UploadAvatarImg 执行上传头像测试回调
func (core *miniappCore) UploadAvatarImg(ctx context.Context, appID string, source coreport.UploadSource) (coreport.MiniappOAuthAddAvatarImageResult, error) {
	core.calls++
	if core.uploadAvatar != nil {
		return core.uploadAvatar(ctx, appID, source)
	}
	return coreport.MiniappOAuthAddAvatarImageResult{}, nil
}

// GetRecord 执行使用记录测试回调
func (core *miniappCore) GetRecord(ctx context.Context) (coreport.MiniappGetUsageRecordResult, error) {
	core.calls++
	if core.getRecord != nil {
		return core.getRecord(ctx)
	}
	return coreport.MiniappGetUsageRecordResult{}, nil
}

// AddRecord 执行添加使用记录测试回调
func (core *miniappCore) AddRecord(ctx context.Context, username string) error {
	core.calls++
	if core.addRecord != nil {
		return core.addRecord(ctx, username)
	}
	return nil
}

// GetUserOpenID 执行 OpenID 查询测试回调
func (core *miniappCore) GetUserOpenID(ctx context.Context, appID, username string) (coreport.MiniappBizJSAPIGetUserOpenIDResult, error) {
	core.calls++
	if core.getUserOpenID != nil {
		return core.getUserOpenID(ctx, appID, username)
	}
	return coreport.MiniappBizJSAPIGetUserOpenIDResult{}, nil
}

// OauthSdkApp 执行 SDK 授权测试回调
func (core *miniappCore) OauthSdkApp(ctx context.Context, params coreport.MiniappOauthSdkAppParams) (coreport.MiniappSDKOAuthAuthorizeConfirmResult, error) {
	core.calls++
	if core.oauthSdkApp != nil {
		return core.oauthSdkApp(ctx, params)
	}
	return coreport.MiniappSDKOAuthAuthorizeConfirmResult{}, nil
}

// ThirdAppGrant 执行第三方授权测试回调
func (core *miniappCore) ThirdAppGrant(ctx context.Context, params coreport.MiniappThirdAppGrantParams) (string, error) {
	core.calls++
	if core.thirdAppGrant != nil {
		return core.thirdAppGrant(ctx, params)
	}
	return "", nil
}

// miniappState 提供测试就绪状态
type miniappState struct {
	ready bool // 当前是否就绪
}

// Account 返回测试账号资料
func (*miniappState) Account() (*contacttype.Contact, error) {
	return &contacttype.Contact{Username: "self"}, nil
}

// Ready 返回测试指定的就绪状态
func (state *miniappState) Ready() bool { return state.ready }

// newMiniappService 创建带人工依赖的小程序测试服务
func newMiniappService(t *testing.T, core *miniappCore, ready bool) *Service {
	t.Helper()
	service, err := New(Dependencies{Core: core, State: &miniappState{ready: ready}})
	if err != nil {
		t.Fatal(err)
	}
	return service
}

// setMiniappCoreError 让全部 Core 操作返回指定错误
func setMiniappCoreError(core *miniappCore, err error) {
	core.jsLogin = func(context.Context, string) (coreport.MiniappJSLoginResult, error) {
		return coreport.MiniappJSLoginResult{}, err
	}
	core.qrcodeAuthLogin = func(context.Context, string) (string, error) { return "", err }
	core.runtimeSession = func(context.Context, string) (coreport.MiniappGetRuntimeSessionResult, error) {
		return coreport.MiniappGetRuntimeSessionResult{}, err
	}
	core.sessionQRCode = func(context.Context, coreport.MiniappSessionQRCodeParams) (string, error) { return "", err }
	core.operateWxData = func(context.Context, string, json.RawMessage, int32) (coreport.MiniappJSOperateResult, error) {
		return coreport.MiniappJSOperateResult{}, err
	}
	core.cloudCall = func(context.Context, string, json.RawMessage) (coreport.MiniappJSOperateResult, error) {
		return coreport.MiniappJSOperateResult{}, err
	}
	core.sendVerifyCode = func(context.Context, string, string, int) (coreport.MiniappPostVerifyCodeResult, error) {
		return coreport.MiniappPostVerifyCodeResult{}, err
	}
	core.checkVerifyCode = func(context.Context, string, string, string, int) (coreport.MiniappCheckVerifyCodeResult, error) {
		return coreport.MiniappCheckVerifyCodeResult{}, err
	}
	core.getAllMobile = func(context.Context, string) ([]coreport.MiniappPhoneItem, error) { return nil, err }
	core.addMobile = func(context.Context, string, string, string) (coreport.MiniappCheckVerifyCodeResult, error) {
		return coreport.MiniappCheckVerifyCodeResult{}, err
	}
	core.delMobile = func(context.Context, string, string) error { return err }
	core.randomAvatar = func(context.Context, string) (coreport.MiniappOAuthGetRandomAvatarResult, error) {
		return coreport.MiniappOAuthGetRandomAvatarResult{}, err
	}
	core.addAvatar = func(context.Context, string, string, string) error { return err }
	core.uploadAvatar = func(context.Context, string, coreport.UploadSource) (coreport.MiniappOAuthAddAvatarImageResult, error) {
		return coreport.MiniappOAuthAddAvatarImageResult{}, err
	}
	core.getRecord = func(context.Context) (coreport.MiniappGetUsageRecordResult, error) {
		return coreport.MiniappGetUsageRecordResult{}, err
	}
	core.addRecord = func(context.Context, string) error { return err }
	core.getUserOpenID = func(context.Context, string, string) (coreport.MiniappBizJSAPIGetUserOpenIDResult, error) {
		return coreport.MiniappBizJSAPIGetUserOpenIDResult{}, err
	}
	core.oauthSdkApp = func(context.Context, coreport.MiniappOauthSdkAppParams) (coreport.MiniappSDKOAuthAuthorizeConfirmResult, error) {
		return coreport.MiniappSDKOAuthAuthorizeConfirmResult{}, err
	}
	core.thirdAppGrant = func(context.Context, coreport.MiniappThirdAppGrantParams) (string, error) { return "", err }
}

// miniappCalls 返回全部十九项 SDK 小程序方法调用
func miniappCalls(service *Service) []struct {
	name string                      // 方法名称
	call func(context.Context) error // 执行调用
} {
	return []struct {
		name string
		call func(context.Context) error
	}{
		{name: "JSLogin", call: func(ctx context.Context) error { _, err := service.JSLogin(ctx, "app"); return err }},
		{name: "QrcodeAuthLogin", call: func(ctx context.Context) error { _, err := service.QrcodeAuthLogin(ctx, "uuid"); return err }},
		{name: "GetRuntimeSession", call: func(ctx context.Context) error { _, err := service.GetRuntimeSession(ctx, "app"); return err }},
		{name: "GetSessionQRCode", call: func(ctx context.Context) error {
			_, err := service.GetSessionQRCode(ctx, &miniapptype.SessionQRCodeParams{
				AppID: "app", SessionID: "session", Timestamp: "timestamp", NonceStr: "nonce", Package: "package", PaySign: "sign",
			})
			return err
		}},
		{name: "OperateWxData", call: func(ctx context.Context) error {
			_, err := service.OperateWxData(ctx, "app", []byte(`{"value":1}`), 0)
			return err
		}},
		{name: "CloudCallFunction", call: func(ctx context.Context) error {
			_, err := service.CloudCallFunction(ctx, "app", []byte(`{"value":1}`))
			return err
		}},
		{name: "SendVerifyCode", call: func(ctx context.Context) error {
			_, err := service.SendVerifyCode(ctx, "app", "12345678901", 0)
			return err
		}},
		{name: "CheckVerifyCode", call: func(ctx context.Context) error {
			_, err := service.CheckVerifyCode(ctx, "app", "12345678901", "code", 0)
			return err
		}},
		{name: "GetAllMobile", call: func(ctx context.Context) error { _, err := service.GetAllMobile(ctx, "app"); return err }},
		{name: "AddMobile", call: func(ctx context.Context) error {
			_, err := service.AddMobile(ctx, "app", "12345678901", "code")
			return err
		}},
		{name: "DelMobile", call: func(ctx context.Context) error { return service.DelMobile(ctx, "app", "12345678901") }},
		{name: "GetRandomAvatar", call: func(ctx context.Context) error { _, err := service.GetRandomAvatar(ctx, "app"); return err }},
		{name: "AddAvatar", call: func(ctx context.Context) error { return service.AddAvatar(ctx, "app", "nickname", "file-key") }},
		{name: "UploadAvatarImg", call: func(ctx context.Context) error {
			_, err := service.UploadAvatarImg(ctx, "app", []byte("image"))
			return err
		}},
		{name: "GetRecord", call: func(ctx context.Context) error { _, err := service.GetRecord(ctx); return err }},
		{name: "AddRecord", call: func(ctx context.Context) error { return service.AddRecord(ctx, "gh_user") }},
		{name: "GetUserOpenID", call: func(ctx context.Context) error { _, err := service.GetUserOpenID(ctx, "app", "gh_user"); return err }},
		{name: "OauthSdkApp", call: func(ctx context.Context) error {
			_, err := service.OauthSdkApp(ctx, &miniapptype.OauthSdkAppParams{AppID: "app"})
			return err
		}},
		{name: "ThirdAppGrant", call: func(ctx context.Context) error {
			_, err := service.ThirdAppGrant(ctx, &miniapptype.ThirdAppGrantParams{AppID: "app", URL: "https://example.invalid/auth"})
			return err
		}},
	}
}

// miniappBase 创建基础响应
func miniappBase(code int32) *coreport.BaseResponseData {
	return &coreport.BaseResponseData{Code: miniappInt32(code)}
}

// miniappString 创建字符串指针
func miniappString(value string) *string { return &value }

// miniappInt32 创建有符号 32 位整数指针
func miniappInt32(value int32) *int32 { return &value }

// miniappUint32 创建无符号 32 位整数指针
func miniappUint32(value uint32) *uint32 { return &value }

// miniappInt64 创建有符号 64 位整数指针
func miniappInt64(value int64) *int64 { return &value }

// miniappBool 创建布尔指针
func miniappBool(value bool) *bool { return &value }
