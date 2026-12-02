package parser

import (
	"context"
	"errors"
	"testing"

	"github.com/golemwx/frame/internal/cache"
	"github.com/golemwx/frame/internal/coreport"
	"github.com/golemwx/sdk/topic"
	contacttype "github.com/golemwx/sdk/types/contact"
	eventtype "github.com/golemwx/sdk/types/event"
)

type parserTestPublisher struct {
	events []*eventtype.Event
	err    error
}

func (publisher *parserTestPublisher) Publish(_ context.Context, event *eventtype.Event) error {
	if publisher.err != nil {
		return publisher.err
	}
	publisher.events = append(publisher.events, event)
	return nil
}

type parserTestAccountSource struct {
	account *contacttype.Contact
	err     error
}

// parserTestTranscriber 提供不访问网络的默认转写结果
type parserTestTranscriber struct {
	params coreport.VoiceTranscribeParams
	ctx    context.Context
	text   string
	err    error
}

// TranscribeVoice 默认成功且没有识别文本
func (transcriber *parserTestTranscriber) TranscribeVoice(
	ctx context.Context,
	params coreport.VoiceTranscribeParams,
) (string, error) {
	transcriber.ctx = ctx
	transcriber.params = params
	return transcriber.text, transcriber.err
}

func (source *parserTestAccountSource) Account() (*contacttype.Contact, error) {
	return source.account, source.err
}

// TestNewRejectsInvalidDependencies 验证构造器拒绝缺失和 typed nil 依赖
func TestNewRejectsInvalidDependencies(t *testing.T) {
	contacts := cache.NewContactCache()
	members := cache.NewMemberCache()
	publisher := &parserTestPublisher{}
	account := &parserTestAccountSource{}
	var nilPublisher *parserTestPublisher
	var nilAccount *parserTestAccountSource
	var nilTranscriber *parserTestTranscriber

	cases := []struct {
		name      string
		contacts  *cache.ContactCache
		members   *cache.MemberCache
		publisher Publisher
		account   AccountSource
	}{
		{name: "联系人缓存缺失", members: members, publisher: publisher, account: account},
		{name: "成员缓存缺失", contacts: contacts, publisher: publisher, account: account},
		{name: "发布器 typed nil", contacts: contacts, members: members, publisher: nilPublisher, account: account},
		{name: "账号来源 typed nil", contacts: contacts, members: members, publisher: publisher, account: nilAccount},
	}

	for _, testCase := range cases {
		t.Run(testCase.name, func(t *testing.T) {
			if _, err := New(testCase.contacts, testCase.members, testCase.publisher, testCase.account, &parserTestTranscriber{}); err == nil {
				t.Fatal("New() 未拒绝无效依赖")
			}
		})
	}
	if _, err := New(contacts, members, publisher, account, nil); err == nil {
		t.Fatal("New() 未拒绝缺失语音转写接口")
	}
	if _, err := New(contacts, members, publisher, account, nilTranscriber); err == nil {
		t.Fatal("New() 未拒绝 typed nil 语音转写接口")
	}
}

// TestHandleRejectsInvalidInput 验证 Handle 拒绝载荷缺失、错配和多个载荷
func TestHandleRejectsInvalidInput(t *testing.T) {
	parser, err := New(
		cache.NewContactCache(),
		cache.NewMemberCache(),
		&parserTestPublisher{},
		&parserTestAccountSource{},
		&parserTestTranscriber{},
	)
	if err != nil {
		t.Fatal(err)
	}

	cases := []struct {
		name  string
		input coreport.Event
	}{
		{name: "载荷缺失", input: coreport.Event{Kind: coreport.EventNewMessage}},
		{name: "载荷错配", input: coreport.Event{Kind: coreport.EventNewMessage, Contact: &coreport.ContactData{}}},
		{
			name: "包含多个载荷",
			input: coreport.Event{
				Kind:    coreport.EventNewMessage,
				Message: &coreport.IncomingMessage{},
				Contact: &coreport.ContactData{},
			},
		},
	}

	for _, testCase := range cases {
		t.Run(testCase.name, func(t *testing.T) {
			if err := parser.Handle(context.Background(), testCase.input); err == nil {
				t.Fatal("Handle() 未拒绝无效事件")
			}
		})
	}
}

