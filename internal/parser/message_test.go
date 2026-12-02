package parser

import (
	"context"
	"errors"
	"path/filepath"
	"testing"

	"github.com/golemwx/frame/internal/cache"
	"github.com/golemwx/frame/internal/coreport"
	"github.com/golemwx/sdk/topic"
	chatroomtype "github.com/golemwx/sdk/types/chatroom"
	contacttype "github.com/golemwx/sdk/types/contact"
	messagetype "github.com/golemwx/sdk/types/message"
	"google.golang.org/protobuf/proto"
)

type messageContactStub struct {
	contacts map[string]coreport.ContactData
	queries  []string
}

func (stub *messageContactStub) List(context.Context) ([]string, error) {
	return nil, nil
}

func (stub *messageContactStub) Detail(_ context.Context, usernames []string) (coreport.ContactQueryResult, error) {
	stub.queries = append(stub.queries, usernames...)
	result := coreport.ContactQueryResult{Raw: &coreport.ContactQueryData{}}
	for _, username := range usernames {
		contact, exists := stub.contacts[username]
		if !exists {
			result.Codes = append(result.Codes, 1)
			continue
		}
		result.Codes = append(result.Codes, 0)
		result.Contacts = append(result.Contacts, contact)
	}
	return result, nil
}

func (stub *messageContactStub) Search(context.Context, coreport.SearchContactParams) (coreport.SearchContactResult, error) {
	return coreport.SearchContactResult{}, nil
}

func (stub *messageContactStub) SendRequest(context.Context, coreport.FriendRequest) (coreport.ContactOperationResult, error) {
	return coreport.ContactOperationResult{}, nil
}

func (stub *messageContactStub) PassVerify(context.Context, coreport.FriendVerification) (coreport.ContactOperationResult, error) {
	return coreport.ContactOperationResult{}, nil
}

func (stub *messageContactStub) SetRemark(context.Context, string, string) (coreport.OperationResult, error) {
	return coreport.OperationResult{}, nil
}

func (stub *messageContactStub) Blacklist(context.Context, string, bool) (coreport.OperationResult, error) {
	return coreport.OperationResult{}, nil
}

func (stub *messageContactStub) Delete(context.Context, string) (coreport.OperationResult, error) {
	return coreport.OperationResult{}, nil
}

// TestHandleMessageConvertsInboundText 验证精确 ID、方向、联系人资料与文本载荷。
func TestHandleMessageConvertsInboundText(t *testing.T) {
	contacts := cache.NewContactCache()
	publisher := &parserTestPublisher{}
	account := &contacttype.Contact{Username: "self", Nickname: "本人"}
	parser := newMessageTestParser(t, contacts, publisher, account)
	if _, err := contacts.Apply(&contacttype.Contact{Username: "alice", Nickname: "联系人"}); err != nil {
		t.Fatal(err)
	}

	const messageID uint64 = 9_007_199_254_740_993
	createdAt := int64(1_700_000_000)
	if err := parser.Handle(context.Background(), coreport.Event{
		Kind: coreport.EventNewMessage,
		Message: &coreport.IncomingMessage{
			ID: 12, NewID: messageID, Sender: "alice", Receiver: "self",
			Type: 1, CreateTime: createdAt, Content: "你好",
			Raw: &coreport.IncomingMessageData{CreateTime: &createdAt},
		},
	}); err != nil {
		t.Fatal(err)
	}

	if len(publisher.events) != 1 || publisher.events[0].GetTopic() != topic.MessageText {
		t.Fatalf("文本消息主题或数量错误: %v", publisher.events)
	}
	got := publisher.events[0].GetMessage()
	if got.GetID() != uint64(messageID) || got.GetDirection() != messagetype.DirectionInbound {
		t.Fatalf("消息 ID 或方向错误: %v", got)
	}
	if got.GetSender().GetUsername() != "alice" || got.GetSender().GetNickname() != "联系人" ||
		got.GetReceiver().GetUsername() != "self" || got.GetReceiver().GetNickname() != "本人" {
		t.Fatalf("消息会话资料错误: sender=%v receiver=%v", got.GetSender(), got.GetReceiver())
	}
	if got.GetTimestamp().GetSeconds() != createdAt || got.GetContent() != "你好" || got.GetRaw() != "你好" {
		t.Fatalf("消息正文或时间错误: %v", got)
	}
	if got.GetText() == nil || got.GetText().GetContent() != "你好" {
		t.Fatalf("文本 oneof 错误: %v", got.GetData())
	}
}

