package official

import (
	"context"
	"net/http"

	"github.com/golemwx/frame/internal/coreport"
)

// MpGetA8Key 获取公众号网页授权信息
func (c *Client) MpGetA8Key(ctx context.Context, address string) (coreport.OfficialGetA8KeyResult, error) {
	var result coreport.OfficialGetA8KeyResult
	if err := c.client.DoJSON(ctx, http.MethodPost, "/api/official/a8key", nil, urlRequest{URL: address}, &result); err != nil {
		return result, err
	}
	return result, checkBase("official.MpGetA8Key", result.BaseResponse)
}

// JSAPIPreVerify 原样提交签名参数和标签字节列表
func (c *Client) JSAPIPreVerify(ctx context.Context, params coreport.OfficialJSAPIPreVerifyParams) (coreport.OfficialJSAPIPreVerifyResult, error) {
	body := jsapiRequest{
		URL: params.URL, AppID: params.AppID, JSAPIList: params.JSAPIList,
		Timestamp: params.Timestamp, NonceString: params.NonceString,
		Signature: params.Signature, SignatureMethod: params.SignatureMethod,
		Scene: params.Scene, SourceAppID: params.SourceAppID, TagNameList: params.TagNameList,
	}
	var result coreport.OfficialJSAPIPreVerifyResult
	if err := c.client.DoJSON(ctx, http.MethodPost, "/api/official/jsapi", nil, body, &result); err != nil {
		return result, err
	}
	if err := checkBase("official.JSAPIPreVerify", result.BaseResponse); err != nil {
		return result, err
	}
	if result.JSAPIResult != nil {
		message := "JSAPI 预验证失败"
		if result.JSAPIResult.Error != nil {
			message = *result.JSAPIResult.Error
		}
		return result, checkCode("official.JSAPIPreVerify", result.JSAPIResult.Code, message)
	}
	return result, nil
}

// OauthAuthorize 发起公众号 OAuth 授权并保留可选状态
func (c *Client) OauthAuthorize(ctx context.Context, params coreport.OfficialOAuthParams) (coreport.OfficialOauthAuthorizeResult, error) {
	body := oauthRequest{URL: params.URL, AppID: params.AppID, Scope: params.Scope, State: params.State, BizUsername: params.BizUsername}
	var result coreport.OfficialOauthAuthorizeResult
	if err := c.client.DoJSON(ctx, http.MethodPost, "/api/official/oauth", nil, body, &result); err != nil {
		return result, err
	}
	return result, checkBase("official.OauthAuthorize", result.BaseResponse)
}
