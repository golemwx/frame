package events

import (
	eventtype "github.com/golemwx/sdk/types/event"
	messagetype "github.com/golemwx/sdk/types/message"
)

// messageConversation 提取消息事件对应的会话目标
func messageConversation(event *eventtype.Event) string {
	if event == nil || event.GetMessage() == nil {
		return ""
	}
	message := event.GetMessage()
	if conversation := message.GetSystem().GetRevoke().GetConversation(); conversation != "" {
		return conversation
	}
	if conversation := message.GetPat().GetConversation(); conversation != "" {
		return conversation
	}
	if message.GetDirection() == messagetype.DirectionOutbound {
		return message.GetReceiver().GetUsername()
	}
	return message.GetSender().GetUsername()
}

// acceptsMessageDirection 判断消息事件是否符合插件订阅方向
func acceptsMessageDirection(event *eventtype.Event, subscriptionDirection messagetype.Direction) bool {
	if event == nil || event.GetMessage() == nil {
		return true
	}

	messageDirection := event.GetMessage().GetDirection()
	switch subscriptionDirection {
	case messagetype.DirectionUnspecified, messagetype.DirectionInbound:
		return messageDirection == messagetype.DirectionInbound
	case messagetype.DirectionOutbound:
		return messageDirection == messagetype.DirectionOutbound
	case messagetype.DirectionMutual:
		return messageDirection == messagetype.DirectionInbound || messageDirection == messagetype.DirectionOutbound
	default:
		return false
	}
}
