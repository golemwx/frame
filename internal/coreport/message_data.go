package coreport

// SendPatData 拍一拍响应
type SendPatData struct {
	BaseResponse  *BaseResponseData `json:"base_response"`  // 基础响应
	SelfMessage   *string           `json:"self_message"`   // 自定义提示语
	Suffix        *string           `json:"suffix"`         // 后缀
	ID            *uint64           `json:"id"`             // 消息 ID
	SuffixVersion *int64            `json:"suffix_version"` // 后缀版本
}

// SendMessageData 发送消息响应
type SendMessageData struct {
	BaseResponse *BaseResponseData   `json:"base_response"` // 基础响应
	Count        *int32              `json:"count"`         // 数量
	List         []*MessageSendEntry `json:"list"`          // 响应列表
	Unknown      *int32              `json:"unknown"`       // 未知字段
}

// MessageSendEntry 单条发送结果
type MessageSendEntry struct {
	Code       *int64       `json:"code"`        // 返回码，0-成功，-22-消息已发出但被对方拒收（被拉黑），-44-对方开启了朋友验证（被删除好友）
	Receiver   *StringValue `json:"receiver"`    // 接收者用户名
	ID         *uint64      `json:"id"`          // 消息ID
	ClientID   *uint64      `json:"client_id"`   // 客户端消息ID
	CreateTime *uint32      `json:"create_time"` // 创建时间
	ServerTime *uint32      `json:"server_time"` // 服务器时间
	Type       *uint32      `json:"type"`        // 类型
	NewID      *uint64      `json:"new_id"`      // 新消息ID
}

// UploadImageData 上传图片响应
type UploadImageData struct {
	BaseResponse *BaseResponseData `json:"base_response"` // 基础响应
	ID           *uint32           `json:"id"`            // 消息ID
	ClientID     *StringValue      `json:"client_id"`     // 客户端图片ID
	Sender       *StringValue      `json:"sender"`        // 发送者用户名
	Receiver     *StringValue      `json:"receiver"`      // 接收者用户名
	Size         *uint32           `json:"size"`          // 总长度
	Offset       *uint32           `json:"offset"`        // 起始位置
	ChunkSize    *uint32           `json:"chunk_size"`    // 数据长度
	CreateTime   *uint32           `json:"create_time"`   // 创建时间
	NewID        *uint64           `json:"new_id"`        // 新消息ID
	AESKey       *string           `json:"aes_key"`       // AES密钥
	FileID       *string           `json:"file_id"`       // 文件ID
	ExtendXML    *string           `json:"extend_xml"`    // 扩展XML
}

// UploadVoiceData 上传音频响应
type UploadVoiceData struct {
	Sender       *string           `json:"sender"`        // 发送者用户名
	Receiver     *string           `json:"receiver"`      // 接收者用户名
	Offset       *uint32           `json:"offset"`        // 数据偏移量
	Size         *int32            `json:"size"`          // 数据长度
	CreateTime   *uint32           `json:"create_time"`   // 创建时间
	ClientID     *string           `json:"client_id"`     // 客户端消息ID
	ID           *uint32           `json:"id"`            // 消息ID
	Duration     *uint32           `json:"duration"`      // 语音时长（毫秒）
	EndFlag      *uint32           `json:"end_flag"`      // 结束标志
	BaseResponse *BaseResponseData `json:"base_response"` // 基础响应
	CancelFlag   *uint32           `json:"cancel_flag"`   // 取消标志
	NewID        *uint64           `json:"new_id"`        // 新消息ID
}

// UploadVideoData 上传视频响应
type UploadVideoData struct {
	BaseResponse *BaseResponseData `json:"base_response"` // 基础响应
	ClientID     *string           `json:"client_id"`     // 客户端消息ID
	ID           *int64            `json:"id"`            // 消息ID
	ThumbOffset  *int64            `json:"thumb_offset"`  // 缩略图偏移量
	VideoOffset  *int64            `json:"video_offset"`  // 视频偏移量
	NewID        *uint64           `json:"new_id"`        // 新消息ID
	AESKey       *string           `json:"aes_key"`       // AES密钥
	ExtendXML    *string           `json:"extend_xml"`    // 扩展XML
	ActionFlag   *int64            `json:"action_flag"`   // 操作标志
}

// UploadEmojiData 上传表情响应
type UploadEmojiData struct {
	BaseResponse *BaseResponseData    `json:"base_response"` // 基础响应
	Count        *int32               `json:"count"`         // emoji项目数量
	Result       []*MessageEmojiEntry `json:"result"`        // emoji上传响应列表
	ActionFlag   *uint32              `json:"action_flag"`   // 操作标志
}

// MessageEmojiEntry emoji上传结果
type MessageEmojiEntry struct {
	Code   *int32  `json:"code"`   // 返回码
	Offset *int32  `json:"offset"` // 起始位置
	Size   *int32  `json:"size"`   // 总长度
	MD5    *string `json:"md5"`    // MD5值
	ID     *uint32 `json:"id"`     // 消息ID
	NewID  *uint64 `json:"new_id"` // 新消息ID
}

// SendAppMessageData 发送APP消息响应
type SendAppMessageData struct {
	BaseResponse *BaseResponseData `json:"base_response"` // 基础响应
	AppID        *string           `json:"app_id"`        // App ID
	Sender       *string           `json:"sender"`        // 发送者用户名
	Receiver     *string           `json:"receiver"`      // 接收者用户名
	ID           *uint32           `json:"id"`            // 消息ID
	ClientID     *string           `json:"client_id"`     // 客户端消息ID
	CreateTime   *int32            `json:"create_time"`   // 创建时间
	Type         *int32            `json:"type"`          // 消息类型
	NewID        *uint64           `json:"new_id"`        // 新消息ID
	AESKey       *string           `json:"aes_key"`       // AES密钥
	ExtendXML    *string           `json:"extend_xml"`    // 扩展XML
	ActionFlag   *int32            `json:"action_flag"`   // 操作标志
}

// RevokeMessageData 撤回消息响应
type RevokeMessageData struct {
	BaseResponse *BaseResponseData `json:"base_response"` // 基础响应
	Introduction *string           `json:"introduction"`  // 介绍
	SysWording   *string           `json:"sys_wording"`   // 系统提示语
}
