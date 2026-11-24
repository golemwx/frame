package label

import (
	basev3 "github.com/golemwx/core/proto/generate/base/v3"
	labelv3 "github.com/golemwx/core/proto/generate/label/v3"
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

// convertLabelAddContactResult 转换原始字段并保留指针存在性
func convertLabelAddContactResult(source *labelv3.AddContactResponse) *coreport.LabelAddContactResult {
	if source == nil {
		return nil
	}
	return &coreport.LabelAddContactResult{
		BaseResponse: convertBaseResponseData(source.BaseResponse),
		Count:        source.Count,
		List:         convertLabelPair(source.List),
	}
}

// convertLabelDeleteContactResult 转换原始字段并保留指针存在性
func convertLabelDeleteContactResult(source *labelv3.DeleteContactResponse) *coreport.LabelDeleteContactResult {
	if source == nil {
		return nil
	}
	return &coreport.LabelDeleteContactResult{
		BaseResponse: convertBaseResponseData(source.BaseResponse),
	}
}

// convertLabelGetContactListResult 转换原始字段并保留指针存在性
func convertLabelGetContactListResult(source *labelv3.GetContactListResponse) *coreport.LabelGetContactListResult {
	if source == nil {
		return nil
	}
	return &coreport.LabelGetContactListResult{
		BaseResponse: convertBaseResponseData(source.BaseResponse),
		Count:        source.Count,
		List:         sliceListPtrlabel_v3_PairToListPtrLabelPair(source.List),
	}
}

// convertLabelModifyContactListResult 转换原始字段并保留指针存在性
func convertLabelModifyContactListResult(source *labelv3.ModifyContactListResponse) *coreport.LabelModifyContactListResult {
	if source == nil {
		return nil
	}
	return &coreport.LabelModifyContactListResult{
		BaseResponse: convertBaseResponseData(source.BaseResponse),
	}
}

// convertLabelPair 转换原始字段并保留指针存在性
func convertLabelPair(source *labelv3.Pair) *coreport.LabelPair {
	if source == nil {
		return nil
	}
	return &coreport.LabelPair{
		Name: source.Name,
		ID:   source.ID,
	}
}

// convertLabelUpdateContactResult 转换原始字段并保留指针存在性
func convertLabelUpdateContactResult(source *labelv3.UpdateContactResponse) *coreport.LabelUpdateContactResult {
	if source == nil {
		return nil
	}
	return &coreport.LabelUpdateContactResult{
		BaseResponse: convertBaseResponseData(source.BaseResponse),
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

// sliceListPtrlabel_v3_PairToListPtrLabelPair 转换列表并保留缺失列表
func sliceListPtrlabel_v3_PairToListPtrLabelPair(source []*labelv3.Pair) []*coreport.LabelPair {
	if source == nil {
		return nil
	}
	result := make([]*coreport.LabelPair, len(source))
	for index, item := range source {
		result[index] = convertLabelPair(item)
	}
	return result
}
