package message

// textRequest 文本发送参数
type textRequest struct {
	Receiver string `json:"receiver"`         // 接收者
	Content  string `json:"content"`          // 正文
	Remind   string `json:"remind,omitempty"` // 提醒用户
}

// patRequest 拍一拍参数
type patRequest struct {
	Receiver       string `json:"receiver"`        // 会话接收者
	PattedUsername string `json:"patted_username"` // 被拍用户
}

// quoteRequest 引用回复参数
type quoteRequest struct {
	Receiver string         `json:"receiver"` // 接收者
	Content  string         `json:"content"`  // 回复正文
	Refer    quoteReference `json:"refer"`    // 被引用原消息元数据
}

// quoteReference 被引用原消息的协议字段
type quoteReference struct {
	Type        int32  `json:"type"`         // 原消息类型
	NewID       uint64 `json:"new_id"`       // 原消息服务端 ID
	FromUser    string `json:"from_user"`    // 原消息来源会话或发送账号
	ChatUser    string `json:"chat_user"`    // 原消息发送者或群成员 ID
	DisplayName string `json:"display_name"` // 原消息发送者昵称
	Content     string `json:"content"`      // 原消息内容
	Source      string `json:"source"`       // 原消息 msgsource
	CreateTime  uint64 `json:"create_time"`  // 原消息创建时间，单位秒
}

// appRequest 应用消息发送参数
type appRequest struct {
	Receiver string `json:"receiver"` // 接收者
	XML      string `json:"xml"`      // 完整应用 XML
	Type     int32  `json:"type"`     // 消息类型
}

// linkRequest 链接卡片参数
type linkRequest struct {
	Receiver    string `json:"receiver"`  // 接收者
	Title       string `json:"title"`     // 标题
	Description string `json:"desc"`      // 摘要
	URL         string `json:"url"`       // 链接地址
	ThumbURL    string `json:"thumb_url"` // 缩略图地址
}

// positionRequest 位置卡片参数
type positionRequest struct {
	Receiver  string  `json:"receiver"` // 接收者
	Label     string  `json:"label"`    // 位置标签
	Name      string  `json:"name"`     // 地点名称
	Longitude float64 `json:"lon"`      // 经度
	Latitude  float64 `json:"lat"`      // 纬度
	Scale     float64 `json:"scale"`    // 缩放比例
}

// nameCardRequest 联系人名片参数
type nameCardRequest struct {
	Receiver string `json:"receiver"` // 接收者
	Username string `json:"username"` // 名片用户
	Nickname string `json:"nickname"` // 昵称
	Alias    string `json:"alias"`    // 别名
}

// revokeRequest 撤回参数，全部整数按原值编码
type revokeRequest struct {
	Receiver   string `json:"receiver"`    // 接收者
	NewID      uint64 `json:"new_id"`      // 服务端标识
	ClientID   uint64 `json:"client_id"`   // 客户端标识
	CreateTime uint64 `json:"create_time"` // 消息时间
}

// forwardRequest 已有消息 XML 的转发参数
type forwardRequest struct {
	Receiver string `json:"receiver"` // 接收者
	XML      string `json:"xml"`      // 原始消息 XML
}

// imageInfo 已有图片资源参数
type imageInfo struct {
	AESKey         string `json:"aes_key"`                   // 图片密钥
	FileID         string `json:"file_id"`                   // 中图标识
	BigFileID      string `json:"big_file_id,omitempty"`     // 大图标识
	ThumbAESKey    string `json:"thumb_aes_key,omitempty"`   // 缩略图密钥
	ThumbID        string `json:"thumb_id,omitempty"`        // 缩略图标识
	FileSize       int32  `json:"file_size"`                 // 中图大小
	BigFileSize    int32  `json:"big_file_size,omitempty"`   // 大图大小
	ThumbSize      int32  `json:"thumb_size,omitempty"`      // 缩略图大小
	ThumbHeight    int32  `json:"thumb_height,omitempty"`    // 缩略图高度
	ThumbWidth     int32  `json:"thumb_width,omitempty"`     // 缩略图宽度
	EncryptVersion int32  `json:"encrypt_version,omitempty"` // 加密版本
}

