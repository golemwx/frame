package contact

import "github.com/golemwx/frame/internal/coreport"

// String 提取 wrapper 内实际出现的值
func String(value *coreport.StringValue) *string {
	if value == nil {
		return nil
	}
	return new(value.Value)
}

// BaseResult 保留基础状态，缺失状态明确作为响应错误
func BaseResult(raw *coreport.BaseResponseData) coreport.OperationResult {
	result := coreport.OperationResult{BaseResponse: raw}
	if raw == nil || raw.Code == nil {
		result.Code = -1
		result.Message = "Core 响应缺少业务状态"
		return result
	}
	result.Code = int64(*raw.Code)
	if raw.Message != nil {
		result.Message = raw.Message.Value
	}
	return result
}

// OperateResult 保留操作日志与逐项返回码
func OperateResult(raw *coreport.OperateData) coreport.OperationResult {
	result := coreport.OperationResult{Raw: raw}
	if raw == nil || raw.Code == nil {
		result.Code = -1
		result.Message = "Core 响应缺少业务状态"
		return result
	}
	result.Code = int64(*raw.Code)
	return result
}

// ProjectRecord 将完整来源投影为无业务分类的联系人资料
func ProjectRecord(raw *coreport.ContactRecord) *coreport.ContactData {
	if raw == nil {
		return nil
	}
	result := &coreport.ContactData{Raw: raw, ContactType: raw.ContactType, VerifyFlag: raw.VerifyFlag, BitMask: raw.BitMask, BitValue: raw.BitValue,
		Nickname: String(raw.Nickname), Remark: String(raw.Remark), Alias: raw.Alias, Gender: raw.Gender, Country: raw.Country, Province: raw.Province,
		City: raw.City, Signature: raw.Signature, BigAvatarURL: raw.BigAvatarURL, SmallAvatarURL: raw.SmallAvatarURL}
	if raw.Username != nil {
		result.Username = raw.Username.Value
	}
	if raw.AvatarBuffer != nil {
		result.AvatarData = raw.AvatarBuffer.Data
	}
	if raw.ChatroomOwner != nil || raw.Members != nil {
		result.Chatroom = &coreport.ChatroomData{Owner: raw.ChatroomOwner, MemberCount: raw.ChatroomInfoCount}
		if raw.Members != nil {
			members := &coreport.MemberListData{InfoMask: raw.Members.InfoMask, Count: raw.Members.Count}
			if raw.Members.List != nil {
				members.Members = make([]coreport.MemberData, 0, len(raw.Members.List))
			}
			for _, entry := range raw.Members.List {
				if entry == nil {
					continue
				}
				member := coreport.MemberData{ContactEntry: entry, Room: result.Username, Nickname: entry.Nickname, DisplayName: entry.DisplayName,
					BigAvatarURL: entry.BigAvatarURL, SmallAvatarURL: entry.SmallAvatarURL, Flags: entry.ChatroomMemberFlag, InviterUsername: entry.InviterUsername, ExtendXML: entry.ExtendXML}
				if entry.Username != nil {
					member.Username = *entry.Username
				}
				members.Members = append(members.Members, member)
			}
			result.Chatroom.Members = members
			result.Chatroom.MemberCount = raw.Members.Count
		}
	}
	return result
}

// ProjectQuery 保留数组原始关系，仅在身份与状态数量对应时形成条目投影
func ProjectQuery(raw *coreport.ContactQueryData) coreport.ContactQueryResult {
	result := coreport.ContactQueryResult{Raw: raw}
	if raw == nil {
		return result
	}
	result.ContactCount, result.Codes, result.SendMessageTickets = raw.ContactCount, raw.Code, raw.SendMessageTicketList
	if raw.ContactList != nil {
		result.Contacts = make([]coreport.ContactData, 0, len(raw.ContactList))
	}
	for index, entry := range raw.ContactList {
		person := ProjectRecord(entry)
		if person == nil {
			continue
		}
		result.Contacts = append(result.Contacts, *person)
		if len(raw.Code) == len(raw.ContactList) && person.Username != "" {
			result.Items = append(result.Items, coreport.ContactItem{Contact: person, Result: coreport.ItemResult{Username: person.Username, Code: int64(raw.Code[index])}})
		}
	}
	if raw.Ticket != nil {
		result.Tickets = make([]coreport.ContactTicket, 0, len(raw.Ticket))
	}
	for _, entry := range raw.Ticket {
		if entry != nil {
			result.Tickets = append(result.Tickets, coreport.ContactTicket{Username: entry.Username, Ticket: entry.Ticket})
		}
	}
	return result
}

// ProjectSearch 保留完整搜索来源并转换明确的匹配列表
func ProjectSearch(raw *coreport.SearchContactData) coreport.SearchContactResult {
	result := coreport.SearchContactResult{Raw: raw}
	if raw == nil {
		return result
	}
	if raw.Username != nil {
		result.V1 = raw.Username.Value
	}
	if raw.AntispamTicket != nil {
		result.V2, result.AntispamTicket = *raw.AntispamTicket, *raw.AntispamTicket
	}
	if raw.ContactList != nil {
		result.Contacts = make([]coreport.ContactData, 0, len(raw.ContactList))
	}
	for _, entry := range raw.ContactList {
		if entry == nil {
			continue
		}
		person := coreport.ContactData{Nickname: String(entry.Nickname), Alias: entry.Alias, Gender: entry.Gender, VerifyFlag: entry.VerifyFlag, Country: entry.Country,
			Province: entry.Province, City: entry.City, Signature: entry.Signature, BigAvatarURL: entry.BigAvatarURL, SmallAvatarURL: entry.SmallAvatarURL}
		if entry.Username != nil {
			person.Username = entry.Username.Value
		}
		if entry.AvatarBuffer != nil {
			person.AvatarData = entry.AvatarBuffer.Data
		}
		result.Contacts = append(result.Contacts, person)
	}
	return result
}

// projectVerification 保留实际返回的身份与业务状态
func projectVerification(raw *coreport.ContactOperationData) coreport.ContactOperationResult {
	result := coreport.ContactOperationResult{Raw: raw, Result: BaseResult(raw.BaseResponse)}
	if raw.Username != nil {
		result.Username = *raw.Username
	}
	return result
}
