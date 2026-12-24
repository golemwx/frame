package coreport

import (
	"context"
	"io"
)

// ClientID 保存 Core 客户端消息 ID 的原始表示
type ClientID struct {
	Number *uint64 // 来源明确为数字的客户端 ID
	Text   *string // 来源明确为字符串的客户端 ID
}

// SendReceipt 保存单个接收者的 Core 消息回执
type SendReceipt struct {
	Receiver   string       // Core 返回的接收者
	ID         *uint64      // Core 返回的原始消息 ID
	NewID      *uint64      // Core 返回的新消息 ID
	ClientID   ClientID     // Core 返回的客户端消息 ID
	CreateTime *int64       // Core 返回的创建时间
	Type       *int32       // Core 返回的消息类型
	Code       int64        // Core 返回的单项业务码
	Message    string       // Core 返回的单项说明
	AESKey     *string      // 响应确认的资源密钥
	ExtendXML  *string      // 响应确认的扩展 XML
	Media      *MediaResult // 响应确认的媒体资源信息
}

// SendResult 保存发送响应的原始回执列表
type SendResult struct {
	Text  *SendMessageData    // 文本来源完整响应
	Image *UploadImageData    // 图片来源完整响应
	Voice *UploadVoiceData    // 语音来源完整响应
	Video *UploadVideoData    // 视频来源完整响应，ID 保留 int64
	Emoji *UploadEmojiData    // 表情来源完整响应
	App   *SendAppMessageData // 应用消息来源完整响应
	Pat   *SendPatData        // 拍一拍来源完整响应

	Receipts []SendReceipt   // Core 返回的逐项回执
	Result   OperationResult // Core 聚合业务结果
}

// RevokeResult 保存撤回消息响应
type RevokeResult struct {
	Raw *RevokeMessageData // 完整撤回来源响应

	Introduction  *string         // Core 返回的撤回说明
	SystemWording *string         // Core 返回的系统文案
	Result        OperationResult // Core 原始业务结果
}

// VoiceDownloadParams 保存语音下载所需的消息标识和大小
type VoiceDownloadParams struct {
	ID    uint64 // 原始消息 ID
	NewID uint64 // 新消息 ID
	Size  uint32 // 语音数据大小
}

// VoiceTranscribeParams 保存语音转文字参数
type VoiceTranscribeParams struct {
	ID     uint32 // 原始消息 ID
	NewID  uint64 // 新消息 ID
	Size   uint32 // 语音数据大小
	Format int32  // Core 原始语音格式
}

// QuoteReference 保存文本引用回复所需的原消息协议元数据
type QuoteReference struct {
	Type        int32  // 原消息类型
	NewID       uint64 // 原消息服务端 ID
	FromUser    string // 原消息来源会话或发送账号
	ChatUser    string // 原消息发送者或群成员 ID
	DisplayName string // 原消息发送者昵称
	Content     string // 原消息内容
	Source      string // 原消息 msgsource
	CreateTime  uint64 // 原消息创建时间，单位秒
}

// DownloadParams 保存 CDN 资源下载参数
type DownloadParams struct {
	Type   MediaType // 资源类型
	FileID string    // CDN 文件标识
	AESKey string    // CDN 解密密钥
	Size   uint64    // 资源大小
	Name   string    // 下载文件名
}

// MediaType 标识 CDN 下载资源类型
type MediaType string

const (
	MediaImage      MediaType = "image"       // 表示图片资源
	MediaVideo      MediaType = "video"       // 表示视频资源
	MediaVideoCover MediaType = "video_cover" // 表示视频封面资源
	MediaFile       MediaType = "file"        // 表示普通文件资源
)

