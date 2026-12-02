package coreport

import "context"

// EventKind 标识 Core 已识别的同步主题
type EventKind string

const (
	EventModifyUserInfo       EventKind = "sync::modify_user_info"       // 表示用户资料变更，载荷为 User
	EventModifyContact        EventKind = "sync::modify_contact"         // 表示联系人资料变更，载荷为 Contact
	EventDeleteContact        EventKind = "sync::delete_contact"         // 表示联系人删除，载荷为 DeletedContact
	EventNewMessage           EventKind = "sync::new_message"            // 表示收到新消息，载荷为 Message
	EventModifyUserAvatar     EventKind = "sync::modify_user_avatar"     // 表示当前账号头像变更，载荷为 Avatar
	EventFunctionSwitch       EventKind = "sync::function_switch"        // 表示功能开关变更，载荷为 Switch
	EventUserInfoExtend       EventKind = "sync::user_info_extend"       // 表示用户扩展资料变更，载荷为 UserExtend
	EventModifyChatroomMember EventKind = "sync::modify_chatroom_member" // 表示群成员资料变更，载荷为 Member
	EventQuitChatroom         EventKind = "sync::quit_chatroom"          // 表示群成员退出，载荷为 MemberQuit
	// 表示群成员显示名变更，载荷为 MemberDisplayName
	EventModifyChatroomMemberDisplayName EventKind = "sync::modify_chatroom_member_display_name"
)

// Event 保存一个 Core 同步事件及其唯一有效载荷
type Event struct {
	Kind              EventKind          // 决定有效载荷
	Message           *IncomingMessage   // 收到的新消息
	Contact           *ContactData       // 发生变更的联系人
	DeletedContact    *ContactDeletion   // 被删除联系人的身份与来源场景
	User              *UserData          // 当前账号资料变更
	Avatar            *AvatarChange      // 当前账号头像变更
	Switch            *FunctionSwitch    // 功能开关状态
	UserExtend        *UserExtendData    // 当前账号扩展资料变更
	Member            *MemberData        // 群成员资料变更，Core 未提供所属群
	MemberQuit        *MemberQuit        // 群成员退出事件
	MemberDisplayName *MemberDisplayName // 群成员显示名变更事件
}

// LoginSink 接收登录流程通知
type LoginSink func(context.Context, LoginNotice) error

// SyncSink 接收 Core 同步事件
type SyncSink func(context.Context, Event) error

// SyncSource 订阅 Core 同步事件
type SyncSource interface {
	// Start 开始推送并返回可重复调用的停止函数
	Start(ctx context.Context, sink SyncSink) (func() error, error)
}

// Lifecycle 管理仅 Embed 模式存在的 Core 生命周期
type Lifecycle interface {
	// Start 启动嵌入的 Core
	Start(ctx context.Context) error
	// Stop 停止嵌入的 Core
	Stop() error
}

// ContactDeletion 保存联系人删除通知中的原始身份字段
type ContactDeletion struct {
	Raw *ContactDeletionData // 完整同步来源，保留 wrapper 和可选值

	Username string  // 被删除联系人的用户名
	Scene    *uint32 // Core 提供的删除场景
}

// UserData 保存用户资料变更通知中的可选原始字段
type UserData struct {
	Raw *UserRecord // 完整同步来源，保留 wrapper 和可选值

	Username  *string // 账号用户名
	Nickname  *string // 昵称
	Gender    *int32  // Core 原始性别值
	Country   *string // 国家或地区
	Province  *string // 省份
	City      *string // 城市
	Signature *string // 个性签名
}

// AvatarChange 保存当前账号头像变更通知
type AvatarChange struct {
	Raw *AvatarChangeData // 完整同步来源，保留 wrapper 和可选值

	Type           *uint32 // Core 原始头像类型
	Data           []byte  // 头像 Buffer 中实际提供的图片字节
	MD5            *string // 图片摘要
	BigAvatarURL   *string // 大头像地址
	SmallAvatarURL *string // 小头像地址
}

// FunctionSwitch 保存功能开关变更通知
type FunctionSwitch struct {
	Raw *FunctionSwitchData // 完整同步来源，保留 wrapper 和可选值

	ID    uint32 // Core 功能开关编号
	Value uint32 // Core 原始开关值
}

// UserExtendData 保存用户扩展资料通知
type UserExtendData struct {
	Raw *UserExtendRecord // 完整同步来源，保留 wrapper 和可选值

	BrandList       *string // 品牌列表原始内容
	BigAvatarURL    *string // 大头像地址
	SmallAvatarURL  *string // 小头像地址
	ExtendXML       *string // 扩展 XML
	RegistryCountry *string // 注册国家或地区
}

// MemberQuit 保存群成员退出通知
type MemberQuit struct {
	Raw *MemberQuitData // 完整同步来源，保留 wrapper 和可选值

	Room     string  // 群用户名
	Username *string // 退出成员用户名
}

// MemberDisplayName 保存群成员显示名变更通知
type MemberDisplayName struct {
	Raw *MemberDisplayNameData // 完整同步来源，保留 wrapper 和可选值

	Room        string  // 群用户名
	Username    string  // 成员用户名
	DisplayName *string // 群内显示名
}
