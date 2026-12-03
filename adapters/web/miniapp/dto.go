package miniapp

import (
	"encoding/json"
)

// appRequest 小程序标识请求
type appRequest struct {
	AppID string `json:"app_id"` // 小程序标识
}

// qrcodeRequest 二维码登录授权请求
type qrcodeRequest struct {
	UUID string `json:"uuid"` // 二维码标识
}

// sessionQRCodeRequest 运行时支付二维码请求
type sessionQRCodeRequest struct {
	AppID     string `json:"app_id"`     // 小程序标识
	SessionID string `json:"session_id"` // 运行时会话
	Timestamp string `json:"timestamp"`  // 签名时间原文
	Nonce     string `json:"nonce"`      // 签名随机串
	Package   string `json:"package"`    // 支付包参数
	PaySign   string `json:"pay_sign"`   // 支付签名
}

// operateRequest 数据操作请求，载荷保持原始 JSON
type operateRequest struct {
	AppID   string          `json:"app_id"`  // 小程序标识
	Data    json.RawMessage `json:"data"`    // 原始 JSON 载荷
	Operate int32           `json:"operate"` // 原始操作值，允许零
}

// cloudRequest 云函数请求，不附加数据操作值
type cloudRequest struct {
	AppID string          `json:"app_id"` // 小程序标识
	Data  json.RawMessage `json:"data"`   // 原始 JSON 载荷
}

// verifyRequest 验证码发送请求
type verifyRequest struct {
	AppID   string `json:"app_id"`  // 小程序标识
	Mobile  string `json:"mobile"`  // 手机号
	Operate int    `json:"operate"` // 手机号操作值
}

// checkCodeRequest 验证码检查请求
type checkCodeRequest struct {
	AppID   string `json:"app_id"`  // 小程序标识
	Mobile  string `json:"mobile"`  // 手机号
	Code    string `json:"code"`    // 验证码
	Operate int    `json:"operate"` // 手机号操作值
}

// addMobileRequest 手机号绑定请求
type addMobileRequest struct {
	AppID  string `json:"app_id"` // 小程序标识
	Mobile string `json:"mobile"` // 手机号
	Code   string `json:"code"`   // 验证码
}

// mobileRequest 手机号解绑请求
type mobileRequest struct {
	AppID  string `json:"app_id"` // 小程序标识
	Mobile string `json:"mobile"` // 手机号
}

// phoneResponse 手机号列表中服务自定义的字段形状
type phoneResponse struct {
	Mobile        string `json:"mobile"`         // 手机号
	ShowMobile    string `json:"show_mobile"`    // 展示用手机号
	NeedAuth      bool   `json:"need_auth"`      // 是否需要授权
	AllowSendSMS  bool   `json:"allow_send_sms"` // 是否允许发送短信
	EncryptedData string `json:"encryptedData"`  // 加密数据
	IV            string `json:"iv"`             // 加密向量
	IsWechat      bool   `json:"is_wechat"`      // 是否来自微信账号
	IsCheck       bool   `json:"is_check"`       // 是否通过检查
}

// avatarRequest 头像及昵称设置请求
type avatarRequest struct {
	AppID    string `json:"app_id"`   // 小程序标识
	Nickname string `json:"nickname"` // 授权昵称
	FileKey  string `json:"file_key"` // 头像文件标识
}

// uploadAvatarRequest 头像图片地址请求
type uploadAvatarRequest struct {
	AppID    string `json:"app_id"`    // 小程序标识
	ImageURL string `json:"image_url"` // 图片地址
}

// recordRequest 使用记录添加请求
type recordRequest struct {
	Username string `json:"username"` // 小程序原始用户名
}

// openIDRequest 业务用户查询请求
type openIDRequest struct {
	AppID    string `json:"app_id"`   // 小程序标识
	Username string `json:"username"` // 业务用户名
}

// oauthRequest SDK 授权请求
type oauthRequest struct {
	AppID       string `json:"app_id"`       // 小程序标识
	AvatarID    int32  `json:"avatar_id"`    // 头像标识，允许零
	State       string `json:"state"`        // 原始授权状态
	PackageName string `json:"package_name"` // 应用包名
}

// thirdGrantRequest 第三方应用授权请求
type thirdGrantRequest struct {
	AppID string `json:"app_id"` // 小程序标识
	URL   string `json:"url"`    // 授权地址
}
