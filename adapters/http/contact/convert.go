package contact

import "github.com/golemwx/frame/internal/coreport"

// Text 把字符串包装转换为可选字符串，包装缺失返回 nil，空壳返回指向空串的指针
func Text(wrapper *coreport.StringValue) *string {
	if wrapper == nil {
		return nil
	}

	value := wrapper.Value

	return &value
}

// TextValue 读取字符串包装的值，包装缺失返回空串
func TextValue(wrapper *coreport.StringValue) string {
	if wrapper == nil {
		return ""
	}

	return wrapper.Value
}

// BufferBytes 读取缓冲外壳中的数据，外壳或 data 缺失返回 nil，明确的空 data 保持非 nil
func BufferBytes(buffer *coreport.BufferData) []byte {
	if buffer == nil {
		return nil
	}

	return buffer.Data
}

// FromRecord 把联系人原始资料转换为联系人投影，只复制来源确认的字段，不识别联系人类别
func FromRecord(record *coreport.ContactRecord) coreport.ContactData {
	if record == nil {
		return coreport.ContactData{}
	}

	data := coreport.ContactData{
		Raw:            record,
		Username:       TextValue(record.Username),
		ContactType:    record.ContactType,
		VerifyFlag:     record.VerifyFlag,
		BitMask:        record.BitMask,
		BitValue:       record.BitValue,
		Nickname:       Text(record.Nickname),
		Remark:         Text(record.Remark),
		Alias:          record.Alias,
		Gender:         record.Gender,
		Country:        record.Country,
		Province:       record.Province,
		City:           record.City,
		Signature:      record.Signature,
		AvatarData:     BufferBytes(record.AvatarBuffer),
		BigAvatarURL:   record.BigAvatarURL,
		SmallAvatarURL: record.SmallAvatarURL,
	}

	// 只有来源携带群主或成员数据时才生成群资料，公告不在联系人资料中
	if record.ChatroomOwner != nil || record.Members != nil {
		data.Chatroom = &coreport.ChatroomData{Owner: record.ChatroomOwner}

		if members := record.Members; members != nil {
			data.Chatroom.MemberCount = members.Count
			data.Chatroom.Members = &coreport.MemberListData{
				InfoMask: members.InfoMask,
				Count:    members.Count,
				Members:  membersFromContactEntries(data.Username, members.List),
			}
		}
	}

	return data
}

// membersFromContactEntries 转换联系人资料内嵌的群成员列表，跳过空条目
func membersFromContactEntries(room string, entries []*coreport.ContactMemberEntry) []coreport.MemberData {
	if entries == nil {
		return nil
	}

	members := make([]coreport.MemberData, 0, len(entries))
	for _, entry := range entries {
		if entry == nil {
			continue
		}

		members = append(members, MemberFromContactEntry(room, entry))
	}

	return members
}

// MemberFromContactEntry 把联系人资料内嵌的群成员条目转换为成员投影，room 为承载该列表的群
func MemberFromContactEntry(room string, entry *coreport.ContactMemberEntry) coreport.MemberData {
	member := coreport.MemberData{ContactEntry: entry, Room: room}
	if entry == nil {
		return member
	}

	if entry.Username != nil {
		member.Username = *entry.Username
	}
	member.Nickname = entry.Nickname
	member.DisplayName = entry.DisplayName
	member.BigAvatarURL = entry.BigAvatarURL
	member.SmallAvatarURL = entry.SmallAvatarURL
	member.InviterUsername = entry.InviterUsername
	member.Flags = entry.ChatroomMemberFlag
	member.ExtendXML = entry.ExtendXML

	return member
}

// MemberFromRecord 把通用群成员通知转换为成员投影，来源没有群、群昵称和邀请人，保持缺失
func MemberFromRecord(record *coreport.MemberRecord) coreport.MemberData {
	if record == nil {
		return coreport.MemberData{}
	}

	return coreport.MemberData{
		Raw:            record,
		Username:       TextValue(record.Username),
		Nickname:       Text(record.Nickname),
		Remark:         Text(record.Remark),
		Alias:          record.Alias,
		Gender:         record.Gender,
		ContactType:    record.ContactType,
		VerifyFlag:     record.VerifyFlag,
		AvatarData:     BufferBytes(record.AvatarBuffer),
		BigAvatarURL:   record.BigAvatarURL,
		SmallAvatarURL: record.SmallAvatarURL,
		Country:        record.Country,
		Province:       record.Province,
		City:           record.City,
		Signature:      record.Signature,
	}
}
