package cache

import (
	"context"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"sync"
	"sync/atomic"
	"testing"

	"github.com/golemwx/frame/internal/coreport"
	chatroomtype "github.com/golemwx/sdk/types/chatroom"
	contacttype "github.com/golemwx/sdk/types/contact"
	"google.golang.org/protobuf/proto"
	"google.golang.org/protobuf/reflect/protodesc"
	"google.golang.org/protobuf/reflect/protoreflect"
	"google.golang.org/protobuf/types/descriptorpb"
	"google.golang.org/protobuf/types/dynamicpb"
)

type delayedLoadContext struct {
	context.Context
	checks      atomic.Int32  // 已检查取消状态的次数
	paused      chan struct{} // 文件读取后的取消检查已暂停
	continueErr chan struct{} // 允许文件读取后的检查继续
}

type contactCacheCoreStub struct {
	result    coreport.ContactQueryResult
	err       error
	calls     int
	usernames []string
}

func (core *contactCacheCoreStub) List(context.Context) ([]string, error) {
	return nil, nil
}

func (core *contactCacheCoreStub) Detail(_ context.Context, usernames []string) (coreport.ContactQueryResult, error) {
	core.calls++
	core.usernames = append([]string(nil), usernames...)
	return core.result, core.err
}

func (core *contactCacheCoreStub) Search(context.Context, coreport.SearchContactParams) (coreport.SearchContactResult, error) {
	return coreport.SearchContactResult{}, nil
}

func (core *contactCacheCoreStub) SendRequest(context.Context, coreport.FriendRequest) (coreport.ContactOperationResult, error) {
	return coreport.ContactOperationResult{}, nil
}

func (core *contactCacheCoreStub) PassVerify(context.Context, coreport.FriendVerification) (coreport.ContactOperationResult, error) {
	return coreport.ContactOperationResult{}, nil
}

func (core *contactCacheCoreStub) SetRemark(context.Context, string, string) (coreport.OperationResult, error) {
	return coreport.OperationResult{}, nil
}

func (core *contactCacheCoreStub) Blacklist(context.Context, string, bool) (coreport.OperationResult, error) {
	return coreport.OperationResult{}, nil
}

func (core *contactCacheCoreStub) Delete(context.Context, string) (coreport.OperationResult, error) {
	return coreport.OperationResult{}, nil
}

// Err 在文件读取后的取消检查处暂停加载
func (ctx *delayedLoadContext) Err() error {
	if ctx.checks.Add(1) == 2 {
		close(ctx.paused)
		<-ctx.continueErr
	}
	return ctx.Context.Err()
}

// TestContactCacheApplyAndCopies 验证联系人差异、字段路径和深复制边界
func TestContactCacheApplyAndCopies(t *testing.T) {
	t.Parallel()

	cache := NewContactCache()
	input := &contacttype.Contact{
		Username: "alice",
		Nickname: "Alice",
		Avatar:   &contacttype.Avatar{Small: "small-v1", Data: []byte{1, 2}},
		Data: &contacttype.Contact_Chatroom{Chatroom: &contacttype.Chatroom{
			Owner:        "owner-v1",
			Announcement: "notice-v1",
		}},
	}
	change, err := cache.Apply(input)
	if err != nil {
		t.Fatal(err)
	}
	if change == nil || change.Before != nil || change.After.GetUsername() != "alice" {
		t.Fatalf("首次应用的变更不正确: %+v", change)
	}

	input.Avatar.Data[0] = 9
	input.GetChatroom().Owner = "mutated-input"
	change.After.Avatar.Data[1] = 8
	change.After.GetChatroom().Announcement = "mutated-change"
	stored, err := cache.Get("alice")
	if err != nil {
		t.Fatal(err)
	}
	if !slices.Equal(stored.GetAvatar().GetData(), []byte{1, 2}) || stored.GetChatroom().GetOwner() != "owner-v1" {
		t.Fatalf("输入或返回副本修改了缓存: %v", stored)
	}

	unchanged, err := cache.Apply(stored)
	if err != nil || unchanged != nil {
		t.Fatalf("相同资料应返回无变化: change=%+v err=%v", unchanged, err)
	}

	updated := proto.Clone(stored).(*contacttype.Contact)
	updated.Avatar.Small = "small-v2"
	updated.GetChatroom().Owner = "owner-v2"
	change, err = cache.Apply(updated)
	if err != nil {
		t.Fatal(err)
	}
	wantPaths := []string{"avatar.small", "chatroom.owner"}
	if !slices.Equal(change.GetChangedFields().GetPaths(), wantPaths) {
		t.Fatalf("字段路径为 %v，预期 %v", change.GetChangedFields().GetPaths(), wantPaths)
	}
	change.Before.GetChatroom().Owner = "mutated-before"
	change.After.GetChatroom().Owner = "mutated-after"
	stored, err = cache.Get("alice")
	if err != nil {
		t.Fatal(err)
	}
	if stored.GetChatroom().GetOwner() != "owner-v2" {
		t.Fatalf("变更副本修改了缓存: %v", stored.GetChatroom())
	}
}

