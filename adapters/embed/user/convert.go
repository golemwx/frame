package user

import (
	basev3 "github.com/golemwx/core/proto/generate/base/v3"
	contactv3 "github.com/golemwx/core/proto/generate/contact/v3"
	messagev3 "github.com/golemwx/core/proto/generate/message/v3"
	userv3 "github.com/golemwx/core/proto/generate/user/v3"
	service "github.com/golemwx/core/service/user"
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

// convertEventDisturbSetting 转换原始字段并保留指针存在性
func convertEventDisturbSetting(source *messagev3.DisturbSetting) *coreport.EventDisturbSetting {
	if source == nil {
		return nil
	}
	return &coreport.EventDisturbSetting{
		NightSetting:  source.NightSetting,
		NightTime:     convertEventDisturbSettingTimeSpan(source.NightTime),
		AllDaySetting: source.AllDaySetting,
		AllDayTime:    convertEventDisturbSettingTimeSpan(source.AllDayTime),
	}
}

// convertEventDisturbSettingTimeSpan 转换原始字段并保留指针存在性
func convertEventDisturbSettingTimeSpan(source *messagev3.DisturbSettingTimeSpan) *coreport.EventDisturbSettingTimeSpan {
	if source == nil {
		return nil
	}
	return &coreport.EventDisturbSettingTimeSpan{
		BeginHour: source.BeginHour,
		BeginMin:  source.BeginMin,
		EndHour:   source.EndHour,
		EndMin:    source.EndMin,
	}
}

// convertEventLinkedinContactItem 转换原始字段并保留指针存在性
func convertEventLinkedinContactItem(source *messagev3.LinkedinContactItem) *coreport.EventLinkedinContactItem {
	if source == nil {
		return nil
	}
	return &coreport.EventLinkedinContactItem{
		LinkedinName:      source.LinkedinName,
		LinkedinMemberID:  source.LinkedinMemberID,
		LinkedinPublicURL: source.LinkedinPublicURL,
	}
}

// convertEventPatternLockInfo 转换原始字段并保留指针存在性
func convertEventPatternLockInfo(source *messagev3.PatternLockInfo) *coreport.EventPatternLockInfo {
	if source == nil {
		return nil
	}
	return &coreport.EventPatternLockInfo{
		PatternVersion: source.PatternVersion,
		Sign:           convertBufferData(source.Sign),
		LockStatus:     source.LockStatus,
	}
}

// convertEventSafeDevice 转换原始字段并保留指针存在性
func convertEventSafeDevice(source *messagev3.SafeDevice) *coreport.EventSafeDevice {
	if source == nil {
		return nil
	}
	return &coreport.EventSafeDevice{
		Name:       source.Name,
		UUID:       source.UUID,
		DeviceType: source.DeviceType,
		CreateTime: source.CreateTime,
	}
}

// convertEventSafeDeviceList 转换原始字段并保留指针存在性
func convertEventSafeDeviceList(source *messagev3.SafeDeviceList) *coreport.EventSafeDeviceList {
	if source == nil {
		return nil
	}
	return &coreport.EventSafeDeviceList{
		Count: source.Count,
		List:  sliceListPtrmessage_v3_SafeDeviceToListPtrEventSafeDevice(source.List),
	}
}

// convertGender 转换枚举并保留缺失值
func convertGender(source *basev3.Gender) *int32 {
	if source == nil {
		return nil
	}
	result := int32(*source)
	return &result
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

// convertUserDeleteSafeDeviceResult 转换原始字段并保留指针存在性
func convertUserDeleteSafeDeviceResult(source *userv3.DeleteSafeDeviceResponse) *coreport.UserDeleteSafeDeviceResult {
	if source == nil {
		return nil
	}
	return &coreport.UserDeleteSafeDeviceResult{
		BaseResponse: convertBaseResponseData(source.BaseResponse),
		RestCount:    source.RestCount,
	}
}

// convertUserExtendRecord 转换原始字段并保留指针存在性
func convertUserExtendRecord(source *messagev3.UserInfoExtend) *coreport.UserExtendRecord {
	if source == nil {
		return nil
	}
	return &coreport.UserExtendRecord{
		BrandList:           source.BrandList,
		MessagePushSound:    source.MessagePushSound,
		VoipPushSound:       source.VoipPushSound,
		BigChatroomSize:     source.BigChatroomSize,
		BigChatroomQuota:    source.BigChatroomQuota,
		BigChatroomInvite:   source.BigChatroomInvite,
		SafeMobile:          source.SafeMobile,
		BigAvatarURL:        source.BigAvatarURL,
		SmallAvatarURL:      source.SmallAvatarURL,
		MainAccountType:     source.MainAccountType,
		ExtendXML:           convertStringValue(source.ExtendXML),
		SafeDeviceList:      convertEventSafeDeviceList(source.SafeDeviceList),
		SafeDevice:          source.SafeDevice,
		GrayscaleFlag:       source.GrayscaleFlag,
		GoogleContactName:   source.GoogleContactName,
		IDCardNum:           source.IDCardNum,
		RealName:            source.RealName,
		RegistryCountry:     source.RegistryCountry,
		BbpPid:              source.BbpPid,
		BbpIn:               source.BbpIn,
		BbmNickName:         source.BbmNickName,
		LinkedinContactItem: convertEventLinkedinContactItem(source.LinkedinContactItem),
		KfInfo:              source.KfInfo,
		PatternLockInfo:     convertEventPatternLockInfo(source.PatternLockInfo),
		SecurityDeviceID:    source.SecurityDeviceID,
		PayWalletType:       source.PayWalletType,
		MicroStoreInfo:      source.MicroStoreInfo,
		WalletRegion:        source.WalletRegion,
		ExtendStatus:        source.ExtendStatus,
		F2FPushSound:        source.F2FPushSound,
		UserStatus:          source.UserStatus,
		PaySetting:          source.PaySetting,
	}
}

// convertUserGeneralSetResult 转换原始字段并保留指针存在性
func convertUserGeneralSetResult(source *userv3.GeneralSetResponse) *coreport.UserGeneralSetResult {
	if source == nil {
		return nil
	}
	return &coreport.UserGeneralSetResult{
		BaseResponse: convertBaseResponseData(source.BaseResponse),
	}
}

// convertUserGetProfileResult 转换原始字段并保留指针存在性
func convertUserGetProfileResult(source *userv3.GetProfileResponse) *coreport.UserGetProfileResult {
	if source == nil {
		return nil
	}
	return &coreport.UserGetProfileResult{
		BaseResponse: convertBaseResponseData(source.BaseResponse),
		UserInfo:     convertUserRecord(source.UserInfo),
		UserInfoExt:  convertUserExtendRecord(source.UserInfoExt),
	}
}

// convertUserGetQRCodeResult 转换原始字段并保留指针存在性
func convertUserGetQRCodeResult(source *contactv3.GetQRCodeResponse) *coreport.UserGetQRCodeResult {
	if source == nil {
		return nil
	}
	return &coreport.UserGetQRCodeResult{
		BaseResponse:        convertBaseResponseData(source.BaseResponse),
		QRCodeBuffer:        convertBufferData(source.QRCodeBuffer),
		Style:               source.Style,
		FooterWording:       source.FooterWording,
		RevokeQRCodeID:      source.RevokeQRCodeID,
		RevokeQRCodeWording: source.RevokeQRCodeWording,
	}
}

// convertUserGetSafetyInfoResult 转换原始字段并保留指针存在性
func convertUserGetSafetyInfoResult(source *userv3.GetSafetyInfoResponse) *coreport.UserGetSafetyInfoResult {
	if source == nil {
		return nil
	}
	return &coreport.UserGetSafetyInfoResult{
		BaseResponse: convertBaseResponseData(source.BaseResponse),
		Info:         convertUserSafetyInfo(source.Info),
	}
}

// convertUserOperateResult 转换原始字段并保留指针存在性
func convertUserOperateResult(source *basev3.OperateResponse) *coreport.UserOperateResult {
	if source == nil {
		return nil
	}
	return &coreport.UserOperateResult{
		Code:   source.Code,
		Result: convertOperateDetails(source.Result),
	}
}

// convertUserRecord 转换原始字段并保留指针存在性
func convertUserRecord(source *messagev3.ModifyUserInfo) *coreport.UserRecord {
	if source == nil {
		return nil
	}
	return &coreport.UserRecord{
		BitFlag:             source.BitFlag,
		UserName:            convertStringValue(source.UserName),
		NickName:            convertStringValue(source.NickName),
		UIN:                 source.Uin,
		Email:               convertStringValue(source.Email),
		Mobile:              convertStringValue(source.Mobile),
		Status:              source.Status,
		AvatarLen:           source.AvatarLen,
		AvatarBuffer:        source.AvatarBuffer,
		Gender:              convertGender(source.Gender),
		Province:            source.Province,
		City:                source.City,
		Signature:           source.Signature,
		PersonalCard:        source.PersonalCard,
		DisturbSetting:      convertEventDisturbSetting(source.DisturbSetting),
		PluginFlag:          source.PluginFlag,
		VerifyFlag:          source.VerifyFlag,
		VerifyInfo:          source.VerifyInfo,
		Point:               source.Point,
		Experience:          source.Experience,
		Level:               source.Level,
		LevelLowExperience:  source.LevelLowExperience,
		LevelHighExperience: source.LevelHighExperience,
		Weibo:               source.Weibo,
		PluginSwitch:        source.PluginSwitch,
		GmailList:           convertUserRecordGmailList(source.GmailList),
		Alias:               source.Alias,
		WeiboNickname:       source.WeiboNickname,
		WeiboFlag:           source.WeiboFlag,
		FacebookFlag:        source.FacebookFlag,
		FacebookUserID:      source.FacebookUserid,
		FacebookUsername:    source.FacebookUsername,
		AlbumStyle:          source.AlbumStyle,
		AlbumFlag:           source.AlbumFlag,
		AlbumBGImageID:      source.AlbumBgImageID,
		NewsCategory:        source.NewsCategory,
		FacebookToken:       source.FacebookToken,
		Country:             source.Country,
	}
}

// convertUserRecordGmailList 转换原始字段并保留指针存在性
func convertUserRecordGmailList(source *messagev3.ModifyUserInfoGmailList) *coreport.UserRecordGmailList {
	if source == nil {
		return nil
	}
	return &coreport.UserRecordGmailList{
		Count: source.Count,
		List:  sliceListPtrmessage_v3_ModifyUserInfoGmailListInfoToListPtrUserRecordGmailListInfo(source.List),
	}
}

// convertUserRecordGmailListInfo 转换原始字段并保留指针存在性
func convertUserRecordGmailListInfo(source *messagev3.ModifyUserInfoGmailListInfo) *coreport.UserRecordGmailListInfo {
	if source == nil {
		return nil
	}
	return &coreport.UserRecordGmailListInfo{
		Account: source.Account,
		Switch:  source.Switch,
		ErrCode: source.ErrCode,
	}
}

// convertUserSafetyDevice 转换原始字段并保留指针存在性
func convertUserSafetyDevice(source *userv3.GetSafetyInfoResponseSafetyDevice) *coreport.UserSafetyDevice {
	if source == nil {
		return nil
	}
	return &coreport.UserSafetyDevice{
		UUID:       source.UUID,
		DeviceName: source.DeviceName,
		DeviceType: source.DeviceType,
		LastTime:   source.LastTime,
	}
}

// convertUserSafetyInfo 转换原始字段并保留指针存在性
func convertUserSafetyInfo(source *userv3.GetSafetyInfoResponseSafetyInfo) *coreport.UserSafetyInfo {
	if source == nil {
		return nil
	}
	return &coreport.UserSafetyInfo{
		DeviceList:  sliceListPtruser_v3_GetSafetyInfoResponseSafetyDeviceToListPtrUserSafetyDevice(source.DeviceList),
		HasVoice:    source.HasVoice,
		SwitchVoice: source.SwitchVoice,
		HasFace:     source.HasFace,
		SwitchFace:  source.SwitchFace,
		HasPassword: source.HasPassword,
	}
}

// convertUserSportDeviceInfo 转换原始字段并保留指针存在性
func convertUserSportDeviceInfo(source *userv3.SportDeviceInfo) *coreport.UserSportDeviceInfo {
	if source == nil {
		return nil
	}
	return &coreport.UserSportDeviceInfo{
		BundleID:      source.BundleID,
		AppName:       source.AppName,
		StepCount:     source.StepCount,
		IsAppleWatch:  source.IsAppleWatch,
		IsWhiteList:   source.IsWhiteList,
		IsLocalIphone: source.IsLocalIphone,
	}
}

// convertUserUploadAvatarResult 转换原始字段并保留指针存在性
func convertUserUploadAvatarResult(source *userv3.UploadAvatarResponse) *coreport.UserUploadAvatarResult {
	if source == nil {
		return nil
	}
	return &coreport.UserUploadAvatarResult{
		BaseResponse:   convertBaseResponseData(source.BaseResponse),
		Size:           source.Size,
		Offset:         source.Offset,
		FinalMD5:       source.FinalMD5,
		BigAvatarURL:   source.BigAvatarURL,
		SmallAvatarURL: source.SmallAvatarURL,
	}
}

// convertUserUploadDeviceStepResult 转换原始字段并保留指针存在性
func convertUserUploadDeviceStepResult(source *userv3.UploadDeviceStepResponse) *coreport.UserUploadDeviceStepResult {
	if source == nil {
		return nil
	}
	return &coreport.UserUploadDeviceStepResult{
		BaseResponse: convertBaseResponseData(source.BaseResponse),
		DeviceInfo:   convertUserSportDeviceInfo(source.DeviceInfo),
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

// sliceListPtrmessage_v3_ModifyUserInfoGmailListInfoToListPtrUserRecordGmailListInfo 转换列表并保留缺失列表
func sliceListPtrmessage_v3_ModifyUserInfoGmailListInfoToListPtrUserRecordGmailListInfo(source []*messagev3.ModifyUserInfoGmailListInfo) []*coreport.UserRecordGmailListInfo {
	if source == nil {
		return nil
	}
	result := make([]*coreport.UserRecordGmailListInfo, len(source))
	for index, item := range source {
		result[index] = convertUserRecordGmailListInfo(item)
	}
	return result
}

// sliceListPtrmessage_v3_SafeDeviceToListPtrEventSafeDevice 转换列表并保留缺失列表
func sliceListPtrmessage_v3_SafeDeviceToListPtrEventSafeDevice(source []*messagev3.SafeDevice) []*coreport.EventSafeDevice {
	if source == nil {
		return nil
	}
	result := make([]*coreport.EventSafeDevice, len(source))
	for index, item := range source {
		result[index] = convertEventSafeDevice(item)
	}
	return result
}

// sliceListPtruser_v3_GetSafetyInfoResponseSafetyDeviceToListPtrUserSafetyDevice 转换列表并保留缺失列表
func sliceListPtruser_v3_GetSafetyInfoResponseSafetyDeviceToListPtrUserSafetyDevice(source []*userv3.GetSafetyInfoResponseSafetyDevice) []*coreport.UserSafetyDevice {
	if source == nil {
		return nil
	}
	result := make([]*coreport.UserSafetyDevice, len(source))
	for index, item := range source {
		result[index] = convertUserSafetyDevice(item)
	}
	return result
}

// toCoreUpdateProfileParam 转换原始字段并保留指针存在性
func toCoreUpdateProfileParam(source *coreport.UserUpdateProfileParam) *service.UpdateProfileParam {
	if source == nil {
		return nil
	}
	return &service.UpdateProfileParam{
		Nickname:  source.Nickname,
		Gender:    source.Gender,
		Country:   source.Country,
		Province:  source.Province,
		City:      source.City,
		Signature: source.Signature,
	}
}