// MediaResult 保存 Core 确认的媒体资源字段
type MediaResult struct {
	Image        *CDNImageData           // 图片上传完整响应
	Video        *CDNVideoData           // 视频上传完整响应
	File         *UploadFileData         // 文件上传完整响应
	MomentsImage *UploadMomentsImageData // 朋友圈图片上传完整响应
	MomentsVideo *UploadMomentsVideoData // 朋友圈视频上传完整响应

	FileID         *string         // CDN 文件标识
	URL            *string         // 资源地址
	FileKey        *string         // 朋友圈资源密钥
	AESKey         *string         // 资源加密密钥
	Size           *uint64         // 资源大小
	MD5            *string         // 资源 MD5
	Head256MD5     *string         // 资源头部摘要
	Format         *string         // 资源格式
	NewMD5         *string         // 视频新格式摘要
	VideoFileID    *string         // 视频文件标识
	EncryptVersion *int32          // 加密版本
	Width          *uint32         // 资源宽度
	Height         *uint32         // 资源高度
	Duration       *float64        // 媒体时长，单位为秒
	Thumb          *MediaThumbnail // 独立的缩略图资源
	NewMessageID   *uint64         // 上传产生的新消息 ID
	CreateTime     *int64          // Core 返回的创建时间
	HitMD5         *bool           // 表示是否命中已有摘要资源
	FileType       *uint32         // Core 原始资源类型
}

// MediaThumbnail 保存独立缩略图资源字段
type MediaThumbnail struct {
	FileID     *string // 缩略图 CDN 标识
	URL        *string // 缩略图地址
	AESKey     *string // 缩略图加密密钥
	Size       *uint64 // 缩略图大小
	MD5        *string // 缩略图摘要
	Head256MD5 *string // 缩略图头部摘要
	Width      *uint32 // 缩略图宽度
	Height     *uint32 // 缩略图高度
	FileType   *uint32 // Core 原始缩略图类型
}

// IncomingMessage 保存 Core 同步推送的新消息
type IncomingMessage struct {
	Raw *IncomingMessageData // 完整同步消息，保留字段出现性和图片 Buffer

	ID          int32  // Core 原始有符号消息 ID
	NewID       uint64 // Core 原始新消息 ID
	Sender      string // 发送者用户名
	Receiver    string // 接收者用户名
	Type        int32  // Core 原始消息类型
	CreateTime  int64  // Core 消息创建时间
	Content     string // Core 原始正文或 XML
	Source      string // Core 原始来源信息
	PushContent string // Core 推送摘要
}

// UploadSource 保存上传来源；Reader 由调用方持有
type UploadSource struct {
	Reader io.Reader // 调用方借用给本次操作的流
	URL    string    // 没有 Reader 时使用的资源地址
	Name   string    // 来源文件名
	Size   int64     // 来源已知大小，未知时为零
}

// VideoSource 保存视频正文和可选封面来源
type VideoSource struct {
	Video UploadSource  // 视频正文来源
	Thumb *UploadSource // 可选的独立封面来源
}

// UploadPurpose 标识聊天媒体上传用途
type UploadPurpose string

const (
	UploadChat   UploadPurpose = "chat"   // 表示聊天消息媒体
	UploadRecord UploadPurpose = "record" // 表示聊天记录或笔记媒体
)

// Record 保存合并聊天记录请求
type Record struct {
	Title       string       // 记录标题
	Description string       // 记录摘要
	FromScene   uint32       // 来源场景
	IsChatRoom  bool         // 表示来源会话为群聊
	Items       []RecordItem // 按原顺序排列的记录条目
}

// RecordItem 保存聊天记录或笔记条目
type RecordItem struct {
	DataType      int32           // Core 记录条目类型
	DataID        string          // 条目标识
	HTMLID        string          // 笔记 HTML 引用标识
	DataSourceID  string          // 来源条目标识
	Title         string          // 条目标题
	Description   string          // 条目描述
	Sender        string          // 来源发送者用户名
	SourceName    string          // 来源显示名称
	SourceHeadURL string          // 来源头像地址
	SourceTime    string          // 来源时间原文
	CreateTime    uint32          // 来源创建时间
	LocalID       uint32          // 来源本地消息标识
	NewMessageID  string          // 来源服务端消息标识原文
	MessageUUID   string          // 来源消息 UUID
	Source        *RecordSource   // 发送者来源信息
	Media         *RecordMedia    // 已有媒体资源
	Emoji         *RecordEmoji    // 已有动画表情资源
	Location      *RecordPosition // 记录位置
}

// RecordSource 保存记录条目的发送者来源信息
type RecordSource struct {
	FromUser     string // 来源用户名
	RealChatName string // 来源群用户名
	HashUsername string // 来源身份摘要
}