// TestContactCacheListResolveAndRemove 验证排序、选择器和删除语义
func TestContactCacheListResolveAndRemove(t *testing.T) {
	t.Parallel()

	cache := NewContactCache()
	for _, contact := range []*contacttype.Contact{
		{Username: "bob", Nickname: "Same", Remark: "Work"},
		{Username: "alice", Nickname: "Same", Remark: "Home"},
	} {
		if _, err := cache.Apply(contact); err != nil {
			t.Fatal(err)
		}
	}
	list := cache.List()
	if got := []string{list[0].GetUsername(), list[1].GetUsername()}; !slices.Equal(got, []string{"alice", "bob"}) {
		t.Fatalf("联系人未按 username 排序: %v", got)
	}
	if _, err := cache.Resolve(t.Context(), "nickname::Same"); !errors.Is(err, ErrAmbiguous) {
		t.Fatalf("重复昵称未返回歧义: %v", err)
	}
	resolved, err := cache.Resolve(t.Context(), "remark::Home")
	if err != nil || resolved.GetUsername() != "alice" {
		t.Fatalf("唯一备注选择失败: contact=%v err=%v", resolved, err)
	}
	if _, err := cache.Resolve(t.Context(), "alias::alice"); !errors.Is(err, ErrInvalidKey) {
		t.Fatalf("未知选择器字段未拒绝: %v", err)
	}
	if _, err := cache.Resolve(t.Context(), "remark::  "); !errors.Is(err, ErrInvalidKey) {
		t.Fatalf("空白选择器值未拒绝: %v", err)
	}
	if _, err := cache.Resolve(t.Context(), "missing"); !errors.Is(err, ErrNotFound) {
		t.Fatalf("不存在的 username 未返回缓存缺席: %v", err)
	}

	change, err := cache.Remove("alice")
	if err != nil || change == nil || change.Before.GetUsername() != "alice" || change.After != nil {
		t.Fatalf("联系人删除结果不正确: change=%+v err=%v", change, err)
	}
	if change, err := cache.Remove("alice"); err != nil || change != nil {
		t.Fatalf("重复删除应无变化: change=%+v err=%v", change, err)
	}
}

// TestContactCacheResolveFetchesMissingUsername 验证 username 缺席时查询 Core 并写入缓存
func TestContactCacheResolveFetchesMissingUsername(t *testing.T) {
	t.Parallel()

	core := &contactCacheCoreStub{result: coreport.ContactQueryResult{
		Raw:      &coreport.ContactQueryData{},
		Codes:    []int32{0},
		Contacts: []coreport.ContactData{{Username: "alice", Nickname: new("Alice"), Alias: new("wechat-id")}},
	}}
	contacts := NewContactCacheWithCore(core)

	got, err := contacts.Resolve(t.Context(), "username::alice")
	if err != nil {
		t.Fatal(err)
	}
	if got.GetUsername() != "alice" || got.GetNickname() != "Alice" || got.GetAlias() != "wechat-id" {
		t.Fatalf("Core 联系人资料转换错误: %+v", got)
	}
	if core.calls != 1 || len(core.usernames) != 1 || core.usernames[0] != "alice" {
		t.Fatalf("Core Detail 调用不正确: calls=%d usernames=%v", core.calls, core.usernames)
	}

	got.Nickname = "modified"
	cached, err := contacts.Resolve(t.Context(), "alice")
	if err != nil {
		t.Fatal(err)
	}
	if cached.GetNickname() != "Alice" || core.calls != 1 {
		t.Fatalf("回源结果未缓存或返回值污染缓存: contact=%+v calls=%d", cached, core.calls)
	}
}

// TestContactCacheResolveOnlyFetchesUsernameSelector 验证昵称备注未命中仍只查本地
func TestContactCacheResolveOnlyFetchesUsernameSelector(t *testing.T) {
	t.Parallel()

	core := &contactCacheCoreStub{}
	contacts := NewContactCacheWithCore(core)
	if _, err := contacts.Resolve(t.Context(), "nickname::Alice"); !errors.Is(err, ErrNotFound) {
		t.Fatalf("昵称未命中错误 = %v，期望缓存缺席", err)
	}
	if core.calls != 0 {
		t.Fatalf("昵称未命中调用 Core %d 次，期望 0", core.calls)
	}
}