// TestContactConvertsKnownFields 验证联系人转换只填写已知资料并复制头像数据
func TestContactConvertsKnownFields(t *testing.T) {
	nickname := "昵称"
	remark := "备注"
	alias := "account"
	smallURL := "small.png"
	emptyAvatar := []byte{}

	got, err := Contact(coreport.ContactData{
		Username:       "contact",
		Nickname:       &nickname,
		Remark:         &remark,
		Alias:          &alias,
		SmallAvatarURL: &smallURL,
		AvatarData:     emptyAvatar,
	})
	if err != nil {
		t.Fatal(err)
	}
	if got.GetUsername() != "contact" || got.GetNickname() != nickname || got.GetRemark() != remark || got.GetAlias() != alias {
		t.Fatalf("联系人通用资料转换错误: %v", got)
	}
	if got.GetType() != contacttype.TypeUnspecified || got.GetFriend() != nil {
		t.Fatalf("依据不足时不应推断联系人类型: %v", got)
	}
	if got.GetAvatar() == nil || got.GetAvatar().GetSmall() != smallURL {
		t.Fatalf("头像地址转换错误: %v", got.GetAvatar())
	}
	if got.GetAvatar().GetData() == nil {
		t.Fatal("明确的空头像数据应保持非 nil")
	}

	nickname = "后续修改"
	if got.GetNickname() != "昵称" {
		t.Fatal("转换结果不应引用输入字符串指针")
	}
}

// TestContactClassifiesConfirmedKinds 验证只依据明确的群资料和公众号标志分类
func TestContactClassifiesConfirmedKinds(t *testing.T) {
	owner := "owner"
	count := uint32(3)
	announcement := "公告"
	chatroom, err := Contact(coreport.ContactData{
		Username: "room@chatroom",
		Chatroom: &coreport.ChatroomData{
			Owner:        &owner,
			MemberCount:  &count,
			Announcement: &announcement,
		},
	})
	if err != nil {
		t.Fatal(err)
	}
	if chatroom.GetType() != contacttype.TypeChatroom || chatroom.GetChatroom() == nil {
		t.Fatalf("完整群资料未转换: %v", chatroom)
	}
	if chatroom.GetChatroom().GetOwner() != owner || chatroom.GetChatroom().GetMemberCount() != count ||
		chatroom.GetChatroom().GetAnnouncement() != announcement {
		t.Fatalf("群资料字段转换错误: %v", chatroom.GetChatroom())
	}

	verifyFlag := officialVerifyFlag
	official, err := Contact(coreport.ContactData{Username: "official", VerifyFlag: &verifyFlag})
	if err != nil {
		t.Fatal(err)
	}
	if official.GetType() != contacttype.TypeOfficial || official.GetOfficial() == nil {
		t.Fatalf("公众号标志未分类: %v", official)
	}

	partialRoom, err := Contact(coreport.ContactData{
		Username: "partial-room@chatroom",
		Chatroom: &coreport.ChatroomData{Owner: &owner},
	})
	if err != nil {
		t.Fatal(err)
	}
	if partialRoom.GetType() != contacttype.TypeChatroom || partialRoom.GetChatroom() != nil {
		t.Fatalf("不完整群资料不应补造未知的零值字段: %v", partialRoom)
	}

	private, err := Contact(coreport.ContactData{
		Username: "Ooops",
		Chatroom: &coreport.ChatroomData{Owner: &owner},
	})
	if err != nil {
		t.Fatal(err)
	}
	if private.GetType() == contacttype.TypeChatroom || private.GetChatroom() != nil {
		t.Fatalf("普通 username 携带群扩展时不应被识别为群: %v", private)
	}

	roomWithoutDetails, err := Contact(coreport.ContactData{Username: "empty@chatroom"})
	if err != nil {
		t.Fatal(err)
	}
	if roomWithoutDetails.GetType() != contacttype.TypeChatroom {
		t.Fatalf("缺少群扩展的群 username 仍应识别为群: %v", roomWithoutDetails)
	}
}

