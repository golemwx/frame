package coreport

import (
	"context"
	"encoding/json"
)

// MiniappSessionQRCodeParams 保存运行时支付二维码请求
type MiniappSessionQRCodeParams struct {
	AppID     string // 小程序标识
	SessionID string // 运行时会话标识
	Timestamp string // 签名时间原文
	NonceStr  string // 签名随机串
	Package   string // 支付包参数
	PaySign   string // 支付签名
}

// MiniappOauthSdkAppParams 保存第三方 SDK 授权请求
type MiniappOauthSdkAppParams struct {
	AppID       string // 小程序标识
	AvatarID    int32  // 头像标识
	State       string // 授权状态原文
	PackageName string // 应用包名
}

// MiniappThirdAppGrantParams 保存第三方应用授权请求
type MiniappThirdAppGrantParams struct {
	AppID string // 小程序标识
	URL   string // 授权地址
}

// MiniappPhoneItem 保存小程序手机号原始展示字段
type MiniappPhoneItem struct {
	Mobile        string // 手机号
	ShowMobile    string // 展示用手机号
	NeedAuth      bool   // 表示是否需要授权
	AllowSendSMS  bool   // 表示是否允许发送短信
	EncryptedData string // 加密手机号数据
	IV            string // 加密向量
	IsWechat      bool   // 表示手机号来自微信账号
	IsCheck       bool   // 表示手机号已通过检查
}

// Miniapp 提供小程序登录、数据、手机号、头像和授权操作
type Miniapp interface {
	// JSLogin 获取小程序 JS 登录信息
	JSLogin(ctx context.Context, appID string) (MiniappJSLoginResult, error)

	// QrcodeAuthLogin 使用二维码授权小程序
	QrcodeAuthLogin(ctx context.Context, uuid string) (string, error)

	// GetRuntimeSession 获取小程序运行时会话
	GetRuntimeSession(ctx context.Context, appID string) (MiniappGetRuntimeSessionResult, error)

	// GetSessionQRCode 获取运行时支付二维码
	GetSessionQRCode(ctx context.Context, params MiniappSessionQRCodeParams) (string, error)

	// OperateWxData 操作小程序数据
	OperateWxData(ctx context.Context, appID string, data json.RawMessage, operate int32) (MiniappJSOperateResult, error)

	// CloudCallFunction 调用小程序云函数
	CloudCallFunction(ctx context.Context, appID string, data json.RawMessage) (MiniappJSOperateResult, error)

	// SendVerifyCode 发送手机号验证码
	SendVerifyCode(ctx context.Context, appID, mobile string, operate int) (MiniappPostVerifyCodeResult, error)

	// CheckVerifyCode 校验手机号验证码
	CheckVerifyCode(ctx context.Context, appID, mobile, code string, operate int) (MiniappCheckVerifyCodeResult, error)

	// GetAllMobile 获取小程序可见手机号
	GetAllMobile(ctx context.Context, appID string) ([]MiniappPhoneItem, error)

	// AddMobile 绑定小程序手机号
	AddMobile(ctx context.Context, appID, mobile, code string) (MiniappCheckVerifyCodeResult, error)

	// DelMobile 解绑小程序手机号
	DelMobile(ctx context.Context, appID, mobile string) error
	// GetRandomAvatar 获取随机头像建议
	GetRandomAvatar(ctx context.Context, appID string) (MiniappOAuthGetRandomAvatarResult, error)

	// AddAvatar 添加小程序头像
	AddAvatar(ctx context.Context, appID, nickname, fileKey string) error
	// UploadAvatarImg 上传小程序头像
	UploadAvatarImg(ctx context.Context, appID string, source UploadSource) (MiniappOAuthAddAvatarImageResult, error)

	// GetRecord 获取小程序使用记录
	GetRecord(ctx context.Context) (MiniappGetUsageRecordResult, error)

	// AddRecord 添加小程序使用记录
	AddRecord(ctx context.Context, username string) error
	// GetUserOpenID 查询业务用户 OpenID
	GetUserOpenID(ctx context.Context, appID, username string) (MiniappBizJSAPIGetUserOpenIDResult, error)

	// OauthSdkApp 确认第三方 SDK 授权
	OauthSdkApp(ctx context.Context, params MiniappOauthSdkAppParams) (MiniappSDKOAuthAuthorizeConfirmResult, error)

	// ThirdAppGrant 发起第三方应用授权
	ThirdAppGrant(ctx context.Context, params MiniappThirdAppGrantParams) (string, error)
}
