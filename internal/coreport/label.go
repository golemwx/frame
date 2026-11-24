package coreport

import "context"

// Label 提供联系人标签的查询和变更
type Label interface {
	// List 查询所有联系人标签
	List(ctx context.Context) (LabelGetContactListResult, error)

	// Add 新增联系人标签
	Add(ctx context.Context, name string) (LabelAddContactResult, error)

	// Delete 删除联系人标签
	Delete(ctx context.Context, ids []uint32) (LabelDeleteContactResult, error)

	// Update 修改标签名称
	Update(ctx context.Context, id uint32, name string) (LabelUpdateContactResult, error)

	// ModifyContactLabels 替换指定联系人的标签集合，空 ids 表示清空
	ModifyContactLabels(ctx context.Context, usernames []string, ids []uint32) (LabelModifyContactListResult, error)
}
