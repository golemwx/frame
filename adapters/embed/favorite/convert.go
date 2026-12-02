package favorite

import (
	basev3 "github.com/golemwx/core/proto/generate/base/v3"
	favoritev3 "github.com/golemwx/core/proto/generate/favorite/v3"
	messagev3 "github.com/golemwx/core/proto/generate/message/v3"
	service "github.com/golemwx/core/service/favorite"
	coreport "github.com/golemwx/frame/internal/coreport"
	wrapperspb "google.golang.org/protobuf/types/known/wrapperspb"
)

// convertBaseResponseData 转换原始字段并保留指针存在性
func convertBaseResponseData(source *basev3.BaseResponse) *coreport.BaseResponseData {
	if source == nil {
		return nil
	}
	return &coreport.BaseResponseData{
		Code:    source.Code,
		Message: convertStringValue(source.Message),
	}
}

// convertFavoriteBatchDeleteItemResult 转换原始字段并保留指针存在性
func convertFavoriteBatchDeleteItemResult(source *favoritev3.BatchDeleteItemResponse) *coreport.FavoriteBatchDeleteItemResult {
	if source == nil {
		return nil
	}
	return &coreport.FavoriteBatchDeleteItemResult{
		BaseResponse: convertBaseResponseData(source.BaseResponse),
		Count:        source.Count,
		Results:      sliceListPtrfavorite_v3_BatchDeleteItemResponseResultToListPtrFavoriteDeleteEntry(source.Results),
	}
}

// convertFavoriteBatchGetItemResult 转换原始字段并保留指针存在性
func convertFavoriteBatchGetItemResult(source *favoritev3.BatchGetItemResponse) *coreport.FavoriteBatchGetItemResult {
	if source == nil {
		return nil
	}
	return &coreport.FavoriteBatchGetItemResult{
		BaseResponse: convertBaseResponseData(source.BaseResponse),
		Count:        source.Count,
		Objects:      sliceListPtrfavorite_v3_BatchGetItemResponseObjectToListPtrFavoriteObject(source.Objects),
	}
}

// convertFavoriteCDNEntry 转换原始字段并保留指针存在性
func convertFavoriteCDNEntry(source *favoritev3.CheckCDNResponseResult) *coreport.FavoriteCDNEntry {
	if source == nil {
		return nil
	}
	return &coreport.FavoriteCDNEntry{
		ID:             source.ID,
		MD5:            source.MD5,
		Head256MD5:     source.Head256MD5,
		Size:           source.Size,
		URL:            source.URL,
		AESKey:         source.AesKey,
		EncryptVersion: source.EncryptVersion,
		MediaID:        source.MediaID,
		Status:         source.Status,
		DataStatus:     source.DataStatus,
	}
}

// convertFavoriteCheckCDNResult 转换原始字段并保留指针存在性
func convertFavoriteCheckCDNResult(source *favoritev3.CheckCDNResponse) *coreport.FavoriteCheckCDNResult {
	if source == nil {
		return nil
	}
	return &coreport.FavoriteCheckCDNResult{
		BaseResponse: convertBaseResponseData(source.BaseResponse),
		Count:        source.Count,
		Result:       sliceListPtrfavorite_v3_CheckCDNResponseResultToListPtrFavoriteCDNEntry(source.Result),
	}
}

// convertFavoriteDeleteEntry 转换原始字段并保留指针存在性
func convertFavoriteDeleteEntry(source *favoritev3.BatchDeleteItemResponseResult) *coreport.FavoriteDeleteEntry {
	if source == nil {
		return nil
	}
	return &coreport.FavoriteDeleteEntry{
		Code: source.Code,
		ID:   source.ID,
	}
}

// convertFavoriteGetInfoResult 转换原始字段并保留指针存在性
func convertFavoriteGetInfoResult(source *favoritev3.GetInfoResponse) *coreport.FavoriteGetInfoResult {
	if source == nil {
		return nil
	}
	return &coreport.FavoriteGetInfoResult{
		BaseResponse:        convertBaseResponseData(source.BaseResponse),
		UsedSize:            source.UsedSize,
		TotalSize:           source.TotalSize,
		MaxFileSize:         source.MaxFileSize,
		MaxAutoUploadSize:   source.MaxAutoUploadSize,
		MaxAutoDownloadSize: source.MaxAutoDownloadSize,
	}
}

// convertFavoriteObject 转换原始字段并保留指针存在性
func convertFavoriteObject(source *favoritev3.BatchGetItemResponseObject) *coreport.FavoriteObject {
	if source == nil {
		return nil
	}
	return &coreport.FavoriteObject{
		ID:             source.ID,
		Status:         source.Status,
		Object:         source.Object,
		Flag:           source.Flag,
		UpdateTime:     source.UpdateTime,
		UpdateSequence: source.UpdateSequence,
	}
}

// convertFavoriteShareResult 转换原始字段并保留指针存在性
func convertFavoriteShareResult(source *favoritev3.ShareResponse) *coreport.FavoriteShareResult {
	if source == nil {
		return nil
	}
	return &coreport.FavoriteShareResult{
		BaseResponse: convertBaseResponseData(source.BaseResponse),
		URLCount:     source.URLCount,
		URLList:      sliceListPtrgoogle_golang_org_protobuf_types_known_wrapperspb_StringValueToListPtrStringValue(source.URLList),
	}
}

