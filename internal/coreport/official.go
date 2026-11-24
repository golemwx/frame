package coreport

import "context"

// OfficialJSAPIPreVerifyParams 保存公众号 JSAPI 预验证请求
type OfficialJSAPIPreVerifyParams struct {
	URL             string   // 待验证页面地址
	AppID           string   // 公众号应用标识
	JSAPIList       []string // 待验证 JSAPI 列表
	Timestamp       string   // 签名时间
	NonceString     string   // 签名随机串
	Signature       string   // 签名
	SignatureMethod string   // 签名算法
	Scene           uint32   // Core 原始场景值
	SourceAppID     string   // 来源应用标识
	TagNameList     [][]byte // 标签名原始字节列表
}

// OfficialOAuthParams 保存公众号 OAuth 授权请求
type OfficialOAuthParams struct {
	URL         string // 授权页面地址
	AppID       string // 公众号应用标识
	Scope       string // 授权范围
	State       string // 授权状态原文
	BizUsername string // 业务用户名
}

// OfficialArticleResult 保存 Core 返回的文章操作响应字符串
type OfficialArticleResult struct {
	ResponseBody string // Core 返回的响应正文
}

// Official 提供公众号关注、授权及文章操作
type Official interface {
	// Follow 关注公众号
	Follow(ctx context.Context, username string) (OfficialVerifyUserResult, error)

	// Quit 取消关注公众号
	Quit(ctx context.Context, username string) (OfficialOperateResult, error)

	// MpGetA8Key 获取公众号 A8Key
	MpGetA8Key(ctx context.Context, url string) (OfficialGetA8KeyResult, error)

	// JSAPIPreVerify 预验证公众号 JSAPI
	JSAPIPreVerify(ctx context.Context, params OfficialJSAPIPreVerifyParams) (OfficialJSAPIPreVerifyResult, error)

	// OauthAuthorize 发起公众号 OAuth 授权
	OauthAuthorize(ctx context.Context, params OfficialOAuthParams) (OfficialOauthAuthorizeResult, error)

	// ReadArticle 上报公众号文章阅读
	ReadArticle(ctx context.Context, url string) (OfficialArticleResult, error)

	// LikeArticle 点赞公众号文章
	LikeArticle(ctx context.Context, url string) (OfficialArticleResult, error)
}
