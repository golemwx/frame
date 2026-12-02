package miniapp

import (
	basev3 "github.com/golemwx/core/proto/generate/base/v3"
	miniappv3 "github.com/golemwx/core/proto/generate/miniapp/v3"
	service "github.com/golemwx/core/service/miniapp"
	coreport "github.com/golemwx/frame/internal/coreport"
	wrapperspb "google.golang.org/protobuf/types/known/wrapperspb"
)

// convertBaseResponseData 转换原始字段并保留指针存在性
func convertBaseResponseData(source *basev3.BaseResponse) *coreport.BaseResponseData {
	if source == nil {
		return nil
	}
	return &coreport.BaseResponseData{
		Code:    source.Code,
		Message: convertStringValue(source.Message),
	}
}

// convertMiniappBizJSAPIGetUserOpenIDResult 转换原始字段并保留指针存在性
func convertMiniappBizJSAPIGetUserOpenIDResult(source *miniappv3.BizJSAPIGetUserOpenIDResponse) *coreport.MiniappBizJSAPIGetUserOpenIDResult {
	if source == nil {
		return nil
	}
	return &coreport.MiniappBizJSAPIGetUserOpenIDResult{
		BaseResponse:   convertBaseResponseData(source.BaseResponse),
		OpenID:         source.OpenID,
		Nickname:       source.Nickname,
		AvatarURL:      source.AvatarURL,
		Signature:      source.Signature,
		FriendRelation: source.FriendRelation,
	}
}

// convertMiniappCheckVerifyCodeResult 转换原始字段并保留指针存在性
func convertMiniappCheckVerifyCodeResult(source *miniappv3.CheckVerifyCodeResponse) *coreport.MiniappCheckVerifyCodeResult {
	if source == nil {
		return nil
	}
	return &coreport.MiniappCheckVerifyCodeResult{
		BaseResponse:  convertBaseResponseData(source.BaseResponse),
		Status:        source.Status,
		EncryptedData: source.EncryptedData,
		IV:            source.Iv,
		ShowMobile:    source.ShowMobile,
		CloudID:       source.CloudID,
	}
}

// convertMiniappGetRuntimeSessionResult 转换原始字段并保留指针存在性
func convertMiniappGetRuntimeSessionResult(source *miniappv3.GetRuntimeSessionResponse) *coreport.MiniappGetRuntimeSessionResult {
	if source == nil {
		return nil
	}
	return &coreport.MiniappGetRuntimeSessionResult{
		BaseResponse: convertBaseResponseData(source.BaseResponse),
		SessionID:    source.SessionID,
		Expire:       source.Expire,
	}
}

// convertMiniappGetUsageRecordResult 转换原始字段并保留指针存在性
func convertMiniappGetUsageRecordResult(source *miniappv3.GetUsageRecordResponse) *coreport.MiniappGetUsageRecordResult {
	if source == nil {
		return nil
	}
	return &coreport.MiniappGetUsageRecordResult{
		BaseResponse: convertBaseResponseData(source.BaseResponse),
		Result:       convertMiniappResult(source.Result),
		StarList:     sliceListPtrminiapp_v3_GetUsageRecordResponseItemToListPtrMiniappUsageItem(source.StarList),
		HistoryList:  sliceListPtrminiapp_v3_GetUsageRecordResponseItemToListPtrMiniappUsageItem(source.HistoryList),
		Status:       source.Status,
	}
}

// convertMiniappJSLoginResult 转换原始字段并保留指针存在性
func convertMiniappJSLoginResult(source *miniappv3.JSLoginResponse) *coreport.MiniappJSLoginResult {
	if source == nil {
		return nil
	}
	return &coreport.MiniappJSLoginResult{
		BaseResponse:  convertBaseResponseData(source.BaseResponse),
		JSAPIResult:   convertMiniappResult(source.JsapiResult),
		Code:          source.Code,
		ScopeInfo:     convertMiniappScopeInfo(source.ScopeInfo),
		AppName:       source.AppName,
		AppIcon:       source.AppIcon,
		OpenID:        source.Openid,
		SessionKey:    source.SessionKey,
		SessionTicket: source.SessionTicket,
		Lifespan:      source.Lifespan,
		State:         source.State,
		Signature:     source.Signature,
	}
}

