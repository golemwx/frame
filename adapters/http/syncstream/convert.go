package syncstream

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"

	"github.com/golemwx/frame/adapters/http/contact"
	"github.com/golemwx/frame/internal/coreport"
)

var (
	// errMissingData 推送缺少载荷
	errMissingData = errors.New("缺少 data")
	// errMissingIdentity 载荷缺少必要身份字段
	errMissingIdentity = errors.New("缺少必要身份字段")
)

// parsePush 解码推送外层结构，topic 缺失视为格式错误
func parsePush(payload string) (pushData, error) {
	var push pushData
	if err := json.Unmarshal([]byte(payload), &push); err != nil {
		return pushData{}, err
	}
	if push.Type == "" {
		return pushData{}, errors.New("缺少 type")
	}

	return push, nil
}

// convert 按 topic 把推送转换为入站事件；未识别的 topic 和初始化聚合返回 false 且不报错
func convert(push pushData) (coreport.Event, bool, error) {
	event := coreport.Event{Kind: coreport.EventKind(push.Type)}

	var err error
	switch event.Kind {
	case coreport.EventNewMessage:
		event.Message, err = convertMessage(push.Data)
	case coreport.EventModifyContact:
		event.Contact, err = convertContact(push.Data)
	case coreport.EventDeleteContact:
		event.DeletedContact, err = convertDeletion(push.Data)
	case coreport.EventModifyUserInfo:
		event.User, err = convertUser(push.Data)
	case coreport.EventModifyUserAvatar:
		event.Avatar, err = convertAvatar(push.Data)
	case coreport.EventFunctionSwitch:
		event.Switch, err = convertSwitch(push.Data)
	case coreport.EventUserInfoExtend:
		event.UserExtend, err = convertUserExtend(push.Data)
	case coreport.EventModifyChatroomMember:
		event.Member, err = convertMember(push.Data)
	case coreport.EventQuitChatroom:
		event.MemberQuit, err = convertQuit(push.Data)
	case coreport.EventModifyChatroomMemberDisplayName:
		event.MemberDisplayName, err = convertDisplayName(push.Data)
	default:
		return coreport.Event{}, false, nil
	}
	if err != nil {
		return coreport.Event{}, false, err
	}

	return event, true, nil
}

// decodeData 把载荷解码为指定的 Core 原始结构，缺失或 null 视为格式错误
func decodeData[T any](raw json.RawMessage) (*T, error) {
	if trimmed := bytes.TrimSpace(raw); len(trimmed) == 0 || bytes.Equal(trimmed, []byte("null")) {
		return nil, errMissingData
	}

	value := new(T)
	if err := json.Unmarshal(raw, value); err != nil {
		return nil, err
	}

	return value, nil
}

// value 读取可选字段的值，缺失返回零值
func value[T any](pointer *T) T {
	if pointer == nil {
		var zero T
		return zero
	}

	return *pointer
}

// convertMessage 转换新消息，要求发送者和至少一个消息 ID
func convertMessage(data json.RawMessage) (*coreport.IncomingMessage, error) {
	raw, err := decodeData[coreport.IncomingMessageData](data)
	if err != nil {
		return nil, err
	}

	sender := contact.TextValue(raw.Sender)
	if sender == "" || (raw.ID == nil && raw.NewID == nil) {
		return nil, errMissingIdentity
	}

	return &coreport.IncomingMessage{
		Raw:         raw,
		ID:          value(raw.ID),
		NewID:       value(raw.NewID),
		Sender:      sender,
		Receiver:    contact.TextValue(raw.Receiver),
		Type:        value(raw.Type),
		CreateTime:  value(raw.CreateTime),
		Content:     contact.TextValue(raw.Content),
		Source:      value(raw.Source),
		PushContent: value(raw.PushContent),
	}, nil
}

// convertContact 转换联系人资料变化，要求用户名
func convertContact(data json.RawMessage) (*coreport.ContactData, error) {
	raw, err := decodeData[coreport.ContactRecord](data)
	if err != nil {
		return nil, err
	}

	result := contact.FromRecord(raw)
	if result.Username == "" {
		return nil, errMissingIdentity
	}

	return &result, nil
}

// convertDeletion 转换联系人删除，要求用户名
func convertDeletion(data json.RawMessage) (*coreport.ContactDeletion, error) {
	raw, err := decodeData[coreport.ContactDeletionData](data)
	if err != nil {
		return nil, err
	}

	username := contact.TextValue(raw.Username)
	if username == "" {
		return nil, errMissingIdentity
	}

	return &coreport.ContactDeletion{Raw: raw, Username: username, Scene: raw.Scene}, nil
}