// TestContactCacheResolveRejectsInvalidCoreResults 验证 Core 失败或结果身份无效时不污染缓存
func TestContactCacheResolveRejectsInvalidCoreResults(t *testing.T) {
	tests := []struct {
		name   string
		result coreport.ContactQueryResult
		err    error
	}{
		{
			name: "缺少逐项状态",
			result: coreport.ContactQueryResult{
				Raw:      &coreport.ContactQueryData{},
				Contacts: []coreport.ContactData{{Username: "alice"}},
			},
		},
		{
			name: "逐项状态失败",
			result: coreport.ContactQueryResult{
				Raw:      &coreport.ContactQueryData{},
				Codes:    []int32{-1},
				Contacts: []coreport.ContactData{{Username: "alice"}},
			},
		},
		{
			name: "返回用户名不匹配",
			result: coreport.ContactQueryResult{
				Raw:      &coreport.ContactQueryData{},
				Codes:    []int32{0},
				Contacts: []coreport.ContactData{{Username: "other"}},
			},
		},
		{name: "Core 查询失败", err: errors.New("Core unavailable")},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			core := &contactCacheCoreStub{result: test.result, err: test.err}
			contacts := NewContactCacheWithCore(core)
			if _, err := contacts.Resolve(t.Context(), "alice"); err == nil {
				t.Fatal("Resolve() unexpectedly succeeded")
			}
			if _, err := contacts.Get("alice"); !errors.Is(err, ErrNotFound) {
				t.Fatalf("失败查询污染缓存: %v", err)
			}
		})
	}
}

// TestContactCacheConcurrentFieldUpdates 验证不同字段更新在同一锁内提交
func TestContactCacheConcurrentFieldUpdates(t *testing.T) {
	t.Parallel()

	cache := NewContactCache()
	if _, err := cache.Apply(&contacttype.Contact{
		Username: "room",
		Data:     &contacttype.Contact_Chatroom{Chatroom: &contacttype.Chatroom{}},
	}); err != nil {
		t.Fatal(err)
	}

	var wait sync.WaitGroup
	wait.Add(2)
	results := make(chan error, 2)
	go func() {
		defer wait.Done()
		_, err := cache.SetRemark("room", "room-remark")
		results <- err
	}()
	go func() {
		defer wait.Done()
		_, err := cache.SetAnnouncement("room", "room-announcement")
		results <- err
	}()
	wait.Wait()
	close(results)
	for err := range results {
		if err != nil {
			t.Fatal(err)
		}
	}
	stored, err := cache.Get("room")
	if err != nil {
		t.Fatal(err)
	}
	if stored.GetRemark() != "room-remark" || stored.GetChatroom().GetAnnouncement() != "room-announcement" {
		t.Fatalf("并发字段更新互相覆盖: %v", stored)
	}
	if _, err := cache.SetAnnouncement("missing", "x"); !errors.Is(err, ErrNotFound) {
		t.Fatalf("缓存缺席错误分类错误: %v", err)
	}
}

