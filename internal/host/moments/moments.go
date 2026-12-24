package moments

import (
	"context"
	"slices"

	"github.com/golemwx/frame/internal/host"
	momentsability "github.com/golemwx/sdk/business/moments"
	momentstype "github.com/golemwx/sdk/types/moments"
)

var _ momentsability.Ability = (*Service)(nil)

// Timeline 获取朋友圈时间线并转换 Core 响应字段
func (service *Service) Timeline(ctx context.Context, params *momentstype.TimelineParams) (*momentstype.TimelineResult, error) {
	if err := service.ready(ctx); err != nil {
		return nil, err
	}
	projected, err := toCoreTimelineParams(params)
	if err != nil {
		return nil, err
	}

	result, err := service.core.Timeline(ctx, projected)
	if err != nil {
		return nil, host.StatusError(err)
	}
	if err := checkBase(result.BaseResponse); err != nil {
		return nil, err
	}
	return convertTimelineResult(result)
}

// UserPage 获取指定用户的朋友圈页并转换 Core 响应字段
func (service *Service) UserPage(ctx context.Context, params *momentstype.UserPageParams) (*momentstype.UserPageResult, error) {
	if err := service.ready(ctx); err != nil {
		return nil, err
	}
	projected, err := toCoreUserPageParams(params)
	if err != nil {
		return nil, err
	}

	result, err := service.core.UserPage(ctx, projected)
	if err != nil {
		return nil, host.StatusError(err)
	}
	if err := checkBase(result.BaseResponse); err != nil {
		return nil, err
	}
	return convertUserPageResult(result)
}

// Detail 查询单条朋友圈并转换 Core 返回的朋友圈对象
func (service *Service) Detail(ctx context.Context, id uint64) (*momentstype.DetailResult, error) {
	if err := service.ready(ctx); err != nil {
		return nil, err
	}

	result, err := service.core.Detail(ctx, id)
	if err != nil {
		return nil, host.StatusError(err)
	}
	if err := checkBase(result.BaseResponse); err != nil {
		return nil, err
	}
	return convertDetailResult(result)
}

// Post 使用 CDN 返回的朋友圈媒体 URL 发布朋友圈
func (service *Service) Post(ctx context.Context, params *momentstype.PostParams) (*momentstype.PostResult, error) {
	if err := service.ready(ctx); err != nil {
		return nil, err
	}
	projected, err := toCorePostParams(params)
	if err != nil {
		return nil, err
	}

	result, err := service.core.Post(ctx, projected)
	if err != nil {
		return nil, host.StatusError(err)
	}
	if err := checkBase(result.BaseResponse); err != nil {
		return nil, err
	}
	return convertPostResult(result)
}

// Comment 发表评论或点赞，并保留 Core 返回的朋友圈对象
func (service *Service) Comment(ctx context.Context, params *momentstype.CommentParams) (*momentstype.CommentResult, error) {
	if err := service.ready(ctx); err != nil {
		return nil, err
	}
	projected, err := toCoreCommentParams(params)
	if err != nil {
		return nil, err
	}

	result, err := service.core.Comment(ctx, projected)
	if err != nil {
		return nil, host.StatusError(err)
	}
	if err := checkBase(result.BaseResponse); err != nil {
		return nil, err
	}
	return convertCommentResult(result)
}

// Operate 批量操作朋友圈并保留 Core 的逐项结果码
func (service *Service) Operate(ctx context.Context, operations []*momentstype.Operation) (*momentstype.OperateResult, error) {
	if err := service.ready(ctx); err != nil {
		return nil, err
	}
	projected, err := toCoreOperations(operations)
	if err != nil {
		return nil, err
	}

	result, err := service.core.Operate(ctx, projected)
	if err != nil {
		return nil, host.StatusError(err)
	}
	if err := checkBase(result.BaseResponse); err != nil {
		return nil, err
	}
	return convertOperateResult(result)
}

// Sync 获取一页朋友圈互动同步，游标由调用方保存
func (service *Service) Sync(ctx context.Context, key []byte) (*momentstype.SyncResult, error) {
	if err := service.ready(ctx); err != nil {
		return nil, err
	}

	result, err := service.core.Sync(ctx, slices.Clone(key))
	if err != nil {
		return nil, host.StatusError(err)
	}
	return convertSyncResult(result)
}

// Delete 删除朋友圈并保留 Core 的操作结果
func (service *Service) Delete(ctx context.Context, id uint64) (*momentstype.OperateResult, error) {
	if err := service.ready(ctx); err != nil {
		return nil, err
	}

	result, err := service.core.Delete(ctx, id)
	if err != nil {
		return nil, host.StatusError(err)
	}
	if err := checkBase(result.BaseResponse); err != nil {
		return nil, err
	}
	return convertOperateResult(result)
}

// SetPrivacy 设置朋友圈公开状态并保留 Core 的操作结果
func (service *Service) SetPrivacy(ctx context.Context, id uint64, public bool) (*momentstype.OperateResult, error) {
	if err := service.ready(ctx); err != nil {
		return nil, err
	}

	result, err := service.core.SetPrivacy(ctx, id, public)
	if err != nil {
		return nil, host.StatusError(err)
	}
	if err := checkBase(result.BaseResponse); err != nil {
		return nil, err
	}
	return convertOperateResult(result)
}
