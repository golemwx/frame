package chatroom

import (
	"context"
	"errors"
	"slices"
	"time"

	"github.com/golemwx/frame/internal/cache"
	"github.com/golemwx/frame/internal/coreport"
	"github.com/golemwx/frame/internal/host"
	"github.com/golemwx/frame/internal/parser"
	"github.com/golemwx/frame/internal/util"
	chatroomtype "github.com/golemwx/sdk/types/chatroom"
	contacttype "github.com/golemwx/sdk/types/contact"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
	"google.golang.org/protobuf/types/known/timestamppb"
)

// Info 返回缓存中的群联系人资料，必要时按 username 回源补全
func (service *Service) Info(ctx context.Context, room string) (*contacttype.Contact, error) {
	if err := service.ready(ctx); err != nil {
		return nil, err
	}
	if err := validateRoom(room); err != nil {
		return nil, err
	}
	contact, err := service.contacts.Resolve(ctx, room)
	if err != nil {
		return nil, mapCacheError(err)
	}
	if !groupUsername(contact.GetUsername()) {
		return nil, status.Error(codes.InvalidArgument, "目标联系人不是群聊")
	}
	if contact.GetType() == contacttype.TypeChatroom && contact.GetChatroom() != nil {
		return contact, nil
	}

	// 联系人详情不含公告时，与群详情合并后再写入完整 SDK 群资料
	if err := service.refreshInfo(ctx, room); err != nil {
		return nil, err
	}
	return service.contacts.Get(room)
}

// Announcement 查询群公告正文及 Core 实际提供的编辑资料
func (service *Service) Announcement(ctx context.Context, room string) (*chatroomtype.Announcement, error) {
	if err := service.ready(ctx); err != nil {
		return nil, err
	}
	if err := validateRoom(room); err != nil {
		return nil, err
	}
	info, err := service.core.Info(ctx, room)
	if err != nil {
		return nil, host.StatusError(err)
	}
	if info.Chatroom != room {
		return nil, status.Error(codes.Internal, "Core 群公告响应与查询目标不一致")
	}
	if info.Raw != nil {
		if err := checkRawBaseResponse(info.Raw.BaseResponse); err != nil {
			return nil, err
		}
	}
	announcement := &chatroomtype.Announcement{}
	announcement.Content = util.DerefOr(info.Announcement, "")
	announcement.Editor = util.DerefOr(info.AnnouncementEditor, "")
	if info.AnnouncementPublishTime != nil {
		timestamp := timestamppb.New(time.Unix(*info.AnnouncementPublishTime, 0))
		if err := timestamp.CheckValid(); err != nil {
			return nil, status.Error(codes.Internal, "Core 公告时间无效")
		}
		announcement.Timestamp = timestamp
	}
	return announcement, nil
}

// QRCode 返回 Core 提供的二维码图片字节
func (service *Service) QRCode(ctx context.Context, room string) ([]byte, error) {
	if err := service.ready(ctx); err != nil {
		return nil, err
	}
	if err := validateRoom(room); err != nil {
		return nil, err
	}
	result, err := service.core.QRCode(ctx, room)
	if err != nil {
		return nil, host.StatusError(err)
	}
	if result.Raw == nil {
		return nil, status.Error(codes.Internal, "Core 群二维码响应为空")
	}
	if err := checkRawBaseResponse(result.Raw.BaseResponse); err != nil {
		return nil, err
	}
	if len(result.Image) == 0 {
		return nil, status.Error(codes.Unimplemented, "Core 未提供二维码图片数据")
	}
	return append([]byte(nil), result.Image...), nil
}

// Members 返回已加载的成员副本；名单缺失时查询完整名单后补入共享缓存
func (service *Service) Members(ctx context.Context, room string) ([]*chatroomtype.Member, error) {
	if err := service.ready(ctx); err != nil {
		return nil, err
	}
	if err := validateRoom(room); err != nil {
		return nil, err
	}
	if members, err := service.members.List(room); err == nil {
		return members, nil
	} else if !errors.Is(err, cache.ErrNotLoaded) {
		return nil, mapCacheError(err)
	}

	members, err := service.loadMembers(ctx, room)
	if err != nil {
		return nil, err
	}
	return members, nil
}

