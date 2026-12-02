package chatroom

import (
	"context"
	"strings"

	"github.com/golemwx/frame/internal/host"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

// SetName 设置非空白群名称
func (service *Service) SetName(ctx context.Context, room, name string) error {
	if err := service.ready(ctx); err != nil {
		return err
	}
	if err := validateRoom(room); err != nil {
		return err
	}
	if strings.TrimSpace(name) == "" {
		return status.Error(codes.InvalidArgument, "群名称不能为空")
	}
	result, err := service.core.SetName(ctx, room, name)
	if err != nil {
		return host.StatusError(err)
	}
	return checkOperation(result)
}

// SetRemark 设置或清除当前账号对群的备注
func (service *Service) SetRemark(ctx context.Context, room, remark string) error {
	if err := service.ready(ctx); err != nil {
		return err
	}
	if err := validateRoom(room); err != nil {
		return err
	}
	result, err := service.contactCore.SetRemark(ctx, room, remark)
	if err != nil {
		return host.StatusError(err)
	}
	return checkOperation(result)
}

// SetAnnouncement 按 Core 当前信息版本提交公告，不乐观更新缓存
func (service *Service) SetAnnouncement(ctx context.Context, room, content string) error {
	if err := service.ready(ctx); err != nil {
		return err
	}
	if err := validateRoom(room); err != nil {
		return err
	}
	info, err := service.core.Info(ctx, room)
	if err != nil {
		return host.StatusError(err)
	}
	if info.Chatroom != room {
		return status.Error(codes.Internal, "Core 群资料响应与查询目标不一致")
	}
	if info.Raw != nil {
		if err := checkRawBaseResponse(info.Raw.BaseResponse); err != nil {
			return err
		}
	}
	if info.InfoVersion == nil || *info.InfoVersion < 0 {
		return status.Error(codes.FailedPrecondition, "Core 群公告版本未确认")
	}
	result, err := service.core.SetAnnouncement(ctx, room, content, uint32(*info.InfoVersion))
	if err != nil {
		return host.StatusError(err)
	}
	return checkOperation(result)
}

// SetDisplayName 设置当前账号在群内显示的昵称
func (service *Service) SetDisplayName(ctx context.Context, room, displayName string) error {
	if err := service.ready(ctx); err != nil {
		return err
	}
	if err := validateRoom(room); err != nil {
		return err
	}
	account, err := service.state.Account()
	if err != nil {
		return host.StatusError(err)
	}
	if account == nil || account.GetUsername() == "" {
		return status.Error(codes.FailedPrecondition, "当前账号尚未确认")
	}
	result, err := service.core.SetDisplayName(ctx, room, displayName)
	if err != nil {
		return host.StatusError(err)
	}
	return checkOperation(result)
}

// Save 设置群是否保存在通讯录
func (service *Service) Save(ctx context.Context, room string, enabled bool) error {
	if err := service.ready(ctx); err != nil {
		return err
	}
	if err := validateRoom(room); err != nil {
		return err
	}
	result, err := service.core.SetSavedToContacts(ctx, room, enabled)
	if err != nil {
		return host.StatusError(err)
	}
	return checkOperation(result)
}

// Quit 退出群聊；成员关系由后续同步通知更新
func (service *Service) Quit(ctx context.Context, room string) error {
	if err := service.ready(ctx); err != nil {
		return err
	}
	if err := validateRoom(room); err != nil {
		return err
	}
	result, err := service.core.Quit(ctx, room)
	if err != nil {
		return host.StatusError(err)
	}
	return checkOperation(result)
}
