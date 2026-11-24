package coreport

// LabelGetContactListResult 获取联系人标签列表响应
type LabelGetContactListResult struct {
	BaseResponse *BaseResponseData `json:"base_response"` // 基础响应
	Count        *uint32           `json:"count"`         // 标签数量
	List         []*LabelPair      `json:"list"`          // 标签列表
}

// LabelPair 标签对
type LabelPair struct {
	Name *string `json:"name"` // 标签名称
	ID   *uint32 `json:"id"`   // 标签ID
}

// LabelAddContactResult 添加联系人标签响应
type LabelAddContactResult struct {
	BaseResponse *BaseResponseData `json:"base_response"` // 基础响应
	Count        *uint32           `json:"count"`         // 标签数量
	List         *LabelPair        `json:"list"`          // 标签项
}

// LabelDeleteContactResult 删除联系人标签响应
type LabelDeleteContactResult struct {
	BaseResponse *BaseResponseData `json:"base_response"` // 基础响应
}

// LabelUpdateContactResult 更新联系人标签响应
type LabelUpdateContactResult struct {
	BaseResponse *BaseResponseData `json:"base_response"` // 基础响应
}

// LabelModifyContactListResult 修改联系人标签列表响应
type LabelModifyContactListResult struct {
	BaseResponse *BaseResponseData `json:"base_response"` // 基础响应
}
