package coreport

// CDNImageData 图片 CDN 上传原始结果；聊天用途的 Thumb 字段描述随正文返回的缩略图，记录用途返回独立缩略图资源
type CDNImageData struct {
	AESKey          *string `json:"aes_key"`           // 图片加密 AES 密钥（hex编码）
	FileID          *string `json:"file_id"`           // CDN 文件ID
	NewMsgID        *uint64 `json:"new_msg_id"`        // 新消息ID
	CreateTime      *uint32 `json:"create_time"`       // 创建时间
	FileSize        *uint32 `json:"file_size"`         // 文件大小
	FileMD5         *string `json:"file_md5"`          // 文件MD5
	FileWidth       *uint32 `json:"file_width"`        // 图片宽度
	FileHeight      *uint32 `json:"file_height"`       // 图片高度
	ThumbSize       *uint32 `json:"thumb_size"`        // 缩略图大小
	ThumbMD5        *string `json:"thumb_md5"`         // 缩略图MD5
	ThumbWidth      *uint32 `json:"thumb_width"`       // 缩略图宽度
	ThumbHeight     *uint32 `json:"thumb_height"`      // 缩略图高度
	HitMD5          *bool   `json:"hit_md5"`           // 通过 CDN 原文 MD5 检查复用资源
	FileType        *uint32 `json:"file_type"`         // 记录用途正文类型为 1
	ThumbID         *string `json:"thumb_id"`          // 记录用途独立缩略图资源
	ThumbAESKey     *string `json:"thumb_aes_key"`     // 独立缩略图 AES 密钥
	ThumbFileType   *uint32 `json:"thumb_file_type"`   // 记录用途缩略图类型为 1
	Format          *string `json:"format"`            // 实际图片格式
	Head256MD5      *string `json:"head256_md5"`       // 正文前最多 256 字节 MD5
	ThumbHead256MD5 *string `json:"thumb_head256_md5"` // 缩略图前最多 256 字节 MD5
}

// CDNVideoData 聊天视频 CDN 上传结果
type CDNVideoData struct {
	AESKey          *string  `json:"aes_key"`           // 视频加密 AES 密钥（hex编码）
	FileID          *string  `json:"file_id"`           // CDN 文件ID
	FileSize        *uint32  `json:"file_size"`         // 视频文件大小
	ThumbSize       *uint32  `json:"thumb_size"`        // 缩略图大小
	FileMD5         *string  `json:"file_md5"`          // 视频MD5
	ThumbWidth      *uint32  `json:"thumb_width"`       // 封面宽度
	ThumbHeight     *uint32  `json:"thumb_height"`      // 封面高度
	ThumbID         *string  `json:"thumb_id"`          // 封面 CDN 标识，未独立返回时与 file_id 相同
	NewMD5          *string  `json:"new_md5"`           // CDN 返回的 MP4 标识摘要
	VideoFileID     *string  `json:"video_file_id"`     // CDN 返回的额外视频标识，保留用于协议核对
	VideoWidth      *uint32  `json:"video_width"`       // 视频显示宽度
	VideoHeight     *uint32  `json:"video_height"`      // 视频显示高度
	Duration        *float64 `json:"duration"`          // 视频时长，单位秒
	HitMD5          *bool    `json:"hit_md5"`           // 通过 CDN 原文 MD5 检查复用资源
	FileType        *uint32  `json:"file_type"`         // 记录用途视频正文类型为 4
	ThumbAESKey     *string  `json:"thumb_aes_key"`     // 记录用途独立封面 AES 密钥
	ThumbFileType   *uint32  `json:"thumb_file_type"`   // 记录用途封面类型为 1
	ThumbMD5        *string  `json:"thumb_md5"`         // 独立封面原文 MD5
	ThumbHead256MD5 *string  `json:"thumb_head256_md5"` // 独立封面前最多 256 字节 MD5
}

// UploadFileData CDN 文件上传结果
type UploadFileData struct {
	AESKey   *string `json:"aes_key"`   // 文件加密 AES 密钥（hex编码）
	FileID   *string `json:"file_id"`   // CDN 文件ID
	FileSize *uint32 `json:"file_size"` // 文件大小
	FileMD5  *string `json:"file_md5"`  // 文件MD5
	HitMD5   *bool   `json:"hit_md5"`   // 通过 CDN 原文 MD5 检查复用资源
}

// UploadMomentsImageData 朋友圈图片 CDN 上传结果
type UploadMomentsImageData struct {
	FileURL     *string `json:"file_url"`     // CDN 文件URL
	ThumbURL    *string `json:"thumb_url"`    // CDN 缩略图URL
	FileKey     *string `json:"file_key"`     // 文件Key
	FileMD5     *string `json:"file_md5"`     // 文件MD5
	ImageWidth  *uint32 `json:"image_width"`  // 图片宽度
	ImageHeight *uint32 `json:"image_height"` // 图片高度
	FileSize    *uint32 `json:"file_size"`    // 图片原文字节数
}

// UploadMomentsVideoData 朋友圈视频 CDN 上传结果
type UploadMomentsVideoData struct {
	FileURL     *string  `json:"file_url"`     // CDN 视频URL
	ThumbURL    *string  `json:"thumb_url"`    // CDN 缩略图URL
	FileID      *string  `json:"file_id"`      // 文件ID
	FileKey     *string  `json:"file_key"`     // 文件Key
	FileMD5     *string  `json:"file_md5"`     // 视频原文MD5
	FileSize    *uint32  `json:"file_size"`    // 视频原文字节数
	VideoWidth  *uint32  `json:"video_width"`  // 视频显示宽度
	VideoHeight *uint32  `json:"video_height"` // 视频显示高度
	Duration    *float64 `json:"duration"`     // 视频时长，单位秒
}
