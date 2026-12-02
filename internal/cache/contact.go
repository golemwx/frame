package cache

import (
	"fmt"
	"sort"
	"sync"

	"github.com/golemwx/frame/internal/coreport"
	contacttype "github.com/golemwx/sdk/types/contact"
	"google.golang.org/protobuf/proto"
	"google.golang.org/protobuf/types/known/fieldmaskpb"
)

// ContactCache 保存联系人资料，群联系人也存放在此缓存
type ContactCache struct {
	mu      sync.RWMutex                    // 保护联系人资料、账号与加载状态
	records map[string]*contacttype.Contact // 以 username 索引的联系人资料
	core    coreport.Contact                // username 缓存未命中时查询详情
	account string                          // 本缓存所属的当前账号
	loaded  bool                            // 联系人必要资料是否已完整加载
}

// NewContactCache 创建不执行 Core 回源的空联系人缓存
func NewContactCache() *ContactCache {
	return newContactCache(nil)
}

// NewContactCacheWithCore 创建启用 username 缓存未命中回源的联系人缓存
func NewContactCacheWithCore(core coreport.Contact) *ContactCache {
	return newContactCache(core)
}

// newContactCache 创建联系人缓存
func newContactCache(core coreport.Contact) *ContactCache {
	return &ContactCache{records: make(map[string]*contacttype.Contact), core: core}
}

// Get 按 username 读取联系人副本
func (cache *ContactCache) Get(username string) (*contacttype.Contact, error) {
	if username == "" {
		return nil, fmt.Errorf("%w: username 不能为空", ErrInvalidKey)
	}

	cache.mu.RLock()
	contact, ok := cache.records[username]
	if !ok {
		cache.mu.RUnlock()
		return nil, fmt.Errorf("%w: %q", ErrNotFound, username)
	}
	result := cloneContact(contact)
	cache.mu.RUnlock()
	return result, nil
}

// List 返回按 username 排序且与缓存隔离的联系人副本
func (cache *ContactCache) List() []*contacttype.Contact {
	cache.mu.RLock()

	contacts := make([]*contacttype.Contact, 0, len(cache.records))
	for _, contact := range cache.records {
		contacts = append(contacts, cloneContact(contact))
	}
	cache.mu.RUnlock()

	sort.Slice(contacts, func(left, right int) bool {
		return contacts[left].GetUsername() < contacts[right].GetUsername()
	})
	return contacts
}

// Apply 原子地新增或更新完整联系人资料
func (cache *ContactCache) Apply(input *contacttype.Contact) (*contacttype.Updated, error) {
	if input == nil {
		return nil, fmt.Errorf("%w: 联系人为空", ErrInvalidData)
	}
	if input.GetUsername() == "" {
		return nil, fmt.Errorf("%w: username 不能为空", ErrInvalidKey)
	}
	if err := validateContact(input); err != nil {
		return nil, err
	}
	cache.mu.Lock()
	defer cache.mu.Unlock()

	username := input.GetUsername()
	before, exists := cache.records[username]
	if exists && proto.Equal(before, input) {
		return nil, nil
	}

	after := cloneContact(input)
	cache.records[after.GetUsername()] = after

	comparison := before
	if !exists {
		comparison = &contacttype.Contact{}
	}
	return &contacttype.Updated{
		Before:        before,
		After:         cloneContact(after),
		ChangedFields: &fieldmaskpb.FieldMask{Paths: changedPaths(comparison, after)},
	}, nil
}

// Remove 删除联系人，重复删除返回无变化
func (cache *ContactCache) Remove(username string) (*contacttype.Updated, error) {
	if username == "" {
		return nil, fmt.Errorf("%w: username 不能为空", ErrInvalidKey)
	}

	cache.mu.Lock()
	defer cache.mu.Unlock()

	before, exists := cache.records[username]
	if !exists {
		return nil, nil
	}
	delete(cache.records, username)
	return &contacttype.Updated{Before: before}, nil
}

