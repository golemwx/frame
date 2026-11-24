package cache

import (
	"fmt"
	"strings"

	contacttype "github.com/golemwx/sdk/types/contact"
)

// Resolve 按 username、nickname 或 remark 选择唯一联系人
func (cache *ContactCache) Resolve(key string) (*contacttype.Contact, error) {
	field, value, err := parseSelector(key)
	if err != nil {
		return nil, err
	}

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