// videoInfo 已有视频和封面参数
type videoInfo struct {
	AESKey         string  `json:"aes_key"`                   // 视频密钥
	FileID         string  `json:"file_id"`                   // 视频标识
	MD5            string  `json:"file_md5,omitempty"`        // 视频摘要
	NewMD5         string  `json:"new_md5,omitempty"`         // 新格式摘要
	ThumbID        string  `json:"thumb_id,omitempty"`        // 封面标识
	ThumbAESKey    string  `json:"thumb_aes_key,omitempty"`   // 封面密钥
	FileSize       uint32  `json:"file_size"`                 // 视频大小
	Duration       uint32  `json:"duration"`                  // 时长，单位秒
	ThumbSize      uint32  `json:"thumb_size,omitempty"`      // 封面大小
	ThumbWidth     uint32  `json:"thumb_width,omitempty"`     // 封面宽度
	ThumbHeight    uint32  `json:"thumb_height,omitempty"`    // 封面高度
	EncryptVersion *uint32 `json:"encrypt_version,omitempty"` // 可选加密版本
}

// fileInfo 已有附件参数
type fileInfo struct {
	FileName       string `json:"file_name"`                 // 附件名称
	FileID         string `json:"file_id"`                   // CDN 标识
	AESKey         string `json:"aes_key,omitempty"`         // 密钥
	FileSize       uint64 `json:"file_size"`                 // 附件大小
	MD5            string `json:"file_md5,omitempty"`        // 摘要
	AttachID       string `json:"attach_id,omitempty"`       // CGI 附件标识
	FileExt        string `json:"file_ext,omitempty"`        // 扩展名
	EncryptVersion int32  `json:"encrypt_version,omitempty"` // 加密版本
	IsLargeFile    bool   `json:"is_large_file,omitempty"`   // 大文件模式
	AppID          string `json:"app_id,omitempty"`          // 来源应用
	SDKVersion     string `json:"sdk_version,omitempty"`     // 来源 SDK 版本
}

// recordRequest 合并记录发送参数
type recordRequest struct {
	Receiver    string       `json:"receiver"`     // 接收者
	Title       string       `json:"title"`        // 标题
	Description string       `json:"description"`  // 摘要
	FromScene   uint32       `json:"from_scene"`   // 来源场景
	IsChatRoom  bool         `json:"is_chat_room"` // 群聊来源
	Items       []recordItem `json:"items"`        // 原顺序条目
}

// noteRequest 图文笔记发送参数
type noteRequest struct {
	Receiver    string       `json:"receiver"`       // 接收者
	Title       string       `json:"title"`          // 标题
	Description string       `json:"description"`    // 摘要
	Author      string       `json:"author"`         // 作者
	Editor      string       `json:"editor"`         // 编辑者
	EditTime    uint32       `json:"edit_time"`      // 编辑时间
	Items       []recordItem `json:"items"`          // 原顺序条目
	HTML        *recordMedia `json:"html,omitempty"` // 已有主文档
}

// recordItem 记录条目的 HTTP 字段
type recordItem struct {
	DataType      int32           `json:"datatype"`                  // 条目类型
	DataID        string          `json:"data_id,omitempty"`         // 条目标识
	HTMLID        string          `json:"html_id,omitempty"`         // HTML 引用标识
	DataSourceID  string          `json:"data_source_id,omitempty"`  // 来源条目标识
	Title         string          `json:"title,omitempty"`           // 标题
	Description   string          `json:"description,omitempty"`     // 描述
	Sender        string          `json:"sender,omitempty"`          // 发送者
	SourceName    string          `json:"source_name,omitempty"`     // 来源名称
	SourceHeadURL string          `json:"source_head_url,omitempty"` // 来源头像
	SourceTime    string          `json:"source_time,omitempty"`     // 来源时间原文
	CreateTime    uint32          `json:"create_time,omitempty"`     // 创建时间
	LocalID       uint32          `json:"local_id,omitempty"`        // 本地标识
	NewMessageID  string          `json:"new_msg_id,omitempty"`      // 服务端标识原文
	MessageUUID   string          `json:"message_uuid,omitempty"`    // 消息 UUID
	Source        *recordSource   `json:"source,omitempty"`          // 来源信息
	Media         *recordMedia    `json:"media,omitempty"`           // 已有媒体
	Emoji         *recordEmoji    `json:"emoji,omitempty"`           // 已有表情
	Location      *recordPosition `json:"location,omitempty"`        // 位置
}

