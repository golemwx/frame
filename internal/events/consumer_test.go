package events

import (
	"context"
	"log/slog"
	"testing"

	"github.com/golemwx/frame/internal/plugins"
	chatroomtype "github.com/golemwx/sdk/types/chatroom"
	contacttype "github.com/golemwx/sdk/types/contact"
	eventtype "github.com/golemwx/sdk/types/event"
	messagetype "github.com/golemwx/sdk/types/message"
)

type countingSessions struct {
	calls int
}

func (sessions *countingSessions) SessionHolder(string) string {
	sessions.calls++
	return "holder"
}

// TestConsumeChecksLeaseOnlyForMessages 验证 Frame 只为消息事件检查会话租约
func TestConsumeChecksLeaseOnlyForMessages(t *testing.T) {
	dispatcher := &Dispatcher{logger: slog.Default()}
	routes := []plugins.Route{{ID: "other"}}
	sessions := &countingSessions{}

	dispatcher.consume(context.Background(), &eventtype.Event{
		Data: &eventtype.Event_ChatroomUpdated{ChatroomUpdated: &chatroomtype.Updated{
			After: &contacttype.Contact{Username: "room"},
		}},
	}, routes, sessions)
	if sessions.calls != 0 {
		t.Fatalf("群资料事件触发租约查询 %d 次，期望 0 次", sessions.calls)
	}

	dispatcher.consume(context.Background(), &eventtype.Event{
		Data: &eventtype.Event_Message{Message: &messagetype.Message{
			Direction: messagetype.DirectionInbound,
			Sender:    &contacttype.Contact{Username: "room"},
		}},
	}, routes, sessions)
	if sessions.calls != 1 {
		t.Fatalf("消息事件触发租约查询 %d 次，期望 1 次", sessions.calls)
	}
}
