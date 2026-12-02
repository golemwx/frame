package chatroom

import (
	"context"
	"testing"

	"github.com/golemwx/frame/internal/coreport"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

// TestAddMembersStopsAfterQueryCancellation 验证查询期间取消不会继续执行成员写操作
func TestAddMembersStopsAfterQueryCancellation(t *testing.T) {
	ctx, cancel := context.WithCancel(t.Context())
	defer cancel()

	core := &chatroomCore{}
	contacts := &chatroomContactCore{detail: func(context.Context, []string) (coreport.ContactQueryResult, error) {
		cancel()
		return contactDetailResult("room@chatroom", &coreport.ChatroomData{MemberCount: uint32Pointer(40)}), nil
	}}
	service := newChatroomService(t, core, contacts, true)
	err := service.AddMembers(ctx, "room@chatroom", []string{"alice"})
	if status.Code(err) != codes.Canceled || core.addCalls != 0 || core.inviteCalls != 0 {
		t.Fatalf("AddMembers() error = %v, add=%d invite=%d", err, core.addCalls, core.inviteCalls)
	}
}
