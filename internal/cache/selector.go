package cache

import (
	"context"
	"errors"
	"fmt"
	"strings"

	"github.com/golemwx/frame/internal/coreport"
	contacttype "github.com/golemwx/sdk/types/contact"
)

// Resolve 按选择器返回联系人；username 缓存缺席时查询 Core 并填充缓存
func (cache *ContactCache) Resolve(ctx context.Context, key string) (*contacttype.Contact, error) {
	if ctx == nil {
		return nil, fmt.Errorf("%w: 查询上下文为空", ErrInvalidData)
	}
	if err := ctx.Err(); err != nil {
		return nil, err
	}

	field, value, err := parseSelector(key)
	if err != nil {
		return nil, err
	}

	contact, err := cache.resolveCached(field, value)
	if err == nil || !errors.Is(err, ErrNotFound) || field != "username" || cache.core == nil {
		return contact, err
	}

	result, err := cache.core.Detail(ctx, []string{value})
	if err != nil {
		return nil, fmt.Errorf("cache: 查询联系人 %q 详情: %w", value, err)
	}
	data, err := contactDetail(result, value)
	if err != nil {
		return nil, err
	}
	contact, err = ContactFromCore(data)
	if err != nil {
		return nil, fmt.Errorf("cache: 转换联系人 %q 详情: %w", value, err)
	}
	change, err := cache.Apply(contact)
	if err != nil {
		return nil, fmt.Errorf("cache: 写入联系人 %q 详情: %w", value, err)
	}
	if change != nil {
		return change.GetAfter(), nil
	}
	return cache.Get(value)
}

// resolveCached 只在当前联系人记录中解析选择器
func (cache *ContactCache) resolveCached(field, value string) (*contacttype.Contact, error) {
	cache.mu.RLock()

	switch field {
	case "username":
		contact, exists := cache.records[value]
		if !exists {
			cache.mu.RUnlock()
			return nil, fmt.Errorf("%w: %s::%q", ErrNotFound, field, value)
		}
		result := cloneContact(contact)
		cache.mu.RUnlock()
		return result, nil
	case "nickname", "remark":
		var match *contacttype.Contact
		for _, contact := range cache.records {
			candidate := contact.GetNickname()
			if field == "remark" {
				candidate = contact.GetRemark()
			}
			if candidate != value {
				continue
			}
			if match != nil {
				cache.mu.RUnlock()
				return nil, fmt.Errorf("%w: %s::%q", ErrAmbiguous, field, value)
			}
			match = contact
		}
		if match == nil {
			cache.mu.RUnlock()
			return nil, fmt.Errorf("%w: %s::%q", ErrNotFound, field, value)
		}
		result := cloneContact(match)
		cache.mu.RUnlock()
		return result, nil
	default:
		cache.mu.RUnlock()
		return nil, fmt.Errorf("%w: 不支持的选择器字段 %q", ErrInvalidKey, field)
	}
}

// contactDetail 校验 Core 详情结果与请求身份及逐项状态一致
func contactDetail(result coreport.ContactQueryResult, username string) (coreport.ContactData, error) {
	if result.Raw == nil {
		return coreport.ContactData{}, fmt.Errorf("%w: Core 联系人详情响应为空", ErrLookupFailed)
	}
	if base := result.Raw.BaseResponse; base != nil {
		if base.Code == nil {
			return coreport.ContactData{}, fmt.Errorf("%w: Core 联系人详情响应缺少业务状态", ErrLookupFailed)
		}
		if *base.Code != 0 {
			return coreport.ContactData{}, fmt.Errorf("%w: Core 联系人详情外层状态码为 %d", ErrLookupFailed, *base.Code)
		}
	}
	if len(result.Items) > 0 {
		if len(result.Items) != 1 {
			return coreport.ContactData{}, fmt.Errorf("%w: Core 联系人详情结果不唯一", ErrLookupFailed)
		}
		item := result.Items[0]
		if item.Contact == nil || item.Result.Username != username || item.Contact.Username != username {
			return coreport.ContactData{}, fmt.Errorf("%w: Core 返回的联系人与请求不匹配", ErrInvalidData)
		}
		if item.Result.Code != 0 {
			return coreport.ContactData{}, fmt.Errorf("%w: Core 联系人详情状态码为 %d", ErrLookupFailed, item.Result.Code)
		}
		return *item.Contact, nil
	}
	if len(result.Codes) != 1 || len(result.Contacts) != 1 {
		return coreport.ContactData{}, fmt.Errorf("%w: Core 未返回可确认的联系人详情", ErrLookupFailed)
	}
	if result.Codes[0] != 0 {
		return coreport.ContactData{}, fmt.Errorf("%w: Core 联系人详情状态码为 %d", ErrLookupFailed, result.Codes[0])
	}
	if result.Contacts[0].Username != username {
		return coreport.ContactData{}, fmt.Errorf("%w: Core 返回的联系人与请求不匹配", ErrInvalidData)
	}
	return result.Contacts[0], nil
}

// parseSelector 解析联系人字段前缀并拒绝空值或不支持的字段
func parseSelector(key string) (string, string, error) {
	if key == "" {
		return "", "", fmt.Errorf("%w: 选择器不能为空", ErrInvalidKey)
	}
	field, value, hasPrefix := strings.Cut(key, "::")
	if !hasPrefix {
		return "username", key, nil
	}
	if value == "" || strings.TrimSpace(value) == "" {
		return "", "", fmt.Errorf("%w: 选择器值不能为空", ErrInvalidKey)
	}

	return field, value, nil
}
