package chatroom

import (
	"context"

	service "github.com/golemwx/core/service/chatroom"
	"github.com/golemwx/frame/adapters/embed/contact"
	"github.com/golemwx/frame/internal/coreport"
)

// Adapter 接入群服务，业务选择由共享宿主完成
type Adapter struct{}

// New 创建群接入
func New() *Adapter { return &Adapter{} }

var _ coreport.Chatroom = (*Adapter)(nil)

// Info 查询群公告和信息版本
func (adapter *Adapter) Info(ctx context.Context, room string) (coreport.ChatroomInfo, error) {
	response, err := service.Info(ctx, room)
	if err != nil {
		return coreport.ChatroomInfo{}, callError("chatroom.Info", err)
	}
	if response == nil {
		return coreport.ChatroomInfo{}, malformed("chatroom.Info")
	}
	raw := convertRoomInfoData(response)
	result := coreport.ChatroomInfo{Raw: raw, Chatroom: room, Announcement: raw.Announcement, InfoVersion: raw.InfoVersion,
		AnnouncementEditor: raw.AnnouncementEditor, Status: raw.Status, BusinessType: raw.BusinessType, Tools: raw.Tools}
	if raw.AnnouncementPublishTime != nil {
		result.AnnouncementPublishTime = new(int64(*raw.AnnouncementPublishTime))
	}
	return result, nil
}

// QRCode 保留服务器提供的二维码图片
func (adapter *Adapter) QRCode(ctx context.Context, room string) (coreport.QRCodeResult, error) {
	response, err := service.QRCode(ctx, room)
	if err != nil {
		return coreport.QRCodeResult{}, callError("chatroom.QRCode", err)
	}
	if response == nil {
		return coreport.QRCodeResult{}, malformed("chatroom.QRCode")
	}
	raw := convertQRCodeData(response)
	result := coreport.QRCodeResult{Raw: raw, Style: raw.Style, FooterWording: raw.FooterWording, RevokeQRCodeID: raw.RevokeQRCodeID, RevokeQRCodeWording: raw.RevokeQRCodeWording}
	if raw.QRCodeBuffer != nil {
		result.Image = raw.QRCodeBuffer.Data
	}
	return result, nil
}

// ListMembers 查询完整名单并保留缺失的名单外壳
func (adapter *Adapter) ListMembers(ctx context.Context, room string) (coreport.ChatroomMembers, error) {
	response, err := service.ListMembers(ctx, room)
	if err != nil {
		return coreport.ChatroomMembers{}, callError("chatroom.ListMembers", err)
	}
	if response == nil {
		return coreport.ChatroomMembers{}, malformed("chatroom.ListMembers")
	}
	return projectMembers(convertRoomMembersData(response)), nil
}

// MemberDetail 在指定群上下文中查询成员
func (adapter *Adapter) MemberDetail(ctx context.Context, room string, usernames []string) (coreport.ContactQueryResult, error) {
	response, err := service.MemberDetail(ctx, room, usernames)
	if err != nil {
		return coreport.ContactQueryResult{}, callError("chatroom.MemberDetail", err)
	}
	if response == nil {
		return coreport.ContactQueryResult{}, malformed("chatroom.MemberDetail")
	}
	return contact.ProjectQuery(convertContactQueryData(response)), nil
}

// Create 直接返回真实群标识和逐项成员结果
func (adapter *Adapter) Create(ctx context.Context, usernames []string) (coreport.ChatroomCreateResult, error) {
	response, err := service.Create(ctx, usernames)
	if err != nil {
		return coreport.ChatroomCreateResult{}, callError("chatroom.Create", err)
	}
	if response == nil {
		return coreport.ChatroomCreateResult{}, malformed("chatroom.Create")
	}
	return projectCreate(convertRoomCreateData(response)), nil
}

// AddMembers 直接添加，不切换邀请策略
func (adapter *Adapter) AddMembers(ctx context.Context, room string, usernames []string) (coreport.ChatroomOperationResult, error) {
	response, err := service.AddMembers(ctx, room, usernames)
	if err != nil {
		return coreport.ChatroomOperationResult{}, callError("chatroom.AddMembers", err)
	}
	if response == nil {
		return coreport.ChatroomOperationResult{}, malformed("chatroom.AddMembers")
	}
	raw := convertRoomAddMembersData(response)
	_, items := projectOperationMembers(room, raw.MemberList)
	return coreport.ChatroomOperationResult{Added: raw, Items: items, Result: contact.BaseResult(raw.BaseResponse)}, nil
}

// InviteMembers 保留邀请受理结果，不构造已入群成员
func (adapter *Adapter) InviteMembers(ctx context.Context, room string, usernames []string) (coreport.ChatroomOperationResult, error) {
	response, err := service.InviteMembers(ctx, room, usernames)
	if err != nil {
		return coreport.ChatroomOperationResult{}, callError("chatroom.InviteMembers", err)
	}
	if response == nil {
		return coreport.ChatroomOperationResult{}, malformed("chatroom.InviteMembers")
	}
	raw := convertBaseResponseData(response.BaseResponse)
	return coreport.ChatroomOperationResult{BaseResponse: raw, Result: contact.BaseResult(raw)}, nil
}