// TestCachesConcurrentReadsAndWrites 验证读取与增删、完整名单替换并发时只返回完整快照
func TestCachesConcurrentReadsAndWrites(t *testing.T) {
	contacts := NewContactCache()
	if _, err := contacts.Apply(&contacttype.Contact{Username: "alice", Nickname: "0", Avatar: &contacttype.Avatar{Data: []byte{0, 0, 0, 0}}}); err != nil {
		t.Fatal(err)
	}

	members := NewMemberCache()
	if _, err := members.Replace("room", []*chatroomtype.Member{{Chatroom: "room", Username: "alice", DisplayName: "0", Avatar: &contacttype.Avatar{Data: []byte{0, 0, 0, 0}}}}); err != nil {
		t.Fatal(err)
	}

	var wait sync.WaitGroup
	wait.Add(4)
	go func() {
		defer wait.Done()
		for value := byte(1); value < 100; value++ {
			_, err := contacts.Apply(&contacttype.Contact{
				Username: "alice",
				Nickname: fmt.Sprint(value),
				Avatar:   &contacttype.Avatar{Data: []byte{value, value, value, value}},
			})
			if err != nil {
				t.Errorf("Apply 联系人失败: %v", err)
			}
			if value%2 == 0 {
				if _, err := contacts.Remove("alice"); err != nil {
					t.Errorf("Remove 联系人失败: %v", err)
				}
			}
		}
	}()
	go func() {
		defer wait.Done()
		for range 200 {
			contact, err := contacts.Get("alice")
			if err != nil {
				if !errors.Is(err, ErrNotFound) {
					t.Errorf("Get 联系人返回意外错误: %v", err)
				}
				continue
			}
			if len(contact.GetAvatar().GetData()) != 4 || !slices.Equal(contact.GetAvatar().GetData(), []byte{
				contact.GetAvatar().GetData()[0], contact.GetAvatar().GetData()[0],
				contact.GetAvatar().GetData()[0], contact.GetAvatar().GetData()[0],
			}) {
				t.Errorf("Get 联系人返回不完整嵌套资料: %v", contact)
			}
			for _, listed := range contacts.List() {
				if len(listed.GetAvatar().GetData()) != 4 {
					t.Errorf("List 联系人返回不完整嵌套资料: %v", listed)
				}
			}
			if _, err := contacts.Resolve(t.Context(), "username::alice"); err != nil && !errors.Is(err, ErrNotFound) {
				t.Errorf("Resolve 联系人返回意外错误: %v", err)
			}
		}
	}()
	go func() {
		defer wait.Done()
		for value := byte(1); value < 100; value++ {
			_, err := members.Replace("room", []*chatroomtype.Member{{
				Chatroom:    "room",
				Username:    "alice",
				DisplayName: fmt.Sprint(value),
				Avatar:      &contacttype.Avatar{Data: []byte{value, value, value, value}},
			}})
			if err != nil {
				t.Errorf("Replace 成员失败: %v", err)
			}
		}
	}()
	go func() {
		defer wait.Done()
		for range 200 {
			member, err := members.Get("room", "alice")
			if err != nil {
				t.Errorf("Get 成员失败: %v", err)
				continue
			}
			data := member.GetAvatar().GetData()
			if len(data) != 4 || data[0] != data[1] || data[1] != data[2] || data[2] != data[3] {
				t.Errorf("Get 成员返回不完整嵌套资料: %v", member)
			}
			list, err := members.List("room")
			if err != nil || len(list) != 1 || len(list[0].GetAvatar().GetData()) != 4 {
				t.Errorf("List 成员返回不完整名单: members=%v err=%v", list, err)
			}
		}
	}()
	wait.Wait()
}

// TestChangedPathsMapValues 验证 map 标量值按 map value 类型比较
func TestChangedPathsMapValues(t *testing.T) {
	file, err := protodesc.NewFile(&descriptorpb.FileDescriptorProto{
		Name:    proto.String("cache_map_test.proto"),
		Package: proto.String("cache"),
		Syntax:  proto.String("proto3"),
		MessageType: []*descriptorpb.DescriptorProto{{
			Name: proto.String("Data"),
			NestedType: []*descriptorpb.DescriptorProto{{
				Name:    proto.String("ValuesEntry"),
				Options: &descriptorpb.MessageOptions{MapEntry: proto.Bool(true)},
				Field: []*descriptorpb.FieldDescriptorProto{
					{Name: proto.String("key"), Number: proto.Int32(1), Label: descriptorpb.FieldDescriptorProto_LABEL_OPTIONAL.Enum(), Type: descriptorpb.FieldDescriptorProto_TYPE_STRING.Enum()},
					{Name: proto.String("value"), Number: proto.Int32(2), Label: descriptorpb.FieldDescriptorProto_LABEL_OPTIONAL.Enum(), Type: descriptorpb.FieldDescriptorProto_TYPE_STRING.Enum()},
				},
			}},
			Field: []*descriptorpb.FieldDescriptorProto{{
				Name:     proto.String("values"),
				Number:   proto.Int32(1),
				Label:    descriptorpb.FieldDescriptorProto_LABEL_REPEATED.Enum(),
				Type:     descriptorpb.FieldDescriptorProto_TYPE_MESSAGE.Enum(),
				TypeName: proto.String(".cache.Data.ValuesEntry"),
			}},
		}},
	}, nil)
	if err != nil {
		t.Fatal(err)
	}

	message := dynamicpb.NewMessage(file.Messages().ByName(protoreflect.Name("Data")))
	field := file.Messages().ByName(protoreflect.Name("Data")).Fields().ByName(protoreflect.Name("values"))
	message.Mutable(field).Map().Set(protoreflect.ValueOfString("one").MapKey(), protoreflect.ValueOfString("first"))
	if got := changedPaths(message, proto.Clone(message)); len(got) != 0 {
		t.Fatalf("相同 map 产生变化路径: %v", got)
	}
	updated := proto.Clone(message)
	updated.ProtoReflect().Mutable(field).Map().Set(protoreflect.ValueOfString("one").MapKey(), protoreflect.ValueOfString("second"))
	if got := changedPaths(message, updated); !slices.Equal(got, []string{"values"}) {
		t.Fatalf("map 值变化路径错误: %v", got)
	}
}

