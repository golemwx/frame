package events

import (
	"testing"

	eventtype "github.com/golemwx/sdk/types/event"
	messagetype "github.com/golemwx/sdk/types/message"
)

// TestAcceptsMessageDirection 验证订阅方向控制入站和出站消息投递
func TestAcceptsMessageDirection(t *testing.T) {
	tests := []struct {
		name                  string
		eventDirection        messagetype.Direction
		subscriptionDirection messagetype.Direction
		want                  bool
		nonMessage            bool
	}{
		{name: "空方向默认接收入站", eventDirection: messagetype.DirectionInbound, want: true},
		{name: "空方向忽略出站", eventDirection: messagetype.DirectionOutbound},
		{name: "入站订阅接收入站", eventDirection: messagetype.DirectionInbound, subscriptionDirection: messagetype.DirectionInbound, want: true},
		{name: "入站订阅忽略出站", eventDirection: messagetype.DirectionOutbound, subscriptionDirection: messagetype.DirectionInbound},
		{name: "出站订阅接收出站", eventDirection: messagetype.DirectionOutbound, subscriptionDirection: messagetype.DirectionOutbound, want: true},
		{name: "出站订阅忽略入站", eventDirection: messagetype.DirectionInbound, subscriptionDirection: messagetype.DirectionOutbound},
		{name: "双向订阅接收入站", eventDirection: messagetype.DirectionInbound, subscriptionDirection: messagetype.DirectionMutual, want: true},
		{name: "双向订阅接收出站", eventDirection: messagetype.DirectionOutbound, subscriptionDirection: messagetype.DirectionMutual, want: true},
		{name: "双向订阅不接收未知方向", eventDirection: messagetype.DirectionUnspecified, subscriptionDirection: messagetype.DirectionMutual},
		{name: "非消息事件不受方向限制", subscriptionDirection: messagetype.DirectionOutbound, want: true, nonMessage: true},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			event := &eventtype.Event{}
			if !test.nonMessage {
				event.Data = &eventtype.Event_Message{Message: &messagetype.Message{Direction: test.eventDirection}}
			}
			if got := acceptsMessageDirection(event, test.subscriptionDirection); got != test.want {
				t.Fatalf("acceptsMessageDirection() = %t，期望 %t", got, test.want)
			}
		})
	}
}
