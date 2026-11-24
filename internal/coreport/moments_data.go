package coreport

// MomentsObject 朋友圈对象
type MomentsObject struct {
	ID                *uint64                       `json:"id"`                  // ID
	Username          *string                       `json:"username"`            // 用户名
	Nickname          *string                       `json:"nickname"`            // 昵称
	CreateTime        *uint32                       `json:"create_time"`         // 创建时间
	ObjectDescription *TextBufferData               `json:"object_description"`  // 对象 XML 描述，包含字节长度和正文
	LikeFlag          *uint32                       `json:"like_flag"`           // 点赞标志
	LikeCount         *uint32                       `json:"like_count"`          // 点赞数量
	LikeUserCount     *uint32                       `json:"like_user_count"`     // 点赞用户数量
	LikeUserList      []*MomentsObjectCommentInfo   `json:"like_user_list"`      // 点赞用户列表
	CommentCount      *uint32                       `json:"comment_count"`       // 评论数量
	CommentUserCount  *uint32                       `json:"comment_user_count"`  // 评论用户数量
	CommentUserList   []*MomentsObjectCommentInfo   `json:"comment_user_list"`   // 评论用户列表
	WithCount         *uint32                       `json:"with_count"`          // 关联数量
	WithUserCount     *uint32                       `json:"with_user_count"`     // 关联用户数量
	WithUserList      []*MomentsObjectCommentInfo   `json:"with_user_list"`      // 关联用户列表
	ExtendFlag        *uint32                       `json:"extend_flag"`         // 扩展标志
	NoChange          *uint32                       `json:"no_change"`           // 无变化标志
	ChatroomCount     *uint32                       `json:"chatroom_count"`      // 分组数量
	ChatroomList      []*UInt64Value                `json:"chatroom_list"`       // 分组ID列表
	IsNotRichText     *uint32                       `json:"is_not_rich_text"`    // 是否非富文本
	ReferUsername     *string                       `json:"refer_username"`      // 引用用户名
	ReferID           *uint64                       `json:"refer_id"`            // 引用ID
	BlackListCount    *uint32                       `json:"black_list_count"`    // 黑名单数量
	BlackList         []*BufferData                 `json:"black_list"`          // 黑名单
	DeleteFlag        *uint32                       `json:"delete_flag"`         // 删除标志
	ChatroomUserCount *uint32                       `json:"chatroom_user_count"` // 分组用户数量
	ChatroomUser      []*BufferData                 `json:"chatroom_user"`       // 分组用户
	ObjectOperation   []*BufferData                 `json:"object_operation"`    // 对象操作数据
	RedEnvelops       *MomentsObjectRedEnvelops     `json:"red_envelops"`        // 红包信息
	PreDownloadInfo   *MomentsObjectPreDownloadInfo `json:"pre_download_info"`   // 预下载信息
	AppInfo           *MomentsObjectAppInfo         `json:"app_info"`            // 应用信息
}

// MomentsObjectCommentInfo 评论信息
type MomentsObjectCommentInfo struct {
	Username        *string `json:"username"`          // 用户名
	Nickname        *string `json:"nickname"`          // 昵称
	Source          *uint32 `json:"source"`            // 来源
	Type            *uint32 `json:"type"`              // 类型
	Content         *string `json:"content"`           // 内容
	CreateTime      *uint32 `json:"create_time"`       // 创建时间
	CommentID       *int32  `json:"comment_id"`        // 评论ID
	ReplyCommentID  *int32  `json:"reply_comment_id"`  // 回复评论ID
	ReplyUsername   *string `json:"reply_username"`    // 回复用户名
	IsNotRichText   *uint32 `json:"is_not_rich_text"`  // 是否非富文本
	ReplyCommentID2 *uint64 `json:"reply_comment_id2"` // 回复评论ID2
	CommentID2      *uint64 `json:"comment_id2"`       // 评论ID2
	DeleteFlag      *uint32 `json:"delete_flag"`       // 删除标志
	CommentFlag     *uint32 `json:"comment_flag"`      // 评论标志
}

// MomentsObjectRedEnvelops 红包信息
type MomentsObjectRedEnvelops struct {
	RewardCount    *uint32 `json:"reward_count"`     // 打赏数量
	RewardUserList []byte  `json:"reward_user_list"` // 打赏用户列表
	ReportID       *uint32 `json:"report_id"`        // 上报ID
	ReportKey      *uint32 `json:"report_key"`       // 上报密钥
	ResourceID     *uint32 `json:"resource_id"`      // 资源ID
}

// MomentsObjectPreDownloadInfo 预下载信息
type MomentsObjectPreDownloadInfo struct {
	Percent            *uint32 `json:"percent"`               // 百分比
	NetType            *uint32 `json:"net_type"`              // 网络类型
	NoPreDownloadRange *string `json:"no_pre_download_range"` // 不预下载范围
}

// MomentsObjectAppInfo 应用信息
type MomentsObjectAppInfo struct {
	MapPOIID    *string `json:"map_poi_id"`   // 地图POI ID
	AppID       *uint32 `json:"app_id"`       // App ID
	Username    *string `json:"username"`     // 用户名
	RedirectURL *string `json:"redirect_url"` // 重定向URL
	ShowType    *uint32 `json:"show_type"`    // 显示类型
	RScore      *uint32 `json:"r_score"`      // R分数
}

// MomentsInteraction 朋友圈操作
type MomentsInteraction struct {
	ID      *uint64     `json:"id"`      // ID
	Operate *uint32     `json:"operate"` // 操作类型
	Extend  *BufferData `json:"extend"`  // 扩展数据
}