// Refresh 强制刷新目标群资料及公告，不合成 SDK 事件
func (service *Service) Refresh(ctx context.Context, key string) (host.RefreshResult, error) {
	if err := service.ready(ctx); err != nil {
		return host.RefreshResult{}, err
	}
	rooms, err := service.refreshTargets(ctx, key)
	if err != nil {
		return host.RefreshResult{}, err
	}
	var result host.RefreshResult
	for _, room := range rooms {
		if err := ctx.Err(); err != nil {
			return result, host.StatusError(err)
		}
		result.Queried++
		if err := service.refreshInfo(ctx, room); err != nil {
			result.Failed++
			if ctx.Err() != nil {
				return result, host.StatusError(ctx.Err())
			}
		}
	}
	if result.Failed > 0 {
		return result, status.Errorf(codes.Unknown, "群资料刷新部分失败：%d/%d", result.Failed, result.Queried)
	}
	return result, nil
}

// RefreshMembers 强制刷新目标群的完整成员名单，不合成 SDK 事件
func (service *Service) RefreshMembers(ctx context.Context, key string) (host.RefreshResult, error) {
	if err := service.ready(ctx); err != nil {
		return host.RefreshResult{}, err
	}
	rooms, err := service.refreshTargets(ctx, key)
	if err != nil {
		return host.RefreshResult{}, err
	}
	var result host.RefreshResult
	for _, room := range rooms {
		if err := ctx.Err(); err != nil {
			return result, host.StatusError(err)
		}
		result.Queried++
		if _, err := service.loadMembers(ctx, room); err != nil {
			result.Failed++
			if ctx.Err() != nil {
				return result, host.StatusError(ctx.Err())
			}
		}
	}
	if result.Failed > 0 {
		return result, status.Errorf(codes.Unknown, "群成员刷新部分失败：%d/%d", result.Failed, result.Queried)
	}
	return result, nil
}

// loadMembers 确认完整名单并更新共享成员缓存
func (service *Service) loadMembers(ctx context.Context, room string) ([]*chatroomtype.Member, error) {
	result, err := service.core.ListMembers(ctx, room)
	if err != nil {
		return nil, host.StatusError(err)
	}
	if result.Chatroom != room || result.Count == nil || result.Members == nil {
		return nil, status.Error(codes.Internal, "Core 未返回可确认的完整群成员名单")
	}
	if err := checkOperation(result.Result); err != nil {
		return nil, err
	}
	if uint64(*result.Count) != uint64(len(result.Members)) {
		return nil, status.Error(codes.Internal, "Core 群成员数量与名单不一致")
	}
	seen := make(map[string]struct{}, len(result.Members))
	for _, data := range result.Members {
		if data.Room != room || data.Username == "" {
			return nil, status.Error(codes.Internal, "Core 群成员身份不完整")
		}
		if _, exists := seen[data.Username]; exists {
			return nil, status.Error(codes.Internal, "Core 群成员名单包含重复 username")
		}
		seen[data.Username] = struct{}{}
	}

	tickets := make(map[string]string)
	if len(result.Members) > 0 {
		tickets, err = service.completeMembers(ctx, room, result.Members)
		if err != nil {
			return nil, err
		}
	}

	group, _ := service.contacts.Get(room)
	owner := ""
	if group != nil && group.GetChatroom() != nil {
		owner = group.GetChatroom().GetOwner()
	}
	members := make([]*chatroomtype.Member, 0, len(result.Members))
	for _, data := range result.Members {
		member, err := parser.Member(data)
		if err != nil {
			return nil, status.Error(codes.Internal, "Core 群成员资料无法转换")
		}
		member.Ticket = tickets[data.Username]
		if owner != "" && owner == member.GetUsername() {
			member.Role = chatroomtype.MemberRoleOwner
		}
		members = append(members, member)
	}
	if _, err := service.members.Replace(room, members); err != nil {
		return nil, status.Error(codes.Internal, "群成员名单无法写入缓存")
	}
	return service.members.List(room)
}

