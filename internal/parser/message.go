package parser

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/golemwx/frame/internal/cache"
	"github.com/golemwx/frame/internal/coreport"
	messagebusiness "github.com/golemwx/sdk/business/message"
	"github.com/golemwx/sdk/topic"
	chatroomtype "github.com/golemwx/sdk/types/chatroom"
	contacttype "github.com/golemwx/sdk/types/contact"
	eventtype "github.com/golemwx/sdk/types/event"
	messagetype "github.com/golemwx/sdk/types/message"
	"google.golang.org/protobuf/proto"
	"google.golang.org/protobuf/types/known/timestamppb"
)

// handleMessage 将 Core 同步消息转换为 SDK 消息并提交对应主题。
func (parser *Parser) handleMessage(ctx context.Context, input coreport.IncomingMessage) error {
	message, err := parser.message(ctx, input)
	if err != nil {
		return err
	}

	event := newEvent(message.GetType().GetTopic())
	event.Data = &eventtype.Event_Message{Message: message}
	return parser.publish(ctx, event)
}

// message 转换消息 ID、时间、方向和会话资料。
func (parser *Parser) message(ctx context.Context, input coreport.IncomingMessage) (*messagetype.Message, error) {
	id, err := messageID(input)
	if err != nil {
		return nil, err
	}
	if input.Sender == "" {
		return nil, errors.New("parser: 消息发送者不能为空")
	}
	if input.Raw == nil || input.Raw.CreateTime == nil {
		return nil, errors.New("parser: 消息缺少创建时间")
	}

	account, err := parser.account.Account()
	if err != nil {
		return nil, fmt.Errorf("parser: 获取当前账号资料: %w", err)
	}
	if account == nil || account.GetUsername() == "" {
		return nil, errors.New("parser: 当前账号尚未确认，无法判断消息方向")
	}

	direction := messagetype.DirectionInbound
	if input.Sender == account.GetUsername() {
		direction = messagetype.DirectionOutbound
	}
	if direction == messagetype.DirectionOutbound && input.Receiver == "" {
		return nil, errors.New("parser: 出站消息接收者不能为空")
	}

	timestamp := timestamppb.New(time.Unix(input.CreateTime, 0))
	if err := timestamp.CheckValid(); err != nil {
		return nil, fmt.Errorf("parser: 消息创建时间无效: %w", err)
	}

	result := &messagetype.Message{
		ID:        id,
		Direction: direction,
		Content:   input.Content,
		Raw:       input.Content,
		Timestamp: timestamp,
	}

	if direction == messagetype.DirectionOutbound {
		result.Sender = cloneContact(account)
		result.Receiver, err = parser.resolveContact(ctx, input.Receiver)
	} else {
		result.Sender, err = parser.resolveContact(ctx, input.Sender)
		if err == nil {
			result.Receiver, err = parser.optionalContact(ctx, input.Receiver, account)
		}
	}
	if err == nil && direction == messagetype.DirectionInbound && strings.HasSuffix(result.GetSender().GetUsername(), "@chatroom") {
		username := groupMessageSender(input.Content)
		result.Member, err = parser.resolveGroupMember(ctx, input, username)
		if username != "" {
			result.Content = groupMessageContent(input.Content)
		}
	}
	if err != nil {
		return nil, err
	}

	parsedInput := input
	parsedInput.Content = result.GetContent()
	setMessageTypeAndData(result, parsedInput)
	parseMessageContent(result, parsedInput)
	if err := parser.transcribeVoice(ctx, result, input); err != nil {
		return nil, err
	}
	formatMessageContent(result)

	return result, nil
}

