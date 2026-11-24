package label

// nameRequest 新增标签请求
type nameRequest struct {
	Name string `json:"name"` // 标签名称
}

// updateRequest 修改标签请求
type updateRequest struct {
	ID   uint32 `json:"id"`   // 标签标识
	Name string `json:"name"` // 新名称
}

// contactsRequest 替换联系人标签，空数组不省略
type contactsRequest struct {
	Usernames []string `json:"usernames"` // 联系人用户名
	IDs       []uint32 `json:"ids"`       // 完整标签集合，空数组表示清空
}
