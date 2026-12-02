package message

import (
	"crypto/rand"

	messagebusiness "github.com/golemwx/sdk/business/message"
	"github.com/golemwx/sdk/topic"
	contacttype "github.com/golemwx/sdk/types/contact"
	eventtype "github.com/golemwx/sdk/types/event"
	messagetype "github.com/golemwx/sdk/types/message"
	"google.golang.org/protobuf/proto"
	"google.golang.org/protobuf/types/known/timestamppb"
)

// sentEvent 根据成功回执构造出站消息事件
func sentEvent(input *messagetype.Message, account *contacttype.Contact, receipt *messagetype.Receipt) *eventtype.Event {
	message := proto.Clone(input).(*messagetype.Message)
	message.ID = receipt.GetID()
	message.Direction = messagetype.DirectionOutbound
	message.Sender = proto.Clone(account).(*contacttype.Contact)
	message.Receiver = &contacttype.Contact{Username: input.GetReceiver().GetUsername()}
	message.Member = nil
	message.Timestamp = cloneTimestamp(receipt.GetTimestamp())

	messageType, eventTopic := sentType(message)
	message.Type = messageType
	if pat := message.GetPat(); pat != nil {
		pat.Conversation = message.GetReceiver().GetUsername()
		pat.From = account.GetUsername()
	}
	if text := message.GetText(); text != nil && message.Content == "" {
		message.Content = text.GetContent()
		if message.Raw == "" {
			message.Raw = message.Content
		}
	}

	return &eventtype.Event{
		ID: rand.Text(), Topic: eventTopic, Timestamp: timestamppb.Now(),
		Data: &eventtype.Event_Message{Message: message},
	}
}

// sentType 返回 SDK 消息的规范类型与事件主题
func sentType(message *messagetype.Message) (*messagetype.Type, string) {
	var messageType *messagetype.Type
	switch message.GetData().(type) {
	case *messagetype.Message_Text:
		messageType = &messagebusiness.TypeText
		if message.GetQuote() != nil {
			messageType = &messagebusiness.TypeQuote
		} else if message.GetType().GetCode() == messagebusiness.TypeHtml.Code {
			messageType = &messagebusiness.TypeHtml
		}
	case *messagetype.Message_Image:
		messageType = &messagebusiness.TypeImage
	case *messagetype.Message_File:
		messageType = &messagebusiness.TypeFile
		if message.GetType().GetCode() == messagebusiness.TypeFileAttach.Code {
			messageType = &messagebusiness.TypeFileAttach
		}
	case *messagetype.Message_Voice:
		messageType = &messagebusiness.TypeVoice
	case *messagetype.Message_NameCard:
		messageType = &messagebusiness.TypePersonalCard
	case *messagetype.Message_Video:
		messageType = &messagebusiness.TypeVideo
	case *messagetype.Message_Emoji:
		messageType = &messagebusiness.TypeEmoji
	case *messagetype.Message_Position:
		messageType = &messagebusiness.TypeLocation
	case *messagetype.Message_AppCard:
		messageType = &messagebusiness.TypeAppCard
	case *messagetype.Message_Link:
		messageType = &messagebusiness.TypeLink
	case *messagetype.Message_Record:
		messageType = &messagebusiness.TypeChatRecord
	case *messagetype.Message_Note:
		messageType = &messagebusiness.TypeNote
	case *messagetype.Message_Music:
		messageType = &messagebusiness.TypeMusic
	case *messagetype.Message_Pat:
		return nil, topic.MessagePat
	default:
		return nil, ""
	}

	return proto.Clone(messageType).(*messagetype.Type), messageType.Topic
}

// cloneTimestamp 复制可选时间戳以隔离回执与事件
func cloneTimestamp(timestamp *timestamppb.Timestamp) *timestamppb.Timestamp {
	if timestamp == nil {
		return nil
	}
	return proto.Clone(timestamp).(*timestamppb.Timestamp)
}
