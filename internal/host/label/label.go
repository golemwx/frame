package label

import (
	"context"
	"strings"

	"github.com/golemwx/frame/internal/coreport"
	"github.com/golemwx/frame/internal/host"
	"github.com/golemwx/sdk/business/label"
	labeltype "github.com/golemwx/sdk/types/label"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

var _ label.Ability = (*Service)(nil)

// List 查询标签并保留 Core 的原有顺序
func (service *Service) List(ctx context.Context) ([]*labeltype.Label, error) {
	if err := service.ready(ctx); err != nil {
		return nil, err
	}

	result, err := service.core.List(ctx)
	if err != nil {
		return nil, host.StatusError(err)
	}
	if err := checkBase(result.BaseResponse); err != nil {
		return nil, err
	}
	if result.Count != nil && uint64(*result.Count) != uint64(len(result.List)) {
		return nil, status.Error(codes.Internal, "Core 标签数量与列表不一致")
	}

	labels := make([]*labeltype.Label, len(result.List))
	for index, item := range result.List {
		converted, err := convertLabel(item)
		if err != nil {
			return nil, err
		}
		labels[index] = converted
	}
	return labels, nil
}

// Add 新增标签并返回 Core 创建的实际标识
func (service *Service) Add(ctx context.Context, name string) (*labeltype.Label, error) {
	if err := service.ready(ctx); err != nil {
		return nil, err
	}
	if err := validateName(name); err != nil {
		return nil, err
	}

	result, err := service.core.Add(ctx, name)
	if err != nil {
		return nil, host.StatusError(err)
	}
	if err := checkBase(result.BaseResponse); err != nil {
		return nil, err
	}
	if result.Count != nil && *result.Count != 1 {
		return nil, status.Error(codes.Internal, "Core 新建标签响应数量无效")
	}
	return convertLabel(result.List)
}

// Delete 删除标签并检查 Core 的业务状态
func (service *Service) Delete(ctx context.Context, ids []uint32) error {
	if err := service.ready(ctx); err != nil {
		return err
	}
	if err := validateIDs(ids, false); err != nil {
		return err
	}

	result, err := service.core.Delete(ctx, ids)
	if err != nil {
		return host.StatusError(err)
	}
	return checkBase(result.BaseResponse)
}

// Update 修改标签名称，不改变标签标识
func (service *Service) Update(ctx context.Context, id uint32, name string) error {
	if err := service.ready(ctx); err != nil {
		return err
	}
	if id == 0 {
		return status.Error(codes.InvalidArgument, "标签标识必须为正数")
	}
	if err := validateName(name); err != nil {
		return err
	}

	result, err := service.core.Update(ctx, id, name)
	if err != nil {
		return host.StatusError(err)
	}
	return checkBase(result.BaseResponse)
}

// ModifyContactLabels 整体替换联系人标签，空 ids 表示清空
func (service *Service) ModifyContactLabels(ctx context.Context, usernames []string, ids []uint32) error {
	if err := service.ready(ctx); err != nil {
		return err
	}
	if err := validateUsernames(usernames); err != nil {
		return err
	}
	if err := validateIDs(ids, true); err != nil {
		return err
	}
	if ids == nil {
		ids = []uint32{}
	}

	result, err := service.core.ModifyContactLabels(ctx, usernames, ids)
	if err != nil {
		return host.StatusError(err)
	}
	return checkBase(result.BaseResponse)
}

// convertLabel 校验并转换 Core 返回的标签资料
func convertLabel(source *coreport.LabelPair) (*labeltype.Label, error) {
	if source == nil || source.ID == nil || *source.ID == 0 || source.Name == nil || strings.TrimSpace(*source.Name) == "" {
		return nil, status.Error(codes.Internal, "Core 标签资料缺少标识或名称")
	}
	return &labeltype.Label{ID: *source.ID, Name: *source.Name}, nil
}
