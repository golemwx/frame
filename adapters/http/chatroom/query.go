package chatroom

import (
	"context"
	"net/http"
	"net/url"

	"github.com/golemwx/frame/adapters/http/contact"
	"github.com/golemwx/frame/internal/coreport"
)

// Info 查询公告及版本，不补造群名称或群主
func (c *Client) Info(ctx context.Context, room string) (coreport.ChatroomInfo, error) {
	path := "/api/chatroom/" + url.PathEscape(room)
	var data coreport.RoomInfoData
	if err := c.client.DoJSON(ctx, http.MethodGet, path, nil, nil, &data); err != nil {
		return coreport.ChatroomInfo{}, err
	}
	if err := checkBase("GET "+path, data.BaseResponse); err != nil {
		return coreport.ChatroomInfo{}, err
	}
	result := coreport.ChatroomInfo{Chatroom: room, Announcement: data.Announcement, InfoVersion: data.InfoVersion,
		AnnouncementEditor: data.AnnouncementEditor, Status: data.Status, BusinessType: data.BusinessType, Tools: data.Tools}
	if data.AnnouncementPublishTime != nil {
		value := int64(*data.AnnouncementPublishTime)
		result.AnnouncementPublishTime = &value
	}
	return result, nil
}

// QRCode 读取真实 Buffer，不用成功空响应替代图片
func (c *Client) QRCode(ctx context.Context, room string) (coreport.QRCodeResult, error) {
	path := "/api/chatroom/qrcode/" + url.PathEscape(room)
	var data coreport.QRCodeData
	if err := c.client.DoJSON(ctx, http.MethodGet, path, nil, nil, &data); err != nil {
		return coreport.QRCodeResult{}, err
	}
	if err := checkBase("GET "+path, data.BaseResponse); err != nil {
		return coreport.QRCodeResult{}, err
	}
	return coreport.QRCodeResult{Raw: &data, Image: contact.BufferBytes(data.QRCodeBuffer), Style: data.Style,
		FooterWording: data.FooterWording, RevokeQRCodeID: data.RevokeQRCodeID, RevokeQRCodeWording: data.RevokeQRCodeWording}, nil
}

// ListMembers 保留来源群、全量名单条件和成员原始字段，由共享层决定是否替换
func (c *Client) ListMembers(ctx context.Context, room string) (coreport.ChatroomMembers, error) {
	var data coreport.RoomMembersData
	if err := c.client.DoJSON(ctx, http.MethodGet, "/api/chatroom/members/"+url.PathEscape(room), nil, nil, &data); err != nil {
		return coreport.ChatroomMembers{}, err
	}
	result := coreport.ChatroomMembers{ServerVersion: data.ServerVersion, Result: contact.BaseResult(data.BaseResponse)}
	if data.Chatroom != nil {
		result.Chatroom = *data.Chatroom
	}
	if data.Result != nil {
		result.Count = data.Result.Count
		result.InfoMask = data.Result.InfoMask
		if data.Result.List != nil {
			result.Members = make([]coreport.MemberData, 0, len(data.Result.List))
			for _, entry := range data.Result.List {
				if entry == nil {
					continue
				}
				member := coreport.MemberData{ListEntry: entry, Room: result.Chatroom, Nickname: entry.Nickname,
					DisplayName: entry.DisplayName, BigAvatarURL: entry.BigAvatarURL, SmallAvatarURL: entry.SmallAvatarURL,
					Flags: entry.Flag, InviterUsername: entry.InviterUsername}
				if entry.Username != nil {
					member.Username = *entry.Username
				}
				result.Members = append(result.Members, member)
			}
		}
	}
	return result, nil
}

// MemberDetail 必须使用带来源群的专用路由，不退化为通用详情
func (c *Client) MemberDetail(ctx context.Context, room string, usernames []string) (coreport.ContactQueryResult, error) {
	var data coreport.ContactQueryData
	if err := c.client.DoJSON(ctx, http.MethodPost, "/api/chatroom/members/detail", nil,
		memberRequest{Chatroom: room, Usernames: usernames}, &data); err != nil {
		return coreport.ContactQueryResult{}, err
	}
	return contact.QueryFromData(&data), nil
}

// checkBase 对无法通过返回值承载业务状态的读取操作返回明确错误
func checkBase(operation string, raw *coreport.BaseResponseData) error {
	if raw == nil || raw.Code == nil {
		return &coreport.Error{Operation: operation, Kind: coreport.ErrorMalformedResponse, HTTPStatus: 200, Message: "Core 响应缺少基础业务状态"}
	}
	if *raw.Code != 0 {
		return &coreport.Error{Operation: operation, Kind: coreport.ErrorBusiness, HTTPStatus: 200, Code: int64(*raw.Code), Message: contact.TextValue(raw.Message)}
	}
	return nil
}
