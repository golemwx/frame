package favorite

import (
	context "context"
	errors "errors"
	service "github.com/golemwx/core/service/favorite"
	transport "github.com/golemwx/core/transport"
	coreport "github.com/golemwx/frame/internal/coreport"
)

// Adapter 接入 Core 的Favorite能力
type Adapter struct{}

// New 创建Favorite接入
func New() *Adapter { return &Adapter{} }

var _ coreport.Favorite = (*Adapter)(nil)

// GetInfo 调用 Core 对应操作，不重试写请求
func (adapter *Adapter) GetInfo(ctx context.Context) (coreport.FavoriteGetInfoResult, error) {
	response, err := service.GetInfo(ctx)
	if err != nil {
		return *new(coreport.FavoriteGetInfoResult), callError("favorite.GetInfo", err)
	}
	if response == nil {
		return *new(coreport.FavoriteGetInfoResult), &coreport.Error{Operation: "favorite.GetInfo", Kind: coreport.ErrorMalformedResponse, Message: "Core 返回空响应"}
	}
	return *convertFavoriteGetInfoResult(response), nil
}

// BatchGetItems 调用 Core 对应操作，不重试写请求
func (adapter *Adapter) BatchGetItems(ctx context.Context, ids []int32) (coreport.FavoriteBatchGetItemResult, error) {
	response, err := service.BatchGetItems(ctx, ids)
	if err != nil {
		return *new(coreport.FavoriteBatchGetItemResult), callError("favorite.BatchGetItems", err)
	}
	if response == nil {
		return *new(coreport.FavoriteBatchGetItemResult), &coreport.Error{Operation: "favorite.BatchGetItems", Kind: coreport.ErrorMalformedResponse, Message: "Core 返回空响应"}
	}
	return *convertFavoriteBatchGetItemResult(response), nil
}

// BatchDelete 调用 Core 对应操作，不重试写请求
func (adapter *Adapter) BatchDelete(ctx context.Context, ids []int32) (coreport.FavoriteBatchDeleteItemResult, error) {
	response, err := service.BatchDelete(ctx, ids)
	if err != nil {
		return *new(coreport.FavoriteBatchDeleteItemResult), callError("favorite.BatchDelete", err)
	}
	if response == nil {
		return *new(coreport.FavoriteBatchDeleteItemResult), &coreport.Error{Operation: "favorite.BatchDelete", Kind: coreport.ErrorMalformedResponse, Message: "Core 返回空响应"}
	}
	return *convertFavoriteBatchDeleteItemResult(response), nil
}

// Sync 调用 Core 对应操作，不重试写请求
func (adapter *Adapter) Sync(ctx context.Context, key []byte) (coreport.FavoriteSyncResult, error) {
	response, err := service.Sync(ctx, key)
	if err != nil {
		return *new(coreport.FavoriteSyncResult), callError("favorite.Sync", err)
	}
	if response == nil {
		return *new(coreport.FavoriteSyncResult), &coreport.Error{Operation: "favorite.Sync", Kind: coreport.ErrorMalformedResponse, Message: "Core 返回空响应"}
	}
	return *convertFavoriteSyncResult(response), nil
}

// Share 调用 Core 对应操作，不重试写请求
func (adapter *Adapter) Share(ctx context.Context, receiver string, ids []uint32, scene uint32) (coreport.FavoriteShareResult, error) {
	response, err := service.Share(ctx, receiver, ids, scene)
	if err != nil {
		return *new(coreport.FavoriteShareResult), callError("favorite.Share", err)
	}
	if response == nil {
		return *new(coreport.FavoriteShareResult), &coreport.Error{Operation: "favorite.Share", Kind: coreport.ErrorMalformedResponse, Message: "Core 返回空响应"}
	}
	return *convertFavoriteShareResult(response), nil
}

// CheckCDN 调用 Core 对应操作，不重试写请求
func (adapter *Adapter) CheckCDN(ctx context.Context, items []coreport.FavoriteCDNItem) (coreport.FavoriteCheckCDNResult, error) {
	response, err := service.CheckCDN(ctx, sliceListFavoriteCDNItemToListfavorite_CDNItem(items))
	if err != nil {
		return *new(coreport.FavoriteCheckCDNResult), callError("favorite.CheckCDN", err)
	}
	if response == nil {
		return *new(coreport.FavoriteCheckCDNResult), &coreport.Error{Operation: "favorite.CheckCDN", Kind: coreport.ErrorMalformedResponse, Message: "Core 返回空响应"}
	}
	return *convertFavoriteCheckCDNResult(response), nil
}

// callError 保留取消、期限及 Core 业务错误的原始原因
func callError(operation string, err error) error {
	if err == nil {
		return nil
	}
	if _, ok := errors.AsType[*coreport.Error](err); ok {
		return err
	}
	result := &coreport.Error{Operation: operation, Kind: coreport.ErrorTransport, Cause: err}
	switch {
	case errors.Is(err, context.Canceled):
		result.Kind = coreport.ErrorCanceled
	case errors.Is(err, context.DeadlineExceeded):
		result.Kind = coreport.ErrorDeadline
	default:
		if response, ok := errors.AsType[transport.ResponseError](err); ok {
			result.Kind = coreport.ErrorBusiness
			result.Code = int64(response.Code)
			result.Message = response.Message
		} else if response, ok := errors.AsType[*transport.ResponseError](err); ok && response != nil {
			result.Kind = coreport.ErrorBusiness
			result.Code = int64(response.Code)
			result.Message = response.Message
		}
	}
	return result
}
