package syncstream

import (
	basev3 "github.com/golemwx/core/proto/generate/base/v3"
	messagev3 "github.com/golemwx/core/proto/generate/message/v3"
	coreport "github.com/golemwx/frame/internal/coreport"
	wrapperspb "google.golang.org/protobuf/types/known/wrapperspb"
)

// convertAvatarChangeData 转换原始字段并保留指针存在性
func convertAvatarChangeData(source *messagev3.ModifyUserAvatar) *coreport.AvatarChangeData {
	if source == nil {
		return nil
	}
	return &coreport.AvatarChangeData{
		Type:           source.Type,
		Size:           source.Size,
		Buffer:         source.Buffer,
		MD5:            source.MD5,
		BigAvatarURL:   source.BigAvatarURL,
		SmallAvatarURL: source.SmallAvatarURL,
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

// convertContactAdditionalList 转换原始字段并保留指针存在性
func convertContactAdditionalList(source *messagev3.ModifyContactAdditionalContactList) *coreport.ContactAdditionalList {
	if source == nil {
		return nil
	}
	return &coreport.ContactAdditionalList{
		Item: convertContactLinkedinEntry(source.Item),
	}
}

// convertContactDeletionData 转换原始字段并保留指针存在性
func convertContactDeletionData(source *messagev3.DeleteContact) *coreport.ContactDeletionData {
	if source == nil {
		return nil
	}
	return &coreport.ContactDeletionData{
		Username: convertStringValue(source.Username),
		Scene:    source.Scene,
	}
}

// convertContactLinkedinEntry 转换原始字段并保留指针存在性
func convertContactLinkedinEntry(source *messagev3.ModifyContactAdditionalContactListLinkedinItem) *coreport.ContactLinkedinEntry {
	if source == nil {
		return nil
	}
	return &coreport.ContactLinkedinEntry{
		Name:      source.Name,
		MemberID:  source.MemberID,
		PublicURL: source.PublicURL,
	}
}

// convertContactMemberEntry 转换原始字段并保留指针存在性
func convertContactMemberEntry(source *messagev3.ModifyContactChatroomMemberDataMemberInfo) *coreport.ContactMemberEntry {
	if source == nil {
		return nil
	}
	return &coreport.ContactMemberEntry{
		Username:           source.Username,
		Nickname:           source.Nickname,
		DisplayName:        source.DisplayName,
		BigAvatarURL:       source.BigAvatarURL,
		SmallAvatarURL:     source.SmallAvatarURL,
		ChatroomMemberFlag: source.ChatroomMemberFlag,
		InviterUsername:    source.InviterUsername,
		ExtendXML:          source.ExtendXML,
	}
}

// convertContactMemberList 转换原始字段并保留指针存在性
func convertContactMemberList(source *messagev3.ModifyContactChatroomMemberData) *coreport.ContactMemberList {
	if source == nil {
		return nil
	}
	return &coreport.ContactMemberList{
		Count:    source.Count,
		List:     sliceListPtrmessage_v3_ModifyContactChatroomMemberDataMemberInfoToListPtrContactMemberEntry(source.List),
		InfoMask: source.InfoMask,
	}
}

// convertContactMobileInfo 转换原始字段并保留指针存在性
func convertContactMobileInfo(source *messagev3.ModifyContactMobileInfo) *coreport.ContactMobileInfo {
	if source == nil {
		return nil
	}
	return &coreport.ContactMobileInfo{
		Count: source.Count,
		List:  source.List,
	}
}

// convertContactRecord 转换原始字段并保留指针存在性
func convertContactRecord(source *messagev3.ModifyContact) *coreport.ContactRecord {
	if source == nil {
		return nil
	}
	return &coreport.ContactRecord{
		Username:              convertStringValue(source.Username),
		Nickname:              convertStringValue(source.Nickname),
		NicknameJianpin:       convertStringValue(source.NicknameJianpin),
		NicknameQuanpin:       convertStringValue(source.NicknameQuanpin),
		Gender:                convertGender(source.Gender),
		AvatarBuffer:          convertBufferData(source.AvatarBuffer),
		BitMask:               source.BitMask,
		BitValue:              source.BitValue,
		ImageFlag:             source.ImageFlag,
		Remark:                convertStringValue(source.Remark),
		RemarkJianpin:         convertStringValue(source.RemarkJianpin),
		RemarkQuanpin:         convertStringValue(source.RemarkQuanpin),
		ContactType:           source.ContactType,
		ChatroomInfoCount:     source.ChatroomInfoCount,
		ChatroomInfoList:      sliceListPtrmessage_v3_ModifyContactChatroomInfoToListPtrContactRoomInfo(source.ChatroomInfoList),
		DomainList:            sliceListPtrgoogle_golang_org_protobuf_types_known_wrapperspb_StringValueToListPtrStringValue(source.DomainList),
		ChatroomNotify:        source.ChatroomNotify,
		AddContactScene:       source.AddContactScene,
		Province:              source.Province,
		City:                  source.City,
		Signature:             source.Signature,
		PersonalCard:          source.PersonalCard,
		HasHdAvatar:           source.HasHdAvatar,
		VerifyFlag:            source.VerifyFlag,
		VerifyInfo:            source.VerifyInfo,
		Level:                 source.Level,
		Source:                source.Source,
		Weibo:                 source.Weibo,
		VerifyContent:         source.VerifyContent,
		Alias:                 source.Alias,
		ChatroomOwner:         source.ChatroomOwner,
		WeiboNickname:         source.WeiboNickname,
		WeiboFlag:             source.WeiboFlag,
		AlbumStyle:            source.AlbumStyle,
		AlbumFlag:             source.AlbumFlag,
		AlbumBGImageID:        source.AlbumBgImageID,
		SNSUserInfo:           convertContactSyncSNSUserInfo(source.SnsUserInfo),
		Country:               source.Country,
		BigAvatarURL:          source.BigAvatarURL,
		SmallAvatarURL:        source.SmallAvatarURL,
		BrandList:             source.BrandList,
		CustomizedInfo:        convertContactSyncCustomizedInfo(source.CustomizedInfo),
		ChatroomData:          source.ChatroomData,
		AvatarMD5:             source.AvatarMD5,
		EncryptUsername:       source.EncryptUsername,
		IDCardNum:             source.IDCardNum,
		RealName:              source.RealName,
		MobileHash:            source.MobileHash,
		MobileFullHash:        source.MobileFullHash,
		AdditionalContactList: convertContactAdditionalList(source.AdditionalContactList),
		ChatroomVersion:       source.ChatroomVersion,
		ExtendInfo:            source.ExtendInfo,
		ChatroomMaxCount:      source.ChatroomMaxCount,
		ChatroomAccessType:    source.ChatroomAccessType,
		Members:               convertContactMemberList(source.Members),
		DeleteFlag:            source.DeleteFlag,
		Description:           source.Description,
		CardImageURL:          source.CardImageURL,
		LabelIDList:           source.LabelIDList,
		MobileInfo:            convertContactMobileInfo(source.MobileInfo),
		MicroStoreInfo:        source.MicroStoreInfo,
		ChatroomInfoVersion:   source.ChatroomInfoVersion,
		DeleteContactScene:    source.DeleteContactScene,
		ChatroomStatus:        source.ChatroomStatus,
		ExtendFlag:            source.ExtendFlag,
		SourceExtendInfo:      source.SourceExtendInfo,
		ChatroomBusinessType:  source.ChatroomBusinessType,
	}
}

// convertContactRoomInfo 转换原始字段并保留指针存在性
func convertContactRoomInfo(source *messagev3.ModifyContactChatroomInfo) *coreport.ContactRoomInfo {
	if source == nil {
		return nil
	}
	return &coreport.ContactRoomInfo{
		Username: convertStringValue(source.Username),
		Nickname: convertStringValue(source.Nickname),
	}
}

// convertContactSyncCustomizedInfo 转换原始字段并保留指针存在性
func convertContactSyncCustomizedInfo(source *messagev3.CustomizedInfo) *coreport.ContactSyncCustomizedInfo {
	if source == nil {
		return nil
	}
	return &coreport.ContactSyncCustomizedInfo{
		BrandFlag:    source.BrandFlag,
		ExtendInfo:   source.ExtendInfo,
		BrandInfo:    source.BrandInfo,
		BrandIconURL: source.BrandIconURL,
	}
}

// convertContactSyncSNSUserInfo 转换原始字段并保留指针存在性
func convertContactSyncSNSUserInfo(source *messagev3.SnsUserInfo) *coreport.ContactSyncSNSUserInfo {
	if source == nil {
		return nil
	}
	return &coreport.ContactSyncSNSUserInfo{
		Flag:       source.Flag,
		BGImageID:  source.BgImageID,
		BGObjectID: source.BgObjectID,
		FlagExtend: source.FlagExtend,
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

// convertFunctionSwitchData 转换原始字段并保留指针存在性
func convertFunctionSwitchData(source *messagev3.FunctionSwitch) *coreport.FunctionSwitchData {
	if source == nil {
		return nil
	}
	return &coreport.FunctionSwitchData{
		ID:    source.ID,
		Value: source.Value,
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

// convertIncomingMessageData 转换原始字段并保留指针存在性
func convertIncomingMessageData(source *messagev3.NewMessage) *coreport.IncomingMessageData {
	if source == nil {
		return nil
	}
	return &coreport.IncomingMessageData{
		ID:          source.ID,
		Sender:      convertStringValue(source.Sender),
		Receiver:    convertStringValue(source.Receiver),
		Type:        source.Type,
		Content:     convertStringValue(source.Content),
		Status:      source.Status,
		ImageStatus: source.ImageStatus,
		ImageBuffer: convertBufferData(source.ImageBuffer),
		CreateTime:  source.CreateTime,
		Source:      source.Source,
		PushContent: source.PushContent,
		NewID:       source.NewID,
		Sequence:    source.Sequence,
	}
}

// convertMemberDisplayNameData 转换原始字段并保留指针存在性
func convertMemberDisplayNameData(source *messagev3.ModifyChatroomMemberDisplayName) *coreport.MemberDisplayNameData {
	if source == nil {
		return nil
	}
	return &coreport.MemberDisplayNameData{
		Chatroom:    source.Chatroom,
		Username:    source.Username,
		DisplayName: source.DisplayName,
	}
}

// convertMemberQuitData 转换原始字段并保留指针存在性
func convertMemberQuitData(source *messagev3.QuitChatroom) *coreport.MemberQuitData {
	if source == nil {
		return nil
	}
	return &coreport.MemberQuitData{
		Chatroom: convertStringValue(source.Chatroom),
		Username: convertStringValue(source.Username),
	}
}

// convertMemberRecord 转换原始字段并保留指针存在性
func convertMemberRecord(source *messagev3.ModifyChatroomMember) *coreport.MemberRecord {
	if source == nil {
		return nil
	}
	return &coreport.MemberRecord{
		Username:        convertStringValue(source.Username),
		Nickname:        convertStringValue(source.Nickname),
		NicknameJianpin: convertStringValue(source.NicknameJianpin),
		NicknameQuanpin: convertStringValue(source.NicknameQuanpin),
		Gender:          convertGender(source.Gender),
		AvatarBuffer:    convertBufferData(source.AvatarBuffer),
		ImageFlag:       source.ImageFlag,
		Remark:          convertStringValue(source.Remark),
		RemarkJianpin:   convertStringValue(source.RemarkJianpin),
		RemarkQuanpin:   convertStringValue(source.RemarkQuanpin),
		ContactType:     source.ContactType,
		Province:        source.Province,
		City:            source.City,
		Signature:       source.Signature,
		PersonalCard:    source.PersonalCard,
		VerifyFlag:      source.VerifyFlag,
		VerifyInfo:      source.VerifyInfo,
		Weibo:           source.Weibo,
		VerifyContent:   source.VerifyContent,
		WeiboNickname:   source.WeiboNickname,
		WeiboFlag:       source.WeiboFlag,
		AlbumStyle:      source.AlbumStyle,
		AlbumFlag:       source.AlbumFlag,
		AlbumBGImageID:  source.AlbumBgImageID,
		Alias:           source.Alias,
		SNSUserInfo:     convertContactSyncSNSUserInfo(source.SnsUserInfo),
		Country:         source.Country,
		BigAvatarURL:    source.BigAvatarURL,
		SmallAvatarURL:  source.SmallAvatarURL,
		BrandList:       source.BrandList,
		CustomizedInfo:  convertContactSyncCustomizedInfo(source.CustomizedInfo),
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

// sliceListPtrmessage_v3_ModifyContactChatroomInfoToListPtrContactRoomInfo 转换列表并保留缺失列表
func sliceListPtrmessage_v3_ModifyContactChatroomInfoToListPtrContactRoomInfo(source []*messagev3.ModifyContactChatroomInfo) []*coreport.ContactRoomInfo {
	if source == nil {
		return nil
	}
	result := make([]*coreport.ContactRoomInfo, len(source))
	for index, item := range source {
		result[index] = convertContactRoomInfo(item)
	}
	return result
}

// sliceListPtrmessage_v3_ModifyContactChatroomMemberDataMemberInfoToListPtrContactMemberEntry 转换列表并保留缺失列表
func sliceListPtrmessage_v3_ModifyContactChatroomMemberDataMemberInfoToListPtrContactMemberEntry(source []*messagev3.ModifyContactChatroomMemberDataMemberInfo) []*coreport.ContactMemberEntry {
	if source == nil {
		return nil
	}
	result := make([]*coreport.ContactMemberEntry, len(source))
	for index, item := range source {
		result[index] = convertContactMemberEntry(item)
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
