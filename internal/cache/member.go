package cache

import (
	"fmt"
	"sort"
	"sync"

	chatroomtype "github.com/golemwx/sdk/types/chatroom"
	"google.golang.org/protobuf/proto"
	"google.golang.org/protobuf/types/known/fieldmaskpb"
)

// MemberCache 保存按群和 username 索引的群成员关系
type MemberCache struct {
	mu      sync.RWMutex                               // 保护群成员、账号与加载状态
	rooms   map[string]map[string]*chatroomtype.Member // 每个群内按 username 索引成员
	loaded  map[string]bool                            // 各群完整名单是否完成必要补全
	account string                                     // 本缓存所属的当前账号
}

// NewMemberCache 创建空群成员缓存
func NewMemberCache() *MemberCache {
	return &MemberCache{
		rooms:  make(map[string]map[string]*chatroomtype.Member),
		loaded: make(map[string]bool),
	}
}

// Get 按群和 username 读取群成员副本
func (cache *MemberCache) Get(room, username string) (*chatroomtype.Member, error) {
	if room == "" || username == "" {
		return nil, fmt.Errorf("%w: room 与 username 均不能为空", ErrInvalidKey)
	}

	cache.mu.RLock()
	member, ok := cache.rooms[room][username]
	if !ok {
		cache.mu.RUnlock()
		return nil, fmt.Errorf("%w: (%q, %q)", ErrNotFound, room, username)
	}
	result := cloneMember(member)
	cache.mu.RUnlock()
	return result, nil
}

// List 返回群成员必要补全完成后的排序副本
func (cache *MemberCache) List(room string) ([]*chatroomtype.Member, error) {
	if room == "" {
		return nil, fmt.Errorf("%w: room 不能为空", ErrInvalidKey)
	}

	cache.mu.RLock()
	if !cache.loaded[room] {
		cache.mu.RUnlock()
		return nil, fmt.Errorf("%w: 群 %q", ErrNotLoaded, room)
	}
	members := cache.rooms[room]
	result := make([]*chatroomtype.Member, 0, len(members))
	for _, member := range members {
		result = append(result, cloneMember(member))
	}
	cache.mu.RUnlock()
	sort.Slice(result, func(left, right int) bool {
		return result[left].GetUsername() < result[right].GetUsername()
	})
	return result, nil
}

// Apply 原子地新增或更新一个群成员关系
func (cache *MemberCache) Apply(input *chatroomtype.Member) (*chatroomtype.MemberUpdated, error) {
	if input == nil {
		return nil, fmt.Errorf("%w: 群成员为空", ErrInvalidData)
	}
	room := input.GetChatroom()
	username := input.GetUsername()
	if room == "" || username == "" {
		return nil, fmt.Errorf("%w: Chatroom 与 Username 均不能为空", ErrInvalidKey)
	}
	cache.mu.Lock()
	defer cache.mu.Unlock()

	if cache.rooms[room] == nil {
		cache.rooms[room] = make(map[string]*chatroomtype.Member)
	}
	before, exists := cache.rooms[room][username]
	if exists && proto.Equal(before, input) {
		return nil, nil
	}
	comparison := before
	if !exists {
		comparison = &chatroomtype.Member{}
	}
	after := cloneMember(input)
	cache.rooms[room][username] = after
	return &chatroomtype.MemberUpdated{
		Chatroom:      room,
		Before:        before,
		After:         cloneMember(after),
		ChangedFields: &fieldmaskpb.FieldMask{Paths: changedPaths(comparison, after)},
	}, nil
}

// Replace 原子替换指定群的完整成员名单并标记名单已加载
func (cache *MemberCache) Replace(room string, members []*chatroomtype.Member) ([]*chatroomtype.MemberUpdated, error) {
	if room == "" {
		return nil, fmt.Errorf("%w: room 不能为空", ErrInvalidKey)
	}
	if members == nil {
		return nil, fmt.Errorf("%w: 完整名单不能为 nil，确认空名单请传入空 slice", ErrInvalidData)
	}

	newMembers := make(map[string]*chatroomtype.Member, len(members))
	for index, member := range members {
		if member == nil {
			return nil, fmt.Errorf("%w: 第 %d 个群成员为空", ErrInvalidData, index)
		}
		if member.GetChatroom() != room || member.GetUsername() == "" {
			return nil, fmt.Errorf("%w: 第 %d 个成员必须属于群 %q 且 username 非空", ErrInvalidData, index, room)
		}
		username := member.GetUsername()
		if _, exists := newMembers[username]; exists {
			return nil, fmt.Errorf("%w: 群 %q 中 username %q 重复", ErrInvalidData, room, username)
		}
		newMembers[username] = cloneMember(member)
	}

	cache.mu.Lock()
	defer cache.mu.Unlock()

	oldMembers := cache.rooms[room]
	usernames := make(map[string]struct{}, len(oldMembers)+len(newMembers))
	for username := range oldMembers {
		usernames[username] = struct{}{}
	}
	for username := range newMembers {
		usernames[username] = struct{}{}
	}
	ordered := make([]string, 0, len(usernames))
	for username := range usernames {
		ordered = append(ordered, username)
	}
	sort.Strings(ordered)

	changes := make([]*chatroomtype.MemberUpdated, 0)
	for _, username := range ordered {
		before, hadBefore := oldMembers[username]
		after, hasAfter := newMembers[username]
		if hadBefore && hasAfter && proto.Equal(before, after) {
			continue
		}
		change := &chatroomtype.MemberUpdated{Chatroom: room}
		comparison := &chatroomtype.Member{}
		if hadBefore {
			change.Before = before
			comparison = before
		}
		if hasAfter {
			change.After = cloneMember(after)
		}
		if hasAfter {
			change.ChangedFields = &fieldmaskpb.FieldMask{Paths: changedPaths(comparison, after)}
		}
		changes = append(changes, change)
	}

	cache.rooms[room] = newMembers
	cache.loaded[room] = true
	return changes, nil
}