// recordSource 记录条目的来源身份
type recordSource struct {
	FromUser     string `json:"from_user,omitempty"`      // 来源用户
	RealChatName string `json:"real_chat_name,omitempty"` // 来源群
	HashUsername string `json:"hash_username,omitempty"`  // 身份摘要
}

// recordMedia 已有正文和独立缩略图资源
type recordMedia struct {
	FileID          string  `json:"file_id"`                     // 正文标识
	AESKey          string  `json:"aes_key"`                     // 正文密钥
	Size            uint64  `json:"file_size"`                   // 正文大小
	MD5             string  `json:"file_md5,omitempty"`          // 正文摘要
	Head256MD5      string  `json:"head256_md5,omitempty"`       // 正文头部摘要
	Format          string  `json:"format,omitempty"`            // 正文格式
	FileType        uint32  `json:"file_type,omitempty"`         // 正文类型
	EncryptVersion  uint32  `json:"encrypt_version,omitempty"`   // 加密版本
	Duration        float64 `json:"duration,omitempty"`          // 时长，单位秒
	ThumbID         string  `json:"thumb_id,omitempty"`          // 缩略图标识
	ThumbAESKey     string  `json:"thumb_aes_key,omitempty"`     // 缩略图密钥
	ThumbSize       uint64  `json:"thumb_size,omitempty"`        // 缩略图大小
	ThumbMD5        string  `json:"thumb_md5,omitempty"`         // 缩略图摘要
	ThumbHead256MD5 string  `json:"thumb_head256_md5,omitempty"` // 缩略图头部摘要
	ThumbWidth      uint32  `json:"thumb_width,omitempty"`       // 缩略图宽度
	ThumbHeight     uint32  `json:"thumb_height,omitempty"`      // 缩略图高度
	ThumbFileType   uint32  `json:"thumb_file_type,omitempty"`   // 缩略图类型
}

// recordEmoji 已有动画表情资源
type recordEmoji struct {
	MD5            string `json:"md5"`                        // 表情摘要
	Type           uint32 `json:"type"`                       // 表情类型
	GameType       uint32 `json:"game_type,omitempty"`        // 游戏类型
	GameContent    uint32 `json:"game_content,omitempty"`     // 游戏内容类型
	URL            string `json:"url,omitempty"`              // 普通地址
	EncryptURL     string `json:"encrypt_url,omitempty"`      // 加密地址
	AESKey         string `json:"aes_key,omitempty"`          // 密钥
	ExternURL      string `json:"extern_url,omitempty"`       // 外部地址
	ExternMD5      string `json:"extern_md5,omitempty"`       // 外部摘要
	ShowRewardTips uint32 `json:"show_reward_tips,omitempty"` // 奖励提示标志
	Width          uint32 `json:"width,omitempty"`            // 宽度
	Height         uint32 `json:"height,omitempty"`           // 高度
}

// recordPosition 记录中的位置字段与普通位置卡片区分
type recordPosition struct {
	Label       string  `json:"label"`                   // 位置标签
	Latitude    float64 `json:"lat"`                     // 纬度
	Longitude   float64 `json:"lng"`                     // 经度
	Scale       uint32  `json:"scale"`                   // 缩放比例
	Name        string  `json:"name"`                    // 地点名称
	POIID       string  `json:"poi_id,omitempty"`        // 地点标识
	FromPOIList bool    `json:"from_poi_list,omitempty"` // POI 来源标志
}

// musicRequest 音乐卡片字段映射 Core 的新请求结构
type musicRequest struct {
	Receiver string       `json:"receiver"` // 接收者
	Song     string       `json:"song"`     // 歌曲名称
	Singer   string       `json:"singer"`   // 歌手或歌曲描述
	Link     string       `json:"link"`     // 分享页面
	URL      string       `json:"url"`      // 音频播放地址
	Cover    string       `json:"cover"`    // 专辑封面
	Lyric    string       `json:"lyric"`    // 歌词
	MID      string       `json:"mid"`      // 音乐标识
	App      musicAppInfo `json:"app"`      // 来源应用
}

// musicAppInfo Core 音乐卡片的来源应用信息
type musicAppInfo struct {
	ID      string `json:"id"`      // 应用标识
	Name    string `json:"name"`    // 应用名称
	Version int32  `json:"version"` // 应用版本
}