// TestMemberCacheApplyAndReplace 验证成员复合键、名单差异与完整加载状态
func TestMemberCacheApplyAndReplace(t *testing.T) {
	t.Parallel()

	cache := NewMemberCache()
	if _, err := cache.List("room-a"); !errors.Is(err, ErrNotLoaded) {
		t.Fatalf("未加载名单被当成空列表返回: %v", err)
	}
	initial := []*chatroomtype.Member{
		{Chatroom: "room-a", Username: "alice", DisplayName: "Alice"},
		{Chatroom: "room-a", Username: "bob", DisplayName: "Bob"},
	}
	changes, err := cache.Replace("room-a", initial)
	if err != nil || len(changes) != 2 || !cache.Loaded("room-a") {
		t.Fatalf("首次完整替换失败: changes=%+v loaded=%t err=%v", changes, cache.Loaded("room-a"), err)
	}
	if got := []string{changes[0].After.GetUsername(), changes[1].After.GetUsername()}; !slices.Equal(got, []string{"alice", "bob"}) {
		t.Fatalf("首次变化顺序不稳定: %v", got)
	}

	otherRoom := &chatroomtype.Member{Chatroom: "room-b", Username: "alice", DisplayName: "Other Alice"}
	if _, err := cache.Apply(otherRoom); err != nil {
		t.Fatal(err)
	}
	got, err := cache.Get("room-b", "alice")
	if err != nil || got.GetDisplayName() != "Other Alice" {
		t.Fatalf("相同 username 的跨群关系冲突: member=%v err=%v", got, err)
	}

	updated := []*chatroomtype.Member{
		{Chatroom: "room-a", Username: "bob", DisplayName: "Bobby"},
		{Chatroom: "room-a", Username: "carol", DisplayName: "Carol"},
	}
	changes, err = cache.Replace("room-a", updated)
	if err != nil || len(changes) != 3 {
		t.Fatalf("名单差异数量错误: changes=%+v err=%v", changes, err)
	}
	if changes[0].Before.GetUsername() != "alice" || changes[0].After != nil ||
		changes[1].Before.GetUsername() != "bob" || changes[1].After.GetDisplayName() != "Bobby" ||
		changes[2].Before != nil || changes[2].After.GetUsername() != "carol" {
		t.Fatalf("名单差异内容或顺序错误: %+v", changes)
	}
	if !slices.Equal(changes[1].GetChangedFields().GetPaths(), []string{"display_name"}) {
		t.Fatalf("成员变化路径错误: %v", changes[1].GetChangedFields().GetPaths())
	}

	before, err := cache.List("room-a")
	if err != nil || len(before) != 2 || before[0].GetUsername() != "bob" {
		t.Fatalf("完整名单读取错误: members=%v err=%v", before, err)
	}
	if _, err := cache.Replace("room-a", []*chatroomtype.Member{
		{Chatroom: "room-a", Username: "duplicate"},
		{Chatroom: "room-a", Username: "duplicate"},
	}); !errors.Is(err, ErrInvalidData) {
		t.Fatalf("重复名单未拒绝: %v", err)
	}
	if _, err := cache.Replace("room-a", nil); !errors.Is(err, ErrInvalidData) {
		t.Fatalf("nil 名单未与已确认空名单区分: %v", err)
	}
	after, err := cache.List("room-a")
	if err != nil || len(after) != len(before) || after[0].GetUsername() != before[0].GetUsername() {
		t.Fatalf("非法名单污染缓存: members=%v err=%v", after, err)
	}

	if err := cache.SetLoaded("empty-room", true); err != nil {
		t.Fatal(err)
	}
	empty, err := cache.List("empty-room")
	if err != nil || len(empty) != 0 {
		t.Fatalf("已确认空名单无法返回: members=%v err=%v", empty, err)
	}
	removed, err := cache.RemoveRoom("room-a")
	if err != nil || len(removed) != 2 || cache.Loaded("room-a") {
		t.Fatalf("退群清理范围错误: changes=%+v loaded=%t err=%v", removed, cache.Loaded("room-a"), err)
	}
}

