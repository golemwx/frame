package parser

import (
	"context"
	"errors"
	"fmt"

	"github.com/golemwx/frame/internal/cache"
	"github.com/golemwx/frame/internal/coreport"
	"github.com/golemwx/frame/internal/util"
	"github.com/golemwx/sdk/topic"
	chatroomtype "github.com/golemwx/sdk/types/chatroom"
	contacttype "github.com/golemwx/sdk/types/contact"
	eventtype "github.com/golemwx/sdk/types/event"
	"google.golang.org/protobuf/proto"
)

// Member 将 Core 群成员资料转换为 SDK 成员，不推断未知角色。
func Member(input coreport.MemberData) (*chatroomtype.Member, error) {
	if input.Room == "" || input.Username == "" {
		return nil, errors.New("parser: 群成员 room 和 username 均不能为空")
	}

	result := &chatroomtype.Member{
		Chatroom:    input.Room,
		Username:    input.Username,
		Nickname:    util.DerefOr(input.Nickname, ""),
		Remark:      util.DerefOr(input.Remark, ""),
		DisplayName: util.DerefOr(input.DisplayName, ""),
		Alias:       util.DerefOr(input.Alias, ""),
		Inviter:     util.DerefOr(input.InviterUsername, ""),
		Country:     util.DerefOr(input.Country, ""),
		Province:    util.DerefOr(input.Province, ""),
		City:        util.DerefOr(input.City, ""),
		Signature:   util.DerefOr(input.Signature, ""),
	}

	if input.SmallAvatarURL != nil || input.BigAvatarURL != nil || input.AvatarData != nil {
		result.Avatar = &contacttype.Avatar{
			Small: util.DerefOr(input.SmallAvatarURL, ""),
			Large: util.DerefOr(input.BigAvatarURL, ""),
		}
		if input.AvatarData != nil {
			result.Avatar.Data = make([]byte, len(input.AvatarData))
			copy(result.Avatar.Data, input.AvatarData)
		}
	}

	return result, nil
}

// handleChatroomContact 同步群资料、公告和明确提供的完整成员名单。
func (parser *Parser) handleChatroomContact(ctx context.Context, input coreport.ContactData) error {
	if input.Username == "" {
		return errors.New("parser: 群联系人 username 不能为空")
	}

	var listedMembers []coreport.MemberData
	if input.Chatroom.Members != nil {
		var err error
		listedMembers, err = validateMemberList(input.Username, input.Chatroom.Members)
		if err != nil {
			return err
		}
	}

	existing, err := parser.contacts.Get(input.Username)
	if err != nil && !errors.Is(err, cache.ErrNotFound) {
		return fmt.Errorf("parser: 读取群联系人 %q: %w", input.Username, err)
	}

	announcement := input.Chatroom.Announcement
	knownChatroom := existing != nil && existing.GetChatroom() != nil
	if announcement != nil && !knownChatroom && !hasCompleteChatroomData(input.Chatroom) {
		return fmt.Errorf("parser: 群 %q 缺少完整资料，无法安全保存公告", input.Username)
	}

	profileInput := input
	if announcement != nil && knownChatroom {
		chatroom := *input.Chatroom
		chatroom.Announcement = nil
		profileInput.Chatroom = &chatroom
	}
	change, err := parser.applyContact(profileInput)
	if err != nil {
		return err
	}
	if err := parser.publishContactChange(ctx, change); err != nil {
		return err
	}

	if announcement != nil && existing != nil {
		if knownChatroom {
			change, err := parser.contacts.SetAnnouncement(input.Username, *announcement)
			if err != nil {
				return fmt.Errorf("parser: 更新群 %q 公告缓存: %w", input.Username, err)
			}
			if change != nil {
				before := &chatroomtype.Announcement{
					Content: change.GetBefore().GetChatroom().GetAnnouncement(),
				}
				after := &chatroomtype.Announcement{
					Content: change.GetAfter().GetChatroom().GetAnnouncement(),
				}
				if err := parser.publishAnnouncement(ctx, input.Username, before, after); err != nil {
					return err
				}
			}
		} else if change != nil && change.GetAfter().GetChatroom() != nil {
			if err := parser.publishAnnouncement(
				ctx,
				input.Username,
				nil,
				&chatroomtype.Announcement{Content: *announcement},
			); err != nil {
				return err
			}
		}
	}

	if input.Chatroom.Members == nil {
		return nil
	}
	return parser.replaceMemberList(ctx, input.Username, listedMembers)
}

// handleMemberUpdate 只处理能明确关联到群的成员资料通知。
func (parser *Parser) handleMemberUpdate(ctx context.Context, input coreport.MemberData) error {
	member, err := parser.memberWithContext(input)
	if err != nil {
		return err
	}

	change, err := parser.members.Apply(member)
	if err != nil {
		return fmt.Errorf("parser: 更新群 %q 成员 %q 缓存: %w", input.Room, input.Username, err)
	}
	if change == nil || change.GetBefore() == nil {
		return nil
	}
	return parser.publishMemberUpdated(ctx, change)
}