// Remove 删除一个已缓存的群成员关系，重复删除返回无变化
func (cache *MemberCache) Remove(room, username string) (*chatroomtype.MemberUpdated, error) {
	if room == "" || username == "" {
		return nil, fmt.Errorf("%w: room 与 username 均不能为空", ErrInvalidKey)
	}

	cache.mu.Lock()
	defer cache.mu.Unlock()

	member, exists := cache.rooms[room][username]
	if !exists {
		return nil, nil
	}
	delete(cache.rooms[room], username)
	return &chatroomtype.MemberUpdated{Chatroom: room, Before: member}, nil
}

// RemoveRoom 删除一个群的全部成员和名单加载状态
func (cache *MemberCache) RemoveRoom(room string) ([]*chatroomtype.MemberUpdated, error) {
	if room == "" {
		return nil, fmt.Errorf("%w: room 不能为空", ErrInvalidKey)
	}

	cache.mu.Lock()
	defer cache.mu.Unlock()

	members := cache.rooms[room]
	changes := make([]*chatroomtype.MemberUpdated, 0, len(members))
	for _, username := range sortedMemberUsernames(members) {
		changes = append(changes, &chatroomtype.MemberUpdated{Chatroom: room, Before: members[username]})
	}
	delete(cache.rooms, room)
	delete(cache.loaded, room)
	return changes, nil
}

// SetAccount 首次绑定缓存账号，拒绝在运行中切换到其他账号
func (cache *MemberCache) SetAccount(username string) error {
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

// Loaded 返回指定群完整名单是否已完成必要补全
func (cache *MemberCache) Loaded(room string) bool {
	cache.mu.RLock()
	defer cache.mu.RUnlock()
	return cache.loaded[room]
}

// SetLoaded 设置指定群名单的加载状态
func (cache *MemberCache) SetLoaded(room string, loaded bool) error {
	if room == "" {
		return fmt.Errorf("%w: room 不能为空", ErrInvalidKey)
	}

	cache.mu.Lock()
	defer cache.mu.Unlock()
	if cache.rooms[room] == nil {
		cache.rooms[room] = make(map[string]*chatroomtype.Member)
	}
	cache.loaded[room] = loaded
	return nil
}

// SetDisplayName 在锁内只修改指定群成员的显示名称
func (cache *MemberCache) SetDisplayName(room, username, name string) (*chatroomtype.MemberUpdated, error) {
	if room == "" || username == "" {
		return nil, fmt.Errorf("%w: room 与 username 均不能为空", ErrInvalidKey)
	}

	cache.mu.Lock()
	defer cache.mu.Unlock()

	current, exists := cache.rooms[room][username]
	if !exists {
		return nil, fmt.Errorf("%w: (%q, %q)", ErrNotFound, room, username)
	}
	before := current
	after := cloneMember(current)
	after.DisplayName = name
	if proto.Equal(before, after) {
		return nil, nil
	}
	cache.rooms[room][username] = after
	return &chatroomtype.MemberUpdated{
		Chatroom:      room,
		Before:        before,
		After:         cloneMember(after),
		ChangedFields: &fieldmaskpb.FieldMask{Paths: changedPaths(before, after)},
	}, nil
}

// cloneMember 深复制成员及其所有 protobuf 嵌套字段
func cloneMember(member *chatroomtype.Member) *chatroomtype.Member {
	if member == nil {
		return nil
	}
	return proto.Clone(member).(*chatroomtype.Member)
}

// sortedMemberUsernames 返回成员 map 中排序后的 username
func sortedMemberUsernames(members map[string]*chatroomtype.Member) []string {
	usernames := make([]string, 0, len(members))
	for username := range members {
		usernames = append(usernames, username)
	}
	sort.Strings(usernames)
	return usernames
}
