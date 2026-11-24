package coreport

import "context"

// FavoriteSyncResult 保存一页收藏变更及后续游标
type FavoriteSyncResult struct {
	Items   []*FavoriteSyncItem // 收藏变更元数据
	Key     []byte              // 下次同步游标
	HasMore bool                // 表示是否还有后续页面
}

// FavoriteCDNItem 保存收藏资源检查请求
type FavoriteCDNItem struct {
	ID         string // 资源标识
	MD5        string // 资源摘要
	Head256MD5 string // 资源头部摘要
	Size       uint32 // 资源大小
	SourceType uint32 // Core 原始来源类型
	SourceID   string // Core 原始来源标识
	IsThumb    uint32 // 表示是否检查缩略图
}

// Favorite 提供收藏查询、同步和管理操作
type Favorite interface {
	// GetInfo 查询收藏空间信息
	GetInfo(ctx context.Context) (FavoriteGetInfoResult, error)

	// BatchGetItems 批量查询收藏内容
	BatchGetItems(ctx context.Context, ids []int32) (FavoriteBatchGetItemResult, error)

	// BatchDelete 批量删除收藏
	BatchDelete(ctx context.Context, ids []int32) (FavoriteBatchDeleteItemResult, error)

	// Sync 获取一页收藏变更
	Sync(ctx context.Context, key []byte) (FavoriteSyncResult, error)

	// Share 分享收藏
	Share(ctx context.Context, receiver string, ids []uint32, scene uint32) (FavoriteShareResult, error)

	// CheckCDN 检查收藏媒体是否已存在
	CheckCDN(ctx context.Context, items []FavoriteCDNItem) (FavoriteCheckCDNResult, error)
}