// SetAccount 首次绑定缓存账号，拒绝在运行中切换到其他账号
func (cache *ContactCache) SetAccount(username string) error {
	if username == "" {
		return fmt.Errorf("%w: account username 不能为空", ErrInvalidKey)
	}

	cache.mu.Lock()
	defer cache.mu.Unlock()
	if cache.account != "" && cache.account != username {
		return fmt.Errorf("%w: 已绑定 %q，不能绑定 %q", ErrAccountMismatch, cache.account, username)
	}
	cache.account = username
	return nil
}

// Loaded 返回联系人必要资料是否已经完成加载
func (cache *ContactCache) Loaded() bool {
	cache.mu.RLock()
	defer cache.mu.RUnlock()
	return cache.loaded
}

// SetLoaded 设置联系人必要资料的加载状态
func (cache *ContactCache) SetLoaded(loaded bool) {
	cache.mu.Lock()
	defer cache.mu.Unlock()
	cache.loaded = loaded
}

// SetRemark 在锁内只修改联系人备注字段
func (cache *ContactCache) SetRemark(username, remark string) (*contacttype.Updated, error) {
	if username == "" {
		return nil, fmt.Errorf("%w: username 不能为空", ErrInvalidKey)
	}

	cache.mu.Lock()
	defer cache.mu.Unlock()

	current, exists := cache.records[username]
	if !exists {
		return nil, fmt.Errorf("%w: %q", ErrNotFound, username)
	}
	if current.GetRemark() == remark {
		return nil, nil
	}

	before := current
	after := cloneContact(current)
	after.Remark = remark
	cache.records[username] = after
	return &contacttype.Updated{
		Before:        before,
		After:         cloneContact(after),
		ChangedFields: &fieldmaskpb.FieldMask{Paths: changedPaths(before, after)},
	}, nil
}

// SetAnnouncement 在锁内只修改已缓存群联系人的公告正文
func (cache *ContactCache) SetAnnouncement(room, content string) (*contacttype.Updated, error) {
	if room == "" {
		return nil, fmt.Errorf("%w: room 不能为空", ErrInvalidKey)
	}

	cache.mu.Lock()
	defer cache.mu.Unlock()

	current, exists := cache.records[room]
	if !exists {
		return nil, fmt.Errorf("%w: %q", ErrNotFound, room)
	}
	chatroom := current.GetChatroom()
	if chatroom == nil {
		return nil, fmt.Errorf("%w: 联系人 %q 不是群联系人", ErrInvalidData, room)
	}
	if chatroom.GetAnnouncement() == content {
		return nil, nil
	}

	before := current
	after := cloneContact(current)
	after.GetChatroom().Announcement = content
	cache.records[room] = after
	return &contacttype.Updated{
		Before:        before,
		After:         cloneContact(after),
		ChangedFields: &fieldmaskpb.FieldMask{Paths: changedPaths(before, after)},
	}, nil
}

// cloneContact 深复制联系人及其所有 protobuf 嵌套字段
func cloneContact(contact *contacttype.Contact) *contacttype.Contact {
	if contact == nil {
		return nil
	}
	return proto.Clone(contact).(*contacttype.Contact)
}

// validateContact 拒绝 oneof 包装存在但对应资料为空的联系人
func validateContact(contact *contacttype.Contact) error {
	switch data := contact.GetData().(type) {
	case nil:
		return nil
	case *contacttype.Contact_Friend:
		if data == nil || data.Friend == nil {
			return fmt.Errorf("%w: friend oneof 缺少资料", ErrInvalidData)
		}
	case *contacttype.Contact_Chatroom:
		if data == nil || data.Chatroom == nil {
			return fmt.Errorf("%w: chatroom oneof 缺少资料", ErrInvalidData)
		}
	case *contacttype.Contact_Official:
		if data == nil || data.Official == nil {
			return fmt.Errorf("%w: official oneof 缺少资料", ErrInvalidData)
		}
	default:
		return fmt.Errorf("%w: 未知联系人资料分支 %T", ErrInvalidData, data)
	}
	return nil
}