// handleMemberDisplayName 只修改指定成员的群内显示名。
func (parser *Parser) handleMemberDisplayName(ctx context.Context, input coreport.MemberDisplayName) error {
	if input.Room == "" || input.Username == "" || input.DisplayName == nil {
		return errors.New("parser: 群成员显示名通知缺少 room、username 或 display name")
	}

	change, err := parser.members.SetDisplayName(input.Room, input.Username, *input.DisplayName)
	if err != nil {
		return fmt.Errorf("parser: 更新群 %q 成员 %q 显示名: %w", input.Room, input.Username, err)
	}
	if change == nil {
		return nil
	}
	return parser.publishMemberUpdated(ctx, change)
}

// handleMemberQuit 按通知身份删除成员关系，当前账号退群时只发布本人离群事件。
func (parser *Parser) handleMemberQuit(ctx context.Context, input coreport.MemberQuit) error {
	username := util.DerefOr(input.Username, "")
	if input.Room == "" || username == "" {
		return errors.New("parser: 群成员退出通知缺少 room 或 username")
	}

	account, err := parser.account.Account()
	if err != nil {
		return fmt.Errorf("parser: 获取当前账号资料: %w", err)
	}
	if account == nil || account.GetUsername() == "" {
		return errors.New("parser: 当前账号尚未确认，无法判断退群成员身份")
	}

	if username != account.GetUsername() {
		change, err := parser.members.Remove(input.Room, username)
		if err != nil {
			return fmt.Errorf("parser: 移除群 %q 成员 %q: %w", input.Room, username, err)
		}
		if change == nil || change.GetBefore() == nil {
			return nil
		}
		return parser.publishMemberLeft(ctx, change.GetBefore(), chatroomtype.LeaveReasonUnspecified)
	}

	change, err := parser.contacts.Remove(input.Room)
	if err != nil {
		return fmt.Errorf("parser: 移除已退出的群联系人 %q: %w", input.Room, err)
	}
	if _, err := parser.members.RemoveRoom(input.Room); err != nil {
		return fmt.Errorf("parser: 清理已退出群 %q 的成员缓存: %w", input.Room, err)
	}
	if change == nil || change.GetBefore() == nil {
		return nil
	}

	event := newEvent(topic.ChatroomLeft)
	event.Data = &eventtype.Event_ChatroomLeft{
		ChatroomLeft: &chatroomtype.Left{
			Chatroom: change.GetBefore(),
			Reason:   chatroomtype.LeaveReasonUnspecified,
		},
	}
	return parser.publish(ctx, event)
}

// memberWithContext 合并已知成员字段，并仅根据群主资料确定 Owner 角色。
func (parser *Parser) memberWithContext(input coreport.MemberData) (*chatroomtype.Member, error) {
	member, err := Member(input)
	if err != nil {
		return nil, err
	}

	existing, err := parser.members.Get(input.Room, input.Username)
	if err == nil {
		member = mergeMember(existing, input)
	} else if !errors.Is(err, cache.ErrNotFound) {
		return nil, fmt.Errorf("parser: 读取群 %q 成员 %q: %w", input.Room, input.Username, err)
	}

	group, err := parser.contacts.Get(input.Room)
	if err != nil && !errors.Is(err, cache.ErrNotFound) {
		return nil, fmt.Errorf("parser: 读取群 %q 资料: %w", input.Room, err)
	}
	if group != nil && group.GetChatroom() != nil && group.GetChatroom().GetOwner() != "" {
		if member.GetUsername() == group.GetChatroom().GetOwner() {
			member.Role = chatroomtype.MemberRoleOwner
		} else if member.GetRole() == chatroomtype.MemberRoleOwner {
			member.Role = chatroomtype.MemberRoleUnspecified
		}
	}

	return member, nil
}

// replaceMemberList 比较已确认完整的名单；首次建立基线时不发布历史关系事件。
func (parser *Parser) replaceMemberList(
	ctx context.Context,
	room string,
	input []coreport.MemberData,
) error {
	loaded := parser.members.Loaded(room)
	members := make([]*chatroomtype.Member, 0, len(input))
	for _, data := range input {
		member, err := parser.memberWithContext(data)
		if err != nil {
			return err
		}
		members = append(members, member)
	}

	changes, err := parser.members.Replace(room, members)
	if err != nil {
		return fmt.Errorf("parser: 替换群 %q 成员完整名单: %w", room, err)
	}
	if !loaded {
		return nil
	}
	return parser.publishMemberChanges(ctx, changes)
}

