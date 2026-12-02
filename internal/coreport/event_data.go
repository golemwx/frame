package coreport

// UserRecord 修改用户信息
type UserRecord struct {
	BitFlag             *uint32              `json:"bit_flag"`              // 位标志
	UserName            *StringValue         `json:"user_name"`             // 用户名
	NickName            *StringValue         `json:"nick_name"`             // 昵称
	UIN                 *uint32              `json:"uin"`                   // 绑定UIN
	Email               *StringValue         `json:"email"`                 // 绑定邮箱
	Mobile              *StringValue         `json:"mobile"`                // 绑定手机
	Status              *uint32              `json:"status"`                // 状态
	AvatarLen           *uint32              `json:"avatar_len"`            // 头像长度
	AvatarBuffer        []byte               `json:"avatar_buffer"`         // 头像缓冲区
	Gender              *int32               `json:"gender"`                // 性别
	Province            *string              `json:"province"`              // 省份
	City                *string              `json:"city"`                  // 城市
	Signature           *string              `json:"signature"`             // 签名
	PersonalCard        *uint32              `json:"personal_card"`         // 个人名片
	DisturbSetting      *EventDisturbSetting `json:"disturb_setting"`       // 免打扰设置
	PluginFlag          *uint32              `json:"plugin_flag"`           // 插件标志
	VerifyFlag          *uint32              `json:"verify_flag"`           // 验证标志
	VerifyInfo          *string              `json:"verify_info"`           // 验证信息
	Point               *uint32              `json:"point"`                 // 积分
	Experience          *uint32              `json:"experience"`            // 经验
	Level               *uint32              `json:"level"`                 // 等级
	LevelLowExperience  *uint32              `json:"level_low_experience"`  // 等级低经验
	LevelHighExperience *uint32              `json:"level_high_experience"` // 等级高经验
	Weibo               *string              `json:"weibo"`                 // 微博
	PluginSwitch        *uint32              `json:"plugin_switch"`         // 插件开关
	GmailList           *UserRecordGmailList `json:"gmail_list"`            // Gmail列表
	Alias               *string              `json:"alias"`                 // 别名
	WeiboNickname       *string              `json:"weibo_nickname"`        // 微博昵称
	WeiboFlag           *uint32              `json:"weibo_flag"`            // 微博标志
	FacebookFlag        *uint32              `json:"facebook_flag"`         // Facebook标志
	FacebookUserID      *uint64              `json:"facebook_userid"`       // Facebook用户ID
	FacebookUsername    *string              `json:"facebook_username"`     // Facebook用户名
	AlbumStyle          *int32               `json:"album_style"`           // 相册样式
	AlbumFlag           *int32               `json:"album_flag"`            // 相册标志
	AlbumBGImageID      *string              `json:"album_bg_image_id"`     // 相册背景图ID
	NewsCategory        *uint32              `json:"news_category"`         // 腾讯新闻分类
	FacebookToken       *string              `json:"facebook_token"`        // Facebook令牌
	Country             *string              `json:"country"`               // 国家
}

// EventDisturbSetting 免打扰设置
type EventDisturbSetting struct {
	NightSetting  *uint32                      `json:"night_setting"`   // 夜间设置
	NightTime     *EventDisturbSettingTimeSpan `json:"night_time"`      // 夜间时间
	AllDaySetting *uint32                      `json:"all_day_setting"` // 全天设置
	AllDayTime    *EventDisturbSettingTimeSpan `json:"all_day_time"`    // 全天时间
}

// EventDisturbSettingTimeSpan 免打扰时间段
type EventDisturbSettingTimeSpan struct {
	BeginHour *uint32 `json:"begin_hour"` // 开始小时
	BeginMin  *uint32 `json:"begin_min"`  // 开始分钟
	EndHour   *uint32 `json:"end_hour"`   // 结束小时
	EndMin    *uint32 `json:"end_min"`    // 结束分钟
}

// UserRecordGmailList Gmail列表
type UserRecordGmailList struct {
	Count *uint32                    `json:"count"` // 数量
	List  []*UserRecordGmailListInfo `json:"list"`  // 列表
}

// UserRecordGmailListInfo Gmail信息
type UserRecordGmailListInfo struct {
	Account *string `json:"account"`  // Gmail账号
	Switch  *uint32 `json:"switch"`   // Gmail开关
	ErrCode *uint32 `json:"err_code"` // Gmail错误码
}

// ContactDeletionData 删除联系人
type ContactDeletionData struct {
	Username *StringValue `json:"username"` // 用户名
	Scene    *uint32      `json:"scene"`    // 删除联系人场景
}

// IncomingMessageData 新增消息
type IncomingMessageData struct {
	ID          *int32       `json:"id"`           // 消息ID
	Sender      *StringValue `json:"sender"`       // 发送者用户名
	Receiver    *StringValue `json:"receiver"`     // 接收者用户名
	Type        *int32       `json:"type"`         // 消息类型
	Content     *StringValue `json:"content"`      // 消息内容
	Status      *uint32      `json:"status"`       // 状态
	ImageStatus *uint32      `json:"image_status"` // 图片状态
	ImageBuffer *BufferData  `json:"image_buffer"` // 图片缓冲区
	CreateTime  *int64       `json:"create_time"`  // 创建时间
	Source      *string      `json:"source"`       // 消息来源
	PushContent *string      `json:"push_content"` // 推送内容
	NewID       *uint64      `json:"new_id"`       // 新消息ID
	Sequence    *uint32      `json:"sequence"`     // 消息序列号
}

