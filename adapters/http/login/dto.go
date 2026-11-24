package login

// statusData 登录状态接口的 data
type statusData struct {
	User    *userData `json:"user"`    // 当前账号资料，未登录时各字段为空
	Status  string    `json:"status"`  // Core 中文登录状态
	Login   string    `json:"login"`   // 登录时间，未知时为空串
	Refresh string    `json:"refresh"` // 状态更新时间，未知时为空串
}

// userData Core 会话中的账号资料
type userData struct {
	Username string `json:"username"` // 账号用户名
	Nickname string `json:"nickname"` // 昵称
	Alias    string `json:"alias"`    // 微信号
}

const (
	eventQRCode           = "qrcode"             // 二维码地址
	eventStatus           = "status"             // 扫码状态变化
	eventLogin            = "login"              // 登录结果或需要验证
	eventError            = "error"              // 登录流程失败
	eventVerifyURL        = "verify_url"         // 人工验证地址
	eventVerifyError      = "verify_error"       // 自动验证未完成的原因
	eventLocalVerify      = "local_verify"       // 同网络验证已开始
	eventLocalVerifyError = "local_verify_error" // 同网络验证失败
)

const (
	loginSuccess    = "success"     // login 事件表示登录完成的取值
	loginNeedVerify = "need verify" // login 事件表示需要验证的取值
)

const (
	statusUnLoggedIn = "未登录" // Core 未登录状态
	statusLoggedIn   = "已登录" // Core 已认证但尚未在线状态
	statusOffline    = "离线"  // Core 离线状态
	statusOnline     = "在线"  // Core 在线状态
)
