package coreport

// ContactSyncSNSUserInfo 朋友圈用户信息
type ContactSyncSNSUserInfo struct {
	Flag       *uint32 `json:"flag"`         // 朋友圈标志
	BGImageID  *string `json:"bg_image_id"`  // 朋友圈背景图ID
	BGObjectID *uint64 `json:"bg_object_id"` // 朋友圈背景对象ID
	FlagExtend *uint32 `json:"flag_extend"`  // 朋友圈扩展标志
}

// ContactSyncCustomizedInfo 自定义信息
type ContactSyncCustomizedInfo struct {
	BrandFlag    *uint32 `json:"brand_flag"`     // 品牌标志
	ExtendInfo   *string `json:"extend_info"`    // 外部信息
	BrandInfo    *string `json:"brand_info"`     // 品牌信息
	BrandIconURL *string `json:"brand_icon_url"` // 品牌图标URL
}

// ContactRecord 修改联系人
type ContactRecord struct {
	Username          *StringValue               `json:"username"`            // 用户名
	Nickname          *StringValue               `json:"nickname"`            // 昵称
	NicknameJianpin   *StringValue               `json:"nickname_jianpin"`    // 拼音首字母
	NicknameQuanpin   *StringValue               `json:"nickname_quanpin"`    // 全拼
	Gender            *int32                     `json:"gender"`              // 性别
	AvatarBuffer      *BufferData                `json:"avatar_buffer"`       // 头像缓冲区
	BitMask           *uint32                    `json:"bit_mask"`            // 位掩码
	BitValue          *uint32                    `json:"bit_value"`           // 位值
	ImageFlag         *uint32                    `json:"image_flag"`          // 头像标志
	Remark            *StringValue               `json:"remark"`              // 备注
	RemarkJianpin     *StringValue               `json:"remark_jianpin"`      // 备注拼音首字母
	RemarkQuanpin     *StringValue               `json:"remark_quanpin"`      // 备注全拼简拼
	ContactType       *uint32                    `json:"contact_type"`        // 联系人类型
	ChatroomInfoCount *uint32                    `json:"chatroom_info_count"` // 群组信息数量
	ChatroomInfoList  []*ContactRoomInfo         `json:"chatroom_info_list"`  // 群组信息列表
	DomainList        []*StringValue             `json:"domain_list"`         // 域列表
	ChatroomNotify    *uint32                    `json:"chatroom_notify"`     // 群聊通知
	AddContactScene   *uint32                    `json:"add_contact_scene"`   // 添加联系人场景
	Province          *string                    `json:"province"`            // 省份
	City              *string                    `json:"city"`                // 城市
	Signature         *string                    `json:"signature"`           // 签名
	PersonalCard      *uint32                    `json:"personal_card"`       // 个人名片
	HasHdAvatar       *uint32                    `json:"has_hd_avatar"`       // 是否有微信高清头像
	VerifyFlag        *uint32                    `json:"verify_flag"`         // 验证标志
	VerifyInfo        *string                    `json:"verify_info"`         // 验证信息
	Level             *int32                     `json:"level"`               // 等级
	Source            *uint32                    `json:"source"`              // 来源
	Weibo             *string                    `json:"weibo"`               // 微博
	VerifyContent     *string                    `json:"verify_content"`      // 验证内容
	Alias             *string                    `json:"alias"`               // 别名
	ChatroomOwner     *string                    `json:"chatroom_owner"`      // 群主
	WeiboNickname     *string                    `json:"weibo_nickname"`      // 微博昵称
	WeiboFlag         *uint32                    `json:"weibo_flag"`          // 微博标志
	AlbumStyle        *int32                     `json:"album_style"`         // 相册样式
	AlbumFlag         *int32                     `json:"album_flag"`          // 相册标志
	AlbumBGImageID    *string                    `json:"album_bg_image_id"`   // 相册背景图ID
	SNSUserInfo       *ContactSyncSNSUserInfo    `json:"sns_user_info"`       // 朋友圈用户信息
	Country           *string                    `json:"country"`             // 国家
	BigAvatarURL      *string                    `json:"big_avatar_url"`      // 大头像URL
	SmallAvatarURL    *string                    `json:"small_avatar_url"`    // 小头像URL
	BrandList         *string                    `json:"brand_list"`          // 我的品牌列表
	CustomizedInfo    *ContactSyncCustomizedInfo `json:"customized_info"`     // 自定义信息
	ChatroomData      *string                    `json:"chatroom_data"`       // 群聊数据
	AvatarMD5         *string                    `json:"avatar_md5"`          // 头像MD5
	EncryptUsername   *string                    `json:"encrypt_username"`    // 加密用户名
	IDCardNum         *string                    `json:"id_card_num"`         // 身份证号
	RealName          *string                    `json:"real_name"`           // 真实姓名
	MobileHash        *string                    `json:"mobile_hash"`         // 手机哈希
	MobileFullHash    *string                    `json:"mobile_full_hash"`    // 手机完整哈希
	// 附加联系人列表
	AdditionalContactList *ContactAdditionalList `json:"additional_contact_list"`
	ChatroomVersion       *uint32                `json:"chatroom_version"`      // 群聊版本
	ExtendInfo            *string                `json:"extend_info"`           // 扩展信息
	ChatroomMaxCount      *uint32                `json:"chatroom_max_count"`    // 群聊最大人数
	ChatroomAccessType    *uint32                `json:"chatroom_access_type"`  // 群聊访问类型
	Members               *ContactMemberList     `json:"members"`               // 群成员数据
	DeleteFlag            *int32                 `json:"delete_flag"`           // 删除标志
	Description           *string                `json:"description"`           // 描述
	CardImageURL          *string                `json:"card_image_url"`        // 名片图片URL
	LabelIDList           *string                `json:"label_id_list"`         // 标签ID列表
	MobileInfo            *ContactMobileInfo     `json:"mobile_info"`           // 电话号码列表信息
	MicroStoreInfo        *string                `json:"micro_store_info"`      // 微店信息
	ChatroomInfoVersion   *int32                 `json:"chatroom_info_version"` // 群聊信息版本
	DeleteContactScene    *int32                 `json:"delete_contact_scene"`  // 删除联系人场景
	ChatroomStatus        *int32                 `json:"chatroom_status"`       // 群聊状态
	ExtendFlag            *int32                 `json:"extend_flag"`           // 扩展标志
	SourceExtendInfo      *string                `json:"source_extend_info"`    // 来源扩展信息
	// 群聊业务类型
	ChatroomBusinessType *uint32 `json:"chatroom_business_type"`
}