// convertMiniappJSOperateResult 转换原始字段并保留指针存在性
func convertMiniappJSOperateResult(source *miniappv3.JSOperateResponse) *coreport.MiniappJSOperateResult {
	if source == nil {
		return nil
	}
	return &coreport.MiniappJSOperateResult{
		BaseResponse:  convertBaseResponseData(source.BaseResponse),
		JSAPIResult:   convertMiniappResult(source.JsapiResult),
		Data:          source.Data,
		ScopeInfo:     convertMiniappScopeInfo(source.ScopeInfo),
		AppName:       source.AppName,
		AppIcon:       source.AppIcon,
		CancelWording: source.CancelWording,
		AllowWording:  source.AllowWording,
		ApplyWording:  source.ApplyWording,
	}
}

// convertMiniappOAuthAddAvatarImageResult 转换原始字段并保留指针存在性
func convertMiniappOAuthAddAvatarImageResult(source *miniappv3.OAuthAddAvatarImageResponse) *coreport.MiniappOAuthAddAvatarImageResult {
	if source == nil {
		return nil
	}
	return &coreport.MiniappOAuthAddAvatarImageResult{
		BaseResponse: convertBaseResponseData(source.BaseResponse),
		FileKey:      source.FileKey,
		CDNURL:       source.CdnURL,
	}
}

// convertMiniappOAuthGetRandomAvatarResult 转换原始字段并保留指针存在性
func convertMiniappOAuthGetRandomAvatarResult(source *miniappv3.OAuthGetRandomAvatarResponse) *coreport.MiniappOAuthGetRandomAvatarResult {
	if source == nil {
		return nil
	}
	return &coreport.MiniappOAuthGetRandomAvatarResult{
		BaseResponse: convertBaseResponseData(source.BaseResponse),
		Nickname:     source.Nickname,
		AvatarURL:    source.AvatarURL,
		FileKey:      source.FileKey,
	}
}

// convertMiniappPhoneItem 转换原始字段并保留指针存在性
func convertMiniappPhoneItem(source *service.PhoneItem) *coreport.MiniappPhoneItem {
	if source == nil {
		return nil
	}
	return &coreport.MiniappPhoneItem{
		Mobile:        source.Mobile,
		ShowMobile:    source.ShowMobile,
		NeedAuth:      source.NeedAuth,
		AllowSendSMS:  source.AllowSendSMS,
		EncryptedData: source.EncryptedData,
		IV:            source.IV,
		IsWechat:      source.IsWechat,
		IsCheck:       source.IsCheck,
	}
}

// convertMiniappPostVerifyCodeResult 转换原始字段并保留指针存在性
func convertMiniappPostVerifyCodeResult(source *miniappv3.PostVerifyCodeResponse) *coreport.MiniappPostVerifyCodeResult {
	if source == nil {
		return nil
	}
	return &coreport.MiniappPostVerifyCodeResult{
		BaseResponse: convertBaseResponseData(source.BaseResponse),
		Status:       source.Status,
	}
}

// convertMiniappResult 转换原始字段并保留指针存在性
func convertMiniappResult(source *miniappv3.Result) *coreport.MiniappResult {
	if source == nil {
		return nil
	}
	return &coreport.MiniappResult{
		Code:  source.Code,
		Error: source.Error,
	}
}

// convertMiniappSDKOAuthAuthorizeConfirmResult 转换原始字段并保留指针存在性
func convertMiniappSDKOAuthAuthorizeConfirmResult(source *miniappv3.SDKOAuthAuthorizeConfirmResponse) *coreport.MiniappSDKOAuthAuthorizeConfirmResult {
	if source == nil {
		return nil
	}
	return &coreport.MiniappSDKOAuthAuthorizeConfirmResult{
		BaseResponse:           convertBaseResponseData(source.BaseResponse),
		RedirectURL:            source.RedirectURL,
		Token:                  source.Token,
		UserConfirmRedirectURL: source.UserConfirmRedirectURL,
		UserConfirmWording:     source.UserConfirmWording,
	}
}