// completeMembers 查询成员详情并关联明确的申请票据
func (service *Service) completeMembers(ctx context.Context, room string, members []coreport.MemberData) (map[string]string, error) {
	usernames := make([]string, len(members))
	wanted := make(map[string]struct{}, len(members))
	for index, member := range members {
		usernames[index] = member.Username
		wanted[member.Username] = struct{}{}
	}
	result, err := service.core.MemberDetail(ctx, room, usernames)
	if err != nil {
		return nil, host.StatusError(err)
	}
	if result.Raw == nil || result.Raw.BaseResponse == nil || result.Raw.BaseResponse.Code == nil {
		return nil, status.Error(codes.Internal, "Core 群成员详情响应缺少业务状态")
	}
	if *result.Raw.BaseResponse.Code != 0 {
		return nil, status.Error(codes.Unknown, "Core 群成员详情查询失败")
	}
	for _, code := range result.Codes {
		if code != 0 {
			return nil, status.Error(codes.Unknown, "Core 群成员详情查询失败")
		}
	}

	details := make(map[string]coreport.ContactData, len(result.Contacts))
	if len(result.Items) > 0 {
		if len(result.Codes) > 0 && len(result.Codes) != len(result.Items) {
			return nil, status.Error(codes.Internal, "Core 群成员详情状态与身份数量不一致")
		}
		seen := make(map[string]struct{}, len(result.Items))
		for _, item := range result.Items {
			if item.Contact == nil || item.Result.Username != item.Contact.Username {
				return nil, status.Error(codes.Internal, "Core 群成员详情身份不完整")
			}
			if _, ok := wanted[item.Result.Username]; !ok {
				return nil, status.Error(codes.Internal, "Core 返回了非请求群成员详情")
			}
			if item.Result.Code != 0 {
				return nil, status.Error(codes.Unknown, "Core 群成员详情查询失败")
			}
			if _, exists := seen[item.Result.Username]; exists {
				return nil, status.Error(codes.Internal, "Core 群成员详情包含重复 username")
			}
			seen[item.Result.Username] = struct{}{}
			details[item.Result.Username] = *item.Contact
		}
	} else if len(result.Contacts) > 0 {
		if len(result.Codes) != len(result.Contacts) {
			return nil, status.Error(codes.Internal, "Core 群成员详情状态与资料数量不一致")
		}
		seen := make(map[string]struct{}, len(result.Contacts))
		for _, contact := range result.Contacts {
			if _, ok := wanted[contact.Username]; !ok || contact.Username == "" {
				return nil, status.Error(codes.Internal, "Core 返回了非请求群成员详情")
			}
			if _, exists := seen[contact.Username]; exists {
				return nil, status.Error(codes.Internal, "Core 群成员详情包含重复 username")
			}
			seen[contact.Username] = struct{}{}
			details[contact.Username] = contact
		}
	}

	tickets := make(map[string]string, len(result.Tickets))
	for _, ticket := range result.Tickets {
		if ticket.Username != nil && ticket.Ticket != nil {
			tickets[*ticket.Username] = *ticket.Ticket
		}
	}
	for index := range members {
		if detail, ok := details[members[index].Username]; ok {
			members[index] = mergeMemberDetail(members[index], detail)
		}
	}
	return tickets, nil
}

// mergeMemberDetail 只用联系人详情补齐名单缺失的公开字段
func mergeMemberDetail(member coreport.MemberData, detail coreport.ContactData) coreport.MemberData {
	if member.Nickname == nil {
		member.Nickname = detail.Nickname
	}
	if member.Remark == nil {
		member.Remark = detail.Remark
	}
	if member.Alias == nil {
		member.Alias = detail.Alias
	}
	if member.Gender == nil {
		member.Gender = detail.Gender
	}
	if member.Country == nil {
		member.Country = detail.Country
	}
	if member.Province == nil {
		member.Province = detail.Province
	}
	if member.City == nil {
		member.City = detail.City
	}
	if member.Signature == nil {
		member.Signature = detail.Signature
	}
	if member.BigAvatarURL == nil {
		member.BigAvatarURL = detail.BigAvatarURL
	}
	if member.SmallAvatarURL == nil {
		member.SmallAvatarURL = detail.SmallAvatarURL
	}
	if member.AvatarData == nil && detail.AvatarData != nil {
		member.AvatarData = slices.Clone(detail.AvatarData)
	}
	return member
}

