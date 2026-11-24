package coreport

// FavoriteSyncItem 添加收藏项
type FavoriteSyncItem struct {
	ID             *int32  `json:"id"`              // 收藏ID
	Type           *int32  `json:"type"`            // 收藏类型
	Flag           *uint32 `json:"flag"`            // 标志
	UpdateTime     *uint32 `json:"update_time"`     // 更新时间
	UpdateSequence *uint32 `json:"update_sequence"` // 更新序列
}

// FavoriteGetInfoResult 获取收藏信息响应
type FavoriteGetInfoResult struct {
	BaseResponse        *BaseResponseData `json:"base_response"`          // 基础响应
	UsedSize            *uint64           `json:"used_size"`              // 已使用容量
	TotalSize           *uint64           `json:"total_size"`             // 总容量
	MaxFileSize         *uint64           `json:"max_file_size"`          // 最大文件大小
	MaxAutoUploadSize   *int32            `json:"max_auto_upload_size"`   // 最大自动上传大小
	MaxAutoDownloadSize *int32            `json:"max_auto_download_size"` // 最大自动下载大小
}

// FavoriteBatchGetItemResult 批量获取收藏项响应
type FavoriteBatchGetItemResult struct {
	BaseResponse *BaseResponseData `json:"base_response"` // 基础响应
	Count        *uint32           `json:"count"`         // 收藏项数量
	Objects      []*FavoriteObject `json:"objects"`       // 收藏对象列表
}

// FavoriteObject 收藏对象
type FavoriteObject struct {
	ID             *uint32 `json:"id"`              // 收藏ID
	Status         *int32  `json:"status"`          // 状态
	Object         *string `json:"object"`          // 收藏对象
	Flag           *uint32 `json:"flag"`            // 标志
	UpdateTime     *uint32 `json:"update_time"`     // 更新时间
	UpdateSequence *uint32 `json:"update_sequence"` // 更新序列
}

// FavoriteBatchDeleteItemResult 批量删除收藏项响应
type FavoriteBatchDeleteItemResult struct {
	BaseResponse *BaseResponseData      `json:"base_response"` // 基础响应
	Count        *uint32                `json:"count"`         // 结果数量
	Results      []*FavoriteDeleteEntry `json:"results"`       // 删除结果列表
}

// FavoriteDeleteEntry 删除收藏项结果
type FavoriteDeleteEntry struct {
	Code *int32  `json:"code"` // 返回码
	ID   *uint32 `json:"id"`   // 收藏ID
}

// FavoriteShareResult 分享收藏项响应
type FavoriteShareResult struct {
	BaseResponse *BaseResponseData `json:"base_response"` // 基础响应
	URLCount     uint32            `json:"url_count"`     // URL数量
	URLList      []*StringValue    `json:"url_list"`      // URL列表
}

// FavoriteCheckCDNResult 检查CDN响应
type FavoriteCheckCDNResult struct {
	BaseResponse *BaseResponseData   `json:"base_response"` // 基础响应
	Count        *uint32             `json:"count"`         // 结果数量
	Result       []*FavoriteCDNEntry `json:"result"`        // 检查结果列表
}

// FavoriteCDNEntry CDN检查结果
type FavoriteCDNEntry struct {
	ID             *string `json:"id"`              // 文件ID
	MD5            *string `json:"md5"`             // MD5
	Head256MD5     *string `json:"head256_md5"`     // 头部256 MD5
	Size           *uint32 `json:"size"`            // 文件大小
	URL            *string `json:"url"`             // 文件URL
	AESKey         *string `json:"aes_key"`         // AES密钥
	EncryptVersion *int32  `json:"encrypt_version"` // 加密版本
	MediaID        *string `json:"media_id"`        // 媒体ID
	Status         *int32  `json:"status"`          // 状态
	DataStatus     *int32  `json:"data_status"`     // 数据状态
}
