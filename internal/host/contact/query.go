package contact

import (
	"context"
	"strings"

	"github.com/golemwx/frame/internal/cache"
	"github.com/golemwx/frame/internal/coreport"
	"github.com/golemwx/frame/internal/host"
	contacttype "github.com/golemwx/sdk/types/contact"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

// Get 按联系人选择器读取缓存资料，username 未命中时由共享缓存回源
func (service *Service) Get(ctx context.Context, key string) (*contacttype.Contact, error) {
	if err := service.ready(ctx); err != nil {
		return nil, err
	}
	if key == "" {
		return nil, status.Error(codes.InvalidArgument, "联系人选择器不能为空")
	}

	contact, err := service.contacts.Resolve(ctx, key)
	if err != nil {
		return nil, mapCacheError(err)
	}
	return contact, nil
}

// List 返回已加载联系人的稳定副本
func (service *Service) List(ctx context.Context) ([]*contacttype.Contact, error) {
	if err := service.ready(ctx); err != nil {
		return nil, err
	}
	if !service.contacts.Loaded() {
		return nil, status.Error(codes.FailedPrecondition, "联系人资料尚未加载")
	}
	return service.contacts.List(), nil
}

// Search 按 Core 搜索结果返回唯一联系人，不改变好友关系或缓存
func (service *Service) Search(ctx context.Context, key string) (*contacttype.Contact, error) {
	if err := service.ready(ctx); err != nil {
		return nil, err
	}
	if strings.TrimSpace(key) == "" {
		return nil, status.Error(codes.InvalidArgument, "搜索关键词不能为空")
	}

	result, err := service.core.Search(ctx, coreport.SearchContactParams{Keyword: key})
	if err != nil {
		return nil, host.StatusError(err)
	}
	if result.Raw == nil {
		return nil, status.Error(codes.Internal, "Core 搜索响应为空")
	}
	if err := checkOperation(result.Result); err != nil {
		return nil, err
	}
	if len(result.Contacts) == 0 {
		return nil, status.Error(codes.NotFound, "没有找到联系人")
	}
	if len(result.Contacts) != 1 {
		return nil, status.Error(codes.FailedPrecondition, "搜索结果不唯一")
	}
	if result.Contacts[0].Username == "" {
		return nil, status.Error(codes.Internal, "Core 搜索结果缺少联系人 username")
	}

	contact, err := cache.ContactFromCore(result.Contacts[0])
	if err != nil {
		return nil, status.Error(codes.Internal, "Core 搜索联系人资料无效")
	}
	return contact, nil
}

// GetOwner 仅按已经绑定的管理员 username 读取资料
func (service *Service) GetOwner(ctx context.Context) (*contacttype.Contact, error) {
	if err := service.ready(ctx); err != nil {
		return nil, err
	}
	username := service.owner.Username()
	if username == "" {
		return nil, status.Error(codes.FailedPrecondition, "管理员尚未绑定")
	}

	contact, err := service.contacts.Get(username)
	if err != nil {
		return nil, mapCacheError(err)
	}
	return contact, nil
}

// Refresh 强制查询联系人详情并直接修复缓存，不发布资料事件
func (service *Service) Refresh(ctx context.Context, key string) (host.RefreshResult, error) {
	if err := service.ready(ctx); err != nil {
		return host.RefreshResult{}, err
	}

	allContacts := key == ""
	var usernames []string
	if allContacts {
		listed, err := service.core.List(ctx)
		if err != nil {
			return host.RefreshResult{}, host.StatusError(err)
		}
		usernames = listed
	} else {
		contact, err := service.contacts.Resolve(ctx, key)
		if err != nil {
			return host.RefreshResult{}, mapCacheError(err)
		}
		usernames = []string{contact.GetUsername()}
	}

	var result host.RefreshResult
	for _, username := range usernames {
		if err := ctx.Err(); err != nil {
			return result, host.StatusError(err)
		}
		result.Queried++
		data, err := service.detail(ctx, username)
		if err != nil {
			result.Failed++
			if ctx.Err() != nil {
				return result, host.StatusError(ctx.Err())
			}
			continue
		}
		contact, err := cache.ContactFromCore(data)
		if err != nil {
			result.Failed++
			continue
		}
		if _, err := service.contacts.Apply(contact); err != nil {
			result.Failed++
		}
	}

	if result.Failed > 0 {
		return result, status.Errorf(codes.Unknown, "联系人刷新部分失败：%d/%d", result.Failed, result.Queried)
	}
	if allContacts {
		service.contacts.SetLoaded(true)
	}
	return result, nil
}

// detail 查询并确认唯一联系人的业务结果
func (service *Service) detail(ctx context.Context, username string) (coreport.ContactData, error) {
	if username == "" {
		return coreport.ContactData{}, status.Error(codes.InvalidArgument, "联系人 username 不能为空")
	}
	result, err := service.core.Detail(ctx, []string{username})
	if err != nil {
		return coreport.ContactData{}, host.StatusError(err)
	}
	if result.Raw == nil {
		return coreport.ContactData{}, status.Error(codes.Internal, "Core 联系人详情响应为空")
	}
	if result.Raw.BaseResponse != nil {
		if err := checkOperation(coreport.OperationResult{BaseResponse: result.Raw.BaseResponse}); err != nil {
			return coreport.ContactData{}, err
		}
	}
	if len(result.Items) == 1 {
		item := result.Items[0]
		if item.Contact == nil || item.Contact.Username != username || item.Result.Username != username {
			return coreport.ContactData{}, status.Error(codes.Internal, "Core 返回的联系人与查询目标不一致")
		}
		if item.Result.Code != 0 {
			return coreport.ContactData{}, status.Error(codes.Unknown, "Core 联系人详情查询失败")
		}
		return *item.Contact, nil
	}
	if len(result.Items) > 0 || len(result.Contacts) != 1 || len(result.Codes) != 1 {
		return coreport.ContactData{}, status.Error(codes.Internal, "Core 未返回唯一且可确认的联系人详情")
	}
	if result.Codes[0] != 0 {
		return coreport.ContactData{}, status.Error(codes.Unknown, "Core 联系人详情查询失败")
	}
	if result.Contacts[0].Username != username {
		return coreport.ContactData{}, status.Error(codes.Internal, "Core 返回的联系人与查询目标不一致")
	}
	return result.Contacts[0], nil
}
