package chatroom

import (
	"context"
	"testing"

	"github.com/golemwx/frame/internal/coreport"
	chatroomtype "github.com/golemwx/sdk/types/chatroom"
	contacttype "github.com/golemwx/sdk/types/contact"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

// TestMembersSharesConversionAndKeepsBusinessFields 验证成员转换保留公开字段与独立票据群主规则
func TestMembersSharesConversionAndKeepsBusinessFields(t *testing.T) {
	avatar := []byte{1, 2, 3}
	core := &chatroomCore{
		list: func(_ context.Context, room string) (coreport.ChatroomMembers, error) {
			return coreport.ChatroomMembers{
				Chatroom: room, Count: uint32Pointer(1), Result: successfulBaseResult(),
				Members: []coreport.MemberData{{
					Room: room, Username: "owner", Nickname: stringPointer("Owner"), DisplayName: stringPointer("群昵称"),
					InviterUsername: stringPointer("inviter"), SmallAvatarURL: stringPointer("small"),
				}},
			}, nil
		},
		memberDetail: func(_ context.Context, _ string, _ []string) (coreport.ContactQueryResult, error) {
			return coreport.ContactQueryResult{
				Raw:   &coreport.ContactQueryData{BaseResponse: &coreport.BaseResponseData{Code: int32Pointer(0)}},
				Codes: []int32{0}, Contacts: []coreport.ContactData{{
					Username: "owner", Alias: stringPointer("alias"), Remark: stringPointer("remark"),
					Country: stringPointer("country"), Province: stringPointer("province"), City: stringPointer("city"),
					Signature: stringPointer("signature"), BigAvatarURL: stringPointer("large"), AvatarData: avatar,
				}},
				Tickets: []coreport.ContactTicket{{Username: stringPointer("owner"), Ticket: stringPointer("ticket")}},
			}, nil
		},
	}
	service := newChatroomService(t, core, &chatroomContactCore{}, true)
	if _, err := service.contacts.Apply(&contacttype.Contact{
		Username: "room@chatroom", Type: contacttype.TypeChatroom,
		Data: &contacttype.Contact_Chatroom{Chatroom: &contacttype.Chatroom{Owner: "owner"}},
	}); err != nil {
		t.Fatal(err)
	}
	members, err := service.Members(t.Context(), "room@chatroom")
	if err != nil || len(members) != 1 {
		t.Fatalf("Members() = (%v, %v)", members, err)
	}
	member := members[0]
	if member.GetChatroom() != "room@chatroom" || member.GetUsername() != "owner" || member.GetNickname() != "Owner" ||
		member.GetDisplayName() != "群昵称" || member.GetInviter() != "inviter" || member.GetAlias() != "alias" || member.GetRemark() != "remark" ||
		member.GetCountry() != "country" || member.GetProvince() != "province" || member.GetCity() != "city" || member.GetSignature() != "signature" ||
		member.GetAvatar().GetSmall() != "small" || member.GetAvatar().GetLarge() != "large" ||
		member.GetTicket() != "ticket" || member.GetRole() != chatroomtype.MemberRoleOwner {
		t.Fatalf("member public/business fields = %v", member)
	}
	avatar[0] = 9
	if member.GetAvatar().GetData()[0] != 1 {
		t.Fatal("member avatar aliases Core data")
	}
}

// TestMergeMemberDetailKeepsEmptyAvatar 验证明确空头像不被详情覆盖且补全保留空值存在性
func TestMergeMemberDetailKeepsEmptyAvatar(t *testing.T) {
	for _, test := range []struct {
		name   string // 用例名称
		avatar []byte // 名单明确提供的头像
		detail []byte // 联系人详情中的头像
	}{
		{name: "名单明确清空", avatar: []byte{}, detail: []byte{1}},
		{name: "详情明确清空", detail: []byte{}},
	} {
		t.Run(test.name, func(t *testing.T) {
			member := mergeMemberDetail(coreport.MemberData{AvatarData: test.avatar}, coreport.ContactData{AvatarData: test.detail})
			if member.AvatarData == nil || len(member.AvatarData) != 0 {
				t.Fatalf("merged avatar = %v, want explicit empty data", member.AvatarData)
			}
		})
	}
}

// TestInfoCompletesAnnouncement 验证联系人详情缺公告时用 HTTP 风格群详情补全
func TestInfoCompletesAnnouncement(t *testing.T) {
	core := &chatroomCore{info: func(_ context.Context, room string) (coreport.ChatroomInfo, error) {
		return coreport.ChatroomInfo{Chatroom: room, Announcement: stringPointer("公告")}, nil
	}}
	contacts := &chatroomContactCore{detail: func(_ context.Context, usernames []string) (coreport.ContactQueryResult, error) {
		return contactDetailResult(usernames[0], &coreport.ChatroomData{
			Owner: stringPointer("owner"), MemberCount: uint32Pointer(40),
		}), nil
	}}
	service := newChatroomService(t, core, contacts, true)
	group, err := service.Info(t.Context(), "room@chatroom")
	if err != nil {
		t.Fatalf("Info() error = %v", err)
	}
	if group.GetChatroom().GetAnnouncement() != "公告" || group.GetChatroom().GetOwner() != "owner" {
		t.Fatalf("Info() = %v", group)
	}
}

// TestAnnouncementAcceptsProjection 验证已检查业务状态的 HTTP 投影不要求 Raw
func TestAnnouncementAcceptsProjection(t *testing.T) {
	core := &chatroomCore{info: func(_ context.Context, room string) (coreport.ChatroomInfo, error) {
		return coreport.ChatroomInfo{Chatroom: room, Announcement: stringPointer("公告")}, nil
	}}
	service := newChatroomService(t, core, &chatroomContactCore{}, true)
	announcement, err := service.Announcement(t.Context(), "room@chatroom")
	if err != nil || announcement.GetContent() != "公告" {
		t.Fatalf("Announcement() = (%v, %v)", announcement, err)
	}
	if announcement.GetTimestamp() != nil || announcement.GetEditor() != "" {
		t.Fatalf("Announcement() fabricated optional fields: %v", announcement)
	}
}

// TestMembersChecksCompleteProjection 验证明确信息为空名单与缺失名单分别处理
func TestMembersChecksCompleteProjection(t *testing.T) {
	for _, test := range []struct {
		name    string                // 用例名称
		members []coreport.MemberData // Core 名单投影
		count   uint32                // Core 明确人数
		want    codes.Code            // 预期状态
	}{
		{name: "empty list", members: []coreport.MemberData{}, want: codes.OK},
		{name: "missing list", want: codes.Internal},
		{name: "incomplete list", members: []coreport.MemberData{}, count: 1, want: codes.Internal},
	} {
		t.Run(test.name, func(t *testing.T) {
			core := &chatroomCore{list: func(_ context.Context, room string) (coreport.ChatroomMembers, error) {
				return coreport.ChatroomMembers{
					Chatroom: room, Count: uint32Pointer(test.count), Members: test.members, Result: successfulBaseResult(),
				}, nil
			}}
			service := newChatroomService(t, core, &chatroomContactCore{}, true)
			members, err := service.Members(t.Context(), "room@chatroom")
			if status.Code(err) != test.want {
				t.Fatalf("Members() error = %v, want %s", err, test.want)
			}
			if err == nil && members == nil {
				t.Fatal("Members() returned nil for an explicit empty list")
			}
		})
	}
}

// TestRefreshForcesCoreQueries 验证已有完整缓存时仍查询 Core 并更新公告
func TestRefreshForcesCoreQueries(t *testing.T) {
	infoCalls, detailCalls := 0, 0
	core := &chatroomCore{info: func(_ context.Context, room string) (coreport.ChatroomInfo, error) {
		infoCalls++
		return coreport.ChatroomInfo{Chatroom: room, Announcement: stringPointer("新公告")}, nil
	}}
	contacts := &chatroomContactCore{detail: func(_ context.Context, usernames []string) (coreport.ContactQueryResult, error) {
		detailCalls++
		return contactDetailResult(usernames[0], &coreport.ChatroomData{
			Owner: stringPointer("owner"), MemberCount: uint32Pointer(41),
		}), nil
	}}
	service := newChatroomService(t, core, contacts, true)
	if _, err := service.contacts.Apply(&contacttype.Contact{
		Username: "room@chatroom", Type: contacttype.TypeChatroom,
		Data: &contacttype.Contact_Chatroom{Chatroom: &contacttype.Chatroom{Owner: "owner", MemberCount: 40, Announcement: "旧公告"}},
	}); err != nil {
		t.Fatal(err)
	}
	result, err := service.Refresh(t.Context(), "room@chatroom")
	if err != nil || result.Queried != 1 || result.Failed != 0 || infoCalls != 1 || detailCalls != 1 {
		t.Fatalf("Refresh() = (%+v, %v), calls: info=%d detail=%d", result, err, infoCalls, detailCalls)
	}
	group, err := service.contacts.Get("room@chatroom")
	if err != nil || group.GetChatroom().GetAnnouncement() != "新公告" || group.GetChatroom().GetMemberCount() != 41 {
		t.Fatalf("refreshed group = (%v, %v)", group, err)
	}
}
