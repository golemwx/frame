package user

import (
	"context"
	"net/http"
	"net/url"
	"strconv"

	"github.com/golemwx/frame/internal/coreport"
)

// GetProfile 查询当前账号资料并保留原始字段
func (c *Client) GetProfile(ctx context.Context) (coreport.UserGetProfileResult, error) {
	var result coreport.UserGetProfileResult
	if err := c.client.DoJSON(ctx, http.MethodGet, "/api/user/profile", nil, nil, &result); err != nil {
		return result, err
	}
	return result, checkBase("user.GetProfile", result.BaseResponse)
}

// UpdateProfile 只修改明确提供的字段，空字符串和性别零值可传递
func (c *Client) UpdateProfile(ctx context.Context, params coreport.UserUpdateProfileParam) (coreport.UserOperateResult, error) {
	body := profileRequest{Nickname: params.Nickname, Gender: params.Gender, Country: params.Country, Province: params.Province, City: params.City, Signature: params.Signature}
	var result coreport.UserOperateResult
	if err := c.client.DoJSON(ctx, http.MethodPut, "/api/user/profile", nil, body, &result); err != nil {
		return result, err
	}
	return result, checkOperate("user.UpdateProfile", result)
}

// GetQRCode 通过查询参数传递二维码样式，包括零值
func (c *Client) GetQRCode(ctx context.Context, style uint32) (coreport.UserGetQRCodeResult, error) {
	query := url.Values{"style": {strconv.FormatUint(uint64(style), 10)}}
	var result coreport.UserGetQRCodeResult
	if err := c.client.DoJSON(ctx, http.MethodGet, "/api/user/qrcode", query, nil, &result); err != nil {
		return result, err
	}
	return result, checkBase("user.GetQRCode", result.BaseResponse)
}

// SetPrivacy 明确传递隐私值，不省略零值
func (c *Client) SetPrivacy(ctx context.Context, function, value int32) (coreport.UserOperateResult, error) {
	var result coreport.UserOperateResult
	if err := c.client.DoJSON(ctx, http.MethodPut, "/api/user/privacy", nil, privacyRequest{Function: function, Value: value}, &result); err != nil {
		return result, err
	}
	return result, checkOperate("user.SetPrivacy", result)
}

// SetAlias 提交微信号原文且不重试
func (c *Client) SetAlias(ctx context.Context, alias string) (coreport.UserGeneralSetResult, error) {
	var result coreport.UserGeneralSetResult
	if err := c.client.DoJSON(ctx, http.MethodPut, "/api/user/alias", nil, aliasRequest{Alias: alias}, &result); err != nil {
		return result, err
	}
	return result, checkBase("user.SetAlias", result.BaseResponse)
}
