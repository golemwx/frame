package parser

import (
	"context"
	"errors"
	"testing"

	"github.com/golemwx/frame/internal/cache"
	"github.com/golemwx/frame/internal/coreport"
	"github.com/golemwx/sdk/topic"
	chatroomtype "github.com/golemwx/sdk/types/chatroom"
	contacttype "github.com/golemwx/sdk/types/contact"
)

// TestMemberConvertsKnownFields 验证成员资料映射及头像缺失语义。
func TestMemberConvertsKnownFields(t *testing.T) {
	displayName := "群昵称"
	inviter := "inviter"
	avatar := []byte{}
	flags := ^uint32(0)
	status := uint32(1)

	got, err := Member(coreport.MemberData{
		Room:            "room@chatroom",
		Username:        "member",
		DisplayName:     &displayName,
		InviterUsername: &inviter,
		AvatarData:      avatar,
		Flags:           &flags,
		Status:          &status,
	})
	if err != nil {
		t.Fatal(err)
	}
	if got.GetChatroom() != "room@chatroom" || got.GetUsername() != "member" ||
		got.GetDisplayName() != displayName || got.GetInviter() != inviter {
		t.Fatalf("成员字段转换错误: %v", got)
	}
	if got.GetRole() != chatroomtype.MemberRoleUnspecified {
		t.Fatalf("未知成员标志不应推断角色: %v", got.GetRole())
	}
	if got.GetAvatar() == nil || got.GetAvatar().GetData() == nil {
		t.Fatal("明确的空头像数据应被保留")
	}

	displayName = "后续修改"
	if got.GetDisplayName() != "群昵称" {
		t.Fatal("转换结果不应引用输入字符串指针")
	}
}

// TestMemberRequiresRoomAndUsername 验证成员资料需要群与成员身份键。
func TestMemberRequiresRoomAndUsername(t *testing.T) {
	for _, input := range []coreport.MemberData{
		{Username: "member"},
		{Room: "room@chatroom"},
	} {
		if _, err := Member(input); err == nil {
			t.Fatalf("Member(%+v) 未拒绝缺少身份键", input)
		}
	}
}

// TestHandleMemberUpdateRequiresRoom 验证没有群 ID 的通用成员通知不会污染缓存。
func TestHandleMemberUpdateRequiresRoom(t *testing.T) {
	contacts := cache.NewContactCache()
	members := cache.NewMemberCache()
	publisher := &parserTestPublisher{}
	parser, err := New(contacts, members, publisher, &parserTestAccountSource{}, &parserTestTranscriber{})
	if err != nil {
		t.Fatal(err)
	}

	err = parser.Handle(context.Background(), coreport.Event{
		Kind:   coreport.EventModifyChatroomMember,
		Member: &coreport.MemberData{Username: "member"},
	})
	if err == nil {
		t.Fatal("Handle() 未拒绝缺少群 ID 的成员通知")
	}
	if len(publisher.events) != 0 {
		t.Fatal("缺少群 ID 时不应发布群成员事件")
	}

	if _, err := members.Apply(&chatroomtype.Member{
		Chatroom: "room@chatroom", Username: "member", Nickname: "原昵称",
	}); err != nil {
		t.Fatal(err)
	}
	remark := "备注"
	if err := parser.Handle(context.Background(), coreport.Event{
		Kind: coreport.EventModifyChatroomMember,
		Member: &coreport.MemberData{
			Room: "room@chatroom", Username: "member", Remark: &remark,
		},
	}); err != nil {
		t.Fatal(err)
	}
	if len(publisher.events) != 1 || publisher.events[0].GetTopic() != topic.ChatroomMemberUpdated {
		t.Fatalf("显式群成员资料更新事件错误: %v", publisher.events)
	}
	updated := publisher.events[0].GetChatroomMemberUpdated()
	if updated.GetBefore().GetNickname() != "原昵称" || updated.GetAfter().GetNickname() != "原昵称" ||
		updated.GetAfter().GetRemark() != remark {
		t.Fatalf("部分成员资料更新覆盖了未提供字段: %v", updated)
	}
}