// TestMemberCacheFieldMutationAndCopies 验证成员专用字段更新和副本隔离
func TestMemberCacheFieldMutationAndCopies(t *testing.T) {
	t.Parallel()

	cache := NewMemberCache()
	input := &chatroomtype.Member{
		Chatroom: "room",
		Username: "alice",
		Avatar:   &contacttype.Avatar{Small: "avatar-v1", Data: []byte{1}},
	}
	change, err := cache.Apply(input)
	if err != nil || change == nil {
		t.Fatalf("成员首次写入失败: change=%+v err=%v", change, err)
	}
	input.Avatar.Data[0] = 2
	change.After.Avatar.Small = "mutated"
	member, err := cache.Get("room", "alice")
	if err != nil {
		t.Fatal(err)
	}
	if !slices.Equal(member.GetAvatar().GetData(), []byte{1}) || member.GetAvatar().GetSmall() != "avatar-v1" {
		t.Fatalf("输入或结果副本修改了成员缓存: %v", member)
	}
	updated := proto.Clone(member).(*chatroomtype.Member)
	updated.Avatar.Small = "avatar-v2"
	change, err = cache.Apply(updated)
	if err != nil || !slices.Equal(change.GetChangedFields().GetPaths(), []string{"avatar.small"}) {
		t.Fatalf("成员头像嵌套字段路径错误: change=%+v err=%v", change, err)
	}
	change, err = cache.SetDisplayName("room", "alice", "Alice In Room")
	if err != nil || !slices.Equal(change.GetChangedFields().GetPaths(), []string{"display_name"}) {
		t.Fatalf("成员显示名称更新错误: change=%+v err=%v", change, err)
	}
	if _, err := cache.Remove("other-room", "alice"); err != nil {
		t.Fatal(err)
	}
	if _, err := cache.Get("room", "alice"); err != nil {
		t.Fatalf("其他群删除影响当前成员关系: %v", err)
	}
}

// TestCacheRejectsInvalidRecords 验证非法键、记录和成员名单不会污染缓存
func TestCacheRejectsInvalidRecords(t *testing.T) {
	contacts := NewContactCache()
	if _, err := contacts.Apply(nil); !errors.Is(err, ErrInvalidData) {
		t.Fatalf("nil 联系人未被拒绝: %v", err)
	}
	if _, err := contacts.Apply(&contacttype.Contact{}); !errors.Is(err, ErrInvalidKey) {
		t.Fatalf("空联系人 username 未被拒绝: %v", err)
	}
	if _, err := contacts.SetRemark("", "remark"); !errors.Is(err, ErrInvalidKey) {
		t.Fatalf("空联系人修改键未被拒绝: %v", err)
	}

	members := NewMemberCache()
	if _, err := members.Apply(nil); !errors.Is(err, ErrInvalidData) {
		t.Fatalf("nil 成员未被拒绝: %v", err)
	}
	if _, err := members.Apply(&chatroomtype.Member{Chatroom: "room"}); !errors.Is(err, ErrInvalidKey) {
		t.Fatalf("空成员 username 未被拒绝: %v", err)
	}
	if _, err := members.Apply(&chatroomtype.Member{Username: "alice"}); !errors.Is(err, ErrInvalidKey) {
		t.Fatalf("空成员 room 未被拒绝: %v", err)
	}
	if _, err := members.Replace("room", []*chatroomtype.Member{{Chatroom: "room", Username: "alice"}}); err != nil {
		t.Fatal(err)
	}
	for _, invalid := range [][]*chatroomtype.Member{
		{{Chatroom: "other-room", Username: "bob"}},
		{{Chatroom: "room", Username: "bob"}, {Chatroom: "room", Username: "bob"}},
	} {
		if _, err := members.Replace("room", invalid); !errors.Is(err, ErrInvalidData) {
			t.Fatalf("无效成员名单未被拒绝: %v", err)
		}
	}
	if _, err := members.Get("room", "alice"); err != nil {
		t.Fatalf("无效名单污染了已缓存成员: %v", err)
	}
	if _, err := members.Remove("room", "alice"); err != nil {
		t.Fatal(err)
	}
	if change, err := members.Remove("room", "alice"); err != nil || change != nil {
		t.Fatalf("重复移除成员应无变化: change=%+v err=%v", change, err)
	}
}