// setMessageTypeAndData 按 Core 类型设置 SDK 类型和对应 oneof
func setMessageTypeAndData(message *messagetype.Message, input coreport.IncomingMessage) {
	var typeInfo *messagetype.Type
	switch input.Type {
	case messagebusiness.TypeAll.Code:
		typeInfo = &messagebusiness.TypeAll
	case messagebusiness.TypeText.Code:
		typeInfo = &messagebusiness.TypeText
		message.Data = &messagetype.Message_Text{
			Text: &messagetype.Text{Content: input.Content},
		}
	case messagebusiness.TypeHtml.Code:
		typeInfo = &messagebusiness.TypeHtml
	case messagebusiness.TypeImage.Code:
		typeInfo = &messagebusiness.TypeImage
	case messagebusiness.TypeFile.Code:
		typeInfo = &messagebusiness.TypeFile
		message.Data = &messagetype.Message_File{File: &messagetype.File{}}
	case messagebusiness.TypeFileAttach.Code:
		typeInfo = &messagebusiness.TypeFileAttach
		message.Data = &messagetype.Message_File{File: &messagetype.File{}}
	case messagebusiness.TypeFileNotify.Code:
		typeInfo = &messagebusiness.TypeFileNotify
		message.Data = &messagetype.Message_File{File: &messagetype.File{}}
	case messagebusiness.TypeVoice.Code:
		typeInfo = &messagebusiness.TypeVoice
	case messagebusiness.TypeVerify.Code:
		typeInfo = &messagebusiness.TypeVerify
	case messagebusiness.TypePossibleFriend.Code:
		typeInfo = &messagebusiness.TypePossibleFriend
	case messagebusiness.TypePersonalCard.Code:
		typeInfo = &messagebusiness.TypePersonalCard
	case messagebusiness.TypeVideo.Code:
		typeInfo = &messagebusiness.TypeVideo
	case messagebusiness.TypeEmoji.Code:
		typeInfo = &messagebusiness.TypeEmoji
	case messagebusiness.TypeLocation.Code:
		typeInfo = &messagebusiness.TypeLocation
	case messagebusiness.TypeAppCard.Code:
		typeInfo = &messagebusiness.TypeAppCard
		message.Data = &messagetype.Message_AppCard{
			AppCard: &messagetype.AppCard{XML: input.Content},
		}
	case messagebusiness.TypeLink.Code:
		typeInfo = &messagebusiness.TypeLink
		message.Data = &messagetype.Message_Link{Link: &messagetype.Link{}}
	case messagebusiness.TypeChatRecord.Code:
		typeInfo = &messagebusiness.TypeChatRecord
		message.Data = &messagetype.Message_Record{Record: &messagetype.Record{}}
	case messagebusiness.TypeNote.Code:
		typeInfo = &messagebusiness.TypeNote
		message.Data = &messagetype.Message_Note{Note: &messagetype.Note{}}
	case messagebusiness.TypeMiniProgram.Code:
		typeInfo = &messagebusiness.TypeMiniProgram
		message.Data = &messagetype.Message_MiniProgram{MiniProgram: &messagetype.MiniProgram{}}
	case messagebusiness.TypeFinder.Code:
		typeInfo = &messagebusiness.TypeFinder
		message.Data = &messagetype.Message_Finder{Finder: &messagetype.Finder{}}
	case messagebusiness.TypeMusic.Code:
		typeInfo = &messagebusiness.TypeMusic
		message.Data = &messagetype.Message_Music{Music: &messagetype.Music{}}
	case messagebusiness.TypeQuote.Code:
		typeInfo = &messagebusiness.TypeQuote
	case messagebusiness.TypeVOIP.Code:
		typeInfo = &messagebusiness.TypeVOIP
	case messagebusiness.TypeStatusNotify.Code:
		typeInfo = &messagebusiness.TypeStatusNotify
	case messagebusiness.TypeVOIPNotify.Code:
		typeInfo = &messagebusiness.TypeVOIPNotify
	case messagebusiness.TypeVOIPInvite.Code:
		typeInfo = &messagebusiness.TypeVOIPInvite
	case messagebusiness.TypeTinyVideo.Code:
		typeInfo = &messagebusiness.TypeTinyVideo
	case messagebusiness.TypeBusinessCard.Code:
		typeInfo = &messagebusiness.TypeBusinessCard
	case messagebusiness.TypeSystemNotify.Code:
		typeInfo = &messagebusiness.TypeSystemNotify
		message.Data = &messagetype.Message_System{System: &messagetype.System{}}
	case messagebusiness.TypeSystem.Code:
		typeInfo = &messagebusiness.TypeSystem
		message.Data = &messagetype.Message_System{System: &messagetype.System{}}
	case messagebusiness.TypeSystemTip.Code:
		typeInfo = &messagebusiness.TypeSystemTip
		message.Data = &messagetype.Message_System{System: &messagetype.System{}}
	default:
		typeInfo = &messagetype.Type{Code: input.Type, Topic: topic.MessageAll}
	}

	setMessageType(message, typeInfo)
}

