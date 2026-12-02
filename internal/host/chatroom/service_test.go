package chatroom

import (
	"context"
	"io"
	"log/slog"
	"testing"

	"github.com/golemwx/frame/internal/cache"
	"github.com/golemwx/frame/internal/coreport"
	chatroomtype "github.com/golemwx/sdk/types/chatroom"
	contacttype "github.com/golemwx/sdk/types/contact"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

// TestAddMembersSelectsByFreshCount 验证人数边界使用当次 Core 查询
func TestAddMembersSelectsByFreshCount(t *testing.T) {
	for _, test := range []struct {
		name       string  // 用例名称
		count      *uint32 // Core 明确返回的人数
		wantAdd    int     // 预期添加次数
		wantInvite int     // 预期邀请次数
	}{
		{name: "39 members", count: uint32Pointer(39), wantAdd: 1},
		{name: "40 members", count: uint32Pointer(40), wantAdd: 1},
		{name: "41 members", count: uint32Pointer(41), wantInvite: 1},
	} {
		t.Run(test.name, func(t *testing.T) {
			core := &chatroomCore{
				add: func(context.Context, string, []string) (coreport.ChatroomOperationResult, error) {
					return coreport.ChatroomOperationResult{Items: []coreport.ItemResult{{Username: "alice"}}, Result: successfulBaseResult()}, nil
				},
				invite: func(context.Context, string, []string) (coreport.ChatroomOperationResult, error) {
					return coreport.ChatroomOperationResult{Result: successfulBaseResult()}, nil
				},
			}
			contacts := &chatroomContactCore{detail: func(_ context.Context, usernames []string) (coreport.ContactQueryResult, error) {
				if len(usernames) != 1 || usernames[0] != "room@chatroom" {
					t.Fatalf("Contact.Detail usernames = %v", usernames)
				}
				return contactDetailResult("room@chatroom", &coreport.ChatroomData{MemberCount: test.count}), nil
			}}
			service := newChatroomService(t, core, contacts, true)
			if err := service.AddMembers(t.Context(), "room@chatroom", []string{"alice"}); err != nil {
				t.Fatalf("AddMembers() error = %v", err)
			}
			if core.addCalls != test.wantAdd || core.inviteCalls != test.wantInvite {
				t.Fatalf("AddMembers selected add=%d invite=%d, want add=%d invite=%d", core.addCalls, core.inviteCalls, test.wantAdd, test.wantInvite)
			}
		})
	}
}

// TestAddMembersRequiresFreshMemberCount 验证人数未确认时不执行添加或邀请
func TestAddMembersRequiresFreshMemberCount(t *testing.T) {
	core := &chatroomCore{}
	contacts := &chatroomContactCore{detail: func(context.Context, []string) (coreport.ContactQueryResult, error) {
		return contactDetailResult("room@chatroom", &coreport.ChatroomData{}), nil
	}}
	service := newChatroomService(t, core, contacts, true)
	if err := service.AddMembers(t.Context(), "room@chatroom", []string{"alice"}); status.Code(err) != codes.FailedPrecondition {
		t.Fatalf("AddMembers() error = %v, want FailedPrecondition", err)
	}
	if core.addCalls != 0 || core.inviteCalls != 0 {
		t.Fatalf("AddMembers executed write before count: add=%d invite=%d", core.addCalls, core.inviteCalls)
	}
}

// TestMembersRequiresCompleteListAndAssignsOnlyConfirmedOwner 验证完整名单、群主角色与返回副本
func TestMembersRequiresCompleteListAndAssignsOnlyConfirmedOwner(t *testing.T) {
	core := &chatroomCore{list: func(_ context.Context, room string) (coreport.ChatroomMembers, error) {
		if room != "room@chatroom" {
			t.Fatalf("ListMembers room = %q", room)
		}
		entry := coreport.MemberData{Room: room, Username: "owner", Nickname: stringPointer("Owner")}
		return coreport.ChatroomMembers{
			Raw:      &coreport.RoomMembersData{Result: &coreport.RoomMemberList{Count: uint32Pointer(1), List: []*coreport.RoomMemberEntry{{Username: stringPointer("owner")}}}},
			Chatroom: room, Count: uint32Pointer(1), Members: []coreport.MemberData{entry}, Result: successfulBaseResult(),
		}, nil
	}}
	service := newChatroomService(t, core, &chatroomContactCore{}, true)
	if _, err := service.contacts.Apply(&contacttype.Contact{
		Username: "room@chatroom", Type: contacttype.TypeChatroom,
		Data: &contacttype.Contact_Chatroom{Chatroom: &contacttype.Chatroom{Owner: "owner", MemberCount: 1, Announcement: ""}},
	}); err != nil {
		t.Fatal(err)
	}
	members, err := service.Members(t.Context(), "room@chatroom")
	if err != nil {
		t.Fatalf("Members() error = %v", err)
	}
	if len(members) != 1 || members[0].GetRole() != chatroomtype.MemberRoleOwner {
		t.Fatalf("Members() = %+v", members)
	}
	members[0].Nickname = "mutated"
	cached, err := service.members.Get("room@chatroom", "owner")
	if err != nil || cached.GetNickname() != "Owner" {
		t.Fatalf("MemberCache returned alias: (%+v, %v)", cached, err)
	}
}

// TestMembersRejectsDetailFailureCodes 验证详情投影不掩盖独立失败码且不写入缓存
func TestMembersRejectsDetailFailureCodes(t *testing.T) {
	core := &chatroomCore{
		list: func(_ context.Context, room string) (coreport.ChatroomMembers, error) {
			return coreport.ChatroomMembers{
				Chatroom: room, Count: uint32Pointer(2),
				Members: []coreport.MemberData{{Room: room, Username: "alice"}, {Room: room, Username: "bob"}},
				Result:  successfulBaseResult(),
			}, nil
		},
		memberDetail: func(_ context.Context, room string, usernames []string) (coreport.ContactQueryResult, error) {
			if len(usernames) != 2 || usernames[0] != "alice" || usernames[1] != "bob" {
				t.Fatalf("MemberDetail usernames = %v", usernames)
			}
			return coreport.ContactQueryResult{
				Raw: &coreport.ContactQueryData{BaseResponse: &coreport.BaseResponseData{Code: int32Pointer(0)}},
				Items: []coreport.ContactItem{{
					Contact: &coreport.ContactData{Username: "alice"},
					Result:  coreport.ItemResult{Username: "alice"},
				}},
				Codes: []int32{0, -1},
			}, nil
		},
	}
	service := newChatroomService(t, core, &chatroomContactCore{}, true)
	if _, err := service.Members(t.Context(), "room@chatroom"); status.Code(err) != codes.Unknown {
		t.Fatalf("Members() error = %v, want Unknown", err)
	}
	if service.members.Loaded("room@chatroom") {
		t.Fatal("Members() marked an incomplete member list as loaded")
	}
}

// TestCreateKeepsUnknownMembers 验证创建群保留失败与未确认成员
func TestCreateKeepsUnknownMembers(t *testing.T) {
	core := &chatroomCore{create: func(_ context.Context, usernames []string) (coreport.ChatroomCreateResult, error) {
		return coreport.ChatroomCreateResult{
			Raw:      &coreport.RoomCreateData{Chatroom: &coreport.StringValue{Value: "new@chatroom"}},
			Chatroom: "new@chatroom", Contact: &coreport.ContactData{Username: "new@chatroom"},
			Items: []coreport.ItemResult{{Username: usernames[0], Code: -1}}, Result: successfulBaseResult(),
		}, nil
	}}
	service := newChatroomService(t, core, &chatroomContactCore{}, true)
	result, err := service.Create(t.Context(), []string{"alice", "bob"})
	if err != nil {
		t.Fatalf("Create() error = %v", err)
	}
	if result.GetChatroom().GetUsername() != "new@chatroom" || len(result.GetFailedMembers()) != 1 || result.GetFailedMembers()[0] != "alice" || len(result.GetUnconfirmedMembers()) != 1 || result.GetUnconfirmedMembers()[0] != "bob" {
		t.Fatalf("Create() result = %+v", result)
	}
	if len(service.contacts.List()) != 0 {
		t.Fatal("Create() updated ContactCache before a sync notification")
	}
}

// newChatroomService 创建带人工依赖的群聊测试服务
func newChatroomService(t *testing.T, core *chatroomCore, contactsCore *chatroomContactCore, ready bool) *Service {
	t.Helper()
	service, err := New(Dependencies{
		Core: core, ContactCore: contactsCore, Contacts: cache.NewContactCacheWithCore(contactsCore),
		Members: cache.NewMemberCache(), State: chatroomState(ready), Logger: slog.New(slog.NewTextHandler(io.Discard, nil)),
	})
	if err != nil {
		t.Fatal(err)
	}
	return service
}

// chatroomState 提供测试就绪状态
type chatroomState bool

// Account 返回测试账号资料
func (chatroomState) Account() (*contacttype.Contact, error) {
	return &contacttype.Contact{Username: "self"}, nil
}

// Ready 返回测试指定的就绪状态
func (state chatroomState) Ready() bool { return bool(state) }

// chatroomCore 提供人工群聊响应
type chatroomCore struct {
	coreport.Chatroom                                                              // 未在本用例调用的 Core 能力
	info              func(context.Context, string) (coreport.ChatroomInfo, error) // 群详情回调
	// 添加成员回调
	add func(context.Context, string, []string) (coreport.ChatroomOperationResult, error)
	// 邀请成员回调
	invite       func(context.Context, string, []string) (coreport.ChatroomOperationResult, error)
	list         func(context.Context, string) (coreport.ChatroomMembers, error)              // 列表查询回调
	memberDetail func(context.Context, string, []string) (coreport.ContactQueryResult, error) // 成员详情回调
	// 创建群回调
	create      func(context.Context, []string) (coreport.ChatroomCreateResult, error)
	addCalls    int // 添加操作调用次数
	inviteCalls int // 邀请操作调用次数
}

// Info 执行测试群详情回调
func (core *chatroomCore) Info(ctx context.Context, room string) (coreport.ChatroomInfo, error) {
	if core.info != nil {
		return core.info(ctx, room)
	}
	return coreport.ChatroomInfo{}, nil
}

// QRCode 返回测试二维码响应
func (*chatroomCore) QRCode(context.Context, string) (coreport.QRCodeResult, error) {
	return coreport.QRCodeResult{}, nil
}

// ListMembers 执行测试群成员查询回调
func (core *chatroomCore) ListMembers(ctx context.Context, room string) (coreport.ChatroomMembers, error) {
	return core.list(ctx, room)
}

// MemberDetail 返回测试成员详情响应
func (core *chatroomCore) MemberDetail(ctx context.Context, room string, usernames []string) (coreport.ContactQueryResult, error) {
	if core.memberDetail != nil {
		return core.memberDetail(ctx, room, usernames)
	}
	return coreport.ContactQueryResult{Raw: &coreport.ContactQueryData{BaseResponse: &coreport.BaseResponseData{Code: int32Pointer(0)}}}, nil
}

// Create 执行测试创建群回调
func (core *chatroomCore) Create(ctx context.Context, usernames []string) (coreport.ChatroomCreateResult, error) {
	return core.create(ctx, usernames)
}

// AddMembers 执行测试添加成员回调
func (core *chatroomCore) AddMembers(ctx context.Context, room string, usernames []string) (coreport.ChatroomOperationResult, error) {
	core.addCalls++
	return core.add(ctx, room, usernames)
}

// InviteMembers 执行测试邀请成员回调
func (core *chatroomCore) InviteMembers(ctx context.Context, room string, usernames []string) (coreport.ChatroomOperationResult, error) {
	core.inviteCalls++
	return core.invite(ctx, room, usernames)
}

// RemoveMembers 返回测试成员移除结果
func (*chatroomCore) RemoveMembers(context.Context, string, []string) (coreport.ChatroomOperationResult, error) {
	return coreport.ChatroomOperationResult{}, nil
}

// AddAdmins 返回测试管理员设置结果
func (*chatroomCore) AddAdmins(context.Context, string, []string) (coreport.OperationResult, error) {
	return successfulBaseResult(), nil
}

// RemoveAdmins 返回测试管理员移除结果
func (*chatroomCore) RemoveAdmins(context.Context, string, []string) (coreport.OperationResult, error) {
	return successfulBaseResult(), nil
}

// TransferOwner 返回测试群主转交结果
func (*chatroomCore) TransferOwner(context.Context, string, string) (coreport.OperationResult, error) {
	return successfulBaseResult(), nil
}

// SetName 返回测试群名设置结果
func (*chatroomCore) SetName(context.Context, string, string) (coreport.OperationResult, error) {
	return successfulBaseResult(), nil
}

// SetRemark 返回测试备注设置结果
func (*chatroomCore) SetRemark(context.Context, string, string) (coreport.OperationResult, error) {
	return successfulBaseResult(), nil
}

// SetAnnouncement 返回测试公告提交结果
func (*chatroomCore) SetAnnouncement(context.Context, string, string, uint32) (coreport.OperationResult, error) {
	return successfulBaseResult(), nil
}

// SetDisplayName 返回测试群昵称设置结果
func (*chatroomCore) SetDisplayName(context.Context, string, string) (coreport.OperationResult, error) {
	return successfulBaseResult(), nil
}

// SetSavedToContacts 返回测试群保存设置结果
func (*chatroomCore) SetSavedToContacts(context.Context, string, bool) (coreport.OperationResult, error) {
	return successfulBaseResult(), nil
}

// Quit 返回测试退群操作结果
func (*chatroomCore) Quit(context.Context, string) (coreport.OperationResult, error) {
	return successfulBaseResult(), nil
}

// chatroomContactCore 提供人工群联系人详情
type chatroomContactCore struct {
	coreport.Contact                                                                      // 未在本用例调用的 Core 能力
	detail           func(context.Context, []string) (coreport.ContactQueryResult, error) // 联系人详情回调
}

// Detail 执行测试联系人详情回调
func (core *chatroomContactCore) Detail(ctx context.Context, usernames []string) (coreport.ContactQueryResult, error) {
	if core.detail != nil {
		return core.detail(ctx, usernames)
	}
	return coreport.ContactQueryResult{}, nil
}

// SetRemark 返回测试备注设置结果
func (*chatroomContactCore) SetRemark(context.Context, string, string) (coreport.OperationResult, error) {
	return successfulBaseResult(), nil
}

// contactDetailResult 构造测试群联系人详情
func contactDetailResult(room string, group *coreport.ChatroomData) coreport.ContactQueryResult {
	return coreport.ContactQueryResult{
		Raw:      &coreport.ContactQueryData{},
		Contacts: []coreport.ContactData{{Username: room, Chatroom: group}},
		Codes:    []int32{0},
	}
}

// successfulBaseResult 构造明确成功的基础业务结果
func successfulBaseResult() coreport.OperationResult {
	return coreport.OperationResult{BaseResponse: &coreport.BaseResponseData{Code: int32Pointer(0)}}
}

// int32Pointer 创建有符号数值指针
func int32Pointer(value int32) *int32 { return &value }

// stringPointer 创建字符串指针
func stringPointer(value string) *string { return &value }

// uint32Pointer 创建无符号数值指针
func uint32Pointer(value uint32) *uint32 { return &value }
