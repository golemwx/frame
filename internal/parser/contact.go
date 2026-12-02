package parser

import (
	"context"
	"errors"
	"fmt"
	"strings"

	"github.com/golemwx/frame/internal/cache"
	"github.com/golemwx/frame/internal/coreport"
	"github.com/golemwx/frame/internal/util"
	"github.com/golemwx/sdk/topic"
	chatroomtype "github.com/golemwx/sdk/types/chatroom"
	contacttype "github.com/golemwx/sdk/types/contact"
	eventtype "github.com/golemwx/sdk/types/event"
	"google.golang.org/protobuf/proto"
)

// officialVerifyFlag 标识 Core 联系人认证字段中的公众号位
const officialVerifyFlag uint32 = 8

// Contact 将 Core 联系人资料转换为 SDK 联系人；无法确认的联系人类型保持未指定
func Contact(input coreport.ContactData) (*contacttype.Contact, error) {
	return cache.ContactFromCore(input)
}

// handleContact 合并资料变更，避免 Core 未提供的字段覆盖缓存值
func (parser *Parser) handleContact(ctx context.Context, input coreport.ContactData) error {
	if input.Chatroom != nil && strings.HasSuffix(input.Username, "@chatroom") {
		return parser.handleChatroomContact(ctx, input)
	}

	change, err := parser.applyContact(input)
	if err != nil {
		return err
	}
	return parser.publishContactChange(ctx, change)
}

// handleUserUpdate 合并当前账号同步资料中的公开联系人字段
func (parser *Parser) handleUserUpdate(ctx context.Context, input coreport.UserData) error {
	return parser.updateAccountContact(ctx, input.Username, func(account *contacttype.Contact) {
		if input.Nickname != nil {
			account.Nickname = *input.Nickname
		}
		if input.Raw != nil && input.Raw.AvatarBuffer != nil {
			setAccountAvatar(account, nil, nil, input.Raw.AvatarBuffer)
		}
	})
}

// handleUserAvatar 合并当前账号同步头像中的已知地址和图片数据
func (parser *Parser) handleUserAvatar(ctx context.Context, input coreport.AvatarChange) error {
	data := input.Data
	if data == nil && input.Raw != nil {
		data = input.Raw.Buffer
	}
	return parser.updateAccountContact(ctx, nil, func(account *contacttype.Contact) {
		setAccountAvatar(account, input.SmallAvatarURL, input.BigAvatarURL, data)
	})
}

// handleUserExtend 只从扩展资料通知中应用 SDK 联系人公开的头像地址
func (parser *Parser) handleUserExtend(ctx context.Context, input coreport.UserExtendData) error {
	return parser.updateAccountContact(ctx, nil, func(account *contacttype.Contact) {
		setAccountAvatar(account, input.SmallAvatarURL, input.BigAvatarURL, nil)
	})
}

// updateAccountContact 按已确认账号合并资料并发布实际的联系人差异
func (parser *Parser) updateAccountContact(
	ctx context.Context,
	username *string,
	update func(*contacttype.Contact),
) error {
	account, err := parser.account.Account()
	if err != nil {
		return fmt.Errorf("parser: 获取当前账号资料: %w", err)
	}
	if account == nil || account.GetUsername() == "" {
		return errors.New("parser: 当前账号尚未确认，无法处理账号资料通知")
	}
	if username != nil && *username != account.GetUsername() {
		return fmt.Errorf("parser: 账号资料通知 username %q 与当前账号不匹配", *username)
	}

	current, err := parser.contacts.Get(account.GetUsername())
	if err != nil && !errors.Is(err, cache.ErrNotFound) {
		return fmt.Errorf("parser: 读取当前账号联系人资料: %w", err)
	}
	if current == nil {
		current = cloneContact(account)
		current.Type = contacttype.TypeSelf
		current.Data = nil
		if _, err := parser.contacts.Apply(current); err != nil {
			return fmt.Errorf("parser: 初始化当前账号联系人资料: %w", err)
		}
	}

	after := cloneContact(current)
	after.Type = contacttype.TypeSelf
	after.Data = nil
	update(after)

	change, err := parser.contacts.Apply(after)
	if err != nil {
		return fmt.Errorf("parser: 更新当前账号联系人资料: %w", err)
	}
	return parser.publishContactChange(ctx, change)
}

// setAccountAvatar 按字段出现性合并本人头像并复制图片数据
func setAccountAvatar(
	account *contacttype.Contact,
	smallURL, bigURL *string,
	data []byte,
) {
	if smallURL == nil && bigURL == nil && data == nil {
		return
	}
	if account.Avatar == nil {
		account.Avatar = &contacttype.Avatar{}
	}
	if smallURL != nil {
		account.Avatar.Small = *smallURL
	}
	if bigURL != nil {
		account.Avatar.Large = *bigURL
	}
	if data != nil {
		account.Avatar.Data = append([]byte{}, data...)
	}
}

