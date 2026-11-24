package official

// urlRequest 保存网页或文章地址，不改写查询参数
type urlRequest struct {
	URL string `json:"url"` // 完整地址
}

// jsapiRequest 使用 Core 实际公开的 JSON 字段
type jsapiRequest struct {
	URL             string   `json:"url"`              // 页面地址
	AppID           string   `json:"appid"`            // 公众号应用标识
	JSAPIList       []string `json:"jsapi_list"`       // 待验证列表
	Timestamp       string   `json:"timestamp"`        // 签名时间
	NonceString     string   `json:"nonce_string"`     // 签名随机串
	Signature       string   `json:"signature"`        // 签名
	SignatureMethod string   `json:"signature_method"` // 签名算法
	Scene           uint32   `json:"scene"`            // 原始场景值
	SourceAppID     string   `json:"source_app_id"`    // 来源应用标识
	TagNameList     [][]byte `json:"tag_name_list"`    // Base64 编码的标签字节
}

// oauthRequest 保存 OAuth 授权参数
type oauthRequest struct {
	URL         string `json:"url"`          // 授权页面地址
	AppID       string `json:"appid"`        // 公众号应用标识
	Scope       string `json:"scope"`        // 授权范围
	State       string `json:"state"`        // 状态原文
	BizUsername string `json:"biz_username"` // 业务用户名
}