// TestContactRejectsMissingUsername 验证联系人转换要求稳定身份键
func TestContactRejectsMissingUsername(t *testing.T) {
	if _, err := Contact(coreport.ContactData{}); err == nil {
		t.Fatal("Contact() 未拒绝空 username")
	}
}

// TestHandleContactUpdatesAndDeletes 验证首次补缓存、资料变化与重复删除语义
func TestHandleContactUpdatesAndDeletes(t *testing.T) {
	contacts := cache.NewContactCache()
	publisher := &parserTestPublisher{}
	parser, err := New(
		contacts,
		cache.NewMemberCache(),
		publisher,
		&parserTestAccountSource{},
		&parserTestTranscriber{},
	)
	if err != nil {
		t.Fatal(err)
	}

	nickname := "联系人"
	if err := parser.Handle(context.Background(), coreport.Event{
		Kind:    coreport.EventModifyContact,
		Contact: &coreport.ContactData{Username: "contact", Nickname: &nickname},
	}); err != nil {
		t.Fatal(err)
	}
	if len(publisher.events) != 0 {
		t.Fatal("首次补全联系人资料不应发布新增或更新事件")
	}

	remark := "新备注"
	update := coreport.Event{
		Kind:    coreport.EventModifyContact,
		Contact: &coreport.ContactData{Username: "contact", Remark: &remark},
	}
	if err := parser.Handle(context.Background(), update); err != nil {
		t.Fatal(err)
	}
	if len(publisher.events) != 1 || publisher.events[0].GetTopic() != topic.ContactUpdated {
		t.Fatalf("联系人更新事件数量或主题错误: %v", publisher.events)
	}
	changed := publisher.events[0].GetContactUpdated()
	if changed == nil || changed.GetBefore().GetNickname() != nickname || changed.GetAfter().GetNickname() != nickname ||
		changed.GetAfter().GetRemark() != remark {
		t.Fatalf("联系人更新事件未保留未提供字段: %v", changed)
	}
	if err := parser.Handle(context.Background(), update); err != nil {
		t.Fatal(err)
	}
	if len(publisher.events) != 1 {
		t.Fatal("重复资料通知不应重复发布事件")
	}

	deletion := coreport.Event{
		Kind:           coreport.EventDeleteContact,
		DeletedContact: &coreport.ContactDeletion{Username: "contact"},
	}
	if err := parser.Handle(context.Background(), deletion); err != nil {
		t.Fatal(err)
	}
	if len(publisher.events) != 2 || publisher.events[1].GetTopic() != topic.ContactRemoved ||
		publisher.events[1].GetContactRemoved().GetContact().GetUsername() != "contact" {
		t.Fatalf("联系人移除事件错误: %v", publisher.events)
	}
	if err := parser.Handle(context.Background(), deletion); err != nil {
		t.Fatal(err)
	}
	if len(publisher.events) != 2 {
		t.Fatal("重复删除不应重复发布联系人移除事件")
	}
}

// TestHandleContactPreservesPartialChatroomData 验证群资料的部分变更保留缓存中的其他字段
func TestHandleContactPreservesPartialChatroomData(t *testing.T) {
	contacts := cache.NewContactCache()
	publisher := &parserTestPublisher{}
	parser, err := New(
		contacts,
		cache.NewMemberCache(),
		publisher,
		&parserTestAccountSource{},
		&parserTestTranscriber{},
	)
	if err != nil {
		t.Fatal(err)
	}

	owner := "owner"
	count := uint32(4)
	announcement := "旧公告"
	initial := &contacttype.Contact{
		Username: "room@chatroom",
		Type:     contacttype.TypeChatroom,
		Data: &contacttype.Contact_Chatroom{Chatroom: &contacttype.Chatroom{
			Owner: owner, MemberCount: count, Announcement: announcement,
		}},
	}
	if _, err := contacts.Apply(initial); err != nil {
		t.Fatal(err)
	}

	newOwner := "new-owner"
	if err := parser.Handle(context.Background(), coreport.Event{
		Kind: coreport.EventModifyContact,
		Contact: &coreport.ContactData{
			Username: "room@chatroom",
			Chatroom: &coreport.ChatroomData{Owner: &newOwner},
		},
	}); err != nil {
		t.Fatal(err)
	}
	if len(publisher.events) != 1 || publisher.events[0].GetTopic() != topic.ChatroomUpdated {
		t.Fatalf("群资料变化事件错误: %v", publisher.events)
	}
	updated := publisher.events[0].GetChatroomUpdated()
	if updated == nil || updated.GetBefore().GetChatroom().GetOwner() != owner ||
		updated.GetAfter().GetChatroom().GetOwner() != newOwner ||
		updated.GetAfter().GetChatroom().GetMemberCount() != count ||
		updated.GetAfter().GetChatroom().GetAnnouncement() != announcement {
		t.Fatalf("部分群资料变更覆盖了未提供字段: %v", updated)
	}
}

