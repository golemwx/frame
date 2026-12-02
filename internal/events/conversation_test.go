package events

import (
	"testing"

	contacttype "github.com/golemwx/sdk/types/contact"
	eventtype "github.com/golemwx/sdk/types/event"
	messagetype "github.com/golemwx/sdk/types/message"
)

// TestMessageConversation 验证消息会话目标与 SDK 消费端规则一致
func TestMessageConversation(t *testing.T) {
	tests := []struct {
		name  string
		event *eventtype.Event
		want  string
	}{
		{
			name: "撤回消息使用会话",
			event: messageEventWithPayload(&messagetype.Message{Data: &messagetype.Message_System{System: &messagetype.System{
				Data: &messagetype.System_Revoke{Revoke: &messagetype.Revoke{Conversation: "revoke-room"}},
			}}}),
			want: "revoke-room",
		},
		{
			name:  "拍一拍使用会话",
			event: messageEventWithPayload(&messagetype.Message{Data: &messagetype.Message_Pat{Pat: &messagetype.Pat{Conversation: "pat-room"}}}),
			want:  "pat-room",
		},
		{
			name: "出站使用接收者",
			event: &eventtype.Event{Data: &eventtype.Event_Message{Message: &messagetype.Message{
				Direction: messagetype.DirectionOutbound,
				Receiver:  &contacttype.Contact{Username: "receiver"},
			}}},
			want: "receiver",
		},
		{
			name: "入站使用发送者",
			event: &eventtype.Event{Data: &eventtype.Event_Message{Message: &messagetype.Message{
				Direction: messagetype.DirectionInbound,
				Sender:    &contacttype.Contact{Username: "sender"},
			}}},
			want: "sender",
		},
		{name: "空事件", want: ""},
		{name: "空消息载荷", event: &eventtype.Event{Data: &eventtype.Event_Message{}}, want: ""},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			if got := messageConversation(test.event); got != test.want {
				t.Fatalf("messageConversation() = %q，期望 %q", got, test.want)
			}
		})
	}
}

// messageEventWithPayload 构造指定消息载荷的事件
func messageEventWithPayload(message *messagetype.Message) *eventtype.Event {
	return &eventtype.Event{Data: &eventtype.Event_Message{Message: message}}
}
