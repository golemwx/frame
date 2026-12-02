package favorite

import (
	"context"

	"github.com/golemwx/frame/internal/host"
	"github.com/golemwx/sdk/business/favorite"
	favoritetype "github.com/golemwx/sdk/types/favorite"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

var _ favorite.Ability = (*Service)(nil)

// GetInfo 查询并转换收藏空间信息
func (service *Service) GetInfo(ctx context.Context) (*favoritetype.Info, error) {
	if err := service.ready(ctx); err != nil {
		return nil, err
	}

	result, err := service.core.GetInfo(ctx)
	if err != nil {
		return nil, host.StatusError(err)
	}
	if err := checkBase(result.BaseResponse); err != nil {
		return nil, err
	}
	if result.UsedSize == nil || result.TotalSize == nil || result.MaxFileSize == nil || result.MaxAutoUploadSize == nil || result.MaxAutoDownloadSize == nil {
		return nil, status.Error(codes.Internal, "Core 收藏空间信息不完整")
	}

	return &favoritetype.Info{
		UsedSize:            *result.UsedSize,
		TotalSize:           *result.TotalSize,
		MaxFileSize:         *result.MaxFileSize,
		MaxAutoUploadSize:   *result.MaxAutoUploadSize,
		MaxAutoDownloadSize: *result.MaxAutoDownloadSize,
	}, nil
}

// BatchGetItems 按 Core 返回结果转换收藏正文
func (service *Service) BatchGetItems(ctx context.Context, ids []int32) (*favoritetype.BatchGetResult, error) {
	if err := service.ready(ctx); err != nil {
		return nil, err
	}

	result, err := service.core.BatchGetItems(ctx, ids)
	if err != nil {
		return nil, host.StatusError(err)
	}
	if err := checkBase(result.BaseResponse); err != nil {
		return nil, err
	}
	if err := checkCount(result.Count, len(result.Objects)); err != nil {
		return nil, err
	}

	items := make([]*favoritetype.Item, len(result.Objects))
	for index, item := range result.Objects {
		if item == nil || item.ID == nil || *item.ID == 0 || item.Status == nil {
			return nil, status.Error(codes.Internal, "Core 收藏内容缺少必要字段")
		}
		items[index] = &favoritetype.Item{
			ID: *item.ID, Status: *item.Status, Object: valueOrZero(item.Object),
			UpdateTime: valueOrZero(item.UpdateTime), UpdateSequence: valueOrZero(item.UpdateSequence),
		}
	}
	return &favoritetype.BatchGetResult{Items: items}, nil
}

// BatchDelete 批量删除收藏并保留 Core 的逐项状态
func (service *Service) BatchDelete(ctx context.Context, ids []int32) (*favoritetype.BatchDeleteResult, error) {
	if err := service.ready(ctx); err != nil {
		return nil, err
	}

	result, err := service.core.BatchDelete(ctx, ids)
	if err != nil {
		return nil, host.StatusError(err)
	}
	if err := checkBase(result.BaseResponse); err != nil {
		return nil, err
	}
	if len(result.Results) != len(ids) {
		return nil, status.Error(codes.Internal, "Core 收藏删除结果未覆盖全部请求项")
	}
	if err := checkCount(result.Count, len(result.Results)); err != nil {
		return nil, err
	}

	entries := make([]*favoritetype.DeleteEntry, len(result.Results))
	for index, entry := range result.Results {
		if entry == nil || entry.Code == nil || entry.ID == nil {
			return nil, status.Error(codes.Internal, "Core 收藏删除结果缺少逐项状态")
		}
		entries[index] = &favoritetype.DeleteEntry{Code: *entry.Code, ID: *entry.ID}
	}
	return &favoritetype.BatchDeleteResult{Results: entries}, nil
}

// Sync 获取一页收藏变更并复制调用方游标
func (service *Service) Sync(ctx context.Context, key []byte) (*favoritetype.SyncResult, error) {
	if err := service.ready(ctx); err != nil {
		return nil, err
	}

	result, err := service.core.Sync(ctx, key)
	if err != nil {
		return nil, host.StatusError(err)
	}
	if result.HasMore && len(result.Key) == 0 {
		return nil, status.Error(codes.Internal, "Core 收藏同步要求继续但未返回游标")
	}

	items := make([]*favoritetype.SyncItem, len(result.Items))
	for index, item := range result.Items {
		if item == nil || item.ID == nil || *item.ID <= 0 {
			return nil, status.Error(codes.Internal, "Core 收藏同步项缺少有效标识")
		}
		items[index] = &favoritetype.SyncItem{
			ID: *item.ID, Type: valueOrZero(item.Type),
			UpdateTime: valueOrZero(item.UpdateTime), UpdateSequence: valueOrZero(item.UpdateSequence),
		}
	}
	return &favoritetype.SyncResult{Items: items, Key: append([]byte(nil), result.Key...), HasMore: result.HasMore}, nil
}

// Share 分享收藏并转换返回链接
func (service *Service) Share(ctx context.Context, receiver string, ids []uint32, scene uint32) (*favoritetype.ShareResult, error) {
	if err := service.ready(ctx); err != nil {
		return nil, err
	}

	result, err := service.core.Share(ctx, receiver, ids, scene)
	if err != nil {
		return nil, host.StatusError(err)
	}
	if err := checkBase(result.BaseResponse); err != nil {
		return nil, err
	}
	if uint64(result.URLCount) != uint64(len(result.URLList)) {
		return nil, status.Error(codes.Internal, "Core 收藏分享链接数量与结果不一致")
	}

	urls := make([]string, len(result.URLList))
	for index, url := range result.URLList {
		if url == nil {
			return nil, status.Error(codes.Internal, "Core 收藏分享结果包含空链接")
		}
		urls[index] = url.Value
	}
	return &favoritetype.ShareResult{Urls: urls}, nil
}

// CheckCDN 检查收藏媒体并映射逐项 CDN 结果
func (service *Service) CheckCDN(ctx context.Context, items []*favoritetype.CDNItem) (*favoritetype.CheckCDNResult, error) {
	if err := service.ready(ctx); err != nil {
		return nil, err
	}
	projected, err := projectCDNItems(items)
	if err != nil {
		return nil, err
	}

	result, err := service.core.CheckCDN(ctx, projected)
	if err != nil {
		return nil, host.StatusError(err)
	}
	if err := checkBase(result.BaseResponse); err != nil {
		return nil, err
	}
	if len(result.Result) != len(projected) {
		return nil, status.Error(codes.Internal, "Core 收藏 CDN 结果未覆盖全部请求项")
	}
	if err := checkCount(result.Count, len(result.Result)); err != nil {
		return nil, err
	}

	entries := make([]*favoritetype.CDNEntry, len(result.Result))
	for index, entry := range result.Result {
		if entry == nil || entry.ID == nil {
			return nil, status.Error(codes.Internal, "Core 收藏 CDN 结果缺少资源标识")
		}
		entries[index] = &favoritetype.CDNEntry{
			ID: *entry.ID, Md5: valueOrZero(entry.MD5), Head256MD5: valueOrZero(entry.Head256MD5),
			Size: valueOrZero(entry.Size), URL: valueOrZero(entry.URL), AesKey: valueOrZero(entry.AESKey),
			EncryptVersion: valueOrZero(entry.EncryptVersion), MediaID: valueOrZero(entry.MediaID),
			Status: valueOrZero(entry.Status), DataStatus: valueOrZero(entry.DataStatus),
		}
	}
	return &favoritetype.CheckCDNResult{Entries: entries}, nil
}

// valueOrZero 将 Core 可选字段转换为 SDK 的零值字段
func valueOrZero[T any](value *T) T {
	if value == nil {
		var zero T
		return zero
	}
	return *value
}