// TestContactCachePersistence 验证联系人文件格式、排序、账号校验与文件替换
func TestContactCachePersistence(t *testing.T) {
	t.Parallel()

	path := filepath.Join(t.TempDir(), "data", "contacts.json")
	original := NewContactCache()
	if err := original.SetAccount("self"); err != nil {
		t.Fatal(err)
	}
	if _, err := original.Apply(&contacttype.Contact{Username: "z-user", Nickname: "Zed"}); err != nil {
		t.Fatal(err)
	}
	if _, err := original.Apply(&contacttype.Contact{Username: "a-room", Data: &contacttype.Contact_Chatroom{Chatroom: &contacttype.Chatroom{Owner: "self"}}}); err != nil {
		t.Fatal(err)
	}
	original.SetLoaded(true)
	if err := original.Save(context.Background(), path); err != nil {
		t.Fatal(err)
	}
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(data), `"chatroom": {`) || !strings.Contains(string(data), `"owner": "self"`) || strings.Index(string(data), `"username": "a-room"`) > strings.Index(string(data), `"username": "z-user"`) {
		t.Fatalf("联系人 JSON schema 或排序不正确: %s", data)
	}

	loaded := NewContactCache()
	if err := loaded.SetAccount("self"); err != nil {
		t.Fatal(err)
	}
	if err := loaded.Load(context.Background(), path); err != nil {
		t.Fatal(err)
	}
	if !loaded.Loaded() || !proto.Equal(loaded.List()[0], original.List()[0]) || len(loaded.List()) != 2 {
		t.Fatalf("联系人文件往返结果错误: %v", loaded.List())
	}
	if err := loaded.Save(context.Background(), path); err != nil {
		t.Fatal(err)
	}
	second, err := os.ReadFile(path)
	if err != nil || string(second) != string(data) {
		t.Fatalf("相同快照没有生成稳定文件: err=%v", err)
	}

	wrongAccount := NewContactCache()
	if err := wrongAccount.SetAccount("another-self"); err != nil {
		t.Fatal(err)
	}
	if _, err := wrongAccount.Apply(&contacttype.Contact{Username: "preserve"}); err != nil {
		t.Fatal(err)
	}
	if err := wrongAccount.Load(context.Background(), path); !errors.Is(err, ErrAccountMismatch) {
		t.Fatalf("账号不匹配未被拒绝: %v", err)
	}
	if _, err := wrongAccount.Get("preserve"); err != nil {
		t.Fatalf("失败加载污染了原缓存: %v", err)
	}
}

// TestMemberCachePersistence 验证成员文件字段名、群排序和完整名单状态
func TestMemberCachePersistence(t *testing.T) {
	t.Parallel()

	path := filepath.Join(t.TempDir(), "members.json")
	original := NewMemberCache()
	if err := original.SetAccount("self"); err != nil {
		t.Fatal(err)
	}
	if _, err := original.Apply(&chatroomtype.Member{Chatroom: "room-z", Username: "alice", DisplayName: "Alice"}); err != nil {
		t.Fatal(err)
	}
	if _, err := original.Replace("room-a", []*chatroomtype.Member{{Chatroom: "room-a", Username: "bob"}}); err != nil {
		t.Fatal(err)
	}
	if err := original.SetLoaded("room-z", false); err != nil {
		t.Fatal(err)
	}
	if err := original.Save(context.Background(), path); err != nil {
		t.Fatal(err)
	}
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(data), `"display_name": "Alice"`) || strings.Index(string(data), `"username": "room-a"`) > strings.Index(string(data), `"username": "room-z"`) {
		t.Fatalf("成员 JSON schema 或群排序错误: %s", data)
	}

	loaded := NewMemberCache()
	if err := loaded.SetAccount("self"); err != nil {
		t.Fatal(err)
	}
	if err := loaded.Load(context.Background(), path); err != nil {
		t.Fatal(err)
	}
	if !loaded.Loaded("room-a") || loaded.Loaded("room-z") {
		t.Fatalf("群名单状态往返错误: room-a=%t room-z=%t", loaded.Loaded("room-a"), loaded.Loaded("room-z"))
	}
	if _, err := loaded.List("room-z"); !errors.Is(err, ErrNotLoaded) {
		t.Fatalf("未完成补全的名单泄露为成功结果: %v", err)
	}
	member, err := loaded.Get("room-z", "alice")
	if err != nil || member.GetDisplayName() != "Alice" {
		t.Fatalf("成员资料往返错误: member=%v err=%v", member, err)
	}
	if err := loaded.Save(context.Background(), path); err != nil {
		t.Fatal(err)
	}
	second, err := os.ReadFile(path)
	if err != nil || string(second) != string(data) {
		t.Fatalf("相同成员快照没有生成稳定文件: err=%v", err)
	}
}

// TestMemberCacheLoadRejectsInvalidFiles 验证成员文件账号和资料错误不会污染缓存
func TestMemberCacheLoadRejectsInvalidFiles(t *testing.T) {
	cache := NewMemberCache()
	if err := cache.SetAccount("self"); err != nil {
		t.Fatal(err)
	}
	if _, err := cache.Apply(&chatroomtype.Member{Chatroom: "existing-room", Username: "existing"}); err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(t.TempDir(), "members.json")
	for _, test := range []struct {
		name string // 用例名称
		data string // 输入文件内容
		want error  // 预期错误类别
	}{
		{
			name: "账号不匹配",
			data: `{"format":1,"account":"other","rooms":[]}`,
			want: ErrAccountMismatch,
		},
		{
			name: "成员身份与群不匹配",
			data: `{"format":1,"account":"self","rooms":[{"username":"room","loaded":true,"members":[{"chatroom":"other","username":"alice"}]}]}`,
			want: ErrFileFormat,
		},
	} {
		t.Run(test.name, func(t *testing.T) {
			if err := os.WriteFile(path, []byte(test.data), 0o600); err != nil {
				t.Fatal(err)
			}
			if err := cache.Load(context.Background(), path); !errors.Is(err, test.want) {
				t.Fatalf("加载错误类别不符: want=%v got=%v", test.want, err)
			}
			if _, err := cache.Get("existing-room", "existing"); err != nil {
				t.Fatalf("失败加载污染了已有成员缓存: %v", err)
			}
		})
	}
}