// MomentsTimelineResult 朋友圈时间线响应
type MomentsTimelineResult struct {
	BaseResponse   *BaseResponseData `json:"base_response"`    // 基础响应
	FirstPageMD5   *string           `json:"first_page_md5"`   // 首页MD5
	ObjectCount    *uint32           `json:"object_count"`     // 对象数量
	ObjectList     []*MomentsObject  `json:"object_list"`      // 对象列表
	NewRequestTime *uint32           `json:"new_request_time"` // 新请求时间
	// 相同MD5的对象数量
	ObjectCountForSameMD5 *uint32                  `json:"object_count_for_same_md5"`
	ControlFlag           *uint32                  `json:"control_flag"`           // 控制标志
	ServerConfig          *MomentsServerConfig     `json:"server_config"`          // 服务器配置
	AdvertiseCount        *uint32                  `json:"advertise_count"`        // 广告数量
	AdvertiseList         []*MomentsAdvertisement  `json:"advertise_list"`         // 广告列表
	Session               *BufferData              `json:"session"`                // 会话
	RecommendCount        *uint32                  `json:"recommend_count"`        // 推荐数量
	RecommendList         []*MomentsRecommendation `json:"recommend_list"`         // 推荐列表
	DeleteAdvertiseCount  *uint32                  `json:"delete_advertise_count"` // 删除广告数量
	DeleteAdvertiseList   []*UInt64Value           `json:"delete_advertise_list"`  // 删除广告ID列表
	UnreadCount           *uint32                  `json:"unread_count"`           // 未读数量
	UnreadList            []uint64                 `json:"unread_list"`            // 未读ID列表
}

// MomentsServerConfig 朋友圈服务器配置
type MomentsServerConfig struct {
	PostMentionLimit      *int32 `json:"post_mention_limit"`        // 发布@限制
	CopyAndPasteWordLimit *int32 `json:"copy_and_paste_word_limit"` // 复制粘贴字数限制
}

// MomentsAdvertisement 广告信息
type MomentsAdvertisement struct {
	Object     *MomentsADObject          `json:"object"`      // 广告对象
	Info       *StringValue              `json:"info"`        // 广告信息
	Pos        *uint32                   `json:"pos"`         // 位置
	RemindInfo *MomentsRemindFriendsInfo `json:"remind_info"` // 提醒信息
}

// MomentsADObject 广告对象
type MomentsADObject struct {
	Object *MomentsObject `json:"object"` // 朋友圈对象
	AdXML  *StringValue   `json:"ad_xml"` // 广告XML
}

// MomentsRemindFriendsInfo 提醒好友信息
type MomentsRemindFriendsInfo struct {
	AdchatroomID   *uint64     `json:"adchatroom_id"`   // 广告组ID
	SourceInfo     *BufferData `json:"source_info"`     // 来源信息
	SelfInfo       *BufferData `json:"self_info"`       // 自身信息
	PaidInfo       *BufferData `json:"paid_info"`       // 付费信息
	ExtraInfo      *BufferData `json:"extra_info"`      // 额外信息
	AdchatroomID64 *uint64     `json:"adchatroom_id64"` // 广告组ID64
}

// MomentsRecommendation 推荐信息
type MomentsRecommendation struct {
	Object *MomentsRecommendObject `json:"object"` // 推荐对象
	Info   *StringValue            `json:"info"`   // 推荐信息
}

// MomentsRecommendObject 推荐对象
type MomentsRecommendObject struct {
	MomentsObject *MomentsObject `json:"moments_object"` // 朋友圈对象
	RecommendXML  *StringValue   `json:"recommend_xml"`  // 推荐XML
}

// MomentsUserPageResult 朋友圈用户页响应
type MomentsUserPageResult struct {
	BaseResponse          *BaseResponseData    `json:"base_response"`             // 基础响应
	FirstPageMD5          *string              `json:"first_page_md5"`            // 首页MD5
	ObjectCount           *uint32              `json:"object_count"`              // 对象数量
	ObjectList            []*MomentsObject     `json:"object_list"`               // 对象列表
	ObjectTotalCount      *uint32              `json:"object_total_count"`        // 对象总数
	NewRequestTime        *uint32              `json:"new_request_time"`          // 新请求时间
	ObjectCountForSameMD5 *uint32              `json:"object_count_for_same_md5"` // 相同MD5的对象数量
	ServerConfig          *MomentsServerConfig `json:"server_config"`             // 服务器配置
	LimitedID             *uint64              `json:"limited_id"`                // 限制ID
	ContinueID            *uint64              `json:"continue_id"`               // 继续ID
	ReturnTips            *string              `json:"return_tips"`               // 返回提示
}

// MomentsDetailResult 朋友圈详情响应
type MomentsDetailResult struct {
	BaseResponse *BaseResponseData `json:"base_response"` // 基础响应
	Object       *MomentsObject    `json:"object"`        // 朋友圈对象
}

// MomentsPostResult 发布朋友圈响应
type MomentsPostResult struct {
	BaseResponse *BaseResponseData `json:"base_response"` // 基础响应
	Object       *MomentsObject    `json:"object"`        // 朋友圈对象
	SpamTips     *string           `json:"spam_tips"`     // 垃圾提示
}

// MomentsCommentResult 朋友圈评论响应
type MomentsCommentResult struct {
	BaseResponse *BaseResponseData `json:"base_response"` // 基础响应
	Object       *MomentsObject    `json:"object"`        // 朋友圈对象
}

// MomentsOperateResult 朋友圈对象操作响应
type MomentsOperateResult struct {
	BaseResponse *BaseResponseData `json:"base_response"` // 基础响应
	Count        *uint32           `json:"count"`         // 操作数量
	List         []int32           `json:"list"`          // 操作结果列表
}
