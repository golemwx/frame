package official

import (
	"context"

	"github.com/golemwx/frame/internal/coreport"
	"github.com/golemwx/frame/internal/host"
	"github.com/golemwx/frame/internal/util"
	officialtype "github.com/golemwx/sdk/types/official"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

// MpGetA8Key 获取公众号 A8Key 并转换授权范围与请求头
func (service *Service) MpGetA8Key(ctx context.Context, url string) (*officialtype.A8KeyResult, error) {
	if err := service.ready(ctx); err != nil {
		return nil, err
	}

	result, err := service.core.MpGetA8Key(ctx, url)
	if err != nil {
		return nil, host.StatusError(err)
	}
	if err := checkBase(result.BaseResponse); err != nil {
		return nil, err
	}
	return convertA8Key(result)
}

// JSAPIPreVerify 预验证公众号 JSAPI 并转换签名响应
func (service *Service) JSAPIPreVerify(
	ctx context.Context,
	params *officialtype.JSAPIPreVerifyParams,
) (*officialtype.JSAPIPreVerifyResult, error) {
	if err := service.ready(ctx); err != nil {
		return nil, err
	}
	if params == nil {
		return nil, status.Error(codes.InvalidArgument, "JSAPI 预验证参数不能为空")
	}

	result, err := service.core.JSAPIPreVerify(ctx, toCoreJSAPIPreVerifyParams(params))
	if err != nil {
		return nil, host.StatusError(err)
	}
	if err := checkBase(result.BaseResponse); err != nil {
		return nil, err
	}
	if result.JSAPIResult != nil && result.JSAPIResult.Code != nil && *result.JSAPIResult.Code != 0 {
		return nil, status.Error(codes.Unknown, "Core 公众号 JSAPI 预验证失败")
	}

	converted := &officialtype.JSAPIPreVerifyResult{
		VerifyInfoList: cloneStrings(result.VerifyInfoList),
		DomainPathList: cloneStrings(result.DomainPathList),
		AppAvatarURL:   util.DerefOr(result.AppAvatarURL, ""),
		AppNickname:    util.DerefOr(result.AppNickname, ""),
	}
	if result.JSAPIResult != nil {
		converted.JsapiResult = &officialtype.JSAPIResult{
			Code:  util.DerefOr(result.JSAPIResult.Code, int32(0)),
			Error: util.DerefOr(result.JSAPIResult.Error, ""),
			JSON:  util.DerefOr(result.JSAPIResult.Json, ""),
		}
	}
	return converted, nil
}

// OauthAuthorize 发起公众号 OAuth 授权并转换可选状态
func (service *Service) OauthAuthorize(
	ctx context.Context,
	params *officialtype.OAuthParams,
) (*officialtype.OAuthResult, error) {
	if err := service.ready(ctx); err != nil {
		return nil, err
	}
	if params == nil {
		return nil, status.Error(codes.InvalidArgument, "OAuth 授权参数不能为空")
	}

	result, err := service.core.OauthAuthorize(ctx, toCoreOAuthParams(params))
	if err != nil {
		return nil, host.StatusError(err)
	}
	if err := checkBase(result.BaseResponse); err != nil {
		return nil, err
	}
	return &officialtype.OAuthResult{
		ScopeList:               cloneByteSlices(result.ScopeList),
		AppName:                 util.DerefOr(result.AppName, ""),
		AppIconURL:              util.DerefOr(result.AppIconURL, ""),
		RedirectURL:             util.DerefOr(result.RedirectURL, ""),
		IsRecentHasAuth:         util.DerefOr(result.IsRecentHasAuth, false),
		IsSilentAuth:            util.DerefOr(result.IsSilentAuth, false),
		IsCallServerWhenConfirm: util.DerefOr(result.IsCallServerWhenConfirm, false),
	}, nil
}

// convertA8Key 校验并转换公众号 A8Key 的权限、范围和请求头
func convertA8Key(result coreport.OfficialGetA8KeyResult) (*officialtype.A8KeyResult, error) {
	if err := checkCount(result.ScopeCount, len(result.ScopeList)); err != nil {
		return nil, err
	}
	if err := checkCount(result.HTTPHeaderCount, len(result.HTTPHeaderList)); err != nil {
		return nil, err
	}

	converted := &officialtype.A8KeyResult{
		FullURL:        util.DerefOr(result.FullURL, ""),
		A8Key:          util.DerefOr(result.A8Key, ""),
		ActionCode:     util.DerefOr(result.ActionCode, ""),
		Title:          util.DerefOr(result.Title, ""),
		Content:        util.DerefOr(result.Content, ""),
		Username:       util.DerefOr(result.UserName, ""),
		ShareURL:       util.DerefOr(result.ShareURL, ""),
		AntispamTicket: util.DerefOr(result.AntispamTicket, ""),
		Ssid:           util.DerefOr(result.SSID, ""),
		Mid:            util.DerefOr(result.MID, ""),
		Wording:        util.DerefOr(result.Wording, ""),
		Avatar:         util.DerefOr(result.Avatar, ""),
		MenuWording:    util.DerefOr(result.MenuWording, ""),
	}
	if result.JSAPIPermission != nil {
		converted.JsapiPermission = &officialtype.JSAPIPermission{
			Value1: util.DerefOr(result.JSAPIPermission.Value1, uint32(0)),
			Value2: util.DerefOr(result.JSAPIPermission.Value2, uint32(0)),
			Value3: util.DerefOr(result.JSAPIPermission.Value3, uint32(0)),
			Value4: util.DerefOr(result.JSAPIPermission.Value4, uint32(0)),
		}
	}
	if result.ScopeList != nil {
		scopes := make([]*officialtype.ScopeInfo, len(result.ScopeList))
		for index, scope := range result.ScopeList {
			if scope == nil {
				return nil, status.Error(codes.Internal, "Core 公众号 A8Key 授权范围包含空项")
			}
			if err := checkCount(scope.APICount, len(scope.APIList)); err != nil {
				return nil, err
			}
			var apis []string
			if scope.APIList != nil {
				apis = make([]string, len(scope.APIList))
				for apiIndex, api := range scope.APIList {
					if api == nil {
						return nil, status.Error(codes.Internal, "Core 公众号 A8Key API 列表包含空项")
					}
					apis[apiIndex] = api.Value
				}
			}
			scopes[index] = &officialtype.ScopeInfo{
				Scope:       util.DerefOr(scope.Scope, ""),
				Status:      util.DerefOr(scope.ScopeStatus, uint32(0)),
				Description: util.DerefOr(scope.ScopeDescription, ""),
				Apis:        apis,
			}
		}
		converted.Scopes = scopes
	}
	if result.HTTPHeaderList != nil {
		headers := make([]*officialtype.HTTPHeader, len(result.HTTPHeaderList))
		for index, header := range result.HTTPHeaderList {
			if header == nil {
				return nil, status.Error(codes.Internal, "Core 公众号 A8Key HTTP 头包含空项")
			}
			headers[index] = &officialtype.HTTPHeader{
				Key:   util.DerefOr(header.Key, ""),
				Value: util.DerefOr(header.Value, ""),
			}
		}
		converted.HTTPHeaders = headers
	}
	return converted, nil
}

// toCoreJSAPIPreVerifyParams 将 SDK 预验证参数转换为共享 Core 参数
func toCoreJSAPIPreVerifyParams(params *officialtype.JSAPIPreVerifyParams) coreport.OfficialJSAPIPreVerifyParams {
	return coreport.OfficialJSAPIPreVerifyParams{
		URL:             params.GetURL(),
		AppID:           params.GetAppID(),
		JSAPIList:       cloneStrings(params.GetJsapiList()),
		Timestamp:       params.GetTimestamp(),
		NonceString:     params.GetNonceString(),
		Signature:       params.GetSignature(),
		SignatureMethod: params.GetSignatureMethod(),
		Scene:           params.GetScene(),
		SourceAppID:     params.GetSourceAppID(),
		TagNameList:     cloneByteSlices(params.GetTagNames()),
	}
}

// toCoreOAuthParams 将 SDK OAuth 参数转换为共享 Core 参数
func toCoreOAuthParams(params *officialtype.OAuthParams) coreport.OfficialOAuthParams {
	return coreport.OfficialOAuthParams{
		URL:         params.GetURL(),
		AppID:       params.GetAppID(),
		Scope:       params.GetScope(),
		State:       params.GetState(),
		BizUsername: params.GetBizUsername(),
	}
}