// TestCacheLoadRejectsMalformedFiles 验证未知字段、尾随 JSON 与缺失文件错误
func TestCacheLoadRejectsMalformedFiles(t *testing.T) {
	t.Parallel()

	cache := NewContactCache()
	if err := cache.SetAccount("self"); err != nil {
		t.Fatal(err)
	}
	if _, err := cache.Apply(&contacttype.Contact{Username: "existing"}); err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(t.TempDir(), "contacts.json")
	for _, test := range []struct {
		name string // 用例名称
		data string // 输入文件内容
	}{
		{name: "外壳未知字段", data: `{"format":1,"account":"self","loaded":true,"contacts":[],"extra":1}`},
		{name: "尾随值", data: `{"format":1,"account":"self","loaded":true,"contacts":[]} {}`},
		{name: "资料未知字段", data: `{"format":1,"account":"self","loaded":true,"contacts":[{"username":"x","unknown":1}]}`},
	} {
		t.Run(test.name, func(t *testing.T) {
			if err := os.WriteFile(path, []byte(test.data), 0o600); err != nil {
				t.Fatal(err)
			}
			if err := cache.Load(context.Background(), path); !errors.Is(err, ErrFileFormat) {
				t.Fatalf("格式错误未拒绝: %v", err)
			}
			if _, err := cache.Get("existing"); err != nil {
				t.Fatalf("失败加载污染已有资料: %v", err)
			}
		})
	}
	if err := cache.Load(context.Background(), filepath.Join(t.TempDir(), "missing.json")); !errors.Is(err, os.ErrNotExist) {
		t.Fatalf("缺失文件未保留 fs.ErrNotExist: %v", err)
	}
	if err := cache.Load(context.Background(), ""); !errors.Is(err, ErrInvalidKey) {
		t.Fatalf("空路径未被拒绝: %v", err)
	}
}

// TestCacheSaveCancellationPreservesFile 验证取消保存不会替换已有文件
func TestCacheSaveCancellationPreservesFile(t *testing.T) {
	t.Parallel()

	cache := NewContactCache()
	if err := cache.SetAccount("self"); err != nil {
		t.Fatal(err)
	}
	if _, err := cache.Apply(&contacttype.Contact{Username: "alice"}); err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(t.TempDir(), "contacts.json")
	if err := cache.Save(context.Background(), path); err != nil {
		t.Fatal(err)
	}
	original, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := cache.Apply(&contacttype.Contact{Username: "bob"}); err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	if err := cache.Save(ctx, path); !errors.Is(err, context.Canceled) {
		t.Fatalf("取消保存未返回 context.Canceled: %v", err)
	}
	current, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if string(current) != string(original) {
		t.Fatal("取消保存覆盖了已有缓存文件")
	}
}

// TestContactCacheLoadCancellationBeforeInstall 验证等待安装期间取消不会覆盖现有缓存
func TestContactCacheLoadCancellationBeforeInstall(t *testing.T) {
	path := filepath.Join(t.TempDir(), "contacts.json")
	if err := os.WriteFile(path, []byte(`{"format":1,"account":"self","loaded":true,"contacts":[]}`), 0o600); err != nil {
		t.Fatal(err)
	}
	cache := NewContactCache()
	if err := cache.SetAccount("self"); err != nil {
		t.Fatal(err)
	}
	if _, err := cache.Apply(&contacttype.Contact{Username: "existing"}); err != nil {
		t.Fatal(err)
	}

	parent, cancel := context.WithCancel(context.Background())
	defer cancel()
	ctx := &delayedLoadContext{
		Context:     parent,
		paused:      make(chan struct{}),
		continueErr: make(chan struct{}),
	}
	result := make(chan error, 1)
	go func() {
		result <- cache.Load(ctx, path)
	}()
	<-ctx.paused
	cache.mu.Lock()
	close(ctx.continueErr)
	cancel()
	cache.mu.Unlock()
	if err := <-result; !errors.Is(err, context.Canceled) {
		t.Fatalf("安装前取消未返回 context.Canceled: %v", err)
	}
	if _, err := cache.Get("existing"); err != nil {
		t.Fatalf("取消加载覆盖了原联系人缓存: %v", err)
	}
	if cache.Loaded() {
		t.Fatal("取消加载安装了文件中的 loaded 状态")
	}
}