// convertUser 转换当前账号资料变化，字段全部按来源出现性保留
func convertUser(data json.RawMessage) (*coreport.UserData, error) {
	raw, err := decodeData[coreport.UserRecord](data)
	if err != nil {
		return nil, err
	}

	return &coreport.UserData{
		Raw:       raw,
		Username:  contact.Text(raw.UserName),
		Nickname:  contact.Text(raw.NickName),
		Gender:    raw.Gender,
		Country:   raw.Country,
		Province:  raw.Province,
		City:      raw.City,
		Signature: raw.Signature,
	}, nil
}

// convertAvatar 转换当前账号头像变化，来源没有用户名
func convertAvatar(data json.RawMessage) (*coreport.AvatarChange, error) {
	raw, err := decodeData[coreport.AvatarChangeData](data)
	if err != nil {
		return nil, err
	}

	return &coreport.AvatarChange{
		Raw:            raw,
		Type:           raw.Type,
		Data:           raw.Buffer,
		MD5:            raw.MD5,
		BigAvatarURL:   raw.BigAvatarURL,
		SmallAvatarURL: raw.SmallAvatarURL,
	}, nil
}

// convertSwitch 转换功能开关变化，要求开关 ID
func convertSwitch(data json.RawMessage) (*coreport.FunctionSwitch, error) {
	raw, err := decodeData[coreport.FunctionSwitchData](data)
	if err != nil {
		return nil, err
	}
	if raw.ID == nil {
		return nil, errMissingIdentity
	}

	return &coreport.FunctionSwitch{Raw: raw, ID: *raw.ID, Value: value(raw.Value)}, nil
}

// convertUserExtend 转换当前账号扩展资料，来源没有用户名
func convertUserExtend(data json.RawMessage) (*coreport.UserExtendData, error) {
	raw, err := decodeData[coreport.UserExtendRecord](data)
	if err != nil {
		return nil, err
	}

	return &coreport.UserExtendData{
		Raw:             raw,
		BrandList:       raw.BrandList,
		BigAvatarURL:    raw.BigAvatarURL,
		SmallAvatarURL:  raw.SmallAvatarURL,
		ExtendXML:       contact.Text(raw.ExtendXML),
		RegistryCountry: raw.RegistryCountry,
	}, nil
}

// convertMember 转换通用群成员资料变化，要求用户名；来源没有群，Room 保持为空
func convertMember(data json.RawMessage) (*coreport.MemberData, error) {
	raw, err := decodeData[coreport.MemberRecord](data)
	if err != nil {
		return nil, err
	}

	result := contact.MemberFromRecord(raw)
	if result.Username == "" {
		return nil, errMissingIdentity
	}

	return &result, nil
}

// convertQuit 转换退群通知，要求群；成员用户名按出现性保留
func convertQuit(data json.RawMessage) (*coreport.MemberQuit, error) {
	raw, err := decodeData[coreport.MemberQuitData](data)
	if err != nil {
		return nil, err
	}

	room := contact.TextValue(raw.Chatroom)
	if room == "" {
		return nil, errMissingIdentity
	}

	return &coreport.MemberQuit{Raw: raw, Room: room, Username: contact.Text(raw.Username)}, nil
}

// convertDisplayName 转换群昵称变化，要求群和成员用户名
func convertDisplayName(data json.RawMessage) (*coreport.MemberDisplayName, error) {
	raw, err := decodeData[coreport.MemberDisplayNameData](data)
	if err != nil {
		return nil, err
	}

	room, username := value(raw.Chatroom), value(raw.Username)
	if room == "" || username == "" {
		return nil, errMissingIdentity
	}

	return &coreport.MemberDisplayName{Raw: raw, Room: room, Username: username, DisplayName: raw.DisplayName}, nil
}

// describe 生成不含载荷内容的格式错误说明，只保留字段名、类型和位置
func describe(err error) string {
	if typed, ok := errors.AsType[*json.UnmarshalTypeError](err); ok {
		return fmt.Sprintf("字段 %s 无法解码为 %s", typed.Field, typed.Type)
	}
	if typed, ok := errors.AsType[*json.SyntaxError](err); ok {
		return fmt.Sprintf("JSON 语法错误，位置 %d", typed.Offset)
	}
	if errors.Is(err, errMissingData) || errors.Is(err, errMissingIdentity) {
		return err.Error()
	}

	return "JSON 无法解码"
}