// refreshTargets 将刷新选择器绑定为确定的群用户名
func (service *Service) refreshTargets(ctx context.Context, key string) ([]string, error) {
	if key != "" {
		contact, err := service.contacts.Resolve(ctx, key)
		if err != nil {
			return nil, mapCacheError(err)
		}
		if !groupUsername(contact.GetUsername()) {
			return nil, status.Error(codes.InvalidArgument, "刷新目标不是群聊")
		}
		return []string{contact.GetUsername()}, nil
	}
	contacts := service.contacts.List()
	rooms := make([]string, 0)
	for _, contact := range contacts {
		if contact.GetType() == contacttype.TypeChatroom && groupUsername(contact.GetUsername()) {
			rooms = append(rooms, contact.GetUsername())
		}
	}
	return rooms, nil
}

// refreshInfo 合并群联系人与公告查询后更新缓存
func (service *Service) refreshInfo(ctx context.Context, room string) error {
	data, err := service.contactDetail(ctx, room)
	if err != nil {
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

	chatroom := &coreport.ChatroomData{}
	if data.Chatroom != nil {
		*chatroom = *data.Chatroom
	}
	// 公告以群详情为准；Core 对从未发布公告的群不返回该字段，此时视为确认的空公告，
	// 与缺失群主或人数不同，不应阻塞资料刷新
	announcement := util.DerefOr(info.Announcement, "")
	chatroom.Announcement = &announcement
	if chatroom.Owner == nil || chatroom.MemberCount == nil {
		return status.Error(codes.FailedPrecondition, "群资料尚不完整，无法安全刷新")
	}
	data.Chatroom = chatroom
	contact, err := cache.ContactFromCore(data)
	if err != nil {
		return status.Error(codes.Internal, "Core 群联系人资料无效")
	}
	if _, err := service.contacts.Apply(contact); err != nil {
		return status.Error(codes.Internal, "Core 群联系人资料无法写入缓存")
	}
	return nil
}

// contactDetail 查询并确认群联系人身份与逐项状态
func (service *Service) contactDetail(ctx context.Context, room string) (coreport.ContactData, error) {
	result, err := service.contactCore.Detail(ctx, []string{room})
	if err != nil {
		return coreport.ContactData{}, host.StatusError(err)
	}
	if result.Raw == nil {
		return coreport.ContactData{}, status.Error(codes.Internal, "Core 群联系人详情响应为空")
	}
	if result.Raw.BaseResponse != nil {
		if err := checkRawBaseResponse(result.Raw.BaseResponse); err != nil {
			return coreport.ContactData{}, err
		}
	}
	if len(result.Items) == 1 {
		item := result.Items[0]
		if item.Contact == nil || item.Contact.Username != room || item.Result.Username != room {
			return coreport.ContactData{}, status.Error(codes.Internal, "Core 返回的群联系人与查询目标不一致")
		}
		if item.Result.Code != 0 {
			return coreport.ContactData{}, status.Error(codes.Unknown, "Core 群联系人详情查询失败")
		}
		return *item.Contact, nil
	}
	if len(result.Items) > 0 || len(result.Contacts) != 1 || len(result.Codes) != 1 {
		return coreport.ContactData{}, status.Error(codes.Internal, "Core 未返回唯一且可确认的群联系人详情")
	}
	if result.Codes[0] != 0 || result.Contacts[0].Username != room {
		return coreport.ContactData{}, status.Error(codes.Unknown, "Core 群联系人详情查询失败")
	}
	return result.Contacts[0], nil
}