// TestHandleCompleteMemberListUsesBaselineThenPublishesDiff 验证完整名单首次只建基线，后续按差异发布。
func TestHandleCompleteMemberListUsesBaselineThenPublishesDiff(t *testing.T) {
	contacts := cache.NewContactCache()
	members := cache.NewMemberCache()
	publisher := &parserTestPublisher{}
	parser, err := New(contacts, members, publisher, &parserTestAccountSource{}, &parserTestTranscriber{})
	if err != nil {
		t.Fatal(err)
	}

	owner := "alice"
	roomCount := uint32(1)
	announcement := "公告"
	first := memberData("room@chatroom", "alice")
	if err := parser.Handle(context.Background(), chatroomContactEvent(
		"room@chatroom", &owner, &roomCount, &announcement, []coreport.MemberData{first},
	)); err != nil {
		t.Fatal(err)
	}
	if len(publisher.events) != 0 {
		t.Fatal("首次群联系人和完整名单只补缓存，不应发布历史事件")
	}
	baseline, err := members.List("room@chatroom")
	if err != nil {
		t.Fatal(err)
	}
	if len(baseline) != 1 || baseline[0].GetRole() != chatroomtype.MemberRoleOwner {
		t.Fatalf("群主上下文未用于成员角色: %v", baseline)
	}

	roomCount = 2
	second := memberData("room@chatroom", "bob")
	if err := parser.Handle(context.Background(), chatroomContactEvent(
		"room@chatroom", &owner, &roomCount, nil, []coreport.MemberData{first, second},
	)); err != nil {
		t.Fatal(err)
	}
	if len(publisher.events) != 2 || publisher.events[0].GetTopic() != topic.ChatroomUpdated ||
		publisher.events[1].GetTopic() != topic.ChatroomMemberJoined {
		t.Fatalf("完整名单新增成员事件错误: %v", publisher.events)
	}
	joined := publisher.events[1].GetChatroomMemberJoined()
	if joined == nil || joined.GetChatroom() != "room@chatroom" || joined.GetMember().GetUsername() != "bob" {
		t.Fatalf("新成员事件载荷错误: %v", joined)
	}

	roomCount = 1
	if err := parser.Handle(context.Background(), chatroomContactEvent(
		"room@chatroom", &owner, &roomCount, nil, []coreport.MemberData{second},
	)); err != nil {
		t.Fatal(err)
	}
	if len(publisher.events) != 4 || publisher.events[2].GetTopic() != topic.ChatroomUpdated ||
		publisher.events[3].GetTopic() != topic.ChatroomMemberLeft {
		t.Fatalf("完整名单移除成员事件错误: %v", publisher.events)
	}
	left := publisher.events[3].GetChatroomMemberLeft()
	if left == nil || left.GetMember().GetUsername() != "alice" ||
		left.GetReason() != chatroomtype.LeaveReasonUnspecified {
		t.Fatalf("离群成员事件载荷错误: %v", left)
	}
}

// TestHandleRejectsIncompleteMemberList 验证缺少完整性依据时不更新群联系人或成员缓存。
func TestHandleRejectsIncompleteMemberList(t *testing.T) {
	contacts := cache.NewContactCache()
	members := cache.NewMemberCache()
	publisher := &parserTestPublisher{}
	parser, err := New(contacts, members, publisher, &parserTestAccountSource{}, &parserTestTranscriber{})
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
		t.Fatal("Handle() 未拒绝不完整成员名单")
	}
	if _, err := contacts.Get("room@chatroom"); !errors.Is(err, cache.ErrNotFound) {
		t.Fatalf("不完整名单导致群资料部分写入: %v", err)
	}
	if members.Loaded("room@chatroom") || len(publisher.events) != 0 {
		t.Fatal("不完整名单不应标记已加载或发布事件")
	}
}

// TestHandleMemberDisplayNameUpdatesOnlyNamedMember 验证显示名通知支持显式清空。
func TestHandleMemberDisplayNameUpdatesOnlyNamedMember(t *testing.T) {
	contacts := cache.NewContactCache()
	members := cache.NewMemberCache()
	publisher := &parserTestPublisher{}
	parser, err := New(contacts, members, publisher, &parserTestAccountSource{}, &parserTestTranscriber{})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := members.Apply(&chatroomtype.Member{
		Chatroom: "room@chatroom", Username: "member", DisplayName: "旧名",
	}); err != nil {
		t.Fatal(err)
	}

	empty := ""
	input := coreport.Event{
		Kind: coreport.EventModifyChatroomMemberDisplayName,
		MemberDisplayName: &coreport.MemberDisplayName{
			Room: "room@chatroom", Username: "member", DisplayName: &empty,
		},
	}
	if err := parser.Handle(context.Background(), input); err != nil {
		t.Fatal(err)
	}
	if len(publisher.events) != 1 || publisher.events[0].GetTopic() != topic.ChatroomMemberUpdated {
		t.Fatalf("成员显示名更新事件错误: %v", publisher.events)
	}
	updated := publisher.events[0].GetChatroomMemberUpdated()
	if updated == nil || updated.GetBefore().GetDisplayName() != "旧名" || updated.GetAfter().GetDisplayName() != "" {
		t.Fatalf("显示名显式清空未反映在事件中: %v", updated)
	}
	if err := parser.Handle(context.Background(), input); err != nil {
		t.Fatal(err)
	}
	if len(publisher.events) != 1 {
		t.Fatal("重复显示名通知不应再次发布事件")
	}
}

