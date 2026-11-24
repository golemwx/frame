package moments

import (
	"context"

	"github.com/golemwx/frame/internal/coreport"
)

const (
	deleteObject  uint32 = 1 // 删除朋友圈
	privateObject uint32 = 2 // 设为私密
	publicObject  uint32 = 3 // 设为公开
)

// Delete 通过 Core 操作入口删除朋友圈
func (adapter *Adapter) Delete(ctx context.Context, id uint64) (coreport.MomentsOperateResult, error) {
	return adapter.Operate(ctx, []coreport.MomentsOperation{{ID: id, Type: deleteObject}})
}

// SetPrivacy 将明确的公开状态转换为对应操作
func (adapter *Adapter) SetPrivacy(ctx context.Context, id uint64, public bool) (coreport.MomentsOperateResult, error) {
	kind := privateObject
	if public {
		kind = publicObject
	}
	return adapter.Operate(ctx, []coreport.MomentsOperation{{ID: id, Type: kind}})
}