// TestHandleMessageKeepsOutboundGroupDirection 验证本人发往群的消息不冒充入站群发言。
func TestHandleMessageKeepsOutboundGroupDirection(t *testing.T) {
	publisher := &parserTestPublisher{}
	account := &contacttype.Contact{Username: "self"}
	contacts := cache.NewContactCache()
	parser := newMessageTestParser(t, contacts, publisher, account)
	if _, err := contacts.Apply(&contacttype.Contact{
		Username: "room@chatroom",
		Type:     contacttype.TypeChatroom,
	}); err != nil {
		t.Fatal(err)
	}
	createdAt := int64(10)

	if err := parser.Handle(context.Background(), coreport.Event{
		Kind: coreport.EventNewMessage,
		Message: &coreport.IncomingMessage{
			ID: 1, Sender: "self", Receiver: "room@chatroom", Type: 1, CreateTime: createdAt,
			Content: "出站群消息", Raw: &coreport.IncomingMessageData{CreateTime: &createdAt},
		},
	}); err != nil {
		t.Fatal(err)
	}

	got := publisher.events[0].GetMessage()
	if got.GetDirection() != messagetype.DirectionOutbound || got.GetSender().GetUsername() != "self" ||
		got.GetReceiver().GetUsername() != "room@chatroom" || got.GetMember() != nil {
		t.Fatalf("出站群消息被错误转换: %v", got)
	}

	if err := parser.Handle(context.Background(), coreport.Event{
		Kind: coreport.EventNewMessage,
		Message: &coreport.IncomingMessage{
			ID: 2, Sender: "room@chatroom", Receiver: "self", Type: 1, CreateTime: createdAt,
			Content: "入站群消息", Raw: &coreport.IncomingMessageData{CreateTime: &createdAt},
		},
	}); err != nil {
		t.Fatal(err)
	}
	inbound := publisher.events[1].GetMessage()
	if inbound.GetDirection() != messagetype.DirectionInbound ||
		inbound.GetSender().GetUsername() != "room@chatroom" || inbound.GetMember() != nil {
		t.Fatalf("未解析群发言者时不应猜测成员: %v", inbound)
	}
}