// applyContact 将联系人变化写入缓存，并返回锁外可用的资料差异
func (parser *Parser) applyContact(input coreport.ContactData) (*contacttype.Updated, error) {
	if input.Username == "" {
		return nil, errors.New("parser: 联系人 username 不能为空")
	}
	account, err := parser.account.Account()
	if err != nil {
		return nil, fmt.Errorf("parser: 获取当前账号资料: %w", err)
	}

	before, err := parser.contacts.Get(input.Username)
	if err != nil && !errors.Is(err, cache.ErrNotFound) {
		return nil, fmt.Errorf("parser: 读取联系人 %q: %w", input.Username, err)
	}

	var after *contacttype.Contact
	if before != nil {
		after = mergeContact(before, input)
	} else {
		after, err = Contact(input)
		if err != nil {
			return nil, fmt.Errorf("parser: 处理联系人变更: %w", err)
		}
	}
	if account != nil && account.GetUsername() == input.Username {
		after.Type = contacttype.TypeSelf
		after.Data = nil
	}

	change, err := parser.contacts.Apply(after)
	if err != nil {
		return nil, fmt.Errorf("parser: 更新联系人 %q 缓存: %w", input.Username, err)
	}
	return change, nil
}

// publishContactChange 只发布已有联系人资料的真实变化
func (parser *Parser) publishContactChange(ctx context.Context, change *contacttype.Updated) error {
	if change == nil || change.GetBefore() == nil {
		return nil
	}

	if change.GetBefore().GetType() == contacttype.TypeChatroom ||
		change.GetAfter().GetType() == contacttype.TypeChatroom {
		event := newEvent(topic.ChatroomUpdated)
		event.Data = &eventtype.Event_ChatroomUpdated{
			ChatroomUpdated: &chatroomtype.Updated{
				Before:        change.GetBefore(),
				After:         change.GetAfter(),
				ChangedFields: change.GetChangedFields(),
			},
		}
		return parser.publish(ctx, event)
	}

	event := newEvent(topic.ContactUpdated)
	event.Data = &eventtype.Event_ContactUpdated{ContactUpdated: change}
	return parser.publish(ctx, event)
}

// handleContactDeletion 只在缓存中确实移除联系人时发布关系移除事件
func (parser *Parser) handleContactDeletion(ctx context.Context, input coreport.ContactDeletion) error {
	change, err := parser.contacts.Remove(input.Username)
	if err != nil {
		return fmt.Errorf("parser: 删除联系人 %q: %w", input.Username, err)
	}
	if change == nil || change.GetBefore() == nil {
		return nil
	}

	event := newEvent(topic.ContactRemoved)
	event.Data = &eventtype.Event_ContactRemoved{
		ContactRemoved: &contacttype.Removed{Contact: change.GetBefore()},
	}
	return parser.publish(ctx, event)
}

// mergeContact 仅覆盖通知中实际出现的字段，群资料缺失时保留缓存中的资料
func mergeContact(existing *contacttype.Contact, input coreport.ContactData) *contacttype.Contact {
	result := proto.Clone(existing).(*contacttype.Contact)
	result.Username = input.Username
	result.Nickname = util.DerefOr(input.Nickname, result.Nickname)
	result.Remark = util.DerefOr(input.Remark, result.Remark)
	result.Alias = util.DerefOr(input.Alias, result.Alias)
	mergeAvatar(result, input)

	if strings.HasSuffix(input.Username, "@chatroom") {
		result.Type = contacttype.TypeChatroom
		if input.Chatroom != nil {
			mergeChatroom(result, input.Chatroom)
		}
		return result
	}

	if input.VerifyFlag == nil {
		return result
	}
	if *input.VerifyFlag&officialVerifyFlag != 0 {
		result.Type = contacttype.TypeOfficial
		result.Data = &contacttype.Contact_Official{Official: &contacttype.Official{}}
		return result
	}
	if result.GetType() == contacttype.TypeOfficial {
		result.Type = contacttype.TypeUnspecified
		result.Data = nil
	}

	return result
}

// mergeAvatar 按来源字段出现性更新头像，保留显式空图片与空 URL
func mergeAvatar(contact *contacttype.Contact, input coreport.ContactData) {
	if input.SmallAvatarURL == nil && input.BigAvatarURL == nil && input.AvatarData == nil {
		return
	}
	if contact.Avatar == nil {
		contact.Avatar = &contacttype.Avatar{}
	}
	contact.Avatar.Small = util.DerefOr(input.SmallAvatarURL, contact.Avatar.Small)
	contact.Avatar.Large = util.DerefOr(input.BigAvatarURL, contact.Avatar.Large)
	if input.AvatarData != nil {
		contact.Avatar.Data = make([]byte, len(input.AvatarData))
		copy(contact.Avatar.Data, input.AvatarData)
	}
}

// mergeChatroom 用已知资料补充群联系人，不把缺失字段写成确认过的零值
func mergeChatroom(contact *contacttype.Contact, input *coreport.ChatroomData) {
	current := contact.GetChatroom()
	if current == nil {
		if !hasCompleteChatroomData(input) {
			contact.Data = nil
			return
		}
		contact.Data = &contacttype.Contact_Chatroom{
			Chatroom: &contacttype.Chatroom{},
		}
		current = contact.GetChatroom()
	}
	current.Owner = util.DerefOr(input.Owner, current.Owner)
	current.MemberCount = util.DerefOr(input.MemberCount, current.MemberCount)
	current.Announcement = util.DerefOr(input.Announcement, current.Announcement)
}

// hasCompleteChatroomData 检查 SDK 群资料的非 optional 字段是否全部已知
func hasCompleteChatroomData(input *coreport.ChatroomData) bool {
	return cache.HasCompleteChatroomData(input)
}
