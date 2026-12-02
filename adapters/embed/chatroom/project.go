package chatroom

import (
	"github.com/golemwx/frame/adapters/embed/contact"
	"github.com/golemwx/frame/internal/coreport"
)

// projectMembers 仅投影完整名单中实际出现的字段
func projectMembers(raw *coreport.RoomMembersData) coreport.ChatroomMembers {
	result := coreport.ChatroomMembers{Raw: raw, ServerVersion: raw.ServerVersion, Result: contact.BaseResult(raw.BaseResponse)}
	if raw.Chatroom != nil {
		result.Chatroom = *raw.Chatroom
	}
	if raw.Result == nil {
		return result
	}
	result.Count, result.InfoMask = raw.Result.Count, raw.Result.InfoMask
	if raw.Result.List != nil {
		result.Members = make([]coreport.MemberData, 0, len(raw.Result.List))
	}
	for _, entry := range raw.Result.List {
		if entry == nil {
			continue
		}
		member := coreport.MemberData{ListEntry: entry, Room: result.Chatroom, Nickname: entry.Nickname, DisplayName: entry.DisplayName,
			BigAvatarURL: entry.BigAvatarURL, SmallAvatarURL: entry.SmallAvatarURL, Flags: entry.Flag, InviterUsername: entry.InviterUsername}
		if entry.Username != nil {
			member.Username = *entry.Username
		}
		result.Members = append(result.Members, member)
	}
	return result
}

// projectCreate 保留创建响应的真实身份与成员状态
func projectCreate(raw *coreport.RoomCreateData) coreport.ChatroomCreateResult {
	result := coreport.ChatroomCreateResult{Raw: raw, Topic: contact.String(raw.Topic), MemberCount: raw.MemberCount,
		BigAvatarURL: raw.BigAvatarURL, SmallAvatarURL: raw.SmallAvatarURL, AvatarBuffer: raw.AvatarBuffer, Result: contact.BaseResult(raw.BaseResponse)}
	if raw.Chatroom != nil {
		result.Chatroom = raw.Chatroom.Value
	}
	result.Members, result.Items = projectOperationMembers(result.Chatroom, raw.MemberList)
	if result.Chatroom != "" {
		result.Contact = &coreport.ContactData{Username: result.Chatroom, Nickname: result.Topic, BigAvatarURL: raw.BigAvatarURL, SmallAvatarURL: raw.SmallAvatarURL}
		if raw.AvatarBuffer != nil {
			result.Contact.AvatarData = raw.AvatarBuffer.Data
		}
	}
	return result
}

// projectOperationMembers 不根据操作状态推导 SDK 角色或缓存关系
func projectOperationMembers(room string, entries []*coreport.RoomMemberRecord) ([]coreport.MemberData, []coreport.ItemResult) {
	if entries == nil {
		return nil, nil
	}
	members := make([]coreport.MemberData, 0, len(entries))
	items := make([]coreport.ItemResult, 0, len(entries))
	for _, entry := range entries {
		if entry == nil {
			continue
		}
		member := coreport.MemberData{OperationEntry: entry, Room: room, Nickname: contact.String(entry.Nickname), Remark: contact.String(entry.Remark), Gender: entry.Gender,
			ContactType: entry.ContactType, VerifyFlag: entry.VerifyFlag, Country: entry.Country, Province: entry.Province, City: entry.City, Signature: entry.Signature, Status: entry.Status}
		if entry.Username != nil {
			member.Username = entry.Username.Value
		}
		members = append(members, member)
		if entry.Status != nil {
			items = append(items, coreport.ItemResult{Username: member.Username, Code: int64(*entry.Status)})
		}
	}
	return members, items
}
