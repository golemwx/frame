package app

import (
	"context"
	"fmt"
	"log/slog"
	"strings"

	"github.com/golemwx/frame/internal/cache"
	"github.com/golemwx/frame/internal/parser"
	eventtype "github.com/golemwx/sdk/types/event"
	messagetype "github.com/golemwx/sdk/types/message"
)

type messageLogPublisher struct {
	publisher parser.Publisher
	logger    *slog.Logger
	contacts  *cache.ContactCache
}

// Publish 先提交事件，再记录成功接纳的入站或出站消息摘要
func (publisher messageLogPublisher) Publish(ctx context.Context, event *eventtype.Event) error {
	if err := publisher.publisher.Publish(ctx, event); err != nil {
		return err
	}

	message := event.GetMessage()
	if message == nil || (message.GetDirection() != messagetype.DirectionInbound &&
		message.GetDirection() != messagetype.DirectionOutbound) {
		return nil
	}

	publisher.logger.InfoContext(ctx, formatMessageSummary(message, publisher.contacts))
	return nil
}

// formatMessageSummary 按联调模式的私聊和群聊格式生成消息摘要
func formatMessageSummary(message *messagetype.Message, contacts *cache.ContactCache) string {
	format := "私聊：%s -> %s: [%s] %s"
	sender := contactNickname(message.GetSender(), contacts)
	receiver := contactNickname(message.GetReceiver(), contacts)
	if strings.HasSuffix(message.GetSender().GetUsername(), "@chatroom") {
		format = "群聊：%s -> %s: [%s] %s"
		sender = memberNickname(message.GetMember())
		receiver = contactNickname(message.GetSender(), contacts)
	} else if strings.HasSuffix(message.GetReceiver().GetUsername(), "@chatroom") {
		format = "群聊：%s -> %s: [%s] %s"
	}

	messageType := message.GetType().GetDesc()
	if messageType == "" {
		messageType = message.GetType().GetTopic()
	}
	return fmt.Sprintf(format, sender, receiver, messageType, message.GetContent())
}
