package moments

import (
	"math"
	"slices"

	"github.com/golemwx/frame/internal/coreport"
	"github.com/golemwx/frame/internal/util"
	momentstype "github.com/golemwx/sdk/types/moments"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

// toCoreTimelineParams 将 SDK 时间线参数转换为共享 Core 参数
func toCoreTimelineParams(params *momentstype.TimelineParams) (coreport.MomentsTimelineParams, error) {
	if params == nil {
		return coreport.MomentsTimelineParams{}, status.Error(codes.InvalidArgument, "朋友圈时间线参数不能为空")
	}
	return coreport.MomentsTimelineParams{
		FirstPageMD5:    params.GetFirstPageMD5(),
		MaxID:           params.GetMaxID(),
		MinFilterID:     params.GetMinFilterID(),
		LastRequestTime: params.GetLastRequestTime(),
		ClientLatestID:  params.GetClientLatestID(),
		Session:         slices.Clone(params.GetSession()),
		UpdateScene:     params.GetUpdateScene(),
		PullType:        params.GetPullType(),
		MinIDForPrePage: params.GetMinIDForPrePage(),
		MinIDForUnread:  params.GetMinIDForUnread(),
	}, nil
}

// toCoreUserPageParams 将 SDK 用户页参数转换为共享 Core 参数
func toCoreUserPageParams(params *momentstype.UserPageParams) (coreport.MomentsUserPageParams, error) {
	if params == nil {
		return coreport.MomentsUserPageParams{}, status.Error(codes.InvalidArgument, "朋友圈用户页参数不能为空")
	}
	return coreport.MomentsUserPageParams{
		Username:        params.GetUsername(),
		FirstPageMD5:    params.GetFirstPageMD5(),
		MaxID:           params.GetMaxID(),
		Source:          params.GetSource(),
		MinFilterID:     params.GetMinFilterID(),
		LastRequestTime: params.GetLastRequestTime(),
		FilterType:      params.GetFilterType(),
	}, nil
}

// toCorePostParams 将 SDK 发布参数转换为共享 Core 参数
func toCorePostParams(params *momentstype.PostParams) (coreport.MomentsPostParams, error) {
	if params == nil {
		return coreport.MomentsPostParams{}, status.Error(codes.InvalidArgument, "朋友圈发布参数不能为空")
	}
	return coreport.MomentsPostParams{
		Content:      params.GetContent(),
		ClientID:     params.GetClientID(),
		Privacy:      params.GetPrivacy(),
		WithUsers:    slices.Clone(params.GetWithUsers()),
		VisibleUsers: slices.Clone(params.GetVisibleUsers()),
		Blacklist:    slices.Clone(params.GetBlacklist()),
		AppName:      params.GetAppName(),
		AppID:        params.GetAppID(),
		ImagesURL:    params.GetImagesURL(),
		VideoURL:     params.GetVideoURL(),
		CoverURL:     params.GetCoverURL(),
	}, nil
}

// toCoreCommentParams 将 SDK 评论参数转换为共享 Core 参数
func toCoreCommentParams(params *momentstype.CommentParams) (coreport.MomentsCommentParams, error) {
	if params == nil {
		return coreport.MomentsCommentParams{}, status.Error(codes.InvalidArgument, "朋友圈评论参数不能为空")
	}
	objectCreateTime := params.GetObjectCreateTime()
	if objectCreateTime < math.MinInt32 || objectCreateTime > math.MaxInt32 {
		return coreport.MomentsCommentParams{}, status.Error(codes.InvalidArgument, "朋友圈创建时间超出 Core 范围")
	}
	return coreport.MomentsCommentParams{
		ID:               params.GetID(),
		Username:         params.GetUsername(),
		Type:             params.GetType(),
		Content:          params.GetContent(),
		ClientID:         params.GetClientID(),
		Receiver:         params.GetReceiver(),
		ReceiverNickname: params.GetReceiverNickname(),
		ReplyCommentID:   params.GetReplyCommentID(),
		ReplyCommentID2:  params.GetReplyCommentID2(),
		ObjectCreateTime: int32(objectCreateTime),
	}, nil
}

// toCoreOperations 将 SDK 操作列表转换为共享 Core 参数
func toCoreOperations(operations []*momentstype.Operation) ([]coreport.MomentsOperation, error) {
	if operations == nil {
		return nil, nil
	}
	projected := make([]coreport.MomentsOperation, len(operations))
	for index, operation := range operations {
		if operation == nil {
			return nil, status.Error(codes.InvalidArgument, "朋友圈操作项不能为空")
		}
		projected[index] = coreport.MomentsOperation{
			ID:     operation.GetID(),
			Type:   operation.GetType(),
			Extend: slices.Clone(operation.GetExtend()),
		}
	}
	return projected, nil
}

// convertTimelineResult 校验并转换 Core 时间线结果
func convertTimelineResult(result coreport.MomentsTimelineResult) (*momentstype.TimelineResult, error) {
	objects, err := convertObjects(result.ObjectList)
	if err != nil {
		return nil, err
	}
	advertisements, err := convertAdvertisements(result.AdvertiseList)
	if err != nil {
		return nil, err
	}
	recommendations, err := convertRecommendations(result.RecommendList)
	if err != nil {
		return nil, err
	}
	deletedAdvertisementIDs, err := convertUInt64Values(result.DeleteAdvertiseList)
	if err != nil {
		return nil, err
	}
	if err := checkCount(result.ObjectCount, len(objects)); err != nil {
		return nil, err
	}
	if err := checkCount(result.AdvertiseCount, len(advertisements)); err != nil {
		return nil, err
	}
	if err := checkCount(result.RecommendCount, len(recommendations)); err != nil {
		return nil, err
	}
	if err := checkCount(result.DeleteAdvertiseCount, len(deletedAdvertisementIDs)); err != nil {
		return nil, err
	}
	if err := checkCount(result.UnreadCount, len(result.UnreadList)); err != nil {
		return nil, err
	}

	var session []byte
	if result.Session != nil {
		session = slices.Clone(result.Session.Data)
	}
	return &momentstype.TimelineResult{
		FirstPageMD5:            util.DerefOr(result.FirstPageMD5, ""),
		ObjectCount:             util.DerefOr(result.ObjectCount, uint32(0)),
		Objects:                 objects,
		NewRequestTime:          util.DerefOr(result.NewRequestTime, uint32(0)),
		ObjectCountForSameMD5:   util.DerefOr(result.ObjectCountForSameMD5, uint32(0)),
		ControlFlag:             util.DerefOr(result.ControlFlag, uint32(0)),
		ServerConfig:            convertServerConfig(result.ServerConfig),
		Advertisements:          advertisements,
		Session:                 session,
		Recommendations:         recommendations,
		DeletedAdvertisementIds: deletedAdvertisementIDs,
		UnreadCount:             util.DerefOr(result.UnreadCount, uint32(0)),
		UnreadIds:               slices.Clone(result.UnreadList),
	}, nil
}

// convertUserPageResult 校验并转换 Core 用户页结果
func convertUserPageResult(result coreport.MomentsUserPageResult) (*momentstype.UserPageResult, error) {
	objects, err := convertObjects(result.ObjectList)
	if err != nil {
		return nil, err
	}
	if err := checkCount(result.ObjectCount, len(objects)); err != nil {
		return nil, err
	}
	return &momentstype.UserPageResult{
		FirstPageMD5:          util.DerefOr(result.FirstPageMD5, ""),
		ObjectCount:           util.DerefOr(result.ObjectCount, uint32(0)),
		Objects:               objects,
		ObjectTotalCount:      util.DerefOr(result.ObjectTotalCount, uint32(0)),
		NewRequestTime:        util.DerefOr(result.NewRequestTime, uint32(0)),
		ObjectCountForSameMD5: util.DerefOr(result.ObjectCountForSameMD5, uint32(0)),
		ServerConfig:          convertServerConfig(result.ServerConfig),
		LimitedID:             util.DerefOr(result.LimitedID, uint64(0)),
		ContinueID:            util.DerefOr(result.ContinueID, uint64(0)),
		ReturnTips:            util.DerefOr(result.ReturnTips, ""),
	}, nil
}

// convertDetailResult 校验并转换 Core 朋友圈详情结果
func convertDetailResult(result coreport.MomentsDetailResult) (*momentstype.DetailResult, error) {
	if result.Object == nil {
		return nil, status.Error(codes.Internal, "Core 朋友圈详情响应缺少朋友圈对象")
	}
	object, err := convertObject(result.Object)
	if err != nil {
		return nil, err
	}
	return &momentstype.DetailResult{Object: object}, nil
}

// convertPostResult 校验并转换 Core 朋友圈发布结果
func convertPostResult(result coreport.MomentsPostResult) (*momentstype.PostResult, error) {
	if result.Object == nil {
		return nil, status.Error(codes.Internal, "Core 朋友圈发布响应缺少朋友圈对象")
	}
	object, err := convertObject(result.Object)
	if err != nil {
		return nil, err
	}
	return &momentstype.PostResult{
		Object:   object,
		SpamTips: util.DerefOr(result.SpamTips, ""),
	}, nil
}

// convertCommentResult 校验并转换 Core 朋友圈评论结果
func convertCommentResult(result coreport.MomentsCommentResult) (*momentstype.CommentResult, error) {
	if result.Object == nil {
		return nil, status.Error(codes.Internal, "Core 朋友圈评论响应缺少朋友圈对象")
	}
	object, err := convertObject(result.Object)
	if err != nil {
		return nil, err
	}
	return &momentstype.CommentResult{Object: object}, nil
}

// convertOperateResult 校验并转换 Core 朋友圈操作结果
func convertOperateResult(result coreport.MomentsOperateResult) (*momentstype.OperateResult, error) {
	if err := checkCount(result.Count, len(result.List)); err != nil {
		return nil, err
	}
	return &momentstype.OperateResult{
		Count: util.DerefOr(result.Count, uint32(0)),
		Codes: slices.Clone(result.List),
	}, nil
}

// convertSyncResult 校验并转换 Core 朋友圈同步页
func convertSyncResult(result coreport.MomentsSyncResult) (*momentstype.SyncResult, error) {
	objects, err := convertObjects(result.Objects)
	if err != nil {
		return nil, err
	}
	interactions, err := convertInteractions(result.Operations)
	if err != nil {
		return nil, err
	}
	if result.HasMore && len(result.Key) == 0 {
		return nil, status.Error(codes.Internal, "Core 朋友圈同步要求继续但未返回游标")
	}
	return &momentstype.SyncResult{
		Objects:      objects,
		Interactions: interactions,
		Key:          slices.Clone(result.Key),
		HasMore:      result.HasMore,
	}, nil
}

// convertObjects 转换朋友圈对象列表并拒绝空项
func convertObjects(source []*coreport.MomentsObject) ([]*momentstype.Object, error) {
	if source == nil {
		return nil, nil
	}
	result := make([]*momentstype.Object, len(source))
	for index, item := range source {
		if item == nil {
			return nil, status.Error(codes.Internal, "Core 朋友圈响应包含空朋友圈对象")
		}
		converted, err := convertObject(item)
		if err != nil {
			return nil, err
		}
		result[index] = converted
	}
	return result, nil
}

// convertObject 转换 Core 朋友圈对象及嵌套字段
func convertObject(source *coreport.MomentsObject) (*momentstype.Object, error) {
	if source == nil {
		return nil, nil
	}
	likeUsers, err := convertActors(source.LikeUserList)
	if err != nil {
		return nil, err
	}
	comments, err := convertComments(source.CommentUserList)
	if err != nil {
		return nil, err
	}
	withUsers, err := convertActors(source.WithUserList)
	if err != nil {
		return nil, err
	}
	chatroomList, err := convertUInt64Values(source.ChatroomList)
	if err != nil {
		return nil, err
	}
	blackList, err := convertBufferList(source.BlackList)
	if err != nil {
		return nil, err
	}
	chatroomUsers, err := convertBufferList(source.ChatroomUser)
	if err != nil {
		return nil, err
	}
	operations, err := convertBufferList(source.ObjectOperation)
	if err != nil {
		return nil, err
	}

	return &momentstype.Object{
		ID:                util.DerefOr(source.ID, uint64(0)),
		Username:          util.DerefOr(source.Username, ""),
		Nickname:          util.DerefOr(source.Nickname, ""),
		CreateTime:        int64(util.DerefOr(source.CreateTime, uint32(0))),
		DescriptionXML:    textBufferValue(source.ObjectDescription),
		LikeFlag:          util.DerefOr(source.LikeFlag, uint32(0)),
		LikeCount:         util.DerefOr(source.LikeCount, uint32(0)),
		LikeUserCount:     util.DerefOr(source.LikeUserCount, uint32(0)),
		LikeUsers:         likeUsers,
		CommentCount:      util.DerefOr(source.CommentCount, uint32(0)),
		CommentUserCount:  util.DerefOr(source.CommentUserCount, uint32(0)),
		Comments:          comments,
		WithCount:         util.DerefOr(source.WithCount, uint32(0)),
		WithUserCount:     util.DerefOr(source.WithUserCount, uint32(0)),
		WithUsers:         withUsers,
		ExtendFlag:        util.DerefOr(source.ExtendFlag, uint32(0)),
		NoChange:          util.DerefOr(source.NoChange, uint32(0)),
		ChatroomCount:     util.DerefOr(source.ChatroomCount, uint32(0)),
		ChatroomList:      chatroomList,
		IsNotRichText:     util.DerefOr(source.IsNotRichText, uint32(0)),
		ReferUsername:     util.DerefOr(source.ReferUsername, ""),
		ReferID:           util.DerefOr(source.ReferID, uint64(0)),
		BlackListCount:    util.DerefOr(source.BlackListCount, uint32(0)),
		BlackList:         blackList,
		DeleteFlag:        util.DerefOr(source.DeleteFlag, uint32(0)),
		ChatroomUserCount: util.DerefOr(source.ChatroomUserCount, uint32(0)),
		ChatroomUsers:     chatroomUsers,
		Operations:        operations,
		RedEnvelops:       convertRedEnvelops(source.RedEnvelops),
		AppInfo:           convertAppInfo(source.AppInfo),
	}, nil
}

// convertActors 转换点赞或关联用户列表
func convertActors(source []*coreport.MomentsObjectCommentInfo) ([]*momentstype.Actor, error) {
	if source == nil {
		return nil, nil
	}
	result := make([]*momentstype.Actor, len(source))
	for index, item := range source {
		if item == nil {
			return nil, status.Error(codes.Internal, "Core 朋友圈响应包含空互动用户")
		}
		result[index] = &momentstype.Actor{
			Username: util.DerefOr(item.Username, ""),
			Nickname: util.DerefOr(item.Nickname, ""),
			Source:   util.DerefOr(item.Source, uint32(0)),
			Type:     util.DerefOr(item.Type, uint32(0)),
		}
	}
	return result, nil
}

// convertComments 转换评论列表并保留全部字段
func convertComments(source []*coreport.MomentsObjectCommentInfo) ([]*momentstype.CommentInfo, error) {
	if source == nil {
		return nil, nil
	}
	result := make([]*momentstype.CommentInfo, len(source))
	for index, item := range source {
		if item == nil {
			return nil, status.Error(codes.Internal, "Core 朋友圈响应包含空评论")
		}
		result[index] = &momentstype.CommentInfo{
			Username:        util.DerefOr(item.Username, ""),
			Nickname:        util.DerefOr(item.Nickname, ""),
			Source:          util.DerefOr(item.Source, uint32(0)),
			Type:            util.DerefOr(item.Type, uint32(0)),
			Content:         util.DerefOr(item.Content, ""),
			CreateTime:      int64(util.DerefOr(item.CreateTime, uint32(0))),
			CommentID:       util.DerefOr(item.CommentID, int32(0)),
			ReplyCommentID:  util.DerefOr(item.ReplyCommentID, int32(0)),
			ReplyUsername:   util.DerefOr(item.ReplyUsername, ""),
			IsNotRichText:   util.DerefOr(item.IsNotRichText, uint32(0)),
			ReplyCommentID2: util.DerefOr(item.ReplyCommentID2, uint64(0)),
			CommentID2:      util.DerefOr(item.CommentID2, uint64(0)),
			DeleteFlag:      util.DerefOr(item.DeleteFlag, uint32(0)),
			CommentFlag:     util.DerefOr(item.CommentFlag, uint32(0)),
		}
	}
	return result, nil
}

// convertRedEnvelops 转换朋友圈对象红包信息
func convertRedEnvelops(source *coreport.MomentsObjectRedEnvelops) *momentstype.ObjectRedEnvelops {
	if source == nil {
		return nil
	}
	return &momentstype.ObjectRedEnvelops{
		RewardCount:    util.DerefOr(source.RewardCount, uint32(0)),
		RewardUserList: slices.Clone(source.RewardUserList),
		ReportID:       util.DerefOr(source.ReportID, uint32(0)),
		ReportKey:      util.DerefOr(source.ReportKey, uint32(0)),
		ResourceID:     util.DerefOr(source.ResourceID, uint32(0)),
	}
}

// convertAppInfo 转换朋友圈对象应用信息
func convertAppInfo(source *coreport.MomentsObjectAppInfo) *momentstype.ObjectAppInfo {
	if source == nil {
		return nil
	}
	return &momentstype.ObjectAppInfo{
		MapPoiID:    util.DerefOr(source.MapPOIID, ""),
		AppID:       util.DerefOr(source.AppID, uint32(0)),
		Username:    util.DerefOr(source.Username, ""),
		RedirectURL: util.DerefOr(source.RedirectURL, ""),
		ShowType:    util.DerefOr(source.ShowType, uint32(0)),
		RScore:      util.DerefOr(source.RScore, uint32(0)),
	}
}

// convertServerConfig 转换朋友圈服务端配置
func convertServerConfig(source *coreport.MomentsServerConfig) *momentstype.ServerConfig {
	if source == nil {
		return nil
	}
	return &momentstype.ServerConfig{
		PostMentionLimit:      util.DerefOr(source.PostMentionLimit, int32(0)),
		CopyAndPasteWordLimit: util.DerefOr(source.CopyAndPasteWordLimit, int32(0)),
	}
}

// convertAdvertisements 转换时间线广告列表
func convertAdvertisements(source []*coreport.MomentsAdvertisement) ([]*momentstype.Advertisement, error) {
	if source == nil {
		return nil, nil
	}
	result := make([]*momentstype.Advertisement, len(source))
	for index, item := range source {
		if item == nil {
			return nil, status.Error(codes.Internal, "Core 朋友圈响应包含空广告")
		}
		var object *momentstype.Object
		if item.Object != nil {
			converted, err := convertObject(item.Object.Object)
			if err != nil {
				return nil, err
			}
			object = converted
		}
		result[index] = &momentstype.Advertisement{
			Object:   object,
			Info:     stringValue(item.Info),
			Position: util.DerefOr(item.Pos, uint32(0)),
		}
	}
	return result, nil
}

// convertRecommendations 转换时间线推荐列表
func convertRecommendations(source []*coreport.MomentsRecommendation) ([]*momentstype.Recommendation, error) {
	if source == nil {
		return nil, nil
	}
	result := make([]*momentstype.Recommendation, len(source))
	for index, item := range source {
		if item == nil {
			return nil, status.Error(codes.Internal, "Core 朋友圈响应包含空推荐")
		}
		var object *momentstype.Object
		if item.Object != nil {
			converted, err := convertObject(item.Object.MomentsObject)
			if err != nil {
				return nil, err
			}
			object = converted
		}
		result[index] = &momentstype.Recommendation{
			Object: object,
			Info:   stringValue(item.Info),
		}
	}
	return result, nil
}

// convertInteractions 转换朋友圈同步互动列表
func convertInteractions(source []*coreport.MomentsInteraction) ([]*momentstype.Interaction, error) {
	if source == nil {
		return nil, nil
	}
	result := make([]*momentstype.Interaction, len(source))
	for index, item := range source {
		if item == nil {
			return nil, status.Error(codes.Internal, "Core 朋友圈响应包含空互动")
		}
		interaction := &momentstype.Interaction{
			ID:      util.DerefOr(item.ID, uint64(0)),
			Operate: util.DerefOr(item.Operate, uint32(0)),
		}
		if item.Extend != nil {
			interaction.Extend = slices.Clone(item.Extend.Data)
		}
		result[index] = interaction
	}
	return result, nil
}

// convertUInt64Values 转换 wrapper 标识列表并拒绝空项
func convertUInt64Values(source []*coreport.UInt64Value) ([]uint64, error) {
	if source == nil {
		return nil, nil
	}
	result := make([]uint64, len(source))
	for index, item := range source {
		if item == nil {
			return nil, status.Error(codes.Internal, "Core 朋友圈响应包含空标识")
		}
		result[index] = item.Value
	}
	return result, nil
}

// convertBufferList 转换缓冲区列表并复制原始字节
func convertBufferList(source []*coreport.BufferData) ([][]byte, error) {
	if source == nil {
		return nil, nil
	}
	result := make([][]byte, len(source))
	for index, item := range source {
		if item == nil {
			return nil, status.Error(codes.Internal, "Core 朋友圈响应包含空缓冲区")
		}
		result[index] = slices.Clone(item.Data)
	}
	return result, nil
}

// textBufferValue 读取文本缓冲区正文
func textBufferValue(source *coreport.TextBufferData) string {
	if source == nil {
		return ""
	}
	return util.DerefOr(source.Value, "")
}

// stringValue 读取可空字符串包装正文
func stringValue(source *coreport.StringValue) string {
	if source == nil {
		return ""
	}
	return source.Value
}
