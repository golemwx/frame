package moments

import (
	basev3 "github.com/golemwx/core/proto/generate/base/v3"
	messagev3 "github.com/golemwx/core/proto/generate/message/v3"
	momentsv3 "github.com/golemwx/core/proto/generate/moments/v3"
	service "github.com/golemwx/core/service/moments"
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

// convertCommandData 转换原始字段并保留指针存在性
func convertCommandData(source *basev3.CommandsItem) *coreport.CommandData {
	if source == nil {
		return nil
	}
	return &coreport.CommandData{
		ID:     source.ID,
		Buffer: convertBufferData(source.Buffer),
	}
}

// convertMomentsADObject 转换原始字段并保留指针存在性
func convertMomentsADObject(source *momentsv3.ADObject) *coreport.MomentsADObject {
	if source == nil {
		return nil
	}
	return &coreport.MomentsADObject{
		Object: convertMomentsObject(source.Object),
		AdXML:  convertStringValue(source.AdXML),
	}
}

// convertMomentsAdvertisement 转换原始字段并保留指针存在性
func convertMomentsAdvertisement(source *momentsv3.TimelineResponseAdvertise) *coreport.MomentsAdvertisement {
	if source == nil {
		return nil
	}
	return &coreport.MomentsAdvertisement{
		Object:     convertMomentsADObject(source.Object),
		Info:       convertStringValue(source.Info),
		Pos:        source.Pos,
		RemindInfo: convertMomentsRemindFriendsInfo(source.RemindInfo),
	}
}

// convertMomentsCommentResult 转换原始字段并保留指针存在性
func convertMomentsCommentResult(source *momentsv3.CommentResponse) *coreport.MomentsCommentResult {
	if source == nil {
		return nil
	}
	return &coreport.MomentsCommentResult{
		BaseResponse: convertBaseResponseData(source.BaseResponse),
		Object:       convertMomentsObject(source.Object),
	}
}

// convertMomentsDetailResult 转换原始字段并保留指针存在性
func convertMomentsDetailResult(source *momentsv3.DetailResponse) *coreport.MomentsDetailResult {
	if source == nil {
		return nil
	}
	return &coreport.MomentsDetailResult{
		BaseResponse: convertBaseResponseData(source.BaseResponse),
		Object:       convertMomentsObject(source.Object),
	}
}

// convertMomentsInteraction 转换原始字段并保留指针存在性
func convertMomentsInteraction(source *messagev3.MomentsOperate) *coreport.MomentsInteraction {
	if source == nil {
		return nil
	}
	return &coreport.MomentsInteraction{
		ID:      source.ID,
		Operate: source.Operate,
		Extend:  convertBufferData(source.Extend),
	}
}

// convertMomentsObject 转换原始字段并保留指针存在性
func convertMomentsObject(source *messagev3.MomentsObject) *coreport.MomentsObject {
	if source == nil {
		return nil
	}
	return &coreport.MomentsObject{
		ID:                source.ID,
		Username:          source.Username,
		Nickname:          source.Nickname,
		CreateTime:        source.CreateTime,
		ObjectDescription: convertTextBufferData(source.ObjectDescription),
		LikeFlag:          source.LikeFlag,
		LikeCount:         source.LikeCount,
		LikeUserCount:     source.LikeUserCount,
		LikeUserList:      sliceListPtrmessage_v3_MomentsObjectCommentInfoToListPtrMomentsObjectCommentInfo(source.LikeUserList),
		CommentCount:      source.CommentCount,
		CommentUserCount:  source.CommentUserCount,
		CommentUserList:   sliceListPtrmessage_v3_MomentsObjectCommentInfoToListPtrMomentsObjectCommentInfo(source.CommentUserList),
		WithCount:         source.WithCount,
		WithUserCount:     source.WithUserCount,
		WithUserList:      sliceListPtrmessage_v3_MomentsObjectCommentInfoToListPtrMomentsObjectCommentInfo(source.WithUserList),
		ExtendFlag:        source.ExtendFlag,
		NoChange:          source.NoChange,
		ChatroomCount:     source.ChatroomCount,
		ChatroomList:      sliceListPtrgoogle_golang_org_protobuf_types_known_wrapperspb_UInt64ValueToListPtrUInt64Value(source.ChatroomList),
		IsNotRichText:     source.IsNotRichText,
		ReferUsername:     source.ReferUsername,
		ReferID:           source.ReferID,
		BlackListCount:    source.BlackListCount,
		BlackList:         sliceListPtrbase_v3_BufferToListPtrBufferData(source.BlackList),
		DeleteFlag:        source.DeleteFlag,
		ChatroomUserCount: source.ChatroomUserCount,
		ChatroomUser:      sliceListPtrbase_v3_BufferToListPtrBufferData(source.ChatroomUser),
		ObjectOperation:   sliceListPtrbase_v3_BufferToListPtrBufferData(source.ObjectOperation),
		RedEnvelops:       convertMomentsObjectRedEnvelops(source.RedEnvelops),
		PreDownloadInfo:   convertMomentsObjectPreDownloadInfo(source.PreDownloadInfo),
		AppInfo:           convertMomentsObjectAppInfo(source.AppInfo),
	}
}

// convertMomentsObjectAppInfo 转换原始字段并保留指针存在性
func convertMomentsObjectAppInfo(source *messagev3.MomentsObjectAppInfo) *coreport.MomentsObjectAppInfo {
	if source == nil {
		return nil
	}
	return &coreport.MomentsObjectAppInfo{
		MapPOIID:    source.MapPoiID,
		AppID:       source.AppID,
		Username:    source.Username,
		RedirectURL: source.RedirectURL,
		ShowType:    source.ShowType,
		RScore:      source.RScore,
	}
}

// convertMomentsObjectCommentInfo 转换原始字段并保留指针存在性
func convertMomentsObjectCommentInfo(source *messagev3.MomentsObjectCommentInfo) *coreport.MomentsObjectCommentInfo {
	if source == nil {
		return nil
	}
	return &coreport.MomentsObjectCommentInfo{
		Username:        source.Username,
		Nickname:        source.Nickname,
		Source:          source.Source,
		Type:            source.Type,
		Content:         source.Content,
		CreateTime:      source.CreateTime,
		CommentID:       source.CommentID,
		ReplyCommentID:  source.ReplyCommentID,
		ReplyUsername:   source.ReplyUsername,
		IsNotRichText:   source.IsNotRichText,
		ReplyCommentID2: source.ReplyCommentID2,
		CommentID2:      source.CommentID2,
		DeleteFlag:      source.DeleteFlag,
		CommentFlag:     source.CommentFlag,
	}
}

// convertMomentsObjectPreDownloadInfo 转换原始字段并保留指针存在性
func convertMomentsObjectPreDownloadInfo(source *messagev3.MomentsObjectPreDownloadInfo) *coreport.MomentsObjectPreDownloadInfo {
	if source == nil {
		return nil
	}
	return &coreport.MomentsObjectPreDownloadInfo{
		Percent:            source.Percent,
		NetType:            source.NetType,
		NoPreDownloadRange: source.NoPreDownloadRange,
	}
}

// convertMomentsObjectRedEnvelops 转换原始字段并保留指针存在性
func convertMomentsObjectRedEnvelops(source *messagev3.MomentsObjectRedEnvelops) *coreport.MomentsObjectRedEnvelops {
	if source == nil {
		return nil
	}
	return &coreport.MomentsObjectRedEnvelops{
		RewardCount:    source.RewardCount,
		RewardUserList: source.RewardUserList,
		ReportID:       source.ReportID,
		ReportKey:      source.ReportKey,
		ResourceID:     source.ResourceID,
	}
}

// convertMomentsOperateResult 转换原始字段并保留指针存在性
func convertMomentsOperateResult(source *momentsv3.OperateResponse) *coreport.MomentsOperateResult {
	if source == nil {
		return nil
	}
	return &coreport.MomentsOperateResult{
		BaseResponse: convertBaseResponseData(source.BaseResponse),
		Count:        source.Count,
		List:         source.List,
	}
}

// convertMomentsPostResult 转换原始字段并保留指针存在性
func convertMomentsPostResult(source *momentsv3.PostResponse) *coreport.MomentsPostResult {
	if source == nil {
		return nil
	}
	return &coreport.MomentsPostResult{
		BaseResponse: convertBaseResponseData(source.BaseResponse),
		Object:       convertMomentsObject(source.Object),
		SpamTips:     source.SpamTips,
	}
}

// convertMomentsRecommendObject 转换原始字段并保留指针存在性
func convertMomentsRecommendObject(source *momentsv3.TimelineResponseRecommendObject) *coreport.MomentsRecommendObject {
	if source == nil {
		return nil
	}
	return &coreport.MomentsRecommendObject{
		MomentsObject: convertMomentsObject(source.MomentsObject),
		RecommendXML:  convertStringValue(source.RecommendXML),
	}
}

// convertMomentsRecommendation 转换原始字段并保留指针存在性
func convertMomentsRecommendation(source *momentsv3.TimelineResponseRecommend) *coreport.MomentsRecommendation {
	if source == nil {
		return nil
	}
	return &coreport.MomentsRecommendation{
		Object: convertMomentsRecommendObject(source.Object),
		Info:   convertStringValue(source.Info),
	}
}

// convertMomentsRemindFriendsInfo 转换原始字段并保留指针存在性
func convertMomentsRemindFriendsInfo(source *momentsv3.RemindFriendsInfo) *coreport.MomentsRemindFriendsInfo {
	if source == nil {
		return nil
	}
	return &coreport.MomentsRemindFriendsInfo{
		AdchatroomID:   source.AdchatroomID,
		SourceInfo:     convertBufferData(source.SourceInfo),
		SelfInfo:       convertBufferData(source.SelfInfo),
		PaidInfo:       convertBufferData(source.PaidInfo),
		ExtraInfo:      convertBufferData(source.ExtraInfo),
		AdchatroomID64: source.AdchatroomID64,
	}
}

// convertMomentsServerConfig 转换原始字段并保留指针存在性
func convertMomentsServerConfig(source *momentsv3.ServerConfig) *coreport.MomentsServerConfig {
	if source == nil {
		return nil
	}
	return &coreport.MomentsServerConfig{
		PostMentionLimit:      source.PostMentionLimit,
		CopyAndPasteWordLimit: source.CopyAndPasteWordLimit,
	}
}

// convertMomentsSyncResult 转换原始字段并保留指针存在性
func convertMomentsSyncResult(source *service.SyncResult) *coreport.MomentsSyncResult {
	if source == nil {
		return nil
	}
	return &coreport.MomentsSyncResult{
		Unknown:    sliceListPtrbase_v3_CommandsItemToListPtrCommandData(source.Unknown),
		Objects:    sliceListPtrmessage_v3_MomentsObjectToListPtrMomentsObject(source.Objects),
		Operations: sliceListPtrmessage_v3_MomentsOperateToListPtrMomentsInteraction(source.Operations),
		Key:        source.Key,
		HasMore:    source.HasMore,
	}
}

// convertMomentsTimelineResult 转换原始字段并保留指针存在性
func convertMomentsTimelineResult(source *momentsv3.TimelineResponse) *coreport.MomentsTimelineResult {
	if source == nil {
		return nil
	}
	return &coreport.MomentsTimelineResult{
		BaseResponse:          convertBaseResponseData(source.BaseResponse),
		FirstPageMD5:          source.FirstPageMD5,
		ObjectCount:           source.ObjectCount,
		ObjectList:            sliceListPtrmessage_v3_MomentsObjectToListPtrMomentsObject(source.ObjectList),
		NewRequestTime:        source.NewRequestTime,
		ObjectCountForSameMD5: source.ObjectCountForSameMD5,
		ControlFlag:           source.ControlFlag,
		ServerConfig:          convertMomentsServerConfig(source.ServerConfig),
		AdvertiseCount:        source.AdvertiseCount,
		AdvertiseList:         sliceListPtrmoments_v3_TimelineResponseAdvertiseToListPtrMomentsAdvertisement(source.AdvertiseList),
		Session:               convertBufferData(source.Session),
		RecommendCount:        source.RecommendCount,
		RecommendList:         sliceListPtrmoments_v3_TimelineResponseRecommendToListPtrMomentsRecommendation(source.RecommendList),
		DeleteAdvertiseCount:  source.DeleteAdvertiseCount,
		DeleteAdvertiseList:   sliceListPtrgoogle_golang_org_protobuf_types_known_wrapperspb_UInt64ValueToListPtrUInt64Value(source.DeleteAdvertiseList),
		UnreadCount:           source.UnreadCount,
		UnreadList:            source.UnreadList,
	}
}

// convertMomentsUserPageResult 转换原始字段并保留指针存在性
func convertMomentsUserPageResult(source *momentsv3.UserPageResponse) *coreport.MomentsUserPageResult {
	if source == nil {
		return nil
	}
	return &coreport.MomentsUserPageResult{
		BaseResponse:          convertBaseResponseData(source.BaseResponse),
		FirstPageMD5:          source.FirstPageMD5,
		ObjectCount:           source.ObjectCount,
		ObjectList:            sliceListPtrmessage_v3_MomentsObjectToListPtrMomentsObject(source.ObjectList),
		ObjectTotalCount:      source.ObjectTotalCount,
		NewRequestTime:        source.NewRequestTime,
		ObjectCountForSameMD5: source.ObjectCountForSameMD5,
		ServerConfig:          convertMomentsServerConfig(source.ServerConfig),
		LimitedID:             source.LimitedID,
		ContinueID:            source.ContinueID,
		ReturnTips:            source.ReturnTips,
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

// convertTextBufferData 转换原始字段并保留指针存在性
func convertTextBufferData(source *basev3.TextBuffer) *coreport.TextBufferData {
	if source == nil {
		return nil
	}
	return &coreport.TextBufferData{
		Size:  source.Size,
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

// sliceListMomentsOperationToListmoments_Operation 转换列表并保留缺失列表
func sliceListMomentsOperationToListmoments_Operation(source []coreport.MomentsOperation) []service.Operation {
	if source == nil {
		return nil
	}
	result := make([]service.Operation, len(source))
	for index, item := range source {
		result[index] = *toCoreOperation(&item)
	}
	return result
}

// sliceListMomentsPostFileToListmoments_PostFile 转换列表并保留缺失列表
func sliceListMomentsPostFileToListmoments_PostFile(source []coreport.MomentsPostFile) []service.PostFile {
	if source == nil {
		return nil
	}
	result := make([]service.PostFile, len(source))
	for index, item := range source {
		result[index] = *toCorePostFile(&item)
	}
	return result
}

// sliceListPtrbase_v3_BufferToListPtrBufferData 转换列表并保留缺失列表
func sliceListPtrbase_v3_BufferToListPtrBufferData(source []*basev3.Buffer) []*coreport.BufferData {
	if source == nil {
		return nil
	}
	result := make([]*coreport.BufferData, len(source))
	for index, item := range source {
		result[index] = convertBufferData(item)
	}
	return result
}

// sliceListPtrbase_v3_CommandsItemToListPtrCommandData 转换列表并保留缺失列表
func sliceListPtrbase_v3_CommandsItemToListPtrCommandData(source []*basev3.CommandsItem) []*coreport.CommandData {
	if source == nil {
		return nil
	}
	result := make([]*coreport.CommandData, len(source))
	for index, item := range source {
		result[index] = convertCommandData(item)
	}
	return result
}

// sliceListPtrgoogle_golang_org_protobuf_types_known_wrapperspb_UInt64ValueToListPtrUInt64Value 转换列表并保留缺失列表
func sliceListPtrgoogle_golang_org_protobuf_types_known_wrapperspb_UInt64ValueToListPtrUInt64Value(source []*wrapperspb.UInt64Value) []*coreport.UInt64Value {
	if source == nil {
		return nil
	}
	result := make([]*coreport.UInt64Value, len(source))
	for index, item := range source {
		result[index] = convertUInt64Value(item)
	}
	return result
}

// sliceListPtrmessage_v3_MomentsObjectCommentInfoToListPtrMomentsObjectCommentInfo 转换列表并保留缺失列表
func sliceListPtrmessage_v3_MomentsObjectCommentInfoToListPtrMomentsObjectCommentInfo(source []*messagev3.MomentsObjectCommentInfo) []*coreport.MomentsObjectCommentInfo {
	if source == nil {
		return nil
	}
	result := make([]*coreport.MomentsObjectCommentInfo, len(source))
	for index, item := range source {
		result[index] = convertMomentsObjectCommentInfo(item)
	}
	return result
}

// sliceListPtrmessage_v3_MomentsObjectToListPtrMomentsObject 转换列表并保留缺失列表
func sliceListPtrmessage_v3_MomentsObjectToListPtrMomentsObject(source []*messagev3.MomentsObject) []*coreport.MomentsObject {
	if source == nil {
		return nil
	}
	result := make([]*coreport.MomentsObject, len(source))
	for index, item := range source {
		result[index] = convertMomentsObject(item)
	}
	return result
}

// sliceListPtrmessage_v3_MomentsOperateToListPtrMomentsInteraction 转换列表并保留缺失列表
func sliceListPtrmessage_v3_MomentsOperateToListPtrMomentsInteraction(source []*messagev3.MomentsOperate) []*coreport.MomentsInteraction {
	if source == nil {
		return nil
	}
	result := make([]*coreport.MomentsInteraction, len(source))
	for index, item := range source {
		result[index] = convertMomentsInteraction(item)
	}
	return result
}

// sliceListPtrmoments_v3_TimelineResponseAdvertiseToListPtrMomentsAdvertisement 转换列表并保留缺失列表
func sliceListPtrmoments_v3_TimelineResponseAdvertiseToListPtrMomentsAdvertisement(source []*momentsv3.TimelineResponseAdvertise) []*coreport.MomentsAdvertisement {
	if source == nil {
		return nil
	}
	result := make([]*coreport.MomentsAdvertisement, len(source))
	for index, item := range source {
		result[index] = convertMomentsAdvertisement(item)
	}
	return result
}

// sliceListPtrmoments_v3_TimelineResponseRecommendToListPtrMomentsRecommendation 转换列表并保留缺失列表
func sliceListPtrmoments_v3_TimelineResponseRecommendToListPtrMomentsRecommendation(source []*momentsv3.TimelineResponseRecommend) []*coreport.MomentsRecommendation {
	if source == nil {
		return nil
	}
	result := make([]*coreport.MomentsRecommendation, len(source))
	for index, item := range source {
		result[index] = convertMomentsRecommendation(item)
	}
	return result
}

// toCoreCommentParams 转换原始字段并保留指针存在性
func toCoreCommentParams(source *coreport.MomentsCommentParams) *service.CommentParams {
	if source == nil {
		return nil
	}
	return &service.CommentParams{
		ID:               source.ID,
		Username:         source.Username,
		Type:             source.Type,
		Content:          source.Content,
		ClientID:         source.ClientID,
		Receiver:         source.Receiver,
		ReceiverNickname: source.ReceiverNickname,
		ReplyCommentID:   source.ReplyCommentID,
		ReplyCommentID2:  source.ReplyCommentID2,
		ObjectCreateTime: source.ObjectCreateTime,
	}
}

// toCoreOperation 转换原始字段并保留指针存在性
func toCoreOperation(source *coreport.MomentsOperation) *service.Operation {
	if source == nil {
		return nil
	}
	return &service.Operation{
		ID:     source.ID,
		Type:   source.Type,
		Extend: source.Extend,
	}
}

// toCorePostFile 转换原始字段并保留指针存在性
func toCorePostFile(source *coreport.MomentsPostFile) *service.PostFile {
	if source == nil {
		return nil
	}
	return &service.PostFile{
		Size: source.Size,
		Open: source.Open,
	}
}

// toCorePostParams 转换原始字段并保留指针存在性
func toCorePostParams(source *coreport.MomentsPostParams) *service.PostParams {
	if source == nil {
		return nil
	}
	return &service.PostParams{
		Content:      source.Content,
		ClientID:     source.ClientID,
		Privacy:      source.Privacy,
		WithUsers:    source.WithUsers,
		VisibleUsers: source.VisibleUsers,
		Blacklist:    source.Blacklist,
		AppName:      source.AppName,
		AppID:        source.AppID,
		ImagesURL:    source.ImagesURL,
		VideoURL:     source.VideoURL,
		CoverURL:     source.CoverURL,
		Images:       sliceListMomentsPostFileToListmoments_PostFile(source.Images),
		Video:        toCorePostFile(source.Video),
		Cover:        toCorePostFile(source.Cover),
	}
}

// toCoreTimelineParams 转换原始字段并保留指针存在性
func toCoreTimelineParams(source *coreport.MomentsTimelineParams) *service.TimelineParams {
	if source == nil {
		return nil
	}
	return &service.TimelineParams{
		FirstPageMD5:    source.FirstPageMD5,
		MaxID:           source.MaxID,
		MinFilterID:     source.MinFilterID,
		LastRequestTime: source.LastRequestTime,
		ClientLatestID:  source.ClientLatestID,
		Session:         source.Session,
		UpdateScene:     source.UpdateScene,
		PullType:        source.PullType,
		MinIDForPrePage: source.MinIDForPrePage,
		MinIDForUnread:  source.MinIDForUnread,
	}
}

// toCoreUserPageParams 转换原始字段并保留指针存在性
func toCoreUserPageParams(source *coreport.MomentsUserPageParams) *service.UserPageParams {
	if source == nil {
		return nil
	}
	return &service.UserPageParams{
		Username:        source.Username,
		FirstPageMD5:    source.FirstPageMD5,
		MaxID:           source.MaxID,
		Source:          source.Source,
		MinFilterID:     source.MinFilterID,
		LastRequestTime: source.LastRequestTime,
		FilterType:      source.FilterType,
	}
}