// RecordMedia 保存记录媒体正文和独立缩略图资源
type RecordMedia struct {
	FileID          string  // 正文资源标识
	AESKey          string  // 正文资源密钥
	Size            uint64  // 正文资源大小
	MD5             string  // 正文摘要
	Head256MD5      string  // 正文头部摘要
	Format          string  // 正文格式
	FileType        uint32  // 正文资源类型
	EncryptVersion  uint32  // 加密版本
	Duration        float64 // 媒体时长，单位为秒
	ThumbID         string  // 缩略图资源标识
	ThumbAESKey     string  // 缩略图资源密钥
	ThumbSize       uint64  // 缩略图大小
	ThumbMD5        string  // 缩略图摘要
	ThumbHead256MD5 string  // 缩略图头部摘要
	ThumbWidth      uint32  // 缩略图宽度
	ThumbHeight     uint32  // 缩略图高度
	ThumbFileType   uint32  // 缩略图资源类型
}

// RecordEmoji 保存已有动画表情资源
type RecordEmoji struct {
	MD5            string // 动画表情摘要
	Type           uint32 // Core 表情类型
	GameType       uint32 // 游戏表情类型
	GameContent    uint32 // 游戏表情内容类型
	URL            string // 普通资源地址
	EncryptURL     string // 加密资源地址
	AESKey         string // 资源密钥
	ExternURL      string // 外部资源地址
	ExternMD5      string // 外部资源摘要
	ShowRewardTips uint32 // 奖励提示标志
	Width          uint32 // 资源宽度
	Height         uint32 // 资源高度
}

// RecordPosition 保存记录或笔记中的位置
type RecordPosition struct {
	Label       string  // 位置显示名称
	Latitude    float64 // 纬度
	Longitude   float64 // 经度
	Scale       uint32  // 地图缩放级别
	Name        string  // 地点名称
	POIID       string  // 地点标识
	FromPOIList bool    // 表示地点来自 POI 列表
}

// Note 保存图文笔记请求
type Note struct {
	Title       string       // 笔记标题
	Description string       // 笔记摘要
	Author      string       // 笔记作者
	Editor      string       // 笔记编辑者
	EditTime    uint32       // 编辑时间
	Items       []RecordItem // 笔记条目
	HTML        *RecordMedia // 调用方提供的已有主文档资源
}

// Music 保存音乐卡片请求参数
type Music struct {
	Title       string // 歌曲名称
	Description string // 歌手或歌曲描述
	URL         string // 歌曲分享页面
	DataURL     string // 可直接播放的音频地址
	AlbumURL    string // 专辑封面地址
	Lyric       string // 歌词
	MID         string // 音乐来源标识
	Statextstr  string // 音乐来源扩展信息
	AppID       string // 来源应用标识
	AppName     string // 来源应用名称
	AppVersion  int32  // 来源应用版本
}

// ImageInfo 保存可重复投递的图片资源参数
type ImageInfo struct {
	AESKey         string // 资源密钥
	FileID         string // 中图资源地址
	BigFileID      string // 大图资源地址
	ThumbAESKey    string // 缩略图密钥
	ThumbID        string // 缩略图资源标识
	FileSize       int32  // 中图大小
	BigFileSize    int32  // 大图大小
	ThumbSize      int32  // 缩略图大小
	ThumbHeight    int32  // 缩略图高度
	ThumbWidth     int32  // 缩略图宽度
	EncryptVersion int32  // 加密版本
}

// VideoInfo 保存可重复投递的视频资源参数
type VideoInfo struct {
	AESKey         string  // 视频密钥
	FileID         string  // 视频资源地址
	MD5            string  // 视频摘要
	NewMD5         string  // 视频新格式摘要
	ThumbID        string  // 缩略图资源标识
	ThumbAESKey    string  // 缩略图密钥
	FileSize       uint32  // 视频大小
	Duration       uint32  // 视频时长，单位为秒
	ThumbSize      uint32  // 缩略图大小
	ThumbWidth     uint32  // 缩略图宽度
	ThumbHeight    uint32  // 缩略图高度
	EncryptVersion *uint32 // 可选加密版本
}