// validateMemberList 拒绝缺失、不完整、越群或重复的成员名单项。
func validateMemberList(room string, input *coreport.MemberListData) ([]coreport.MemberData, error) {
	if input == nil || input.Count == nil || input.Members == nil || uint64(*input.Count) != uint64(len(input.Members)) {
		return nil, fmt.Errorf("parser: 群 %q 的成员名单不完整", room)
	}

	seen := make(map[string]struct{}, len(input.Members))
	members := make([]coreport.MemberData, len(input.Members))
	for index, member := range input.Members {
		if member.Room != room {
			return nil, fmt.Errorf("parser: 群 %q 成员名单第 %d 项所属群不匹配", room, index)
		}
		if _, err := Member(member); err != nil {
			return nil, fmt.Errorf("parser: 群 %q 成员名单第 %d 项无效: %w", room, index, err)
		}
		if _, exists := seen[member.Username]; exists {
			return nil, fmt.Errorf("parser: 群 %q 成员名单包含重复 username %q", room, member.Username)
		}
		seen[member.Username] = struct{}{}
		members[index] = member
	}
	return members, nil
}

// mergeMember 只覆盖 Core 本次提供的成员资料字段。
func mergeMember(existing *chatroomtype.Member, input coreport.MemberData) *chatroomtype.Member {
	member := proto.Clone(existing).(*chatroomtype.Member)
	member.Nickname = util.DerefOr(input.Nickname, member.Nickname)
	member.Remark = util.DerefOr(input.Remark, member.Remark)
	member.DisplayName = util.DerefOr(input.DisplayName, member.DisplayName)
	member.Alias = util.DerefOr(input.Alias, member.Alias)
	member.Inviter = util.DerefOr(input.InviterUsername, member.Inviter)
	member.Country = util.DerefOr(input.Country, member.Country)
	member.Province = util.DerefOr(input.Province, member.Province)
	member.City = util.DerefOr(input.City, member.City)
	member.Signature = util.DerefOr(input.Signature, member.Signature)
	if input.SmallAvatarURL != nil || input.BigAvatarURL != nil || input.AvatarData != nil {
		if member.Avatar == nil {
			member.Avatar = &contacttype.Avatar{}
		}
		member.Avatar.Small = util.DerefOr(input.SmallAvatarURL, member.Avatar.Small)
		member.Avatar.Large = util.DerefOr(input.BigAvatarURL, member.Avatar.Large)
		if input.AvatarData != nil {
			member.Avatar.Data = make([]byte, len(input.AvatarData))
			copy(member.Avatar.Data, input.AvatarData)
		}
	}
	return member
}

// publishMemberChanges 按名单差异发布加入、离开和资料变化事件。
func (parser *Parser) publishMemberChanges(ctx context.Context, changes []*chatroomtype.MemberUpdated) error {
	for _, change := range changes {
		switch {
		case change.GetBefore() == nil && change.GetAfter() != nil:
			if err := parser.publishMemberJoined(ctx, change.GetAfter()); err != nil {
				return err
			}
		case change.GetBefore() != nil && change.GetAfter() == nil:
			if err := parser.publishMemberLeft(ctx, change.GetBefore(), chatroomtype.LeaveReasonUnspecified); err != nil {
				return err
			}
		case change.GetBefore() != nil && change.GetAfter() != nil:
			if err := parser.publishMemberUpdated(ctx, change); err != nil {
				return err
			}
		}
	}
	return nil
}

// publishMemberJoined 发布完整名单确认的新成员关系。
func (parser *Parser) publishMemberJoined(ctx context.Context, member *chatroomtype.Member) error {
	event := newEvent(topic.ChatroomMemberJoined)
	event.Data = &eventtype.Event_ChatroomMemberJoined{
		ChatroomMemberJoined: &chatroomtype.MemberJoined{
			Chatroom: member.GetChatroom(),
			Member:   member,
		},
	}
	return parser.publish(ctx, event)
}

// publishMemberLeft 发布已确认删除的群成员关系。
func (parser *Parser) publishMemberLeft(
	ctx context.Context,
	member *chatroomtype.Member,
	reason chatroomtype.LeaveReason,
) error {
	event := newEvent(topic.ChatroomMemberLeft)
	event.Data = &eventtype.Event_ChatroomMemberLeft{
		ChatroomMemberLeft: &chatroomtype.MemberLeft{
			Chatroom: member.GetChatroom(),
			Member:   member,
			Reason:   reason,
		},
	}
	return parser.publish(ctx, event)
}

// publishMemberUpdated 发布群成员缓存中的资料差异。
func (parser *Parser) publishMemberUpdated(ctx context.Context, change *chatroomtype.MemberUpdated) error {
	event := newEvent(topic.ChatroomMemberUpdated)
	event.Data = &eventtype.Event_ChatroomMemberUpdated{ChatroomMemberUpdated: change}
	return parser.publish(ctx, event)
}

// publishAnnouncement 发布群公告正文变化，不补造编辑者和发布时间。
func (parser *Parser) publishAnnouncement(
	ctx context.Context,
	room string,
	before, after *chatroomtype.Announcement,
) error {
	event := newEvent(topic.ChatroomAnnouncementUpdated)
	event.Data = &eventtype.Event_ChatroomAnnouncementUpdated{
		ChatroomAnnouncementUpdated: &chatroomtype.AnnouncementUpdated{
			Chatroom: room,
			Before:   before,
			After:    after,
		},
	}
	return parser.publish(ctx, event)
}