// TestHandleMessageResolvesGroupAndMemberContacts 验证群消息补全资料并保存已确认的群成员关系
func TestHandleMessageResolvesGroupAndMemberContacts(t *testing.T) {
	roomOwner := "owner"
	memberCount := uint32(2)
	announcement := ""
	core := &messageContactStub{contacts: map[string]coreport.ContactData{
		"room@chatroom": {
			Username: "room@chatroom",
			Nickname: new("群昵称"),
			Chatroom: &coreport.ChatroomData{
				Owner:        &roomOwner,
				MemberCount:  &memberCount,
				Announcement: &announcement,
			},
		},
		"wxid_member": {Username: "wxid_member", Nickname: new("成员昵称")},
	}}
	contacts := cache.NewContactCacheWithCore(core)
	if _, err := contacts.Apply(&contacttype.Contact{Username: "self", Nickname: "本人"}); err != nil {
		t.Fatal(err)
	}
	publisher := &parserTestPublisher{}
	parser := newMessageTestParser(t, contacts, publisher, &contacttype.Contact{Username: "self"})
	createdAt := int64(10)

	if err := parser.Handle(context.Background(), coreport.Event{
		Kind: coreport.EventNewMessage,
		Message: &coreport.IncomingMessage{
			ID: 1, Sender: "room@chatroom", Receiver: "self", Type: 1, CreateTime: createdAt,
			Content: "wxid_member:\n你好", Raw: &coreport.IncomingMessageData{CreateTime: &createdAt},
		},
	}); err != nil {
		t.Fatal(err)
	}

	message := publisher.events[0].GetMessage()
	if message.GetSender().GetType() != contacttype.TypeChatroom || message.GetSender().GetNickname() != "群昵称" {
		t.Fatalf("群会话未从 Core 详情补全: %v", message.GetSender())
	}
	if message.GetMember().GetUsername() != "wxid_member" || message.GetMember().GetNickname() != "成员昵称" {
		t.Fatalf("群发言者未从 Core 详情补全: %v", message.GetMember())
	}
	if message.GetContent() != "你好" || message.GetText().GetContent() != "你好" || message.GetRaw() != "wxid_member:\n你好" {
		t.Fatalf("群发言者前缀未从可读正文移除或原始内容未保留: %v", message)
	}
	if len(core.queries) != 2 || core.queries[0] != "room@chatroom" || core.queries[1] != "wxid_member" {
		t.Fatalf("Core 详情查询顺序不符: %v", core.queries)
	}
	for _, username := range []string{"room@chatroom", "wxid_member"} {
		if _, err := contacts.Get(username); err != nil {
			t.Fatalf("联系人 %q 未回填缓存: %v", username, err)
		}
	}
	cachedMember, err := parser.members.Get("room@chatroom", "wxid_member")
	if err != nil {
		t.Fatalf("群发言者未回填成员缓存: %v", err)
	}
	if !proto.Equal(cachedMember, message.GetMember()) {
		t.Fatalf("成员缓存与消息资料不一致: %v", cachedMember)
	}
	if parser.members.Loaded("room@chatroom") {
		t.Fatal("单条群消息不能标记完整成员名单已加载")
	}

	if err := parser.Handle(context.Background(), coreport.Event{
		Kind: coreport.EventNewMessage,
		Message: &coreport.IncomingMessage{
			ID: 2, Sender: "room@chatroom", Receiver: "self", Type: 1, CreateTime: createdAt,
			Content: "群内显示名:\n再试一次", Raw: &coreport.IncomingMessageData{CreateTime: &createdAt},
		},
	}); err != nil {
		t.Fatal(err)
	}
	member := publisher.events[1].GetMessage().GetMember()
	if member.GetUsername() != "" || member.GetDisplayName() != "群内显示名" {
		t.Fatalf("无法由 Core 确认的前缀不应被当作 username: %v", member)
	}
	if got := publisher.events[1].GetMessage().GetContent(); got != "再试一次" {
		t.Fatalf("群内显示名前缀未从可读正文移除: %q", got)
	}
	if _, err := parser.members.Get("room@chatroom", "群内显示名"); !errors.Is(err, cache.ErrNotFound) {
		t.Fatalf("未确认身份不应写入成员缓存: %v", err)
	}
	if len(publisher.events) != 2 {
		t.Fatalf("消息资料补全不应额外发布成员关系事件: %v", publisher.events)
	}

	if err := parser.members.SetAccount("self"); err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(t.TempDir(), "members.json")
	if err := parser.members.Save(context.Background(), path); err != nil {
		t.Fatal(err)
	}
	reloaded := cache.NewMemberCache()
	if err := reloaded.SetAccount("self"); err != nil {
		t.Fatal(err)
	}
	if err := reloaded.Load(context.Background(), path); err != nil {
		t.Fatal(err)
	}
	savedMember, err := reloaded.Get("room@chatroom", "wxid_member")
	if err != nil || !proto.Equal(savedMember, cachedMember) {
		t.Fatalf("members.json 未保留群发言者资料: member=%v err=%v", savedMember, err)
	}
	if reloaded.Loaded("room@chatroom") {
		t.Fatal("保存再加载不能把局部成员关系变成完整名单")
	}
}

// TestResolveGroupMemberKeepsRoomSpecificData 验证联系人命中时仍补齐群成员关系且不覆盖其他群的资料
func TestResolveGroupMemberKeepsRoomSpecificData(t *testing.T) {
	contacts := cache.NewContactCache()
	if _, err := contacts.Apply(&contacttype.Contact{Username: "member", Nickname: "联系人昵称"}); err != nil {
		t.Fatal(err)
	}
	parser := newMessageTestParser(t, contacts, &parserTestPublisher{}, &contacttype.Contact{Username: "self"})
	existing := &chatroomtype.Member{
		Chatroom:    "first@chatroom",
		Username:    "member",
		Nickname:    "已有成员昵称",
		DisplayName: "一群显示名",
		Inviter:     "inviter",
	}
	if _, err := parser.members.Apply(existing); err != nil {
		t.Fatal(err)
	}

	member, err := parser.resolveGroupMember(context.Background(), coreport.IncomingMessage{Sender: "second@chatroom"}, "member")
	if err != nil {
		t.Fatal(err)
	}
	cachedMember, err := parser.members.Get("second@chatroom", "member")
	if err != nil || !proto.Equal(cachedMember, member) || cachedMember.GetNickname() != "联系人昵称" {
		t.Fatalf("联系人缓存命中时未补齐当前群的成员关系: member=%v err=%v", cachedMember, err)
	}
	firstMember, err := parser.resolveGroupMember(context.Background(), coreport.IncomingMessage{Sender: "first@chatroom"}, "member")
	if err != nil || !proto.Equal(firstMember, existing) {
		t.Fatalf("同一用户在其他群的资料被覆盖: member=%v err=%v", firstMember, err)
	}
}