// ContactRoomInfo 群组信息
type ContactRoomInfo struct {
	Username *StringValue `json:"username"` // 用户名
	Nickname *StringValue `json:"nickname"` // 昵称
}

// ContactAdditionalList 附加联系人列表
type ContactAdditionalList struct {
	Item *ContactLinkedinEntry `json:"item"` // LinkedIn联系人项
}

// ContactLinkedinEntry LinkedIn联系人项
type ContactLinkedinEntry struct {
	Name      *string `json:"name"`       // LinkedIn名称
	MemberID  *string `json:"member_id"`  // LinkedIn成员ID
	PublicURL *string `json:"public_url"` // LinkedIn公开URL
}

// ContactMemberList 群成员数据
type ContactMemberList struct {
	Count    *uint32               `json:"count"`     // 成员数量
	List     []*ContactMemberEntry `json:"list"`      // 群成员列表
	InfoMask *uint32               `json:"info_mask"` // 信息掩码
}

// ContactMemberEntry 群成员信息
type ContactMemberEntry struct {
	Username           *string `json:"username"`             // 用户名
	Nickname           *string `json:"nickname"`             // 昵称
	DisplayName        *string `json:"display_name"`         // 显示名称
	BigAvatarURL       *string `json:"big_avatar_url"`       // 大头像URL
	SmallAvatarURL     *string `json:"small_avatar_url"`     // 小头像URL
	ChatroomMemberFlag *uint32 `json:"chatroom_member_flag"` // 群成员标志
	InviterUsername    *string `json:"inviter_username"`     // 邀请者用户名
	ExtendXML          *string `json:"extend_xml"`           // 入群追溯消息
}

