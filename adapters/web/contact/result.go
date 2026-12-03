package contact

import "github.com/golemwx/frame/internal/coreport"

// BaseResult 转换仅有基础响应的操作，不构造操作日志或逐项状态
func BaseResult(raw *coreport.BaseResponseData) coreport.OperationResult {
	result := coreport.OperationResult{BaseResponse: raw}
	if raw != nil {
		if raw.Code != nil {
			result.Code = int64(*raw.Code)
		}
		result.Message = TextValue(raw.Message)
	}
	return result
}

// OperateResult 保留完整操作日志，逐项返回码仍在 Raw 中
func OperateResult(raw *coreport.OperateData) coreport.OperationResult {
	result := coreport.OperationResult{Raw: raw}
	if raw != nil && raw.Code != nil {
		result.Code = int64(*raw.Code)
	}
	return result
}

// QueryFromData 转换详情资料但不猜测 code 数组和联系人数组的对应关系
func QueryFromData(raw *coreport.ContactQueryData) coreport.ContactQueryResult {
	result := coreport.ContactQueryResult{
		Raw: raw, ContactCount: raw.ContactCount, Codes: raw.Code,
		SendMessageTickets: raw.SendMessageTicketList,
	}
	if raw.ContactList != nil {
		result.Contacts = make([]coreport.ContactData, 0, len(raw.ContactList))
		for _, record := range raw.ContactList {
			if record != nil {
				result.Contacts = append(result.Contacts, FromRecord(record))
			}
		}
	}
	if raw.Ticket != nil {
		result.Tickets = make([]coreport.ContactTicket, 0, len(raw.Ticket))
		for _, ticket := range raw.Ticket {
			if ticket != nil {
				result.Tickets = append(result.Tickets, coreport.ContactTicket{Username: ticket.Username, Ticket: ticket.Ticket})
			}
		}
	}
	return result
}

// searchFromData 保留搜索外壳的有符号标志，不转为候选的无符号标志
func searchFromData(raw *coreport.SearchContactData) coreport.SearchContactResult {
	result := coreport.SearchContactResult{Raw: raw, Result: BaseResult(raw.BaseResponse)}
	if raw.AntispamTicket != nil {
		result.AntispamTicket = *raw.AntispamTicket
		result.V2 = *raw.AntispamTicket
	}
	if raw.Username != nil {
		result.V1 = raw.Username.Value
		result.Contacts = append(result.Contacts, coreport.ContactData{
			Username: raw.Username.Value, Nickname: Text(raw.Nickname), Gender: raw.Gender,
			AvatarData: BufferBytes(raw.AvatarBuffer), Alias: raw.Alias, Country: raw.Country,
			Province: raw.Province, City: raw.City, Signature: raw.Signature,
			BigAvatarURL: raw.BigAvatarURL, SmallAvatarURL: raw.SmallAvatarURL,
		})
	}
	for _, entry := range raw.ContactList {
		if entry == nil {
			continue
		}
		result.Contacts = append(result.Contacts, coreport.ContactData{
			Username: TextValue(entry.Username), Nickname: Text(entry.Nickname), Gender: entry.Gender,
			AvatarData: BufferBytes(entry.AvatarBuffer), VerifyFlag: entry.VerifyFlag, Alias: entry.Alias,
			Country: entry.Country, Province: entry.Province, City: entry.City, Signature: entry.Signature,
			BigAvatarURL: entry.BigAvatarURL, SmallAvatarURL: entry.SmallAvatarURL,
		})
	}
	for _, entry := range raw.OpenIMContactList {
		if entry == nil {
			continue
		}
		data := coreport.ContactData{Nickname: entry.Nickname, Remark: entry.Remark,
			BigAvatarURL: entry.BigAvatar, SmallAvatarURL: entry.SmallAvatar, Gender: entry.Gender}
		if entry.Username != nil {
			data.Username = *entry.Username
		}
		result.Contacts = append(result.Contacts, data)
	}
	return result
}