// TestHandleMessageKeepsPrivateContactWithChatroomExtensionPrivate 验证普通联系人附带群扩展时仍按私聊处理
func TestHandleMessageKeepsPrivateContactWithChatroomExtensionPrivate(t *testing.T) {
	owner := "another-user"
	core := &messageContactStub{contacts: map[string]coreport.ContactData{
		"Ooops": {
			Username: "Ooops",
			Nickname: new("Ooops 昵称"),
			Chatroom: &coreport.ChatroomData{Owner: &owner},
		},
	}}
	contacts := cache.NewContactCacheWithCore(core)
	if _, err := contacts.Apply(&contacttype.Contact{Username: "self", Nickname: "本人"}); err != nil {
		t.Fatal(err)
	}
	publisher := &parserTestPublisher{}
	parser := newMessageTestParser(t, contacts, publisher, &contacttype.Contact{Username: "self"})
	createdAt := int64(10)

	if err := parser.Handle(context.Background(), coreport.Event{
		Kind: coreport.EventNewMessage,
		Message: &coreport.IncomingMessage{
			ID: 1, Sender: "Ooops", Receiver: "self", Type: 1, CreateTime: createdAt,
			Content: "gg", Raw: &coreport.IncomingMessageData{CreateTime: &createdAt},
		},
	}); err != nil {
		t.Fatal(err)
	}

	message := publisher.events[0].GetMessage()
	if message.GetSender().GetType() == contacttype.TypeChatroom || message.GetMember() != nil {
		t.Fatalf("普通联系人被错误处理成群消息: %v", message)
	}
	if message.GetSender().GetNickname() != "Ooops 昵称" || message.GetContent() != "gg" {
		t.Fatalf("私聊联系人昵称或正文错误: %v", message)
	}
}

// TestHandleMessagePreservesSystemAndUnknownTypes 验证系统消息与未知消息保留各自主题和原始内容。
func TestHandleMessagePreservesSystemAndUnknownTypes(t *testing.T) {
	tests := []struct {
		name    string
		code    int32
		topic   string
		system  bool
		unknown bool
		appCard bool
		link    bool
	}{
		{name: "系统消息", code: 10000, topic: topic.MessageSystem, system: true},
		{name: "未知消息", code: 12345, topic: topic.MessageAll, unknown: true},
		{name: "应用卡片", code: 49, topic: topic.MessageAppCard, appCard: true},
		{name: "已解析链接类型", code: 4905, topic: topic.MessageLink, link: true},
	}

	for _, testCase := range tests {
		t.Run(testCase.name, func(t *testing.T) {
			publisher := &parserTestPublisher{}
			parser := newMessageTestParser(
				t,
				cache.NewContactCache(),
				publisher,
				&contacttype.Contact{Username: "self"},
			)
			createdAt := int64(0)
			if err := parser.Handle(context.Background(), coreport.Event{
				Kind: coreport.EventNewMessage,
				Message: &coreport.IncomingMessage{
					ID: 42, Sender: "alice", Receiver: "self", Type: testCase.code,
					CreateTime: createdAt, Content: "原始消息",
					Raw: &coreport.IncomingMessageData{CreateTime: &createdAt},
				},
			}); err != nil {
				t.Fatal(err)
			}

			if len(publisher.events) != 1 || publisher.events[0].GetTopic() != testCase.topic {
				t.Fatalf("事件主题错误: %v", publisher.events)
			}
			got := publisher.events[0].GetMessage()
			if got.GetRaw() != "原始消息" || got.GetType().GetCode() != testCase.code {
				t.Fatalf("消息类型或原文丢失: %v", got)
			}
			if testCase.system && got.GetSystem() == nil {
				t.Fatal("系统消息缺少 System oneof")
			}
			if testCase.unknown && got.GetData() != nil {
				t.Fatalf("未知消息不应伪造业务 oneof: %v", got.GetData())
			}
			if testCase.appCard && (got.GetAppCard() == nil || got.GetAppCard().GetXML() != "原始消息" ||
				got.GetAppCard().GetType() != 0) {
				t.Fatalf("应用 XML 未保留或伪造了子类型: %v", got.GetAppCard())
			}
			if testCase.link && got.GetLink() == nil {
				t.Fatalf("已知链接类型缺少 Link oneof: %v", got.GetData())
			}
		})
	}
}