// TestHandleContactMarksCurrentAccount 验证账号来源能够确认当前账号类型
func TestHandleContactMarksCurrentAccount(t *testing.T) {
	contacts := cache.NewContactCache()
	account := &parserTestAccountSource{account: &contacttype.Contact{Username: "self"}}
	parser, err := New(contacts, cache.NewMemberCache(), &parserTestPublisher{}, account, &parserTestTranscriber{})
	if err != nil {
		t.Fatal(err)
	}

	if err := parser.Handle(context.Background(), coreport.Event{
		Kind:    coreport.EventModifyContact,
		Contact: &coreport.ContactData{Username: "self"},
	}); err != nil {
		t.Fatal(err)
	}
	got, err := contacts.Get("self")
	if err != nil {
		t.Fatal(err)
	}
	if got.GetType() != contacttype.TypeSelf {
		t.Fatalf("当前账号类型错误: %v", got.GetType())
	}
}

// TestHandleContactRejectsIncompleteEmbeddedMemberList 验证不完整群名单不会被静默丢弃
func TestHandleContactRejectsIncompleteEmbeddedMemberList(t *testing.T) {
	contacts := cache.NewContactCache()
	publisher := &parserTestPublisher{}
	parser, err := New(contacts, cache.NewMemberCache(), publisher, &parserTestAccountSource{}, &parserTestTranscriber{})
	if err != nil {
		t.Fatal(err)
	}

	err = parser.Handle(context.Background(), coreport.Event{
		Kind: coreport.EventModifyContact,
		Contact: &coreport.ContactData{
			Username: "room@chatroom",
			Chatroom: &coreport.ChatroomData{Members: &coreport.MemberListData{}},
		},
	})
	if err == nil {
		t.Fatal("Handle() 未报告尚未处理的群成员名单")
	}
	if _, err := contacts.Get("room@chatroom"); !errors.Is(err, cache.ErrNotFound) {
		t.Fatalf("拒绝未处理名单时不应部分写入群资料: %v", err)
	}
	if len(publisher.events) != 0 {
		t.Fatal("拒绝未处理名单时不应发布事件")
	}
}

// TestHandleContactPublishesFailureAfterCacheUpdate 验证发布失败不会回滚已经更新的缓存
func TestHandleContactPublishesFailureAfterCacheUpdate(t *testing.T) {
	contacts := cache.NewContactCache()
	publisher := &parserTestPublisher{}
	parser, err := New(
		contacts,
		cache.NewMemberCache(),
		publisher,
		&parserTestAccountSource{},
		&parserTestTranscriber{},
	)
	if err != nil {
		t.Fatal(err)
	}

	if _, err := contacts.Apply(&contacttype.Contact{Username: "contact"}); err != nil {
		t.Fatal(err)
	}
	publishErr := errors.New("发布失败")
	publisher.err = publishErr
	remark := "新备注"
	err = parser.Handle(context.Background(), coreport.Event{
		Kind:    coreport.EventModifyContact,
		Contact: &coreport.ContactData{Username: "contact", Remark: &remark},
	})
	if !errors.Is(err, publishErr) {
		t.Fatalf("Handle() 未保留发布错误: %v", err)
	}
	got, err := contacts.Get("contact")
	if err != nil {
		t.Fatal(err)
	}
	if got.GetRemark() != remark {
		t.Fatalf("发布失败后缓存被回滚: %v", got)
	}
}