// ContactMobileInfo 电话号码列表信息
type ContactMobileInfo struct {
	Count *uint32  `json:"count"` // 数量
	List  []string `json:"list"`  // 电话号码列表
}

// MemberRecord 修改群成员
type MemberRecord struct {
	Username        *StringValue               `json:"username"`          // 用户名
	Nickname        *StringValue               `json:"nickname"`          // 昵称
	NicknameJianpin *StringValue               `json:"nickname_jianpin"`  // 拼音首字母
	NicknameQuanpin *StringValue               `json:"nickname_quanpin"`  // 全拼
	Gender          *int32                     `json:"gender"`            // 性别
	AvatarBuffer    *BufferData                `json:"avatar_buffer"`     // 头像缓冲区
	ImageFlag       *uint32                    `json:"image_flag"`        // 头像标志
	Remark          *StringValue               `json:"remark"`            // 备注
	RemarkJianpin   *StringValue               `json:"remark_jianpin"`    // 备注拼音首字母
	RemarkQuanpin   *StringValue               `json:"remark_quanpin"`    // 备注全拼简拼
	ContactType     *uint32                    `json:"contact_type"`      // 联系人类型
	Province        *string                    `json:"province"`          // 省份
	City            *string                    `json:"city"`              // 城市
	Signature       *string                    `json:"signature"`         // 签名
	PersonalCard    *uint32                    `json:"personal_card"`     // 个人名片
	VerifyFlag      *uint32                    `json:"verify_flag"`       // 验证标志
	VerifyInfo      *string                    `json:"verify_info"`       // 验证信息
	Weibo           *string                    `json:"weibo"`             // 微博
	VerifyContent   *string                    `json:"verify_content"`    // 验证内容
	WeiboNickname   *string                    `json:"weibo_nickname"`    // 微博昵称
	WeiboFlag       *uint32                    `json:"weibo_flag"`        // 微博标志
	AlbumStyle      *int32                     `json:"album_style"`       // 相册样式
	AlbumFlag       *int32                     `json:"album_flag"`        // 相册标志
	AlbumBGImageID  *string                    `json:"album_bg_image_id"` // 相册背景图ID
	Alias           *string                    `json:"alias"`             // 别名
	SNSUserInfo     *ContactSyncSNSUserInfo    `json:"sns_user_info"`     // 朋友圈用户信息
	Country         *string                    `json:"country"`           // 国家
	BigAvatarURL    *string                    `json:"big_avatar_url"`    // 大头像URL
	SmallAvatarURL  *string                    `json:"small_avatar_url"`  // 小头像URL
	BrandList       *string                    `json:"brand_list"`        // 我的品牌列表
	CustomizedInfo  *ContactSyncCustomizedInfo `json:"customized_info"`   // 自定义信息
}

// ContactQueryData 获取联系人详情响应
type ContactQueryData struct {
	BaseResponse          *BaseResponseData     `json:"base_response"`            // 基础响应
	ContactCount          *int32                `json:"contact_count"`            // 联系人数量
	ContactList           []*ContactRecord      `json:"contact_list"`             // 联系人列表
	Code                  []int32               `json:"code"`                     // 返回码列表
	Ticket                []*ContactValidTicket `json:"ticket"`                   // 验证用户票据，正常好友为空
	SendMessageTicketList [][]byte              `json:"send_message_ticket_list"` // 发消息票据列表
}

// ContactValidTicket 验证用户有效票据
type ContactValidTicket struct {
	Username *string `json:"username"` // 用户名
	Ticket   *string `json:"ticket"`   // 票据
}

