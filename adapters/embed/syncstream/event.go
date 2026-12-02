package syncstream

import (
	messagev3 "github.com/golemwx/core/proto/generate/message/v3"
	coresync "github.com/golemwx/core/service/sync"
	"github.com/golemwx/frame/adapters/embed/contact"
	"github.com/golemwx/frame/internal/coreport"
)

// convertEvent 校验主题与载荷类型，并移交转换后对象
func convertEvent(event coresync.Event) (coreport.Event, error) {
	result := coreport.Event{Kind: coreport.EventKind(event.Kind)}
	switch event.Kind {
	case coresync.EventModifyContact:
		data, ok := event.Data.(*messagev3.ModifyContact)
		if !ok || data == nil {
			return result, invalidEvent()
		}
		result.Contact = contact.ProjectRecord(convertContactRecord(data))
	case coresync.EventModifyUserInfo:
		data, ok := event.Data.(*messagev3.ModifyUserInfo)
		if !ok || data == nil {
			return result, invalidEvent()
		}
		raw := convertUserRecord(data)
		result.User = &coreport.UserData{Raw: raw, Username: contact.String(raw.UserName), Nickname: contact.String(raw.NickName), Gender: raw.Gender,
			Country: raw.Country, Province: raw.Province, City: raw.City, Signature: raw.Signature}
	case coresync.EventDeleteContact:
		data, ok := event.Data.(*messagev3.DeleteContact)
		if !ok || data == nil {
			return result, invalidEvent()
		}
		raw := convertContactDeletionData(data)
		result.DeletedContact = &coreport.ContactDeletion{Raw: raw, Scene: raw.Scene}
		if raw.Username != nil {
			result.DeletedContact.Username = raw.Username.Value
		}
	case coresync.EventNewMessage:
		data, ok := event.Data.(*messagev3.NewMessage)
		if !ok || data == nil {
			return result, invalidEvent()
		}
		raw := convertIncomingMessageData(data)
		message := &coreport.IncomingMessage{Raw: raw}
		if raw.ID != nil {
			message.ID = *raw.ID
		}
		if raw.NewID != nil {
			message.NewID = *raw.NewID
		}
		if raw.Type != nil {
			message.Type = *raw.Type
		}
		if raw.CreateTime != nil {
			message.CreateTime = *raw.CreateTime
		}
		if raw.Sender != nil {
			message.Sender = raw.Sender.Value
		}
		if raw.Receiver != nil {
			message.Receiver = raw.Receiver.Value
		}
		if raw.Content != nil {
			message.Content = raw.Content.Value
		}
		if raw.Source != nil {
			message.Source = *raw.Source
		}
		if raw.PushContent != nil {
			message.PushContent = *raw.PushContent
		}
		result.Message = message
	case coresync.EventModifyUserAvatar:
		data, ok := event.Data.(*messagev3.ModifyUserAvatar)
		if !ok || data == nil {
			return result, invalidEvent()
		}
		raw := convertAvatarChangeData(data)
		result.Avatar = &coreport.AvatarChange{Raw: raw, Type: raw.Type, MD5: raw.MD5, BigAvatarURL: raw.BigAvatarURL, SmallAvatarURL: raw.SmallAvatarURL}
		result.Avatar.Data = raw.Buffer
	case coresync.EventFunctionSwitch:
		data, ok := event.Data.(*messagev3.FunctionSwitch)
		if !ok || data == nil {
			return result, invalidEvent()
		}
		raw := convertFunctionSwitchData(data)
		result.Switch = &coreport.FunctionSwitch{Raw: raw}
		if raw.ID != nil {
			result.Switch.ID = *raw.ID
		}
		if raw.Value != nil {
			result.Switch.Value = *raw.Value
		}
	case coresync.EventUserInfoExtend:
		data, ok := event.Data.(*messagev3.UserInfoExtend)
		if !ok || data == nil {
			return result, invalidEvent()
		}
		raw := convertUserExtendRecord(data)
		result.UserExtend = &coreport.UserExtendData{Raw: raw, BrandList: raw.BrandList, BigAvatarURL: raw.BigAvatarURL, SmallAvatarURL: raw.SmallAvatarURL, ExtendXML: contact.String(raw.ExtendXML), RegistryCountry: raw.RegistryCountry}
	case coresync.EventModifyChatroomMember:
		data, ok := event.Data.(*messagev3.ModifyChatroomMember)
		if !ok || data == nil {
			return result, invalidEvent()
		}
		raw := convertMemberRecord(data)
		member := &coreport.MemberData{Raw: raw, Nickname: contact.String(raw.Nickname), Remark: contact.String(raw.Remark), Gender: raw.Gender, ContactType: raw.ContactType,
			VerifyFlag: raw.VerifyFlag, Country: raw.Country, Province: raw.Province, City: raw.City, Signature: raw.Signature}
		if raw.Username != nil {
			member.Username = raw.Username.Value
		}
		if raw.AvatarBuffer != nil {
			member.AvatarData = raw.AvatarBuffer.Data
		}
		result.Member = member
	case coresync.EventQuitChatroom:
		data, ok := event.Data.(*messagev3.QuitChatroom)
		if !ok || data == nil {
			return result, invalidEvent()
		}
		raw := convertMemberQuitData(data)
		result.MemberQuit = &coreport.MemberQuit{Raw: raw, Username: contact.String(raw.Username)}
		if raw.Chatroom != nil {
			result.MemberQuit.Room = raw.Chatroom.Value
		}
	case coresync.EventModifyChatroomMemberDisplayName:
		data, ok := event.Data.(*messagev3.ModifyChatroomMemberDisplayName)
		if !ok || data == nil {
			return result, invalidEvent()
		}
		raw := convertMemberDisplayNameData(data)
		result.MemberDisplayName = &coreport.MemberDisplayName{Raw: raw, DisplayName: raw.DisplayName}
		if raw.Chatroom != nil {
			result.MemberDisplayName.Room = *raw.Chatroom
		}
		if raw.Username != nil {
			result.MemberDisplayName.Username = *raw.Username
		}
	default:
		return result, &coreport.Error{Operation: "syncstream.convert", Kind: coreport.ErrorUnsupported, Message: "未知同步主题"}
	}
	return result, nil
}

// invalidEvent 拒绝主题和类型不符的载荷
func invalidEvent() error {
	return &coreport.Error{Operation: "syncstream.convert", Kind: coreport.ErrorMalformedResponse, Message: "同步载荷类型不匹配或为空"}
}