// convertFavoriteSyncItem 转换原始字段并保留指针存在性
func convertFavoriteSyncItem(source *messagev3.AddFavoriteItem) *coreport.FavoriteSyncItem {
	if source == nil {
		return nil
	}
	return &coreport.FavoriteSyncItem{
		ID:             source.ID,
		Type:           source.Type,
		Flag:           source.Flag,
		UpdateTime:     source.UpdateTime,
		UpdateSequence: source.UpdateSequence,
	}
}

// convertFavoriteSyncResult 转换原始字段并保留指针存在性
func convertFavoriteSyncResult(source *service.SyncResult) *coreport.FavoriteSyncResult {
	if source == nil {
		return nil
	}
	return &coreport.FavoriteSyncResult{
		Items:   sliceListPtrmessage_v3_AddFavoriteItemToListPtrFavoriteSyncItem(source.Items),
		Key:     source.Key,
		HasMore: source.HasMore,
	}
}

// convertStringValue 转换原始字段并保留指针存在性
func convertStringValue(source *wrapperspb.StringValue) *coreport.StringValue {
	if source == nil {
		return nil
	}
	return &coreport.StringValue{
		Value: source.Value,
	}
}

// sliceListFavoriteCDNItemToListfavorite_CDNItem 转换列表并保留缺失列表
func sliceListFavoriteCDNItemToListfavorite_CDNItem(source []coreport.FavoriteCDNItem) []service.CDNItem {
	if source == nil {
		return nil
	}
	result := make([]service.CDNItem, len(source))
	for index, item := range source {
		result[index] = *toCoreCDNItem(&item)
	}
	return result
}

// sliceListPtrfavorite_v3_BatchDeleteItemResponseResultToListPtrFavoriteDeleteEntry 转换列表并保留缺失列表
func sliceListPtrfavorite_v3_BatchDeleteItemResponseResultToListPtrFavoriteDeleteEntry(source []*favoritev3.BatchDeleteItemResponseResult) []*coreport.FavoriteDeleteEntry {
	if source == nil {
		return nil
	}
	result := make([]*coreport.FavoriteDeleteEntry, len(source))
	for index, item := range source {
		result[index] = convertFavoriteDeleteEntry(item)
	}
	return result
}

// sliceListPtrfavorite_v3_BatchGetItemResponseObjectToListPtrFavoriteObject 转换列表并保留缺失列表
func sliceListPtrfavorite_v3_BatchGetItemResponseObjectToListPtrFavoriteObject(source []*favoritev3.BatchGetItemResponseObject) []*coreport.FavoriteObject {
	if source == nil {
		return nil
	}
	result := make([]*coreport.FavoriteObject, len(source))
	for index, item := range source {
		result[index] = convertFavoriteObject(item)
	}
	return result
}

// sliceListPtrfavorite_v3_CheckCDNResponseResultToListPtrFavoriteCDNEntry 转换列表并保留缺失列表
func sliceListPtrfavorite_v3_CheckCDNResponseResultToListPtrFavoriteCDNEntry(source []*favoritev3.CheckCDNResponseResult) []*coreport.FavoriteCDNEntry {
	if source == nil {
		return nil
	}
	result := make([]*coreport.FavoriteCDNEntry, len(source))
	for index, item := range source {
		result[index] = convertFavoriteCDNEntry(item)
	}
	return result
}

// sliceListPtrgoogle_golang_org_protobuf_types_known_wrapperspb_StringValueToListPtrStringValue 转换列表并保留缺失列表
func sliceListPtrgoogle_golang_org_protobuf_types_known_wrapperspb_StringValueToListPtrStringValue(source []*wrapperspb.StringValue) []*coreport.StringValue {
	if source == nil {
		return nil
	}
	result := make([]*coreport.StringValue, len(source))
	for index, item := range source {
		result[index] = convertStringValue(item)
	}
	return result
}

// sliceListPtrmessage_v3_AddFavoriteItemToListPtrFavoriteSyncItem 转换列表并保留缺失列表
func sliceListPtrmessage_v3_AddFavoriteItemToListPtrFavoriteSyncItem(source []*messagev3.AddFavoriteItem) []*coreport.FavoriteSyncItem {
	if source == nil {
		return nil
	}
	result := make([]*coreport.FavoriteSyncItem, len(source))
	for index, item := range source {
		result[index] = convertFavoriteSyncItem(item)
	}
	return result
}

// toCoreCDNItem 转换原始字段并保留指针存在性
func toCoreCDNItem(source *coreport.FavoriteCDNItem) *service.CDNItem {
	if source == nil {
		return nil
	}
	return &service.CDNItem{
		ID:         source.ID,
		MD5:        source.MD5,
		Head256MD5: source.Head256MD5,
		Size:       source.Size,
		SourceType: source.SourceType,
		SourceID:   source.SourceID,
		IsThumb:    source.IsThumb,
	}
}
