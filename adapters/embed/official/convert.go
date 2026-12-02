package official

import (
	basev3 "github.com/golemwx/core/proto/generate/base/v3"
	contactv3 "github.com/golemwx/core/proto/generate/contact/v3"
	officialv3 "github.com/golemwx/core/proto/generate/official/v3"
	service "github.com/golemwx/core/service/official"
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

// convertBufferData 转换原始字段并保留指针存在性
func convertBufferData(source *basev3.Buffer) *coreport.BufferData {
	if source == nil {
		return nil
	}
	return &coreport.BufferData{
		Size: source.Size,
		Data: source.Data,
	}
}

// convertOfficialArticleResult 转换原始字段并保留指针存在性
func convertOfficialArticleResult(source *service.ArticleResult) *coreport.OfficialArticleResult {
	if source == nil {
		return nil
	}
	return &coreport.OfficialArticleResult{
		ResponseBody: source.ResponseBody,
	}
}

// convertOfficialGetA8KeyResult 转换原始字段并保留指针存在性
func convertOfficialGetA8KeyResult(source *officialv3.GetA8KeyResponse) *coreport.OfficialGetA8KeyResult {
	if source == nil {
		return nil
	}
	return &coreport.OfficialGetA8KeyResult{
		BaseResponse:      convertBaseResponseData(source.BaseResponse),
		FullURL:           source.FullURL,
		A8Key:             source.A8Key,
		ActionCode:        source.ActionCode,
		Title:             source.Title,
		Content:           source.Content,
		JSAPIPermission:   convertOfficialJSAPIPermission(source.JsapiPermission),
		GeneralControl:    convertUInt32Value(source.GeneralControl),
		UserName:          source.UserName,
		ShareURL:          source.ShareURL,
		ScopeCount:        source.ScopeCount,
		ScopeList:         sliceListPtrofficial_v3_GetA8KeyResponseBizScopeInfoToListPtrOfficialScopeInfo(source.ScopeList),
		AntispamTicket:    source.AntispamTicket,
		SSID:              source.Ssid,
		MID:               source.Mid,
		DeepLink:          convertUInt64Value(source.DeepLink),
		JSAPIControlBytes: convertBufferData(source.JsapiControlBytes),
		HTTPHeaderCount:   source.HTTPHeaderCount,
		HTTPHeaderList:    sliceListPtrofficial_v3_GetA8KeyResponseHTTPHeaderToListPtrOfficialHTTPHeader(source.HTTPHeaderList),
		Wording:           source.Wording,
		Avatar:            source.Avatar,
		Cookie:            convertBufferData(source.Cookie),
		MenuWording:       source.MenuWording,
	}
}

// convertOfficialHTTPHeader 转换原始字段并保留指针存在性
func convertOfficialHTTPHeader(source *officialv3.GetA8KeyResponseHTTPHeader) *coreport.OfficialHTTPHeader {
	if source == nil {
		return nil
	}
	return &coreport.OfficialHTTPHeader{
		Key:   source.Key,
		Value: source.Value,
	}
}

// convertOfficialJSAPIPermission 转换原始字段并保留指针存在性
func convertOfficialJSAPIPermission(source *officialv3.GetA8KeyResponseJSAPIPermissionBitSet) *coreport.OfficialJSAPIPermission {
	if source == nil {
		return nil
	}
	return &coreport.OfficialJSAPIPermission{
		Value1: source.Value1,
		Value2: source.Value2,
		Value3: source.Value3,
		Value4: source.Value4,
	}
}

// convertOfficialJSAPIPreVerifyResult 转换原始字段并保留指针存在性
func convertOfficialJSAPIPreVerifyResult(source *officialv3.JSAPIPreVerifyResponse) *coreport.OfficialJSAPIPreVerifyResult {
	if source == nil {
		return nil
	}
	return &coreport.OfficialJSAPIPreVerifyResult{
		BaseResponse:   convertBaseResponseData(source.BaseResponse),
		JSAPIResult:    convertOfficialJSAPIResult(source.JsapiResult),
		VerifyInfoList: source.VerifyInfoList,
		DomainPathList: source.DomainPathList,
		AppAvatarURL:   source.AppAvatarURL,
		AppNickname:    source.AppNickname,
	}
}

// convertOfficialJSAPIResult 转换原始字段并保留指针存在性
func convertOfficialJSAPIResult(source *officialv3.JSAPIPreVerifyResponseJSAPIResult) *coreport.OfficialJSAPIResult {
	if source == nil {
		return nil
	}
	return &coreport.OfficialJSAPIResult{
		Code:  source.Code,
		Error: source.Error,
		Json:  source.JSON,
	}
}

// convertOfficialOauthAuthorizeResult 转换原始字段并保留指针存在性
func convertOfficialOauthAuthorizeResult(source *officialv3.OauthAuthorizeResponse) *coreport.OfficialOauthAuthorizeResult {
	if source == nil {
		return nil
	}
	return &coreport.OfficialOauthAuthorizeResult{
		BaseResponse:            convertBaseResponseData(source.BaseResponse),
		ScopeList:               source.ScopeList,
		AppName:                 source.AppName,
		AppIconURL:              source.AppIconURL,
		RedirectURL:             source.RedirectURL,
		IsRecentHasAuth:         source.IsRecentHasAuth,
		IsSilentAuth:            source.IsSilentAuth,
		IsCallServerWhenConfirm: source.IsCallServerWhenConfirm,
	}
}

// convertOfficialOperateResult 转换原始字段并保留指针存在性
func convertOfficialOperateResult(source *basev3.OperateResponse) *coreport.OfficialOperateResult {
	if source == nil {
		return nil
	}
	return &coreport.OfficialOperateResult{
		Code:   source.Code,
		Result: convertOperateDetails(source.Result),
	}
}

// convertOfficialScopeInfo 转换原始字段并保留指针存在性
func convertOfficialScopeInfo(source *officialv3.GetA8KeyResponseBizScopeInfo) *coreport.OfficialScopeInfo {
	if source == nil {
		return nil
	}
	return &coreport.OfficialScopeInfo{
		Scope:            source.Scope,
		ScopeStatus:      source.ScopeStatus,
		ScopeDescription: source.ScopeDescription,
		APICount:         source.APICount,
		APIList:          sliceListPtrgoogle_golang_org_protobuf_types_known_wrapperspb_StringValueToListPtrStringValue(source.APIList),
	}
}

// convertOfficialVerifyUserResult 转换原始字段并保留指针存在性
func convertOfficialVerifyUserResult(source *contactv3.VerifyUserResponse) *coreport.OfficialVerifyUserResult {
	if source == nil {
		return nil
	}
	return &coreport.OfficialVerifyUserResult{
		BaseResponse: convertBaseResponseData(source.BaseResponse),
		Username:     source.Username,
	}
}

// convertOperateDetails 转换原始字段并保留指针存在性
func convertOperateDetails(source *basev3.OperateResponseResult) *coreport.OperateDetails {
	if source == nil {
		return nil
	}
	return &coreport.OperateDetails{
		Count:    source.Count,
		Codes:    source.Codes,
		Messages: sliceListPtrbase_v3_OperateResponseResultErrorMessageToListPtrOperateErrorMessage(source.Messages),
	}
}

// convertOperateErrorMessage 转换原始字段并保留指针存在性
func convertOperateErrorMessage(source *basev3.OperateResponseResultErrorMessage) *coreport.OperateErrorMessage {
	if source == nil {
		return nil
	}
	return &coreport.OperateErrorMessage{
		Content: source.Content,
		Title:   source.Title,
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

// convertUInt32Value 转换原始字段并保留指针存在性
func convertUInt32Value(source *wrapperspb.UInt32Value) *coreport.UInt32Value {
	if source == nil {
		return nil
	}
	return &coreport.UInt32Value{
		Value: source.Value,
	}
}

// convertUInt64Value 转换原始字段并保留指针存在性
func convertUInt64Value(source *wrapperspb.UInt64Value) *coreport.UInt64Value {
	if source == nil {
		return nil
	}
	return &coreport.UInt64Value{
		Value: source.Value,
	}
}

// sliceListPtrbase_v3_OperateResponseResultErrorMessageToListPtrOperateErrorMessage 转换列表并保留缺失列表
func sliceListPtrbase_v3_OperateResponseResultErrorMessageToListPtrOperateErrorMessage(source []*basev3.OperateResponseResultErrorMessage) []*coreport.OperateErrorMessage {
	if source == nil {
		return nil
	}
	result := make([]*coreport.OperateErrorMessage, len(source))
	for index, item := range source {
		result[index] = convertOperateErrorMessage(item)
	}
	return result
}

// sliceListPtrgoogle_golang_org_protobuf_types_known_wrapperspb_StringValueToListPtrStringValue 转换列表并保留缺失列表
func sliceListPtrgoogle_golang_org_protobuf_types_known_wrapperspb_StringValueToListPtrStringValue(source []*wrapperspb.StringValue) []*coreport.StringValue {
	if source == nil {
		return nil
	}
	result := make([]*coreport.StringValue, len(source))
	for index, item := range source {
		result[index] = convertStringValue(item)
	}
	return result
}

// sliceListPtrofficial_v3_GetA8KeyResponseBizScopeInfoToListPtrOfficialScopeInfo 转换列表并保留缺失列表
func sliceListPtrofficial_v3_GetA8KeyResponseBizScopeInfoToListPtrOfficialScopeInfo(source []*officialv3.GetA8KeyResponseBizScopeInfo) []*coreport.OfficialScopeInfo {
	if source == nil {
		return nil
	}
	result := make([]*coreport.OfficialScopeInfo, len(source))
	for index, item := range source {
		result[index] = convertOfficialScopeInfo(item)
	}
	return result
}

// sliceListPtrofficial_v3_GetA8KeyResponseHTTPHeaderToListPtrOfficialHTTPHeader 转换列表并保留缺失列表
func sliceListPtrofficial_v3_GetA8KeyResponseHTTPHeaderToListPtrOfficialHTTPHeader(source []*officialv3.GetA8KeyResponseHTTPHeader) []*coreport.OfficialHTTPHeader {
	if source == nil {
		return nil
	}
	result := make([]*coreport.OfficialHTTPHeader, len(source))
	for index, item := range source {
		result[index] = convertOfficialHTTPHeader(item)
	}
	return result
}

// toCoreJSAPIPreVerifyParams 转换原始字段并保留指针存在性
func toCoreJSAPIPreVerifyParams(source *coreport.OfficialJSAPIPreVerifyParams) *service.JSAPIPreVerifyParams {
	if source == nil {
		return nil
	}
	return &service.JSAPIPreVerifyParams{
		URL:             source.URL,
		AppID:           source.AppID,
		JSAPIList:       source.JSAPIList,
		Timestamp:       source.Timestamp,
		NonceString:     source.NonceString,
		Signature:       source.Signature,
		SignatureMethod: source.SignatureMethod,
		Scene:           source.Scene,
		SourceAppID:     source.SourceAppID,
		TagNameList:     source.TagNameList,
	}
}

// toCoreOAuthParams 转换原始字段并保留指针存在性
func toCoreOAuthParams(source *coreport.OfficialOAuthParams) *service.OAuthParams {
	if source == nil {
		return nil
	}
	return &service.OAuthParams{
		URL:         source.URL,
		AppID:       source.AppID,
		Scope:       source.Scope,
		State:       source.State,
		BizUsername: source.BizUsername,
	}
}
