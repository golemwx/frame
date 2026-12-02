package contact

import (
	"context"
	"strings"

	"github.com/golemwx/frame/internal/host"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

// SetRemark 设置联系人备注；空字符串明确表示清除
func (service *Service) SetRemark(ctx context.Context, key, remark string) error {
	if err := service.ready(ctx); err != nil {
		return err
	}
	if key == "" {
		return status.Error(codes.InvalidArgument, "联系人选择器不能为空")
	}

	contact, err := service.contacts.Resolve(ctx, key)
	if err != nil {
		return mapCacheError(err)
	}
	result, err := service.core.SetRemark(ctx, contact.GetUsername(), remark)
	if err != nil {
		return host.StatusError(err)
	}
	return checkOperation(result)
}

// BlacklistAdd 将唯一匹配的联系人加入黑名单
func (service *Service) BlacklistAdd(ctx context.Context, key string) error {
	return service.blacklist(ctx, key, true)
}

// BlacklistRemove 将唯一匹配的联系人移出黑名单
func (service *Service) BlacklistRemove(ctx context.Context, key string) error {
	return service.blacklist(ctx, key, false)
}

// blacklist 按选择器修改黑名单关系
func (service *Service) blacklist(ctx context.Context, key string, enabled bool) error {
	if err := service.ready(ctx); err != nil {
		return err
	}
	if key == "" {
		return status.Error(codes.InvalidArgument, "联系人选择器不能为空")
	}

	contact, err := service.contacts.Resolve(ctx, key)
	if err != nil {
		return mapCacheError(err)
	}
	result, err := service.core.Blacklist(ctx, contact.GetUsername(), enabled)
	if err != nil {
		return host.StatusError(err)
	}
	return checkOperation(result)
}

// Delete 删除联系人关系，不乐观修改缓存
func (service *Service) Delete(ctx context.Context, key string) error {
	if err := service.ready(ctx); err != nil {
		return err
	}
	if key == "" || strings.TrimSpace(key) == "" {
		return status.Error(codes.InvalidArgument, "联系人选择器不能为空")
	}

	contact, err := service.contacts.Resolve(ctx, key)
	if err != nil {
		return mapCacheError(err)
	}
	result, err := service.core.Delete(ctx, contact.GetUsername())
	if err != nil {
		return host.StatusError(err)
	}
	return checkOperation(result)
}