// FileInfo 保存可重复投递的附件资源参数
type FileInfo struct {
	FileName       string // 附件文件名
	FileID         string // CDN 文件标识
	AESKey         string // 资源密钥
	FileSize       uint64 // 资源大小
	MD5            string // 资源摘要
	AttachID       string // 普通 CGI 附件标识
	FileExt        string // 文件扩展名
	EncryptVersion int32  // 加密版本
	IsLargeFile    bool   // 表示 Core 大文件模式
	AppID          string // 来源应用标识
	SDKVersion     string // 来源 SDK 版本
}

// Message 提供消息发送、转发与语音操作
type Message interface {
	// SendText 发送文本消息
	SendText(ctx context.Context, receiver, content, remind string) (SendResult, error)

	// SendEmoji 发送已有表情或上传表情
	SendEmoji(ctx context.Context, receiver, md5 string, source UploadSource, referID uint64) (SendResult, error)

	// SendImage 发送图片
	SendImage(ctx context.Context, receiver string, source UploadSource, referID uint64) (SendResult, error)

	// SendVoice 发送语音，duration 单位为毫秒
	SendVoice(ctx context.Context, receiver string, source UploadSource, duration, format int32) (SendResult, error)

	// SendVideo 发送视频，duration 单位为秒
	SendVideo(ctx context.Context, receiver string, source VideoSource, duration uint32, referID uint64) (SendResult, error)

	// SendPat 向指定会话中的用户发送拍一拍
	SendPat(ctx context.Context, receiver, pattedUsername string) (SendResult, error)

	// SendQuote 引用已有服务端消息并回复文本
	SendQuote(ctx context.Context, receiver, content string, refer QuoteReference) (SendResult, error)

	// SendApp 发送应用消息
	SendApp(ctx context.Context, receiver, xml string, kind int32) (SendResult, error)

	// SendRecord 发送合并聊天记录
	SendRecord(ctx context.Context, receiver string, params Record) (SendResult, error)

	// SendNote 发送图文笔记
	SendNote(ctx context.Context, receiver string, params Note) (SendResult, error)

	// SendFile 发送文件
	SendFile(ctx context.Context, receiver string, source UploadSource) (SendResult, error)

	// SendLink 发送链接卡片
	SendLink(ctx context.Context, receiver, title, description, url, thumbURL string) (SendResult, error)

	// SendMusic 发送音乐卡片
	SendMusic(ctx context.Context, receiver string, params Music) (SendResult, error)

	// SendPosition 发送位置卡片
	SendPosition(ctx context.Context, receiver, label, name string, longitude, latitude, scale float64) (SendResult, error)

	// SendNameCard 发送联系人名片
	SendNameCard(ctx context.Context, receiver, username, nickname, alias string) (SendResult, error)

	// Revoke 撤回消息并原样接收 Core 所需的全部标识参数
	Revoke(ctx context.Context, receiver string, newID, clientID, createTime uint64) (RevokeResult, error)

	// DownloadVoice 下载语音数据
	DownloadVoice(ctx context.Context, params VoiceDownloadParams) ([]byte, error)

	// TranscribeVoice 将语音转换为文字
	TranscribeVoice(ctx context.Context, params VoiceTranscribeParams) (string, error)

	// ForwardXMLImage 按 XML 转发图片
	ForwardXMLImage(ctx context.Context, receiver, xml string) (SendResult, error)

	// ForwardXMLVideo 按 XML 转发视频
	ForwardXMLVideo(ctx context.Context, receiver, xml string) (SendResult, error)

	// ForwardXMLFile 按 XML 转发文件
	ForwardXMLFile(ctx context.Context, receiver, xml string) (SendResult, error)

	// ForwardCDNImage 转发已有 CDN 图片
	ForwardCDNImage(ctx context.Context, receiver string, params ImageInfo) (SendResult, error)

	// ForwardCDNVideo 转发已有 CDN 视频
	ForwardCDNVideo(ctx context.Context, receiver string, params VideoInfo) (SendResult, error)

	// ForwardCDNFile 转发已有 CDN 文件
	ForwardCDNFile(ctx context.Context, receiver string, params FileInfo) (SendResult, error)
}
