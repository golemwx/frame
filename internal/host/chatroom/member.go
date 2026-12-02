package chatroom

import (
	"context"
	"strings"

	"github.com/golemwx/frame/internal/cache"
	"github.com/golemwx/frame/internal/coreport"
	"github.com/golemwx/frame/internal/host"
	chatroomtype "github.com/golemwx/sdk/types/chatroom"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

// Create 创建群并保留逐项失败或未确认的成员结果
func (service *Service) Create(ctx context.Context, usernames []string) (*chatroomtype.CreateResult, error) {
	if err := service.ready(ctx); err != nil {
		return nil, err
	}
	if err := validateUsernames(usernames); err != nil {
		return nil, err
	}
	result, err := service.core.Create(ctx, usernames)
	if err != nil {
		return nil, host.StatusError(err)
	}
	if !groupUsername(result.Chatroom) {
		return nil, status.Error(codes.Internal, "Core 未确认创建群 username")
	}
	if err := checkOperation(result.Result); err != nil {
		return nil, err
	}

	data := coreport.ContactData{Username: result.Chatroom, Nickname: result.Topic}
	if result.Contact != nil {
		data = *result.Contact
		if data.Username != result.Chatroom {
			return nil, status.Error(codes.Internal, "Core 创建结果中的群身份不一致")
		}
	}
	if data.BigAvatarURL == nil {
		data.BigAvatarURL = result.BigAvatarURL
	}
	if data.SmallAvatarURL == nil {
		data.SmallAvatarURL = result.SmallAvatarURL
	}
	if data.AvatarData == nil && result.AvatarBuffer != nil {
		data.AvatarData = append([]byte(nil), result.AvatarBuffer.Data...)
	}
	group, err := cache.ContactFromCore(data)
	if err != nil {
		return nil, status.Error(codes.Internal, "Core 创建群资料无效")
	}

	items := make(map[string]coreport.ItemResult, len(result.Items))
	requested := make(map[string]struct{}, len(usernames))
	for _, username := range usernames {
		requested[username] = struct{}{}
	}
	for _, item := range result.Items {
		if _, exists := requested[item.Username]; !exists || item.Username == "" {
			return nil, status.Error(codes.Internal, "Core 创建结果包含未知成员")
		}
		if _, exists := items[item.Username]; exists {
			return nil, status.Error(codes.Internal, "Core 创建结果包含重复成员")
		}
		items[item.Username] = item
	}
	failed := make([]string, 0)
	unconfirmed := make([]string, 0)
	for _, username := range usernames {
		item, confirmed := items[username]
		if !confirmed {
			unconfirmed = append(unconfirmed, username)
		} else if item.Code != 0 {
			failed = append(failed, username)
		}
	}
	return &chatroomtype.CreateResult{Chatroom: group, FailedMembers: failed, UnconfirmedMembers: unconfirmed}, nil
}

// AddMembers 按本次详情返回的人数选择直接添加或邀请
func (service *Service) AddMembers(ctx context.Context, room string, usernames []string) error {
	if err := service.ready(ctx); err != nil {
		return err
	}
	if err := validateRoom(room); err != nil {
		return err
	}
	if err := validateUsernames(usernames); err != nil {
		return err
	}
	detail, err := service.contactDetail(ctx, room)
	if err != nil {
		return err
	}
	if !groupUsername(detail.Username) || detail.Chatroom == nil || detail.Chatroom.MemberCount == nil {
		return status.Error(codes.FailedPrecondition, "Core 未返回可确认的群成员人数")
	}
	if err := ctx.Err(); err != nil {
		return host.StatusError(err)
	}

	if *detail.Chatroom.MemberCount <= 40 {
		result, err := service.core.AddMembers(ctx, room, usernames)
		if err != nil {
			return host.StatusError(err)
		}
		if err := checkOperation(result.Result); err != nil {
			return err
		}
		return checkItems(result.Items, usernames)
	}
	result, err := service.core.InviteMembers(ctx, room, usernames)
	if err != nil {
		return host.StatusError(err)
	}
	return checkOperation(result.Result)
}

// RemoveMembers 移除指定成员，关系缓存由后续同步通知更新
func (service *Service) RemoveMembers(ctx context.Context, room string, usernames []string) error {
	if err := service.ready(ctx); err != nil {
		return err
	}
	if err := validateRoom(room); err != nil {
		return err
	}
	if err := validateUsernames(usernames); err != nil {
		return err
	}
	result, err := service.core.RemoveMembers(ctx, room, usernames)
	if err != nil {
		return host.StatusError(err)
	}
	if err := checkOperation(result.Result); err != nil {
		return err
	}
	return checkItems(result.Items, usernames)
}

// AddAdmins 为成员设置管理员身份
func (service *Service) AddAdmins(ctx context.Context, room string, usernames []string) error {
	if err := service.ready(ctx); err != nil {
		return err
	}
	if err := validateRoom(room); err != nil {
		return err
	}
	if err := validateUsernames(usernames); err != nil {
		return err
	}
	result, err := service.core.AddAdmins(ctx, room, usernames)
	if err != nil {
		return host.StatusError(err)
	}
	return checkOperation(result)
}

// RemoveAdmins 取消成员的管理员身份
func (service *Service) RemoveAdmins(ctx context.Context, room string, usernames []string) error {
	if err := service.ready(ctx); err != nil {
		return err
	}
	if err := validateRoom(room); err != nil {
		return err
	}
	if err := validateUsernames(usernames); err != nil {
		return err
	}
	result, err := service.core.RemoveAdmins(ctx, room, usernames)
	if err != nil {
		return host.StatusError(err)
	}
	return checkOperation(result)
}

// TransferOwner 将群主身份转交给指定成员
func (service *Service) TransferOwner(ctx context.Context, room, username string) error {
	if err := service.ready(ctx); err != nil {
		return err
	}
	if err := validateRoom(room); err != nil {
		return err
	}
	if err := validateUsernames([]string{username}); err != nil {
		return err
	}
	result, err := service.core.TransferOwner(ctx, room, username)
	if err != nil {
		return host.StatusError(err)
	}
	return checkOperation(result)
}

// checkItems 校验成员逐项身份与操作状态
func checkItems(items []coreport.ItemResult, requested []string) error {
	if len(items) != len(requested) {
		return status.Error(codes.Internal, "Core 未返回完整的成员逐项结果")
	}
	want := make(map[string]struct{}, len(requested))
	for _, username := range requested {
		want[username] = struct{}{}
	}
	seen := make(map[string]struct{}, len(items))
	failed := make([]string, 0)
	for _, item := range items {
		if _, ok := want[item.Username]; !ok || item.Username == "" {
			return status.Error(codes.Internal, "Core 成员逐项结果身份不一致")
		}
		if _, ok := seen[item.Username]; ok {
			return status.Error(codes.Internal, "Core 成员逐项结果包含重复 username")
		}
		seen[item.Username] = struct{}{}
		if item.Code != 0 {
			failed = append(failed, item.Username)
		}
	}
	if len(failed) > 0 {
		return status.Errorf(codes.Unknown, "群成员操作部分失败：%s", strings.Join(failed, ", "))
	}
	return nil
}
