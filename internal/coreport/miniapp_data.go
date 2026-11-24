package coreport

// MiniappJSLoginResult 小程序 JS 登录响应
type MiniappJSLoginResult struct {
	BaseResponse  *BaseResponseData `json:"base_response"`  // 基础响应
	JSAPIResult   *MiniappResult    `json:"jsapi_result"`   // JSAPI结果
	Code          *string           `json:"code"`           // 授权码
	ScopeInfo     *MiniappScopeInfo `json:"scope_info"`     // 授权范围信息
	AppName       *string           `json:"app_name"`       // 应用名称
	AppIcon       *string           `json:"app_icon"`       // 应用图标
	OpenID        *string           `json:"openid"`         // OpenID
	SessionKey    *string           `json:"session_key"`    // 会话密钥
	SessionTicket *string           `json:"session_ticket"` // 会话票据
	Lifespan      *int32            `json:"lifespan"`       // 有效期
	State         *string           `json:"state"`          // 状态
	Signature     *string           `json:"signature"`      // 签名
}

// MiniappResult 操作结果
type MiniappResult struct {
	Code  int32  `json:"code"`  // 结果码
	Error string `json:"error"` // 错误信息
}

// MiniappScopeInfo 授权范围信息
type MiniappScopeInfo struct {
	Scope           *string `json:"scope"`            // 授权范围
	Description     *string `json:"description"`      // 描述
	AuthState       *int32  `json:"auth_state"`       // 授权状态
	ExtendDesc      *string `json:"extend_desc"`      // 扩展描述
	AuthDescription *string `json:"auth_description"` // 授权描述
}

// MiniappJSOperateResult 小程序 JS 操作响应
type MiniappJSOperateResult struct {
	BaseResponse  *BaseResponseData `json:"base_response"`  // 基础响应
	JSAPIResult   *MiniappResult    `json:"jsapi_result"`   // JSAPI结果
	Data          []byte            `json:"data"`           // 数据
	ScopeInfo     *MiniappScopeInfo `json:"scope_info"`     // 授权范围信息
	AppName       *string           `json:"app_name"`       // 应用名称
	AppIcon       *string           `json:"app_icon"`       // 应用图标
	CancelWording *string           `json:"cancel_wording"` // 取消文案
	AllowWording  *string           `json:"allow_wording"`  // 允许文案
	ApplyWording  *string           `json:"apply_wording"`  // 申请文案
}

// MiniappGetRuntimeSessionResult 获取运行时会话响应
type MiniappGetRuntimeSessionResult struct {
	BaseResponse *BaseResponseData `json:"base_response"` // 基础响应
	SessionID    *string           `json:"session_id"`    // 会话ID
	Expire       *uint32           `json:"expire"`        // 过期时间
}

// MiniappPostVerifyCodeResult 发送手机验证码响应
type MiniappPostVerifyCodeResult struct {
	BaseResponse *BaseResponseData `json:"base_response"` // 基础响应
	Status       *uint32           `json:"status"`        // 状态
}

// MiniappCheckVerifyCodeResult 验证手机验证码响应
type MiniappCheckVerifyCodeResult struct {
	BaseResponse  *BaseResponseData `json:"base_response"`  // 基础响应
	Status        *int32            `json:"status"`         // 状态
	EncryptedData *string           `json:"encrypted_data"` // 加密数据
	IV            *string           `json:"iv"`             // 初始向量
	ShowMobile    *string           `json:"show_mobile"`    // 展示手机号
	CloudID       *string           `json:"cloud_id"`       // 云端ID
}

// MiniappOAuthGetRandomAvatarResult 获取随机头像响应
type MiniappOAuthGetRandomAvatarResult struct {
	BaseResponse *BaseResponseData `json:"base_response"` // 基础响应
	Nickname     *string           `json:"nickname"`      // 昵称
	AvatarURL    *string           `json:"avatar_url"`    // 头像URL
	FileKey      *string           `json:"file_key"`      // 文件Key
}

// MiniappOAuthAddAvatarImageResult 上传头像图片响应
type MiniappOAuthAddAvatarImageResult struct {
	BaseResponse *BaseResponseData `json:"base_response"` // 基础响应
	FileKey      *string           `json:"file_key"`      // 文件Key
	CDNURL       *string           `json:"cdn_url"`       // CDN URL
}

// MiniappGetUsageRecordResult 获取小程序使用记录响应
type MiniappGetUsageRecordResult struct {
	BaseResponse *BaseResponseData   `json:"base_response"` // 基础响应
	Result       *MiniappResult      `json:"result"`        // 业务结果
	StarList     []*MiniappUsageItem `json:"star_list"`     // 收藏列表
	HistoryList  []*MiniappUsageItem `json:"history_list"`  // 历史列表
	Status       *uint32             `json:"status"`        // 状态
}

// MiniappUsageItem 小程序条目
type MiniappUsageItem struct {
	Username    *string `json:"username"`      // 用户名
	UpdateTime  *uint32 `json:"update_time"`   // 更新时间
	VersionType *uint32 `json:"version_type"`  // 版本类型
	Order       *int64  `json:"order"`         // 排序值
	IsFromOuter *bool   `json:"is_from_outer"` // 是否来自外部
	AppDesc     *string `json:"app_desc"`      // 小程序描述
}

// MiniappBizJSAPIGetUserOpenIDResult 获取用户OpenId响应
type MiniappBizJSAPIGetUserOpenIDResult struct {
	BaseResponse   *BaseResponseData `json:"base_response"`   // 基础响应
	OpenID         *string           `json:"open_id"`         // OpenID
	Nickname       *string           `json:"nickname"`        // 昵称
	AvatarURL      *string           `json:"avatar_url"`      // 头像URL
	Signature      *string           `json:"signature"`       // 签名
	FriendRelation *uint32           `json:"friend_relation"` // 好友关系
}

// MiniappSDKOAuthAuthorizeConfirmResult SDK OAuth确认授权响应
type MiniappSDKOAuthAuthorizeConfirmResult struct {
	BaseResponse           *BaseResponseData `json:"base_response"`             // 基础响应
	RedirectURL            *string           `json:"redirect_url"`              // 重定向URL
	Token                  *string           `json:"token"`                     // Token
	UserConfirmRedirectURL *string           `json:"user_confirm_redirect_url"` // 用户确认重定向URL
	UserConfirmWording     *string           `json:"user_confirm_wording"`      // 用户确认文案
}