// SearchContactData 搜索联系人响应
type SearchContactData struct {
	BaseResponse       *BaseResponseData       `json:"base_response"`         // 基础响应
	Username           *StringValue            `json:"username"`              // 用户名
	Nickname           *StringValue            `json:"nickname"`              // 昵称
	NicknameJianpin    *StringValue            `json:"nickname_jianpin"`      // 拼音首字母
	NicknameQuanpin    *StringValue            `json:"nickname_quanpin"`      // 全拼
	Gender             *int32                  `json:"gender"`                // 性别
	AvatarBuffer       *BufferData             `json:"avatar_buffer"`         // 头像缓冲区
	Province           *string                 `json:"province"`              // 省份
	City               *string                 `json:"city"`                  // 城市
	Signature          *string                 `json:"signature"`             // 签名
	PersonalCard       *uint32                 `json:"personal_card"`         // 个人名片
	VerifyFlag         *int32                  `json:"verify_flag"`           // 验证标志
	VerifyInfo         *string                 `json:"verify_info"`           // 验证信息
	Weibo              *string                 `json:"weibo"`                 // 微博
	Alias              *string                 `json:"alias"`                 // 别名
	WeiboNickname      *string                 `json:"weibo_nickname"`        // 微博昵称
	WeiboFlag          *int32                  `json:"weibo_flag"`            // 微博标志
	AlbumStyle         *int32                  `json:"album_style"`           // 相册样式
	AlbumFlag          *int32                  `json:"album_flag"`            // 相册标志
	AlbumBGImageID     *string                 `json:"album_bg_image_id"`     // 相册背景图ID
	SNSUserInfo        *ContactSNSUserInfo     `json:"sns_user_info"`         // 朋友圈用户信息
	Country            *string                 `json:"country"`               // 国家
	BrandList          *string                 `json:"brand_list"`            // 我的品牌列表
	CustomizedInfo     *ContactCustomizedInfo  `json:"customized_info"`       // 自定义信息
	ContactCount       *uint32                 `json:"contact_count"`         // 联系人数量
	ContactList        []*SearchContactEntry   `json:"contact_list"`          // 联系人列表
	BigAvatarURL       *string                 `json:"big_avatar_url"`        // 大头像URL
	SmallAvatarURL     *string                 `json:"small_avatar_url"`      // 小头像URL
	ResponseBuffer     *BufferData             `json:"response_buffer"`       // 响应缓冲区
	AntispamTicket     *string                 `json:"antispam_ticket"`       // 反垃圾票据
	KfWorkerID         *string                 `json:"kf_worker_id"`          // 客服工作者ID
	MatchType          *uint32                 `json:"match_type"`            // 匹配类型
	PopupInfoMsg       *string                 `json:"popup_info_msg"`        // 弹窗信息
	OpenIMContactCount *uint32                 `json:"open_im_contact_count"` // OpenIM联系人数量
	OpenIMContactList  []*ContactOpenIMContact `json:"open_im_contact_list"`  // OpenIM联系人列表
}

// ContactSNSUserInfo 朋友圈用户信息
type ContactSNSUserInfo struct {
	Flag       *uint32 `json:"flag"`         // 朋友圈标志
	BGImageID  *string `json:"bg_image_id"`  // 朋友圈背景图ID
	BGObjectID *uint64 `json:"bg_object_id"` // 朋友圈背景对象ID
	FlagExtend *uint32 `json:"flag_extend"`  // 朋友圈扩展标志
}

// ContactCustomizedInfo 自定义信息
type ContactCustomizedInfo struct {
	BrandFlag    *uint32 `json:"brand_flag"`     // 品牌标志
	ExtendInfo   *string `json:"extend_info"`    // 外部信息
	BrandInfo    *string `json:"brand_info"`     // 品牌信息
	BrandIconURL *string `json:"brand_icon_url"` // 品牌图标URL
}

