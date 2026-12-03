package favorite

import "github.com/golemwx/frame/internal/coreport"

// syncResponse 接收收藏同步的实际 JSON 字段
type syncResponse struct {
	Items   []*coreport.FavoriteSyncItem `json:"items"`    // 本页收藏元数据
	Key     []byte                       `json:"key"`      // 下一页游标
	HasMore bool                         `json:"has_more"` // 是否还有后续页
}

// shareRequest 收藏分享请求
type shareRequest struct {
	Receiver string   `json:"receiver"` // 接收者
	IDs      []uint32 `json:"ids"`      // 收藏标识
	Scene    uint32   `json:"scene"`    // 原始场景值
}

// cdnItemRequest 收藏资源检查项
type cdnItemRequest struct {
	ID         string `json:"id"`          // 资源标识
	MD5        string `json:"md5"`         // 文件摘要
	Head256MD5 string `json:"head256_md5"` // 头部摘要
	Size       uint32 `json:"size"`        // 文件大小
	SourceType uint32 `json:"source_type"` // 来源类型
	SourceID   string `json:"source_id"`   // 来源标识
	IsThumb    uint32 `json:"is_thumb"`    // 缩略图标志
}