// TestHandleMemberQuitSeparatesSelfFromOtherMember 验证本人退群与其他成员离群使用不同事件。
func TestHandleMemberQuitSeparatesSelfFromOtherMember(t *testing.T) {
	contacts := cache.NewContactCache()
	members := cache.NewMemberCache()
	publisher := &parserTestPublisher{}
	account := &parserTestAccountSource{account: &contacttype.Contact{Username: "self"}}
	parser, err := New(contacts, members, publisher, account, &parserTestTranscriber{})
	if err != nil {
		t.Fatal(err)
	}
	roomContact := &contacttype.Contact{
		Username: "room@chatroom",
		Type:     contacttype.TypeChatroom,
		Data: &contacttype.Contact_Chatroom{Chatroom: &contacttype.Chatroom{
			Owner: "self", MemberCount: 2, Announcement: "公告",
		}},
	}
	if _, err := contacts.Apply(roomContact); err != nil {
		t.Fatal(err)
	}
	for _, username := range []string{"self", "other"} {
		if _, err := members.Apply(&chatroomtype.Member{Chatroom: "room@chatroom", Username: username}); err != nil {
			t.Fatal(err)
		}
	}
	if err := members.SetLoaded("room@chatroom", true); err != nil {
		t.Fatal(err)
	}

	other := "other"
	if err := parser.Handle(context.Background(), coreport.Event{
		Kind: coreport.EventQuitChatroom,
		MemberQuit: &coreport.MemberQuit{
			Room: "room@chatroom", Username: &other,
		},
	}); err != nil {
		t.Fatal(err)
	}
	if len(publisher.events) != 1 || publisher.events[0].GetTopic() != topic.ChatroomMemberLeft {
		t.Fatalf("其他成员退出事件错误: %v", publisher.events)
	}

	self := "self"
	if err := parser.Handle(context.Background(), coreport.Event{
		Kind: coreport.EventQuitChatroom,
		MemberQuit: &coreport.MemberQuit{
			Room: "room@chatroom", Username: &self,
		},
	}); err != nil {
		t.Fatal(err)
	}
	if len(publisher.events) != 2 || publisher.events[1].GetTopic() != topic.ChatroomLeft {
		t.Fatalf("本人退群事件错误: %v", publisher.events)
	}
	if publisher.events[1].GetChatroomLeft().GetChatroom().GetUsername() != "room@chatroom" {
		t.Fatalf("本人退群事件未携带群资料: %v", publisher.events[1])
	}
	if _, err := contacts.Get("room@chatroom"); !errors.Is(err, cache.ErrNotFound) {
		t.Fatalf("本人退群后群联系人未清理: %v", err)
	}
	if _, err := members.List("room@chatroom"); !errors.Is(err, cache.ErrNotLoaded) {
		t.Fatalf("本人退群后成员名单加载状态未清理: %v", err)
	}
}

// TestHandleAnnouncementPublishesContentOnly 验证公告事件只携带已知正文且重复内容不重复发布。
func TestHandleAnnouncementPublishesContentOnly(t *testing.T) {
	contacts := cache.NewContactCache()
	publisher := &parserTestPublisher{}
	parser, err := New(contacts, cache.NewMemberCache(), publisher, &parserTestAccountSource{}, &parserTestTranscriber{})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := contacts.Apply(&contacttype.Contact{
		Username: "room@chatroom",
		Type:     contacttype.TypeChatroom,
		Data: &contacttype.Contact_Chatroom{Chatroom: &contacttype.Chatroom{
			Owner: "owner", MemberCount: 1, Announcement: "旧公告",
		}},
	}); err != nil {
		t.Fatal(err)
	}

	owner := "new-owner"
	announcement := "新公告"
	input := coreport.Event{
		Kind: coreport.EventModifyContact,
		Contact: &coreport.ContactData{
			Username: "room@chatroom",
			Chatroom: &coreport.ChatroomData{
				Owner: &owner, Announcement: &announcement,
			},
		},
	}
	if err := parser.Handle(context.Background(), input); err != nil {
		t.Fatal(err)
	}
	if len(publisher.events) != 2 || publisher.events[0].GetTopic() != topic.ChatroomUpdated ||
		publisher.events[1].GetTopic() != topic.ChatroomAnnouncementUpdated {
		t.Fatalf("群资料与公告事件顺序或主题错误: %v", publisher.events)
	}
	updated := publisher.events[1].GetChatroomAnnouncementUpdated()
	if updated == nil || updated.GetBefore().GetContent() != "旧公告" || updated.GetAfter().GetContent() != announcement ||
		updated.GetAfter().GetEditor() != "" || updated.GetAfter().GetTimestamp() != nil {
		t.Fatalf("公告事件补造了未知字段或正文错误: %v", updated)
	}
	if err := parser.Handle(context.Background(), input); err != nil {
		t.Fatal(err)
	}
	if len(publisher.events) != 2 {
		t.Fatal("重复公告通知不应重复发布事件")
	}
}

func memberData(room, username string) coreport.MemberData {
	return coreport.MemberData{Room: room, Username: username}
}

func chatroomContactEvent(
	room string,
	owner *string,
	count *uint32,
	announcement *string,
	members []coreport.MemberData,
) coreport.Event {
	return coreport.Event{
		Kind: coreport.EventModifyContact,
		Contact: &coreport.ContactData{
			Username: room,
			Chatroom: &coreport.ChatroomData{
				Owner:        owner,
				MemberCount:  count,
				Announcement: announcement,
				Members: &coreport.MemberListData{
					Count:   uint32Pointer(uint32(len(members))),
					Members: members,
				},
			},
		},
	}
}

func uint32Pointer(value uint32) *uint32 {
	return &value
}