// setMessageType 复制共享类型，避免消息对象持有可变全局类型
func setMessageType(message *messagetype.Message, typeInfo *messagetype.Type) {
	message.Type = proto.Clone(typeInfo).(*messagetype.Type)
}

// resolveContact 通过联系人缓存读取或按 username 回源补全资料。
func (parser *Parser) resolveContact(ctx context.Context, username string) (*contacttype.Contact, error) {
	if username == "" {
		return nil, errors.New("parser: 消息会话用户名不能为空")
	}

	contact, err := parser.contacts.Resolve(ctx, username)
	if err == nil {
		return contact, nil
	}
	if !errors.Is(err, cache.ErrNotFound) {
		return nil, fmt.Errorf("parser: 读取消息联系人 %q: %w", username, err)
	}

	return &contacttype.Contact{Username: username}, nil
}

// resolveGroupMember 从群消息正文前缀补充发言者资料。
func (parser *Parser) resolveGroupMember(
	ctx context.Context,
	input coreport.IncomingMessage,
	username string,
) (*chatroomtype.Member, error) {
	if username == "" {
		return nil, nil
	}

	member, err := parser.members.Get(input.Sender, username)
	if err == nil {
		return member, nil
	}
	if !errors.Is(err, cache.ErrNotFound) {
		return nil, fmt.Errorf("parser: 读取群 %q 成员 %q: %w", input.Sender, username, err)
	}

	contact, err := parser.contacts.Resolve(ctx, username)
	if errors.Is(err, cache.ErrNotFound) || errors.Is(err, cache.ErrLookupFailed) {
		return &chatroomtype.Member{Chatroom: input.Sender, DisplayName: username}, nil
	}
	if err != nil {
		return nil, fmt.Errorf("parser: 读取群 %q 发言者 %q: %w", input.Sender, username, err)
	}

	member = &chatroomtype.Member{
		Chatroom: input.Sender,
		Username: contact.GetUsername(),
		Nickname: contact.GetNickname(),
		Remark:   contact.GetRemark(),
		Alias:    contact.GetAlias(),
	}
	if _, err := parser.members.Apply(member); err != nil {
		return nil, fmt.Errorf("parser: 缓存群 %q 发言者 %q: %w", input.Sender, username, err)
	}
	return member, nil
}

// groupMessageSender 读取 Core 群消息正文首行的发言者 username。
func groupMessageSender(content string) string {
	line, _, hasBody := strings.Cut(content, "\n")
	if !hasBody {
		return ""
	}

	line = strings.TrimSpace(line)
	if !strings.HasSuffix(line, ":") {
		return ""
	}
	return strings.TrimSpace(strings.TrimSuffix(line, ":"))
}

// groupMessageContent 返回去掉 Core 群发言者前缀后的正文。
func groupMessageContent(content string) string {
	_, body, hasBody := strings.Cut(content, "\n")
	if !hasBody {
		return content
	}
	return body
}

// optionalContact 仅在 Core 提供接收者用户名时补充接收者资料。
func (parser *Parser) optionalContact(
	ctx context.Context,
	username string,
	account *contacttype.Contact,
) (*contacttype.Contact, error) {
	if username == "" {
		return nil, nil
	}
	if account != nil && username == account.GetUsername() {
		return cloneContact(account), nil
	}
	return parser.resolveContact(ctx, username)
}

// messageID 选择正有效的新消息 ID，缺少时回退到旧消息 ID。
func messageID(input coreport.IncomingMessage) (uint64, error) {
	if input.NewID > 0 {
		return uint64(input.NewID), nil
	}
	if input.ID > 0 {
		return uint64(input.ID), nil
	}
	return 0, errors.New("parser: 消息缺少有效 ID")
}

// cloneContact 复制账号资料，避免发布后与账号来源共享可变 protobuf。
func cloneContact(contact *contacttype.Contact) *contacttype.Contact {
	if contact == nil {
		return nil
	}
	return proto.Clone(contact).(*contacttype.Contact)
}
