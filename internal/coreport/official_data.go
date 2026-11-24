package coreport

// OfficialVerifyUserResult 关注公众号响应
type OfficialVerifyUserResult struct {
	BaseResponse *BaseResponseData `json:"base_response"` // 基础响应
	Username     *string           `json:"username"`      // 用户名
}

// OfficialOperateResult 取消关注公众号的操作日志响应
type OfficialOperateResult struct {
	Code   *int32          `json:"code"`   // 返回码
	Result *OperateDetails `json:"result"` // 逐项操作结果
}

// OfficialGetA8KeyResult 获取公众号A8Key响应
type OfficialGetA8KeyResult struct {
	BaseResponse      *BaseResponseData        `json:"base_response"`       // 基础响应
	FullURL           *string                  `json:"full_url"`            // 完整URL
	A8Key             *string                  `json:"a8_key"`              // A8密钥
	ActionCode        *string                  `json:"action_code"`         // 动作码
	Title             *string                  `json:"title"`               // 标题
	Content           *string                  `json:"content"`             // 内容
	JSAPIPermission   *OfficialJSAPIPermission `json:"jsapi_permission"`    // JSAPI权限位集
	GeneralControl    *UInt32Value             `json:"general_control"`     // 通用控制值
	UserName          *string                  `json:"user_name"`           // 用户名
	ShareURL          *string                  `json:"share_url"`           // 分享URL
	ScopeCount        *uint32                  `json:"scope_count"`         // 授权范围数量
	ScopeList         []*OfficialScopeInfo     `json:"scope_list"`          // 授权范围列表
	AntispamTicket    *string                  `json:"antispam_ticket"`     // 反垃圾票据
	SSID              *string                  `json:"ssid"`                // SSID
	MID               *string                  `json:"mid"`                 // MID
	DeepLink          *UInt64Value             `json:"deep_link"`           // Deep Link
	JSAPIControlBytes *BufferData              `json:"jsapi_control_bytes"` // JSAPI控制字节流
	HTTPHeaderCount   *uint32                  `json:"http_header_count"`   // HTTP头数量
	HTTPHeaderList    []*OfficialHTTPHeader    `json:"http_header_list"`    // HTTP头列表
	Wording           *string                  `json:"wording"`             // 文案
	Avatar            *string                  `json:"avatar"`              // 头像URL
	Cookie            *BufferData              `json:"cookie"`              // Cookie
	MenuWording       *string                  `json:"menu_wording"`        // 菜单文案
}

// OfficialJSAPIPermission JSAPI权限位集
type OfficialJSAPIPermission struct {
	Value1 *uint32 `json:"value1"` // 权限值1
	Value2 *uint32 `json:"value2"` // 权限值2
	Value3 *uint32 `json:"value3"` // 权限值3
	Value4 *uint32 `json:"value4"` // 权限值4
}

// OfficialScopeInfo 业务授权范围信息
type OfficialScopeInfo struct {
	Scope            *string        `json:"scope"`             // 授权范围
	ScopeStatus      *uint32        `json:"scope_status"`      // 授权范围状态
	ScopeDescription *string        `json:"scope_description"` // 授权范围说明
	APICount         *uint32        `json:"api_count"`         // API数量
	APIList          []*StringValue `json:"api_list"`          // API列表
}

// OfficialHTTPHeader HTTP头
type OfficialHTTPHeader struct {
	Key   *string `json:"key"`   // 键
	Value *string `json:"value"` // 值
}

// OfficialJSAPIPreVerifyResult JSAPI预验证响应
type OfficialJSAPIPreVerifyResult struct {
	BaseResponse   *BaseResponseData    `json:"base_response"`    // 基础响应
	JSAPIResult    *OfficialJSAPIResult `json:"jsapi_result"`     // JSAPI基础响应
	VerifyInfoList []string             `json:"verify_info_list"` // 验证信息列表
	DomainPathList []string             `json:"domain_path_list"` // 域名路径列表
	AppAvatarURL   *string              `json:"app_avatar_url"`   // App头像URL
	AppNickname    *string              `json:"app_nickname"`     // App昵称
}

// OfficialJSAPIResult JSAPI基础响应
type OfficialJSAPIResult struct {
	Code  *int32  `json:"code"`  // 返回码
	Error *string `json:"error"` // 错误信息
	Json  *string `json:"json"`  // 微信响应JSON
}

// OfficialOauthAuthorizeResult OAuth授权响应
type OfficialOauthAuthorizeResult struct {
	BaseResponse            *BaseResponseData `json:"base_response"`               // 基础响应
	ScopeList               [][]byte          `json:"scope_list"`                  // 授权范围列表
	AppName                 *string           `json:"app_name"`                    // App名称
	AppIconURL              *string           `json:"app_icon_url"`                // App图标URL
	RedirectURL             *string           `json:"redirect_url"`                // 重定向URL
	IsRecentHasAuth         *bool             `json:"is_recent_has_auth"`          // 最近是否有授权
	IsSilentAuth            *bool             `json:"is_silent_auth"`              // 是否静默授权
	IsCallServerWhenConfirm *bool             `json:"is_call_server_when_confirm"` // 确认时是否调用服务器
}