// AvatarChangeData 修改用户头像
type AvatarChangeData struct {
	Type           *uint32 `json:"type"`             // 头像类型
	Size           *uint32 `json:"size"`             // 头像长度
	Buffer         []byte  `json:"buffer"`           // 头像缓冲区
	MD5            *string `json:"md5"`              // 头像MD5
	BigAvatarURL   *string `json:"big_avatar_url"`   // 大头像URL
	SmallAvatarURL *string `json:"small_avatar_url"` // 小头像URL
}

// FunctionSwitchData 功能开关
type FunctionSwitchData struct {
	ID    *uint32 `json:"id"`    // 开关ID
	Value *uint32 `json:"value"` // 开关值
}

// UserExtendRecord 用户信息扩展
type UserExtendRecord struct {
	BrandList           *string                   `json:"brand_list"`            // 我的品牌列表
	MessagePushSound    *string                   `json:"message_push_sound"`    // 消息推送声音
	VoipPushSound       *string                   `json:"voip_push_sound"`       // VoIP推送声音
	BigChatroomSize     *uint32                   `json:"big_chatroom_size"`     // 大群大小
	BigChatroomQuota    *uint32                   `json:"big_chatroom_quota"`    // 大群配额
	BigChatroomInvite   *uint32                   `json:"big_chatroom_invite"`   // 大群邀请
	SafeMobile          *string                   `json:"safe_mobile"`           // 安全手机
	BigAvatarURL        *string                   `json:"big_avatar_url"`        // 大头像URL
	SmallAvatarURL      *string                   `json:"small_avatar_url"`      // 小头像URL
	MainAccountType     *uint32                   `json:"main_account_type"`     // 主账号类型
	ExtendXML           *StringValue              `json:"extend_xml"`            // 扩展XML
	SafeDeviceList      *EventSafeDeviceList      `json:"safe_device_list"`      // 安全设备列表
	SafeDevice          *uint32                   `json:"safe_device"`           // 安全设备
	GrayscaleFlag       *uint32                   `json:"grayscale_flag"`        // 灰度标志
	GoogleContactName   *string                   `json:"google_contact_name"`   // Google联系人名称
	IDCardNum           *string                   `json:"id_card_num"`           // 身份证号
	RealName            *string                   `json:"real_name"`             // 真实姓名
	RegistryCountry     *string                   `json:"registry_country"`      // 注册国家
	BbpPid              *string                   `json:"bbp_pid"`               // BBPPID
	BbpIn               *string                   `json:"bbp_in"`                // BBPIN
	BbmNickName         *string                   `json:"bbm_nick_name"`         // BBM昵称
	LinkedinContactItem *EventLinkedinContactItem `json:"linkedin_contact_item"` // LinkedIn联系人项
	KfInfo              *string                   `json:"kf_info"`               // 客服信息
	PatternLockInfo     *EventPatternLockInfo     `json:"pattern_lock_info"`     // 图案锁信息
	SecurityDeviceID    *string                   `json:"security_device_id"`    // 安全设备ID
	PayWalletType       *uint32                   `json:"pay_wallet_type"`       // 支付钱包类型
	MicroStoreInfo      *string                   `json:"micro_store_info"`      // 微店信息
	WalletRegion        *uint32                   `json:"wallet_region"`         // 钱包地区
	ExtendStatus        *uint64                   `json:"extend_status"`         // 扩展状态
	F2FPushSound        *string                   `json:"f2f_push_sound"`        // 面对面推送声音
	UserStatus          *uint32                   `json:"user_status"`           // 用户状态
	PaySetting          *uint64                   `json:"pay_setting"`           // 支付设置
}

// EventSafeDeviceList 安全设备列表
type EventSafeDeviceList struct {
	Count *int32             `json:"count"` // 数量
	List  []*EventSafeDevice `json:"list"`  // 列表
}

// EventSafeDevice 安全设备
type EventSafeDevice struct {
	Name       *string `json:"name"`        // 名称
	UUID       *string `json:"uuid"`        // UUID
	DeviceType *string `json:"device_type"` // 设备类型
	CreateTime *uint32 `json:"create_time"` // 创建时间
}

// EventLinkedinContactItem LinkedIn联系人项
type EventLinkedinContactItem struct {
	LinkedinName      *string `json:"linkedin_name"`       // LinkedIn名称
	LinkedinMemberID  *string `json:"linkedin_member_id"`  // LinkedIn成员ID
	LinkedinPublicURL *string `json:"linkedin_public_url"` // LinkedIn公开URL
}

// EventPatternLockInfo 图案锁信息
type EventPatternLockInfo struct {
	PatternVersion *uint32     `json:"pattern_version"` // 图案版本
	Sign           *BufferData `json:"sign"`            // 签名
	LockStatus     *uint32     `json:"lock_status"`     // 锁定状态
}

// MemberQuitData 退出群聊
type MemberQuitData struct {
	Chatroom *StringValue `json:"chatroom"` // 群ID
	Username *StringValue `json:"username"` // 用户名
}

// MemberDisplayNameData 修改群成员显示名称
type MemberDisplayNameData struct {
	Chatroom    *string `json:"chatroom"`     // 群ID
	Username    *string `json:"username"`     // 用户名
	DisplayName *string `json:"display_name"` // 显示名称
}
