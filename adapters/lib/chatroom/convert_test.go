package chatroom

import (
	"testing"

	basev3 "github.com/golemwx/core/proto/generate/base/v3"
	contactv3 "github.com/golemwx/core/proto/generate/contact/v3"
	"google.golang.org/protobuf/types/known/wrapperspb"
)

// TestFullMembersPresence 验证名单外壳缺失与明确空名单不同
func TestFullMembersPresence(t *testing.T) {
	missing := projectMembers(convertRoomMembersData(&contactv3.ListMembersResponse{}))
	if missing.Raw.Result != nil || missing.Members != nil || missing.Count != nil {
		t.Fatal("缺失名单被当成完整空名单")
	}
	raw := &contactv3.ListMembersResponse{Chatroom: new("room@chatroom"), Result: &contactv3.ListMembersResponseResult{Count: new(uint32(0)), List: []*contactv3.ListMembersResponseResultMemberInfo{}}}
	result := projectMembers(convertRoomMembersData(raw))
	if result.Raw.Result == nil || result.Count == nil || *result.Count != 0 || result.Members == nil {
		t.Fatal("明确空名单存在性丢失")
	}
}

// TestCreatePartialFailure 验证真实群标识、空主题与成员混合状态
func TestCreatePartialFailure(t *testing.T) {
	response := &contactv3.CreateChatroomResponse{BaseResponse: &basev3.BaseResponse{Code: new(int32(0))}, Chatroom: wrapperspb.String("actual@chatroom"), Topic: wrapperspb.String(""),
		MemberList: []*contactv3.Member{{Username: wrapperspb.String("ok"), Status: new(uint32(0))}, {Username: wrapperspb.String("failed"), Status: new(uint32(4))}}}
	result := projectCreate(convertRoomCreateData(response))
	if result.Chatroom != "actual@chatroom" || result.Topic == nil || *result.Topic != "" || len(result.Items) != 2 || result.Items[1].Code != 4 {
		t.Fatalf("创建投影错误: %+v", result)
	}
	if result.Contact == nil || result.Contact.ContactType != nil || result.Members[0].Flags != nil {
		t.Fatal("生成了不存在的联系人分类或成员角色标志")
	}
}
