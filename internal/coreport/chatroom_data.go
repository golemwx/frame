package coreport

// RoomMemberRecord 群成员信息
type RoomMemberRecord struct {
	Username        *StringValue `json:"username"`         // 成员用户名
	Status          *uint32      `json:"status"`           // 成员状态
	Nickname        *StringValue `json:"nickname"`         // 昵称
	NicknameJianpin *StringValue `json:"nickname_jianpin"` // 拼音首字母
	NicknameQuanpin *StringValue `json:"nickname_quanpin"` // 全拼
	Gender          *int32       `json:"gender"`           // 性别
	Remark          *StringValue `json:"remark"`           // 备注
	RemarkJianpin   *StringValue `json:"remark_jianpin"`   // 备注拼音首字母
	RemarkQuanpin   *StringValue `json:"remark_quanpin"`   // 备注全拼简拼
	ContactType     *uint32      `json:"contact_type"`     // 联系人类型
	Province        *string      `json:"province"`         // 省份
	City            *string      `json:"city"`             // 城市
	Signature       *string      `json:"signature"`        // 签名
	PersonalCard    *uint32      `json:"personal_card"`    // 个人名片
	VerifyFlag      *uint32      `json:"verify_flag"`      // 验证标志
	VerifyInfo      *string      `json:"verify_info"`      // 验证信息
	Country         *string      `json:"country"`          // 国家
}

// RoomInfoData 获取群详情响应
type RoomInfoData struct {
	BaseResponse            *BaseResponseData `json:"base_response"`             // 基础响应
	Announcement            *string           `json:"announcement"`              // 群公告
	InfoVersion             *int32            `json:"info_version"`              // 群信息版本
	AnnouncementEditor      *string           `json:"announcement_editor"`       // 公告编辑者
	AnnouncementPublishTime *int32            `json:"announcement_publish_time"` // 公告发布时间
	Status                  *int32            `json:"status"`                    // 群状态
	BusinessType            *int32            `json:"business_type"`             // 群业务类型
	Tools                   *RoomTools        `json:"tools"`                     // 群工具
}

// RoomTools 群工具
type RoomTools struct {
	AppCount *int32      `json:"app_count"` // 群工具小程序数量
	AppList  []*RoomTool `json:"app_list"`  // 群工具小程序列表
}

// RoomTool 群工具待办
type RoomTool struct {
	ID           *string `json:"id"`             // 待办ID
	Username     *string `json:"username"`       // 用户名
	Path         *string `json:"path"`           // 路径
	Time         *int32  `json:"time"`           // 时间
	CustomInfo   []byte  `json:"custom_info"`    // 自定义信息
	Title        *string `json:"title"`          // 标题
	Creator      *string `json:"creator"`        // 创建者
	RelatedMsgID *uint64 `json:"related_msg_id"` // 相关消息ID
	Manager      *string `json:"manager"`        // 管理员
}

// QRCodeData 获取二维码响应
type QRCodeData struct {
	BaseResponse        *BaseResponseData `json:"base_response"`         // 基础响应
	QRCodeBuffer        *BufferData       `json:"qrcode_buffer"`         // 二维码图片数据
	Style               *uint32           `json:"style"`                 // 服务端下发的样式版本号
	FooterWording       *string           `json:"footer_wording"`        // 底部文字
	RevokeQRCodeID      *string           `json:"revoke_qrcode_id"`      // 撤销二维码的标识
	RevokeQRCodeWording *string           `json:"revoke_qrcode_wording"` // 撤销后的提示文字
}

// RoomMembersData 获取群成员详情响应
type RoomMembersData struct {
	BaseResponse  *BaseResponseData `json:"base_response"`  // 基础响应
	Chatroom      *string           `json:"chatroom"`       // 群ID
	ServerVersion *int32            `json:"server_version"` // 服务端版本
	Result        *RoomMemberList   `json:"result"`         // 群成员数据
}

// RoomMemberList 群成员数据
type RoomMemberList struct {
	Count    *uint32            `json:"count"`     // 成员数量
	List     []*RoomMemberEntry `json:"list"`      // 群成员列表
	InfoMask *uint32            `json:"info_mask"` // 信息掩码
}

// RoomMemberEntry 群成员信息
type RoomMemberEntry struct {
	Username        *string `json:"username"`         // 用户名
	Nickname        *string `json:"nickname"`         // 昵称
	DisplayName     *string `json:"display_name"`     // 显示名称
	BigAvatarURL    *string `json:"big_avatar_url"`   // 大头像URL
	SmallAvatarURL  *string `json:"small_avatar_url"` // 小头像URL
	Flag            *uint32 `json:"flag"`             // 群成员标志
	InviterUsername *string `json:"inviter_username"` // 邀请者用户名
}

// RoomCreateData 创建群聊响应
type RoomCreateData struct {
	BaseResponse   *BaseResponseData   `json:"base_response"`    // 基础响应
	Topic          *StringValue        `json:"topic"`            // 群名称
	TopicJianpin   *StringValue        `json:"topic_jianpin"`    // 拼音首字母
	TopicQuanpin   *StringValue        `json:"topic_quanpin"`    // 全拼
	MemberCount    *uint32             `json:"member_count"`     // 成员数量
	MemberList     []*RoomMemberRecord `json:"member_list"`      // 成员列表
	Chatroom       *StringValue        `json:"chatroom"`         // 群ID
	AvatarBuffer   *BufferData         `json:"avatar_buffer"`    // 头像缓冲区
	BigAvatarURL   *string             `json:"big_avatar_url"`   // 大头像URL
	SmallAvatarURL *string             `json:"small_avatar_url"` // 小头像URL
}

// RoomAddMembersData 添加群成员响应
type RoomAddMembersData struct {
	BaseResponse *BaseResponseData   `json:"base_response"` // 基础响应
	MemberCount  *uint32             `json:"member_count"`  // 成员数量
	MemberList   []*RoomMemberRecord `json:"member_list"`   // 成员列表
}

// RoomRemoveMembersData 删除群成员响应
type RoomRemoveMembersData struct {
	BaseResponse *BaseResponseData   `json:"base_response"` // 基础响应
	MemberCount  *uint32             `json:"member_count"`  // 成员数量
	MemberList   []*RoomMemberRecord `json:"member_list"`   // 成员列表
}
