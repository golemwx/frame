package coreport

import "context"

// ContactData 保存 Core 联系人资料，不包含 SDK 派生分类
type ContactData struct {
	Raw *ContactRecord // 普通联系人来源完整原始资料

	Username       string        // 联系人用户名
	ContactType    *uint32       // Core 原始联系人类型标志
	VerifyFlag     *uint32       // Core 原始验证标志
	BitMask        *uint32       // Core 原始通讯录掩码
	BitValue       *uint32       // Core 原始通讯录值
	Nickname       *string       // 昵称
	Remark         *string       // 备注
	Alias          *string       // 微信号
	Gender         *int32        // Core 原始性别值
	Country        *string       // 国家或地区
	Province       *string       // 省份
	City           *string       // 城市
	Signature      *string       // 个性签名
	AvatarData     []byte        // avatar_buffer.data 的原始图片字节
	BigAvatarURL   *string       // 大头像地址
	SmallAvatarURL *string       // 小头像地址
	Chatroom       *ChatroomData // 联系人资料中实际出现的群扩展
}

// ChatroomData 保存联系人资料中出现的群扩展
type ChatroomData struct {
	Owner        *string         // Core 提供的群主用户名
	MemberCount  *uint32         // Core 提供的群成员数
	Announcement *string         // Core 提供的群公告
	Members      *MemberListData // Core 提供的群成员列表结构
}

// MemberListData 保存 Core 群成员列表外壳
type MemberListData struct {
	InfoMask *uint32 // 原始名单信息掩码

	Count   *uint32      // Core 提供的成员数
	Members []MemberData // Core 提供的成员资料
}

// MemberData 保存来源中实际出现的群成员资料
type MemberData struct {
	Raw            *MemberRecord       // 通用成员通知完整原始资料
	ListEntry      *RoomMemberEntry    // 完整名单来源原始条目
	ContactEntry   *ContactMemberEntry // 联系人群扩展来源原始条目
	OperationEntry *RoomMemberRecord   // 创建或增删成员响应的原始条目

	Room            string  // 来源明确提供的群用户名
	Username        string  // 成员用户名
	Nickname        *string // 成员昵称
	DisplayName     *string // 群内显示名
	Remark          *string // 联系人备注
	Alias           *string // 微信号
	Gender          *int32  // Core 原始性别值
	ContactType     *uint32 // Core 原始联系人类型标志
	VerifyFlag      *uint32 // Core 原始验证标志
	AvatarData      []byte  // 来源头像 Buffer 中实际图片字节
	BigAvatarURL    *string // 大头像地址
	SmallAvatarURL  *string // 小头像地址
	InviterUsername *string // 邀请人成员的用户名
	Country         *string // 国家或地区
	Province        *string // 省份
	City            *string // 城市
	Signature       *string // 个性签名
	Flags           *uint32 // 来源原始群成员标志
	Status          *uint32 // 来源原始操作状态
	ExtendXML       *string // 来源扩展 XML
}

// ItemResult 保存 Core 批量操作的单项原始状态
type ItemResult struct {
	Username string // 对应用户名
	Code     int64  // Core 原始业务码
	Message  string // Core 原始说明
}

// OperationResult 保存 Core 操作的原始业务状态
type OperationResult struct {
	Raw          *OperateData      // 操作日志原始响应及逐项错误
	BaseResponse *BaseResponseData // 仅返回基础响应的来源状态

	Code    int64  // Core 原始业务码
	Message string // Core 原始说明
}

// ContactItem 是经身份和逐项状态确认后的读取投影
type ContactItem struct {
	Contact *ContactData // 联系人原始资料
	Result  ItemResult   // 对应的逐项结果
}

// ContactTicket 保存 GetContactResponse 中带用户名的原始票据
type ContactTicket struct {
	Username *string // 票据所属用户名
	Ticket   *string // Core 返回的票据
}

// ContactQueryResult 保存联系人详情响应及明确的读取投影
type ContactQueryResult struct {
	Raw *ContactQueryData // 完整联系人查询响应

	ContactCount       *int32          // Core 返回的联系人数量
	Contacts           []ContactData   // Core 原始联系人列表
	Codes              []int32         // Core 原始逐项状态码
	Tickets            []ContactTicket // Core 原始好友申请票据列表
	SendMessageTickets [][]byte        // Core 原始发送消息票据列表
	Items              []ContactItem   // 经身份和逐项状态确认后的读取投影
}

// SearchContactParams 保存联系人搜索请求
type SearchContactParams struct {
	Keyword     string // 搜索关键词
	FromScene   uint32 // 搜索来源场景
	SearchScene uint32 // 搜索场景
}

// SearchContactResult 保存联系人搜索结果
type SearchContactResult struct {
	Raw *SearchContactData // 完整搜索响应

	Contacts       []ContactData   // 搜索返回的联系人资料
	V1             string          // Core 返回的申请校验参数
	V2             string          // Core 返回的申请校验参数
	AntispamTicket string          // Core 返回的反垃圾票据
	Result         OperationResult // Core 原始业务结果
}

// FriendRequest 保存好友申请参数
type FriendRequest struct {
	V1      string // Core 申请参数
	V2      string // Core 申请参数
	Content string // 申请附言
	Scene   uint32 // 申请场景
}

// FriendVerification 保存好友验证通过参数
type FriendVerification struct {
	V1    string // Core 验证参数
	V2    string // Core 验证参数
	Scene uint32 // 验证场景
}

// ContactOperationResult 保存联系人操作及对应用户名
type ContactOperationResult struct {
	Raw *ContactOperationData // 完整验证用户响应

	Username string          // 操作目标用户名
	Result   OperationResult // Core 原始操作结果
}

// Contact 提供联系人查询及变更操作
type Contact interface {
	// List 返回通讯录用户名
	List(ctx context.Context) ([]string, error)

	// Detail 查询联系人详情
	Detail(ctx context.Context, usernames []string) (ContactQueryResult, error)

	// Search 按 Core 搜索参数查找联系人
	Search(ctx context.Context, params SearchContactParams) (SearchContactResult, error)

	// SendRequest 提交好友申请
	SendRequest(ctx context.Context, params FriendRequest) (ContactOperationResult, error)

	// PassVerify 通过好友验证
	PassVerify(ctx context.Context, params FriendVerification) (ContactOperationResult, error)

	// SetRemark 设置联系人备注
	SetRemark(ctx context.Context, username, remark string) (OperationResult, error)

	// Blacklist 添加或移除黑名单
	Blacklist(ctx context.Context, username string, enabled bool) (OperationResult, error)

	// Delete 删除联系人
	Delete(ctx context.Context, username string) (OperationResult, error)
}
