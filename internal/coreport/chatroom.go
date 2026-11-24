package coreport

import "context"

// ChatroomInfo 保存群资料查询结果中的原始字段
type ChatroomInfo struct {
	Raw *RoomInfoData // 完整群详情响应

	Chatroom                string     // 查询的群用户名
	Announcement            *string    // 群公告
	InfoVersion             *int32     // 公告信息版本
	AnnouncementEditor      *string    // 公告编辑者用户名
	AnnouncementPublishTime *int64     // 公告发布时间
	Status                  *int32     // Core 原始群状态
	BusinessType            *int32     // Core 原始群业务类型
	Tools                   *RoomTools // 来源实际返回的群工具
}

// QRCodeResult 保存群二维码响应
type QRCodeResult struct {
	Raw *QRCodeData // 完整二维码响应

	Image               []byte  // 二维码 Buffer 中实际提供的字节
	URL                 string  // 二维码地址或 Core 返回的二维码内容
	Style               *uint32 // Core 原始二维码样式
	FooterWording       *string // 二维码页脚文案
	RevokeQRCodeID      *string // 二维码撤销标识
	RevokeQRCodeWording *string // 二维码撤销文案
}

// ChatroomMembers 保存群成员名单和 Core 返回的名单状态
type ChatroomMembers struct {
	Raw *RoomMembersData // 完整群成员响应，保留名单外壳存在性

	Chatroom      string          // Core 返回的群用户名
	ServerVersion *int32          // Core 返回的服务端版本
	Count         *uint32         // Core 返回的名单数量
	Members       []MemberData    // Core 返回的成员资料
	InfoMask      *uint32         // Core 返回的名单信息掩码
	Result        OperationResult // Core 原始列表结果
}

// ChatroomCreateResult 保存创建群聊的真实响应结果
type ChatroomCreateResult struct {
	Raw *RoomCreateData // 完整创建响应

	Chatroom       string          // Core 返回的群用户名
	Topic          *string         // Core 返回的群主题
	Contact        *ContactData    // 创建响应实际确认的群资料
	Members        []MemberData    // Core 返回的成员资料
	Items          []ItemResult    // Core 实际返回的逐项成员状态
	MemberCount    *uint32         // Core 返回的群成员数
	BigAvatarURL   *string         // 大头像地址
	SmallAvatarURL *string         // 小头像地址
	AvatarBuffer   *BufferData     // Core 返回的原始头像 Buffer
	Result         OperationResult // Core 原始业务结果
}

// ChatroomOperationResult 保存群成员操作的逐项状态
type ChatroomOperationResult struct {
	Added        *RoomAddMembersData    // 实际添加成员响应
	Removed      *RoomRemoveMembersData // 实际删除成员响应
	BaseResponse *BaseResponseData      // 邀请仅提供的基础响应

	Items  []ItemResult    // Core 实际返回的逐项结果
	Result OperationResult // Core 原始业务结果
}

// Chatroom 提供群聊资料、成员和管理操作
type Chatroom interface {
	// Info 查询群信息
	Info(ctx context.Context, room string) (ChatroomInfo, error)

	// QRCode 查询群二维码
	QRCode(ctx context.Context, room string) (QRCodeResult, error)

	// ListMembers 查询完整群成员名单
	ListMembers(ctx context.Context, room string) (ChatroomMembers, error)

	// MemberDetail 查询指定群成员的联系人详情
	MemberDetail(ctx context.Context, room string, usernames []string) (ContactQueryResult, error)

	// Create 创建群聊
	Create(ctx context.Context, usernames []string) (ChatroomCreateResult, error)

	// AddMembers 添加群成员
	AddMembers(ctx context.Context, room string, usernames []string) (ChatroomOperationResult, error)

	// InviteMembers 邀请群成员
	InviteMembers(ctx context.Context, room string, usernames []string) (ChatroomOperationResult, error)

	// RemoveMembers 移除群成员
	RemoveMembers(ctx context.Context, room string, usernames []string) (ChatroomOperationResult, error)

	// AddAdmins 添加群管理员
	AddAdmins(ctx context.Context, room string, usernames []string) (OperationResult, error)

	// RemoveAdmins 移除群管理员
	RemoveAdmins(ctx context.Context, room string, usernames []string) (OperationResult, error)

	// TransferOwner 转让群主
	TransferOwner(ctx context.Context, room, username string) (OperationResult, error)

	// SetName 设置群名称
	SetName(ctx context.Context, room, name string) (OperationResult, error)

	// SetRemark 设置群备注
	SetRemark(ctx context.Context, room, remark string) (OperationResult, error)

	// SetAnnouncement 设置群公告
	SetAnnouncement(ctx context.Context, room, content string, infoVersion uint32) (OperationResult, error)

	// SetDisplayName 设置当前账号在群内的显示名
	SetDisplayName(ctx context.Context, room, displayName string) (OperationResult, error)

	// SetSavedToContacts 设置群是否保存到通讯录
	SetSavedToContacts(ctx context.Context, room string, enabled bool) (OperationResult, error)

	// Quit 退出群聊
	Quit(ctx context.Context, room string) (OperationResult, error)
}