// convertMiniappScopeInfo 转换原始字段并保留指针存在性
func convertMiniappScopeInfo(source *miniappv3.ScopeInfo) *coreport.MiniappScopeInfo {
	if source == nil {
		return nil
	}
	return &coreport.MiniappScopeInfo{
		Scope:           source.Scope,
		Description:     source.Description,
		AuthState:       source.AuthState,
		ExtendDesc:      source.ExtendDesc,
		AuthDescription: source.AuthDescription,
	}
}

// convertMiniappUsageItem 转换原始字段并保留指针存在性
func convertMiniappUsageItem(source *miniappv3.GetUsageRecordResponseItem) *coreport.MiniappUsageItem {
	if source == nil {
		return nil
	}
	return &coreport.MiniappUsageItem{
		Username:    source.Username,
		UpdateTime:  source.UpdateTime,
		VersionType: source.VersionType,
		Order:       source.Order,
		IsFromOuter: source.IsFromOuter,
		AppDesc:     source.AppDesc,
	}
}

// convertStringValue 转换原始字段并保留指针存在性
func convertStringValue(source *wrapperspb.StringValue) *coreport.StringValue {
	if source == nil {
		return nil
	}
	return &coreport.StringValue{
		Value: source.Value,
	}
}

// sliceListPtrminiapp_v3_GetUsageRecordResponseItemToListPtrMiniappUsageItem 转换列表并保留缺失列表
func sliceListPtrminiapp_v3_GetUsageRecordResponseItemToListPtrMiniappUsageItem(source []*miniappv3.GetUsageRecordResponseItem) []*coreport.MiniappUsageItem {
	if source == nil {
		return nil
	}
	result := make([]*coreport.MiniappUsageItem, len(source))
	for index, item := range source {
		result[index] = convertMiniappUsageItem(item)
	}
	return result
}

// sliceListminiapp_PhoneItemToListMiniappPhoneItem 转换列表并保留缺失列表
func sliceListminiapp_PhoneItemToListMiniappPhoneItem(source []service.PhoneItem) []coreport.MiniappPhoneItem {
	if source == nil {
		return nil
	}
	result := make([]coreport.MiniappPhoneItem, len(source))
	for index, item := range source {
		result[index] = *convertMiniappPhoneItem(&item)
	}
	return result
}

// toCoreOauthSdkAppParams 转换原始字段并保留指针存在性
func toCoreOauthSdkAppParams(source *coreport.MiniappOauthSdkAppParams) *service.OauthSdkAppParams {
	if source == nil {
		return nil
	}
	return &service.OauthSdkAppParams{
		AppID:       source.AppID,
		AvatarID:    source.AvatarID,
		State:       source.State,
		PackageName: source.PackageName,
	}
}

// toCoreSessionQRCodeParams 转换原始字段并保留指针存在性
func toCoreSessionQRCodeParams(source *coreport.MiniappSessionQRCodeParams) *service.SessionQRCodeParams {
	if source == nil {
		return nil
	}
	return &service.SessionQRCodeParams{
		AppID:     source.AppID,
		SessionID: source.SessionID,
		Timestamp: source.Timestamp,
		NonceStr:  source.NonceStr,
		Package:   source.Package,
		PaySign:   source.PaySign,
	}
}

// toCoreThirdAppGrantParams 转换原始字段并保留指针存在性
func toCoreThirdAppGrantParams(source *coreport.MiniappThirdAppGrantParams) *service.ThirdAppGrantParams {
	if source == nil {
		return nil
	}
	return &service.ThirdAppGrantParams{
		AppID: source.AppID,
		URL:   source.URL,
	}
}