// RemoveMembers 返回实际删除成员结果
func (adapter *Adapter) RemoveMembers(ctx context.Context, room string, usernames []string) (coreport.ChatroomOperationResult, error) {
	response, err := service.RemoveMembers(ctx, room, usernames)
	if err != nil {
		return coreport.ChatroomOperationResult{}, callError("chatroom.RemoveMembers", err)
	}
	if response == nil {
		return coreport.ChatroomOperationResult{}, malformed("chatroom.RemoveMembers")
	}
	raw := convertRoomRemoveMembersData(response)
	_, items := projectOperationMembers(room, raw.MemberList)
	return coreport.ChatroomOperationResult{Removed: raw, Items: items, Result: contact.BaseResult(raw.BaseResponse)}, nil
}

// AddAdmins 请求添加管理员，权限交 Core 校验
func (adapter *Adapter) AddAdmins(ctx context.Context, room string, usernames []string) (coreport.OperationResult, error) {
	response, err := service.AddAdmins(ctx, room, usernames)
	if err != nil {
		return coreport.OperationResult{}, callError("chatroom.AddAdmins", err)
	}
	if response == nil {
		return coreport.OperationResult{}, malformed("chatroom.AddAdmins")
	}
	return contact.BaseResult(convertBaseResponseData(response.BaseResponse)), nil
}

// RemoveAdmins 请求移除管理员
func (adapter *Adapter) RemoveAdmins(ctx context.Context, room string, usernames []string) (coreport.OperationResult, error) {
	response, err := service.RemoveAdmins(ctx, room, usernames)
	if err != nil {
		return coreport.OperationResult{}, callError("chatroom.RemoveAdmins", err)
	}
	if response == nil {
		return coreport.OperationResult{}, malformed("chatroom.RemoveAdmins")
	}
	return contact.BaseResult(convertBaseResponseData(response.BaseResponse)), nil
}

// TransferOwner 转让群主给指定成员
func (adapter *Adapter) TransferOwner(ctx context.Context, room, username string) (coreport.OperationResult, error) {
	response, err := service.TransferOwner(ctx, room, username)
	if err != nil {
		return coreport.OperationResult{}, callError("chatroom.TransferOwner", err)
	}
	if response == nil {
		return coreport.OperationResult{}, malformed("chatroom.TransferOwner")
	}
	return contact.BaseResult(convertBaseResponseData(response.BaseResponse)), nil
}

// SetName 设置群名
func (adapter *Adapter) SetName(ctx context.Context, room, name string) (coreport.OperationResult, error) {
	response, err := service.SetName(ctx, room, name)
	if err != nil {
		return coreport.OperationResult{}, callError("chatroom.SetName", err)
	}
	if response == nil {
		return coreport.OperationResult{}, malformed("chatroom.SetName")
	}
	return contact.OperateResult(convertOperateData(response)), nil
}

// SetRemark 设置或清空群备注
func (adapter *Adapter) SetRemark(ctx context.Context, room, remark string) (coreport.OperationResult, error) {
	response, err := service.SetRemark(ctx, room, remark)
	if err != nil {
		return coreport.OperationResult{}, callError("chatroom.SetRemark", err)
	}
	if response == nil {
		return coreport.OperationResult{}, malformed("chatroom.SetRemark")
	}
	return contact.OperateResult(convertOperateData(response)), nil
}

// SetAnnouncement 原样传递公告内容和版本
func (adapter *Adapter) SetAnnouncement(ctx context.Context, room, content string, infoVersion uint32) (coreport.OperationResult, error) {
	response, err := service.SetAnnouncement(ctx, room, content, infoVersion)
	if err != nil {
		return coreport.OperationResult{}, callError("chatroom.SetAnnouncement", err)
	}
	if response == nil {
		return coreport.OperationResult{}, malformed("chatroom.SetAnnouncement")
	}
	return contact.BaseResult(convertBaseResponseData(response.BaseResponse)), nil
}

// SetDisplayName 设置当前账号的群昵称
func (adapter *Adapter) SetDisplayName(ctx context.Context, room, displayName string) (coreport.OperationResult, error) {
	response, err := service.SetDisplayName(ctx, room, displayName)
	if err != nil {
		return coreport.OperationResult{}, callError("chatroom.SetDisplayName", err)
	}
	if response == nil {
		return coreport.OperationResult{}, malformed("chatroom.SetDisplayName")
	}
	return contact.OperateResult(convertOperateData(response)), nil
}

// SetSavedToContacts 设置明确的群保存状态
func (adapter *Adapter) SetSavedToContacts(ctx context.Context, room string, enabled bool) (coreport.OperationResult, error) {
	response, err := service.SetSavedToContacts(ctx, room, enabled)
	if err != nil {
		return coreport.OperationResult{}, callError("chatroom.SetSavedToContacts", err)
	}
	if response == nil {
		return coreport.OperationResult{}, malformed("chatroom.SetSavedToContacts")
	}
	return contact.OperateResult(convertOperateData(response)), nil
}

// Quit 主动退出指定群
func (adapter *Adapter) Quit(ctx context.Context, room string) (coreport.OperationResult, error) {
	response, err := service.Quit(ctx, room)
	if err != nil {
		return coreport.OperationResult{}, callError("chatroom.Quit", err)
	}
	if response == nil {
		return coreport.OperationResult{}, malformed("chatroom.Quit")
	}
	return contact.OperateResult(convertOperateData(response)), nil
}

// malformed 拒绝空响应
func malformed(operation string) error {
	return &coreport.Error{Operation: operation, Kind: coreport.ErrorMalformedResponse, Message: "Core 返回空响应"}
}
