package commands

import (
	"context"
	"errors"
	"path/filepath"
	"strings"
	"testing"

	"github.com/golemwx/frame/internal/cache"
	"github.com/golemwx/frame/internal/host"
	"github.com/golemwx/frame/internal/plugins"
	sdkframe "github.com/golemwx/sdk/frame"
	chatroomtype "github.com/golemwx/sdk/types/chatroom"
	commandtype "github.com/golemwx/sdk/types/command"
	contacttype "github.com/golemwx/sdk/types/contact"
	eventtype "github.com/golemwx/sdk/types/event"
	messagetype "github.com/golemwx/sdk/types/message"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

// testOwner 提供测试中已绑定的管理员身份
type testOwner struct {
	username string // 已绑定的管理员 username
}

// Username 返回测试管理员 username
func (owner *testOwner) Username() string { return owner.username }

// testContacts 记录联系人服务调用并提供可控返回值
type testContacts struct {
	owner       *contacttype.Contact                                      // 测试管理员资料
	bySelector  map[string]*contacttype.Contact                           // selector 到联系人的测试映射
	refreshes   []string                                                  // 已调用的刷新目标
	refreshCall func(context.Context, string) (host.RefreshResult, error) // 可选的刷新替身
}

// GetOwner 返回测试管理员资料
func (contacts *testContacts) GetOwner(context.Context) (*contacttype.Contact, error) {
	if contacts.owner == nil {
		return nil, errors.New("owner unavailable")
	}
	return contacts.owner, nil
}

// Get 按测试映射解析联系人
func (contacts *testContacts) Get(_ context.Context, selector string) (*contacttype.Contact, error) {
	contact := contacts.bySelector[selector]
	if contact == nil {
		return nil, status.Error(codes.NotFound, "联系人不存在")
	}
	return contact, nil
}

// Refresh 记录联系人刷新目标
func (contacts *testContacts) Refresh(ctx context.Context, selector string) (host.RefreshResult, error) {
	contacts.refreshes = append(contacts.refreshes, selector)
	if contacts.refreshCall != nil {
		return contacts.refreshCall(ctx, selector)
	}
	return host.RefreshResult{Queried: 1}, nil
}

// testChatrooms 记录群资料和成员刷新调用
type testChatrooms struct {
	refreshed []string // 已请求刷新的群资料
	members   []string // 已请求刷新的成员名单
	infoErr   error    // 群资料刷新错误
	memberErr error    // 成员名单刷新错误
}

// Refresh 记录群资料刷新目标
func (rooms *testChatrooms) Refresh(_ context.Context, key string) (host.RefreshResult, error) {
	rooms.refreshed = append(rooms.refreshed, key)
	return host.RefreshResult{Queried: 1}, rooms.infoErr
}

// RefreshMembers 记录群成员刷新目标
func (rooms *testChatrooms) RefreshMembers(_ context.Context, key string) (host.RefreshResult, error) {
	rooms.members = append(rooms.members, key)
	return host.RefreshResult{Queried: 1}, rooms.memberErr
}

// testReplies 收集路由发出的各种回复
type testReplies struct {
	notices []string              // 命令用法提示
	texts   []string              // 普通文本回复
	records []*messagetype.Record // 聊天记录回复
}

// Text 收集普通文本回复
func (replies *testReplies) Text(_ context.Context, _ *messagetype.Message, text string) error {
	replies.texts = append(replies.texts, text)
	return nil
}

// CommandNotice 收集命令用法回复
func (replies *testReplies) CommandNotice(_ context.Context, _ *messagetype.Message, text string) error {
	replies.notices = append(replies.notices, text)
	return nil
}

// Record 收集聊天记录回复
func (replies *testReplies) Record(_ context.Context, _ *messagetype.Message, record *messagetype.Record) error {
	replies.records = append(replies.records, record)
	return nil
}

// TestNewRegistersBuiltinCommands 验证两个内建插件进入唯一管理器命令索引
func TestNewRegistersBuiltinCommands(t *testing.T) {
	router, manager, _, _, _ := newTestRouter(t)
	if router == nil {
		t.Fatal("Router 未创建")
	}
	wantChildren := map[string]map[string]bool{
		"cm": {"contact": true, "chatroom": true},
		"pm": {"list": true, "info": true, "load": true, "unload": true, "enable": true, "disable": true, "reload": true},
	}
	for _, id := range []string{"cm", "pm"} {
		info, err := manager.Info(id)
		if err != nil || info.Kind != plugins.KindBuiltin || info.File != "" || info.State != plugins.StateEnabled {
			t.Fatalf("Info(%q) = %#v, %v", id, info, err)
		}
		roots := info.Commands.GetRoots()
		if info.Metadata.GetID() != id || info.Metadata.GetName() == "" || len(roots) != 1 ||
			roots[0].GetName() != id || roots[0].GetScope() != commandtype.ScopeOwner ||
			len(roots[0].GetChildren()) != len(wantChildren[id]) {
			t.Fatalf("内建插件 %s 的 SDK 元数据或命令声明未进入 Manager: %#v", id, info)
		}
		for _, child := range roots[0].GetChildren() {
			if !wantChildren[id][child.GetName()] || child.GetScope() != commandtype.ScopeOwner {
				t.Fatalf("内建插件 %s 注册了未声明或非管理员命令: %#v", id, child)
			}
			delete(wantChildren[id], child.GetName())
		}
		if len(wantChildren[id]) != 0 {
			t.Fatalf("内建插件 %s 缺少命令: %v", id, wantChildren[id])
		}
		route, ok := manager.LookupCommand(id)
		if !ok || route.ID != id || route.Kind != plugins.KindBuiltin {
			t.Fatalf("LookupCommand(%q) = %#v, %t", id, route, ok)
		}
	}
	if _, err := manager.Load(t.Context(), "pm"); status.Code(err) != codes.FailedPrecondition {
		t.Fatalf("内建插件 Load 应被拒绝: %v", err)
	}
}

// TestHandleCommandRecognitionAndHelp 验证入站判别、保留入口与帮助不触发列表
func TestHandleCommandRecognitionAndHelp(t *testing.T) {
	router, _, contacts, _, replies := newTestRouter(t)
	for _, event := range []*eventtype.Event{
		{},
		messageEvent("/pm", messagetype.DirectionOutbound, &contacttype.Contact{Username: "owner"}),
		{Data: &eventtype.Event_Message{Message: &messagetype.Message{
			Direction: messagetype.DirectionInbound,
			Data:      &messagetype.Message_Image{Image: &messagetype.Image{}},
		}}},
		messageEvent(" /pm", messagetype.DirectionInbound, &contacttype.Contact{Username: "owner"}),
	} {
		handled, err := router.Handle(t.Context(), event)
		if err != nil || handled {
			t.Fatalf("普通事件分流 = %t, %v", handled, err)
		}
	}
	if len(contacts.refreshes) != 0 || len(replies.notices) != 0 || len(replies.texts) != 0 {
		t.Fatal("普通事件触发了命令或回复")
	}

	for _, raw := range []string{"/pm", "/pm --help", "/golem", "/"} {
		handled, err := router.Handle(t.Context(), messageEvent(raw, messagetype.DirectionInbound, &contacttype.Contact{Username: "owner"}))
		if err != nil || !handled {
			t.Fatalf("Handle(%q) = %t, %v", raw, handled, err)
		}
	}
	for _, raw := range []string{"//pm", "/pmx", "/PM", "/pm reload-config"} {
		if handled, err := router.Handle(t.Context(), messageEvent(raw, messagetype.DirectionInbound, &contacttype.Contact{Username: "owner"})); err != nil || !handled {
			t.Fatalf("Handle(%q) 未接管命令: %t, %v", raw, handled, err)
		}
	}
	if len(replies.notices) != 6 || len(replies.texts) != 2 {
		t.Fatalf("帮助与保留回复数量错误: notices=%v texts=%v", replies.notices, replies.texts)
	}
	if replies.notices[0] == "" || replies.notices[1] == "" || len(contacts.refreshes) != 0 {
		t.Fatal("pm 帮助为空或错误触发刷新")
	}
}

// TestOwnerUsesActualGroupMember 验证群聊管理员身份来自实际发言成员
func TestOwnerUsesActualGroupMember(t *testing.T) {
	router, _, _, _, _ := newTestRouter(t)
	group := &contacttype.Contact{Username: "room@chatroom", Type: contacttype.TypeChatroom}
	message := &messagetype.Message{Direction: messagetype.DirectionInbound, Sender: group}
	if router.isOwner(t.Context(), message) {
		t.Fatal("群联系人不能替代实际发言成员")
	}
	message.Member = &chatroomtype.Member{Username: "stranger"}
	if router.isOwner(t.Context(), message) {
		t.Fatal("非管理员群成员不应通过 Owner 核验")
	}
	message.Member = &chatroomtype.Member{Username: "owner"}
	if !router.isOwner(t.Context(), message) {
		t.Fatal("实际管理员群成员应通过 Owner 核验")
	}
}

// TestPMListRequiresOwnerAndUsesRecord 验证 Owner 门禁和唯一列表记录分支
func TestPMListRequiresOwnerAndUsesRecord(t *testing.T) {
	router, _, _, _, replies := newTestRouter(t)
	if _, err := router.Handle(t.Context(), messageEvent("/pm list", messagetype.DirectionInbound, &contacttype.Contact{Username: "stranger"})); err != nil {
		t.Fatal(err)
	}
	if len(replies.texts) != 1 || replies.texts[0] != "仅管理员可以执行此命令" || len(replies.records) != 0 {
		t.Fatalf("未授权命令产生意外副作用: %#v", replies)
	}
	if _, err := router.Handle(t.Context(), messageEvent("/pm list", messagetype.DirectionInbound, &contacttype.Contact{Username: "owner"})); err != nil {
		t.Fatal(err)
	}
	if len(replies.records) != 1 || len(replies.records[0].GetItems()) != 2 || len(replies.notices) != 0 {
		t.Fatalf("插件列表记录无效: %#v", replies.records)
	}
	if _, err := router.Handle(t.Context(), messageEvent("/pm info cm", messagetype.DirectionInbound, &contacttype.Contact{Username: "owner"})); err != nil {
		t.Fatal(err)
	}
	if len(replies.texts) != 2 || !strings.Contains(replies.texts[1], "cm（缓存刷新）") {
		t.Fatalf("pm info 没有调用声明的 Run 命令或未绑定参数: %v", replies.texts)
	}
}

// TestPMLifecycleRejectsBuiltinTargets 验证聊天管理命令不能操作内建插件
func TestPMLifecycleRejectsBuiltinTargets(t *testing.T) {
	router, manager, _, _, replies := newTestRouter(t)
	for _, operation := range []string{"load", "unload", "enable", "disable", "reload"} {
		for _, id := range []string{"pm", "cm"} {
			raw := "/pm " + operation + " " + id
			if _, err := router.Handle(t.Context(), messageEvent(raw, messagetype.DirectionInbound, &contacttype.Contact{Username: "owner"})); err != nil {
				t.Fatalf("Handle(%q): %v", raw, err)
			}
		}
	}
	if len(replies.texts) != 10 {
		t.Fatalf("内建生命周期操作回复数 = %d, want 10", len(replies.texts))
	}
	for _, text := range replies.texts {
		if text != "内建插件不支持此操作" {
			t.Fatalf("内建生命周期拒绝消息错误: %q", text)
		}
	}
	if _, err := manager.Info("pm"); err != nil {
		t.Fatalf("/pm 操作影响了内建插件记录: %v", err)
	}
}

// TestCMRefreshScope 验证联系人 selector 和群两阶段固定目标
func TestCMRefreshScope(t *testing.T) {
	router, _, contacts, rooms, replies := newTestRouter(t)
	contacts.bySelector["nickname::测试 群"] = &contacttype.Contact{Username: "room@chatroom", Type: contacttype.TypeChatroom}
	for _, raw := range []string{
		"/cm contact",
		"/cm contact alice",
		`/cm chatroom "nickname::测试 群"`,
	} {
		if _, err := router.Handle(t.Context(), messageEvent(raw, messagetype.DirectionInbound, &contacttype.Contact{Username: "owner"})); err != nil {
			t.Fatalf("Handle(%q): %v", raw, err)
		}
	}
	if len(contacts.refreshes) != 2 || contacts.refreshes[0] != "" || contacts.refreshes[1] != "alice" {
		t.Fatalf("联系人刷新目标错误: %v", contacts.refreshes)
	}
	if len(rooms.refreshed) != 1 || len(rooms.members) != 1 || rooms.refreshed[0] != "room@chatroom" || rooms.members[0] != "room@chatroom" {
		t.Fatalf("群刷新未使用固定目标: %#v %#v", rooms.refreshed, rooms.members)
	}
	if len(replies.texts) != 3 {
		t.Fatalf("刷新结果回复数量错误: %v", replies.texts)
	}
}

// TestCMStopsAfterRoomRefreshFailure 验证群资料失败时不会查询成员
func TestCMStopsAfterRoomRefreshFailure(t *testing.T) {
	router, _, contacts, rooms, replies := newTestRouter(t)
	contacts.bySelector["room"] = &contacttype.Contact{Username: "room@chatroom", Type: contacttype.TypeChatroom}
	rooms.infoErr = status.Error(codes.Unavailable, "sensitive core response")
	if _, err := router.Handle(t.Context(), messageEvent("/cm chatroom room", messagetype.DirectionInbound, &contacttype.Contact{Username: "owner"})); err != nil {
		t.Fatal(err)
	}
	if len(rooms.members) != 0 || len(replies.texts) != 1 || replies.texts[0] != "群资料刷新失败，未刷新成员" {
		t.Fatalf("群资料失败仍刷新成员或泄漏错误: %#v", replies)
	}
}

// TestCMCurrentGroupSelection 验证群内可省略目标且私聊不能刷新空目标
func TestCMCurrentGroupSelection(t *testing.T) {
	router, _, _, rooms, replies := newTestRouter(t)
	group := &contacttype.Contact{Username: "current@chatroom", Type: contacttype.TypeChatroom}
	message := messageEvent("/cm chatroom", messagetype.DirectionInbound, group)
	message.GetMessage().Member = &chatroomtype.Member{Username: "owner"}
	if _, err := router.Handle(t.Context(), message); err != nil {
		t.Fatal(err)
	}
	if len(rooms.refreshed) != 1 || len(rooms.members) != 1 || rooms.refreshed[0] != "current@chatroom" || rooms.members[0] != "current@chatroom" {
		t.Fatalf("群内刷新目标错误: %#v %#v", rooms.refreshed, rooms.members)
	}
	private := messageEvent("/cm chatroom", messagetype.DirectionInbound, &contacttype.Contact{Username: "owner"})
	if _, err := router.Handle(t.Context(), private); err != nil {
		t.Fatal(err)
	}
	if len(rooms.refreshed) != 1 || len(rooms.members) != 1 || len(replies.texts) != 2 || replies.texts[1] != "请指定群选择器" {
		t.Fatalf("私聊未指定群时不应查询空目标: %#v", replies)
	}
}

// TestCMContactPartialFailureUsesCounts 验证联系人部分失败回复真实尝试数且不泄漏详情
func TestCMContactPartialFailureUsesCounts(t *testing.T) {
	router, _, contacts, _, replies := newTestRouter(t)
	contacts.refreshCall = func(context.Context, string) (host.RefreshResult, error) {
		return host.RefreshResult{Queried: 12, Failed: 2}, status.Error(codes.Unknown, "sensitive core response")
	}
	if _, err := router.Handle(t.Context(), messageEvent("/cm contact", messagetype.DirectionInbound, &contacttype.Contact{Username: "owner"})); err != nil {
		t.Fatal(err)
	}
	if len(replies.texts) != 1 || replies.texts[0] != "已查询 12 个联系人，2 个刷新失败" {
		t.Fatalf("联系人部分失败计数错误或泄漏 Core 详情: %v", replies.texts)
	}
}

// TestBuiltinCommandsUseKongHelpAndValidation 验证声明生成帮助并在执行前拒绝无效参数
func TestBuiltinCommandsUseKongHelpAndValidation(t *testing.T) {
	router, _, contacts, _, replies := newTestRouter(t)
	owner := &contacttype.Contact{Username: "owner"}
	for _, raw := range []string{
		"/pm",
		"/pm load",
		"/pm load example extra",
		"/cm contact -h",
		`/cm contact ""`,
		"/cm contact alice unexpected",
		"/pm info",
		"/pm reload",
	} {
		if _, err := router.Handle(t.Context(), messageEvent(raw, messagetype.DirectionInbound, owner)); err != nil {
			t.Fatalf("Handle(%q): %v", raw, err)
		}
	}
	if len(replies.notices) != 8 || len(replies.texts) != 0 {
		t.Fatalf("内建帮助和参数错误应统一走命令提示: notices=%v texts=%v", replies.notices, replies.texts)
	}
	if !strings.Contains(replies.notices[1], "缺少参数") ||
		!strings.Contains(replies.notices[1], "用法: /pm load <id>") ||
		!strings.Contains(replies.notices[1], "插件 ID") ||
		!strings.Contains(replies.notices[2], "多余参数") ||
		!strings.Contains(replies.notices[2], "用法: /pm load <id>") ||
		!strings.Contains(replies.notices[4], "联系人选择器不能为空") ||
		!strings.Contains(replies.notices[0], "用法: /pm <command>") ||
		!strings.Contains(replies.notices[0], "/pm load") ||
		strings.Contains(replies.notices[0], "Usage: golem") ||
		strings.Contains(replies.notices[0], "golem pm") {
		t.Fatalf("SDK 命令帮助或空选择器提示错误: %v", replies.notices)
	}
	if !strings.Contains(replies.notices[0], "/pm list") || !strings.Contains(replies.notices[0], "列出插件状态") {
		t.Fatalf("pm 根帮助没有把命令和说明放在同一行: %q", replies.notices[0])
	}
	if !strings.Contains(replies.notices[5], "用法: /cm contact [<selector>]") ||
		!strings.Contains(replies.notices[6], "用法: /pm info <id>") ||
		!strings.Contains(replies.notices[7], "缺少参数 <id>") ||
		!strings.Contains(replies.notices[7], "用法: /pm reload <id>") {
		t.Fatalf("内建参数错误缺少对应命令用法: %v", replies.notices)
	}
	if len(contacts.refreshes) != 0 {
		t.Fatalf("无效参数触发联系人刷新: %v", contacts.refreshes)
	}
}

// newTestRouter 构造带有内建命令的测试路由
func newTestRouter(t *testing.T) (*Router, *plugins.Manager, *testContacts, *testChatrooms, *testReplies) {
	t.Helper()
	owner := &testOwner{username: "owner"}
	contacts := &testContacts{owner: &contacttype.Contact{Username: "owner"}, bySelector: make(map[string]*contacttype.Contact)}
	rooms := &testChatrooms{}
	replies := &testReplies{}
	services, err := sdkframe.NewServices()
	if err != nil {
		t.Fatal(err)
	}
	manager, err := plugins.New(filepath.Join(t.TempDir(), "plugins"), services, plugins.Options{
		Owner: owner, Contacts: cache.NewContactCache(),
	})
	if err != nil {
		t.Fatal(err)
	}
	router, err := New(manager, contacts, rooms, replies, Options{})
	if err != nil {
		t.Fatal(err)
	}
	return router, manager, contacts, rooms, replies
}

// messageEvent 构造带有指定发言者和方向的 SDK 文本事件
func messageEvent(raw string, direction messagetype.Direction, sender *contacttype.Contact) *eventtype.Event {
	return &eventtype.Event{Data: &eventtype.Event_Message{Message: &messagetype.Message{
		Direction: direction,
		Sender:    sender,
		Type:      &messagetype.Type{Code: 1},
		Data:      &messagetype.Message_Text{Text: &messagetype.Text{Content: raw}},
	}}}
}
