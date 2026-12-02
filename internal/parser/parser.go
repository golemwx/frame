package parser

import (
	"context"
	"crypto/rand"
	"errors"
	"fmt"
	"reflect"

	"github.com/golemwx/frame/internal/cache"
	"github.com/golemwx/frame/internal/coreport"
	"github.com/golemwx/frame/internal/host"
	contacttype "github.com/golemwx/sdk/types/contact"
	eventtype "github.com/golemwx/sdk/types/event"
	"google.golang.org/protobuf/types/known/timestamppb"
)

// Publisher 是 parser 与 SDK 事件入口共用的发布契约
type Publisher = host.Publisher

// AccountSource 提供本次运行已经确认的账号资料
type AccountSource interface {
	Account() (*contacttype.Contact, error)
}

// VoiceTranscriber 提供 Core 语音转写能力，不依赖具体接入方式
type VoiceTranscriber interface {
	TranscribeVoice(context.Context, coreport.VoiceTranscribeParams) (string, error)
}

// Parser 解析 Core 同步事件并发布 SDK 业务事件
type Parser struct {
	contacts  *cache.ContactCache // 联系人和群资料缓存
	members   *cache.MemberCache  // 群成员关系缓存
	publisher Publisher           // 统一 SDK 事件入口
	account   AccountSource       // 当前运行账号来源
	voice     VoiceTranscriber    // Core 语音转写接口
}

// New 创建同步事件解析器并注入 Core 语音转写能力
func New(
	contacts *cache.ContactCache,
	members *cache.MemberCache,
	publisher Publisher,
	account AccountSource,
	voice VoiceTranscriber,
) (*Parser, error) {
	if contacts == nil {
		return nil, errors.New("parser: 联系人缓存不能为空")
	}
	if members == nil {
		return nil, errors.New("parser: 群成员缓存不能为空")
	}
	if isNilDependency(publisher) {
		return nil, errors.New("parser: 事件发布器不能为空")
	}
	if isNilDependency(account) {
		return nil, errors.New("parser: 账号来源不能为空")
	}
	if isNilDependency(voice) {
		return nil, errors.New("parser: 语音转写接口不能为空")
	}

	return &Parser{
		contacts:  contacts,
		members:   members,
		publisher: publisher,
		account:   account,
		voice:     voice,
	}, nil
}

// Handle 分派并处理一条 Core 同步事件
func (parser *Parser) Handle(ctx context.Context, input coreport.Event) error {
	if parser == nil {
		return errors.New("parser: 解析器不能为空")
	}
	if ctx == nil {
		return errors.New("parser: 事件上下文不能为空")
	}
	if err := ctx.Err(); err != nil {
		return err
	}
	if err := validateInput(input); err != nil {
		return err
	}

	switch input.Kind {
	case coreport.EventNewMessage:
		return parser.handleMessage(ctx, *input.Message)
	case coreport.EventModifyUserInfo:
		return parser.handleUserUpdate(ctx, *input.User)
	case coreport.EventModifyContact:
		return parser.handleContact(ctx, *input.Contact)
	case coreport.EventDeleteContact:
		return parser.handleContactDeletion(ctx, *input.DeletedContact)
	case coreport.EventModifyUserAvatar:
		return parser.handleUserAvatar(ctx, *input.Avatar)
	case coreport.EventFunctionSwitch:
		// 功能开关没有对应的 SDK 联系人字段或业务事件
		return nil
	case coreport.EventUserInfoExtend:
		return parser.handleUserExtend(ctx, *input.UserExtend)
	case coreport.EventModifyChatroomMember:
		return parser.handleMemberUpdate(ctx, *input.Member)
	case coreport.EventQuitChatroom:
		return parser.handleMemberQuit(ctx, *input.MemberQuit)
	case coreport.EventModifyChatroomMemberDisplayName:
		return parser.handleMemberDisplayName(ctx, *input.MemberDisplayName)
	}

	return fmt.Errorf("parser: Core 同步事件 %q 没有处理分支", input.Kind)
}

// newEvent 创建带唯一 ID 和形成时间的 SDK 事件
func newEvent(topic string) *eventtype.Event {
	return &eventtype.Event{
		ID:        rand.Text(),
		Topic:     topic,
		Timestamp: timestamppb.Now(),
	}
}

// publish 将已形成的 SDK 事件提交给统一入口
func (parser *Parser) publish(ctx context.Context, event *eventtype.Event) error {
	if parser == nil || isNilDependency(parser.publisher) {
		return fmt.Errorf("parser: 事件发布器不可用")
	}
	if ctx == nil {
		return fmt.Errorf("parser: 事件上下文不能为空")
	}
	if event == nil {
		return fmt.Errorf("parser: 不能发布空事件")
	}
	if err := ctx.Err(); err != nil {
		return err
	}
	if err := parser.publisher.Publish(ctx, event); err != nil {
		return fmt.Errorf("parser: 发布主题 %q 失败: %w", event.GetTopic(), err)
	}
	return nil
}

// validateInput 检查事件种类与唯一有效载荷是否一致
func validateInput(input coreport.Event) error {
	if payloadCount(input) != 1 {
		return fmt.Errorf("parser: Core 同步事件 %q 必须且只能包含一个有效载荷", input.Kind)
	}

	valid := false
	switch input.Kind {
	case coreport.EventModifyUserInfo:
		valid = input.User != nil
	case coreport.EventModifyContact:
		valid = input.Contact != nil
	case coreport.EventDeleteContact:
		valid = input.DeletedContact != nil
	case coreport.EventNewMessage:
		valid = input.Message != nil
	case coreport.EventModifyUserAvatar:
		valid = input.Avatar != nil
	case coreport.EventFunctionSwitch:
		valid = input.Switch != nil
	case coreport.EventUserInfoExtend:
		valid = input.UserExtend != nil
	case coreport.EventModifyChatroomMember:
		valid = input.Member != nil
	case coreport.EventQuitChatroom:
		valid = input.MemberQuit != nil
	case coreport.EventModifyChatroomMemberDisplayName:
		valid = input.MemberDisplayName != nil
	default:
		return fmt.Errorf("parser: 未知 Core 同步事件种类 %q", input.Kind)
	}
	if !valid {
		return fmt.Errorf("parser: Core 同步事件 %q 的载荷种类不匹配", input.Kind)
	}
	return nil
}

// payloadCount 返回事件中非 nil 的载荷数量
func payloadCount(input coreport.Event) int {
	payloads := [...]bool{
		input.Message != nil,
		input.Contact != nil,
		input.DeletedContact != nil,
		input.User != nil,
		input.Avatar != nil,
		input.Switch != nil,
		input.UserExtend != nil,
		input.Member != nil,
		input.MemberQuit != nil,
		input.MemberDisplayName != nil,
	}

	count := 0
	for _, present := range payloads {
		if present {
			count++
		}
	}
	return count
}

// isNilDependency 检查接口及其承载的 nil 值
func isNilDependency(dependency any) bool {
	if dependency == nil {
		return true
	}

	value := reflect.ValueOf(dependency)
	switch value.Kind() {
	case reflect.Chan, reflect.Func, reflect.Interface, reflect.Map, reflect.Pointer, reflect.Slice:
		return value.IsNil()
	default:
		return false
	}
}
