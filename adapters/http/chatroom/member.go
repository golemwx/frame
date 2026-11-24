package chatroom

import (
	"context"
	"net/http"

	"github.com/golemwx/frame/adapters/http/contact"
	"github.com/golemwx/frame/internal/coreport"
)

// Create 原样发送初始用户名数组，仅投影响应实际提供的群资料
func (c *Client) Create(ctx context.Context, usernames []string) (coreport.ChatroomCreateResult, error) {
	var data coreport.RoomCreateData
	if err := c.client.DoJSON(ctx, http.MethodPost, "/api/chatroom", nil, usernames, &data); err != nil {
		return coreport.ChatroomCreateResult{}, err
	}
	result := coreport.ChatroomCreateResult{Chatroom: contact.TextValue(data.Chatroom), Topic: contact.Text(data.Topic),
		MemberCount: data.MemberCount, AvatarBuffer: data.AvatarBuffer, BigAvatarURL: data.BigAvatarURL,
		SmallAvatarURL: data.SmallAvatarURL, Result: contact.BaseResult(data.BaseResponse)}
	result.Members, result.Items = operationMembers(result.Chatroom, data.MemberList)
	if data.Chatroom != nil {
		result.Contact = &coreport.ContactData{Username: result.Chatroom, Nickname: result.Topic,
			AvatarData: contact.BufferBytes(data.AvatarBuffer), BigAvatarURL: data.BigAvatarURL, SmallAvatarURL: data.SmallAvatarURL}
	}
	return result, nil
}

// AddMembers 直接添加，不依人数或失败结果改发邀请
func (c *Client) AddMembers(ctx context.Context, room string, usernames []string) (coreport.ChatroomOperationResult, error) {
	var data coreport.RoomAddMembersData
	if err := c.client.DoJSON(ctx, http.MethodPost, "/api/chatroom/members", nil, memberRequest{Chatroom: room, Usernames: usernames}, &data); err != nil {
		return coreport.ChatroomOperationResult{}, err
	}
	_, items := operationMembers(room, data.MemberList)
	return coreport.ChatroomOperationResult{Items: items, Result: contact.BaseResult(data.BaseResponse)}, nil
}

// InviteMembers 只表达邀请受理，不生成已入群成员
func (c *Client) InviteMembers(ctx context.Context, room string, usernames []string) (coreport.ChatroomOperationResult, error) {
	result, err := c.baseOperation(ctx, http.MethodPost, "/api/chatroom/members/invitations", memberRequest{Chatroom: room, Usernames: usernames})
	return coreport.ChatroomOperationResult{Result: result}, err
}

// RemoveMembers 原样保留服务器逐项移除状态
func (c *Client) RemoveMembers(ctx context.Context, room string, usernames []string) (coreport.ChatroomOperationResult, error) {
	var data coreport.RoomRemoveMembersData
	if err := c.client.DoJSON(ctx, http.MethodDelete, "/api/chatroom/members", nil, memberRequest{Chatroom: room, Usernames: usernames}, &data); err != nil {
		return coreport.ChatroomOperationResult{}, err
	}
	_, items := operationMembers(room, data.MemberList)
	return coreport.ChatroomOperationResult{Items: items, Result: contact.BaseResult(data.BaseResponse)}, nil
}

// operationMembers 读取成员实际 status，不把缺失状态解释为成功
func operationMembers(room string, entries []*coreport.RoomMemberRecord) ([]coreport.MemberData, []coreport.ItemResult) {
	if entries == nil {
		return nil, nil
	}
	members := make([]coreport.MemberData, 0, len(entries))
	items := make([]coreport.ItemResult, 0, len(entries))
	for _, entry := range entries {
		if entry == nil {
			continue
		}
		member := coreport.MemberData{OperationEntry: entry, Room: room, Username: contact.TextValue(entry.Username),
			Nickname: contact.Text(entry.Nickname), Remark: contact.Text(entry.Remark), Gender: entry.Gender,
			ContactType: entry.ContactType, VerifyFlag: entry.VerifyFlag, Country: entry.Country,
			Province: entry.Province, City: entry.City, Signature: entry.Signature, Status: entry.Status}
		members = append(members, member)
		if entry.Status != nil && member.Username != "" {
			items = append(items, coreport.ItemResult{Username: member.Username, Code: int64(*entry.Status)})
		}
	}
	return members, items
}