// SearchContactEntry 搜索联系人项
type SearchContactEntry struct {
	Username        *StringValue           `json:"username"`          // 用户名
	Nickname        *StringValue           `json:"nickname"`          // 昵称
	NicknameJianpin *StringValue           `json:"nickname_jianpin"`  // 拼音首字母
	NicknameQuanpin *StringValue           `json:"nickname_quanpin"`  // 全拼
	Gender          *int32                 `json:"gender"`            // 性别
	AvatarBuffer    *BufferData            `json:"avatar_buffer"`     // 头像缓冲区
	Province        *string                `json:"province"`          // 省份
	City            *string                `json:"city"`              // 城市
	Signature       *string                `json:"signature"`         // 签名
	PersonalCard    *uint32                `json:"personal_card"`     // 个人名片
	VerifyFlag      *uint32                `json:"verify_flag"`       // 验证标志
	VerifyInfo      *string                `json:"verify_info"`       // 验证信息
	Weibo           *string                `json:"weibo"`             // 微博
	Alias           *string                `json:"alias"`             // 别名
	WeiboNickname   *string                `json:"weibo_nickname"`    // 微博昵称
	WeiboFlag       *uint32                `json:"weibo_flag"`        // 微博标志
	AlbumStyle      *int32                 `json:"album_style"`       // 相册样式
	AlbumFlag       *int32                 `json:"album_flag"`        // 相册标志
	AlbumBGImageID  *string                `json:"album_bg_image_id"` // 相册背景图ID
	SNSUserInfo     *ContactSNSUserInfo    `json:"sns_user_info"`     // 朋友圈用户信息
	Country         *string                `json:"country"`           // 国家
	BrandList       *string                `json:"brand_list"`        // 我的品牌列表
	CustomizedInfo  *ContactCustomizedInfo `json:"customized_info"`   // 自定义信息
	BigAvatarURL    *string                `json:"big_avatar_url"`    // 大头像URL
	SmallAvatarURL  *string                `json:"small_avatar_url"`  // 小头像URL
	AntispamTicket  *string                `json:"antispam_ticket"`   // 反垃圾票据
	MatchType       *uint32                `json:"match_type"`        // 匹配类型
}

// ContactOpenIMContact OpenIM联系人
type ContactOpenIMContact struct {
	Username        *string                         `json:"username"`         // TP用户名
	Nickname        *string                         `json:"nickname"`         // 昵称
	Type            *uint32                         `json:"type"`             // 类型
	Remark          *string                         `json:"remark"`           // 备注
	BigAvatar       *string                         `json:"big_avatar"`       // 大头像
	SmallAvatar     *string                         `json:"small_avatar"`     // 小头像
	Source          *uint32                         `json:"source"`           // 来源
	NicknameJianpin *string                         `json:"nickname_jianpin"` // 昵称拼音首字母
	NicknameQuanpin *string                         `json:"nickname_quanpin"` // 昵称全拼
	RemarkJianpin   *string                         `json:"remark_jianpin"`   // 备注拼音首字母
	RemarkQuanpin   *string                         `json:"remark_quanpin"`   // 备注全拼
	CustomInfo      *ContactOpenIMContactCustomInfo `json:"custom_info"`      // 自定义信息
	AntispamTicket  *string                         `json:"antispam_ticket"`  // 反垃圾票据
	AppID           *string                         `json:"app_id"`           // App ID
	Gender          *int32                          `json:"gender"`           // 性别
	DescWordingID   *string                         `json:"desc_wording_id"`  // 描述措辞ID
}

// ContactOpenIMContactCustomInfo OpenIM联系人自定义信息
type ContactOpenIMContactCustomInfo struct {
	DetailVisible *uint32 `json:"detail_visible"` // 详情可见
	Detail        *string `json:"detail"`         // 详情
}

// ContactOperationData 验证用户响应
type ContactOperationData struct {
	BaseResponse *BaseResponseData `json:"base_response"` // 基础响应
	Username     *string           `json:"username"`      // 用户名
}
