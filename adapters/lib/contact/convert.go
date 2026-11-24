package contact

import (
	basev3 "github.com/golemwx/core/proto/generate/base/v3"
	contactv3 "github.com/golemwx/core/proto/generate/contact/v3"
	messagev3 "github.com/golemwx/core/proto/generate/message/v3"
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

// convertContactAdditionalList 转换原始字段并保留指针存在性
func convertContactAdditionalList(source *messagev3.ModifyContactAdditionalContactList) *coreport.ContactAdditionalList {
	if source == nil {
		return nil
	}
	return &coreport.ContactAdditionalList{
		Item: convertContactLinkedinEntry(source.Item),
	}
}

// convertContactCustomizedInfo 转换原始字段并保留指针存在性
func convertContactCustomizedInfo(source *contactv3.CustomizedInfo) *coreport.ContactCustomizedInfo {
	if source == nil {
		return nil
	}
	return &coreport.ContactCustomizedInfo{
		BrandFlag:    source.BrandFlag,
		ExtendInfo:   source.ExtendInfo,
		BrandInfo:    source.BrandInfo,
		BrandIconURL: source.BrandIconURL,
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

// convertContactOpenIMContact 转换原始字段并保留指针存在性
func convertContactOpenIMContact(source *contactv3.OpenIMContact) *coreport.ContactOpenIMContact {
	if source == nil {
		return nil
	}
	return &coreport.ContactOpenIMContact{
		Username:        source.Username,
		Nickname:        source.Nickname,
		Type:            source.Type,
		Remark:          source.Remark,
		BigAvatar:       source.BigAvatar,
		SmallAvatar:     source.SmallAvatar,
		Source:          source.Source,
		NicknameJianpin: source.NicknameJianpin,
		NicknameQuanpin: source.NicknameQuanpin,
		RemarkJianpin:   source.RemarkJianpin,
		RemarkQuanpin:   source.RemarkQuanpin,
		CustomInfo:      convertContactOpenIMContactCustomInfo(source.CustomInfo),
		AntispamTicket:  source.AntispamTicket,
		AppID:           source.AppID,
		Gender:          convertGender(source.Gender),
		DescWordingID:   source.DescWordingID,
	}
}

// convertContactOpenIMContactCustomInfo 转换原始字段并保留指针存在性
func convertContactOpenIMContactCustomInfo(source *contactv3.OpenIMContactCustomInfo) *coreport.ContactOpenIMContactCustomInfo {
	if source == nil {
		return nil
	}
	return &coreport.ContactOpenIMContactCustomInfo{
		DetailVisible: source.DetailVisible,
		Detail:        source.Detail,
	}
}

// convertContactOperationData 转换原始字段并保留指针存在性
func convertContactOperationData(source *contactv3.VerifyUserResponse) *coreport.ContactOperationData {
	if source == nil {
		return nil
	}
	return &coreport.ContactOperationData{
		BaseResponse: convertBaseResponseData(source.BaseResponse),
		Username:     source.Username,
	}
}

// convertContactQueryData 转换原始字段并保留指针存在性
func convertContactQueryData(source *contactv3.GetContactResponse) *coreport.ContactQueryData {
	if source == nil {
		return nil
	}
	return &coreport.ContactQueryData{
		BaseResponse:          convertBaseResponseData(source.BaseResponse),
		ContactCount:          source.ContactCount,
		ContactList:           sliceListPtrmessage_v3_ModifyContactToListPtrContactRecord(source.ContactList),
		Code:                  source.Code,
		Ticket:                sliceListPtrcontact_v3_GetContactResponseVerifyUserValidTicketToListPtrContactValidTicket(source.Ticket),
		SendMessageTicketList: source.SendMessageTicketList,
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

// convertContactSNSUserInfo 转换原始字段并保留指针存在性
func convertContactSNSUserInfo(source *contactv3.SnsUserInfo) *coreport.ContactSNSUserInfo {
	if source == nil {
		return nil
	}
	return &coreport.ContactSNSUserInfo{
		Flag:       source.Flag,
		BGImageID:  source.BgImageID,
		BGObjectID: source.BgObjectID,
		FlagExtend: source.FlagExtend,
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

// convertContactValidTicket 转换原始字段并保留指针存在性
func convertContactValidTicket(source *contactv3.GetContactResponseVerifyUserValidTicket) *coreport.ContactValidTicket {
	if source == nil {
		return nil
	}
	return &coreport.ContactValidTicket{
		Username: source.Username,
		Ticket:   source.Ticket,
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

// convertOperateData 转换原始字段并保留指针存在性
func convertOperateData(source *basev3.OperateResponse) *coreport.OperateData {
	if source == nil {
		return nil
	}
	return &coreport.OperateData{
		Code:   source.Code,
		Result: convertOperateDetails(source.Result),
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

// convertSearchContactData 转换原始字段并保留指针存在性
func convertSearchContactData(source *contactv3.SearchContactResponse) *coreport.SearchContactData {
	if source == nil {
		return nil
	}
	return &coreport.SearchContactData{
		BaseResponse:       convertBaseResponseData(source.BaseResponse),
		Username:           convertStringValue(source.Username),
		Nickname:           convertStringValue(source.Nickname),
		NicknameJianpin:    convertStringValue(source.NicknameJianpin),
		NicknameQuanpin:    convertStringValue(source.NicknameQuanpin),
		Gender:             convertGender(source.Gender),
		AvatarBuffer:       convertBufferData(source.AvatarBuffer),
		Province:           source.Province,
		City:               source.City,
		Signature:          source.Signature,
		PersonalCard:       source.PersonalCard,
		VerifyFlag:         source.VerifyFlag,
		VerifyInfo:         source.VerifyInfo,
		Weibo:              source.Weibo,
		Alias:              source.Alias,
		WeiboNickname:      source.WeiboNickname,
		WeiboFlag:          source.WeiboFlag,
		AlbumStyle:         source.AlbumStyle,
		AlbumFlag:          source.AlbumFlag,
		AlbumBGImageID:     source.AlbumBgImageID,
		SNSUserInfo:        convertContactSNSUserInfo(source.SnsUserInfo),
		Country:            source.Country,
		BrandList:          source.BrandList,
		CustomizedInfo:     convertContactCustomizedInfo(source.CustomizedInfo),
		ContactCount:       source.ContactCount,
		ContactList:        sliceListPtrcontact_v3_SearchContactResponseSearchContactItemToListPtrSearchContactEntry(source.ContactList),
		BigAvatarURL:       source.BigAvatarURL,
		SmallAvatarURL:     source.SmallAvatarURL,
		ResponseBuffer:     convertBufferData(source.ResponseBuffer),
		AntispamTicket:     source.AntispamTicket,
		KfWorkerID:         source.KfWorkerID,
		MatchType:          source.MatchType,
		PopupInfoMsg:       source.PopupInfoMsg,
		OpenIMContactCount: source.OpenImContactCount,
		OpenIMContactList:  sliceListPtrcontact_v3_OpenIMContactToListPtrContactOpenIMContact(source.OpenImContactList),
	}
}

// convertSearchContactEntry 转换原始字段并保留指针存在性
func convertSearchContactEntry(source *contactv3.SearchContactResponseSearchContactItem) *coreport.SearchContactEntry {
	if source == nil {
		return nil
	}
	return &coreport.SearchContactEntry{
		Username:        convertStringValue(source.Username),
		Nickname:        convertStringValue(source.Nickname),
		NicknameJianpin: convertStringValue(source.NicknameJianpin),
		NicknameQuanpin: convertStringValue(source.NicknameQuanpin),
		Gender:          convertGender(source.Gender),
		AvatarBuffer:    convertBufferData(source.AvatarBuffer),
		Province:        source.Province,
		City:            source.City,
		Signature:       source.Signature,
		PersonalCard:    source.PersonalCard,
		VerifyFlag:      source.VerifyFlag,
		VerifyInfo:      source.VerifyInfo,
		Weibo:           source.Weibo,
		Alias:           source.Alias,
		WeiboNickname:   source.WeiboNickname,
		WeiboFlag:       source.WeiboFlag,
		AlbumStyle:      source.AlbumStyle,
		AlbumFlag:       source.AlbumFlag,
		AlbumBGImageID:  source.AlbumBgImageID,
		SNSUserInfo:     convertContactSNSUserInfo(source.SnsUserInfo),
		Country:         source.Country,
		BrandList:       source.BrandList,
		CustomizedInfo:  convertContactCustomizedInfo(source.CustomizedInfo),
		BigAvatarURL:    source.BigAvatarURL,
		SmallAvatarURL:  source.SmallAvatarURL,
		AntispamTicket:  source.AntispamTicket,
		MatchType:       source.MatchType,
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

// sliceListPtrcontact_v3_GetContactResponseVerifyUserValidTicketToListPtrContactValidTicket 转换列表并保留缺失列表
func sliceListPtrcontact_v3_GetContactResponseVerifyUserValidTicketToListPtrContactValidTicket(source []*contactv3.GetContactResponseVerifyUserValidTicket) []*coreport.ContactValidTicket {
	if source == nil {
		return nil
	}
	result := make([]*coreport.ContactValidTicket, len(source))
	for index, item := range source {
		result[index] = convertContactValidTicket(item)
	}
	return result
}

// sliceListPtrcontact_v3_OpenIMContactToListPtrContactOpenIMContact 转换列表并保留缺失列表
func sliceListPtrcontact_v3_OpenIMContactToListPtrContactOpenIMContact(source []*contactv3.OpenIMContact) []*coreport.ContactOpenIMContact {
	if source == nil {
		return nil
	}
	result := make([]*coreport.ContactOpenIMContact, len(source))
	for index, item := range source {
		result[index] = convertContactOpenIMContact(item)
	}
	return result
}

// sliceListPtrcontact_v3_SearchContactResponseSearchContactItemToListPtrSearchContactEntry 转换列表并保留缺失列表
func sliceListPtrcontact_v3_SearchContactResponseSearchContactItemToListPtrSearchContactEntry(source []*contactv3.SearchContactResponseSearchContactItem) []*coreport.SearchContactEntry {
	if source == nil {
		return nil
	}
	result := make([]*coreport.SearchContactEntry, len(source))
	for index, item := range source {
		result[index] = convertSearchContactEntry(item)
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

// sliceListPtrmessage_v3_ModifyContactToListPtrContactRecord 转换列表并保留缺失列表
func sliceListPtrmessage_v3_ModifyContactToListPtrContactRecord(source []*messagev3.ModifyContact) []*coreport.ContactRecord {
	if source == nil {
		return nil
	}
	result := make([]*coreport.ContactRecord, len(source))
	for index, item := range source {
		result[index] = convertContactRecord(item)
	}
	return result
}