// TestHandleMessageValidatesIDTimeAndAccount 验证无效身份、时间和账号状态会返回错误。
func TestHandleMessageValidatesIDTimeAndAccount(t *testing.T) {
	createdAt := int64(1)
	valid := coreport.IncomingMessage{
		ID: 1, Sender: "alice", Receiver: "self", Type: 1,
		CreateTime: createdAt, Raw: &coreport.IncomingMessageData{CreateTime: &createdAt},
	}
	tests := []struct {
		name    string
		message coreport.IncomingMessage
		account *contacttype.Contact
	}{
		{name: "消息 ID 缺失", message: coreport.IncomingMessage{Sender: "alice", CreateTime: createdAt}},
		{name: "发送者缺失", message: coreport.IncomingMessage{ID: 1, CreateTime: createdAt}},
		{name: "创建时间超出范围", message: invalidMessageTime(253_402_300_800)},
		{name: "账号未就绪", message: valid},
	}

	for _, testCase := range tests {
		t.Run(testCase.name, func(t *testing.T) {
			publisher := &parserTestPublisher{}
			parser := newMessageTestParser(t, cache.NewContactCache(), publisher, testCase.account)
			err := parser.Handle(context.Background(), coreport.Event{
				Kind:    coreport.EventNewMessage,
				Message: &testCase.message,
			})
			if err == nil {
				t.Fatal("Handle() 未拒绝无效消息")
			}
			if len(publisher.events) != 0 {
				t.Fatal("无效消息不应发布 SDK 事件")
			}
		})
	}

	missingTime := valid
	missingTime.Raw = &coreport.IncomingMessageData{}
	parser := newMessageTestParser(t, cache.NewContactCache(), &parserTestPublisher{}, &contacttype.Contact{Username: "self"})
	if err := parser.Handle(context.Background(), coreport.Event{
		Kind: coreport.EventNewMessage, Message: &missingTime,
	}); err == nil {
		t.Fatal("Handle() 未拒绝来源缺失的创建时间")
	}

	missingNewID := valid
	missingNewID.NewID = 0
	missingNewID.ID = 2
	converted, err := parser.message(context.Background(), missingNewID)
	if err != nil || converted.GetID() != 2 {
		t.Fatalf("无效 NewID 未回退到有效旧 ID: message=%v err=%v", converted, err)
	}

	invalidID := valid
	invalidID.ID = -1
	invalidID.NewID = 0
	if _, err := parser.message(context.Background(), invalidID); err == nil {
		t.Fatal("message() 未拒绝无效 ID")
	}

}

// TestHandleMessageReturnsPublisherFailure 验证发布错误可由调用方识别。
func TestHandleMessageReturnsPublisherFailure(t *testing.T) {
	publishErr := errors.New("发布失败")
	publisher := &parserTestPublisher{err: publishErr}
	parser := newMessageTestParser(
		t,
		cache.NewContactCache(),
		publisher,
		&contacttype.Contact{Username: "self"},
	)
	createdAt := int64(1)
	err := parser.Handle(context.Background(), coreport.Event{
		Kind: coreport.EventNewMessage,
		Message: &coreport.IncomingMessage{
			ID: 1, Sender: "alice", Receiver: "self", Type: 1,
			CreateTime: createdAt, Raw: &coreport.IncomingMessageData{CreateTime: &createdAt},
		},
	})
	if !errors.Is(err, publishErr) {
		t.Fatalf("Handle() 未保留 Publisher 错误: %v", err)
	}
}

func newMessageTestParser(
	t *testing.T,
	contacts *cache.ContactCache,
	publisher *parserTestPublisher,
	account *contacttype.Contact,
) *Parser {
	t.Helper()
	parser, err := New(contacts, cache.NewMemberCache(), publisher, &parserTestAccountSource{account: account}, &parserTestTranscriber{})
	if err != nil {
		t.Fatal(err)
	}
	return parser
}

func invalidMessageTime(seconds int64) coreport.IncomingMessage {
	return coreport.IncomingMessage{
		ID: 1, Sender: "alice", Type: 1, CreateTime: seconds,
		Raw: &coreport.IncomingMessageData{CreateTime: &seconds},
	}
}
