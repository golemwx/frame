package cache

import (
	"errors"
	"strings"

	"github.com/golemwx/frame/internal/coreport"
	contacttype "github.com/golemwx/sdk/types/contact"
)

// officialVerifyFlag 标识 Core 联系人认证字段中的公众号位
const officialVerifyFlag uint32 = 8

// ContactFromCore 将 Core 联系人资料转换为共享 SDK 联系人
func ContactFromCore(input coreport.ContactData) (*contacttype.Contact, error) {
	if input.Username == "" {
		return nil, errors.New("联系人 username 不能为空")
	}

	result := &contacttype.Contact{
		Username: input.Username,
		Nickname: contactValue(input.Nickname, ""),
		Remark:   contactValue(input.Remark, ""),
		Alias:    contactValue(input.Alias, ""),
	}

	if input.SmallAvatarURL != nil || input.BigAvatarURL != nil || input.AvatarData != nil {
		result.Avatar = &contacttype.Avatar{
			Small: contactValue(input.SmallAvatarURL, ""),
			Large: contactValue(input.BigAvatarURL, ""),
		}
		if input.AvatarData != nil {
			result.Avatar.Data = make([]byte, len(input.AvatarData))
			copy(result.Avatar.Data, input.AvatarData)
		}
	}

	if strings.HasSuffix(input.Username, "@chatroom") {
		result.Type = contacttype.TypeChatroom
		if hasCompleteChatroomData(input.Chatroom) {
			result.Data = &contacttype.Contact_Chatroom{
				Chatroom: &contacttype.Chatroom{
					Owner:        contactValue(input.Chatroom.Owner, ""),
					MemberCount:  contactValue(input.Chatroom.MemberCount, uint32(0)),
					Announcement: contactValue(input.Chatroom.Announcement, ""),
				},
			}
		}
		return result, nil
	}

	if contactValue(input.VerifyFlag, uint32(0))&officialVerifyFlag != 0 {
		result.Type = contacttype.TypeOfficial
		result.Data = &contacttype.Contact_Official{Official: &contacttype.Official{}}
	}

	return result, nil
}

// HasCompleteChatroomData 检查 SDK 群资料所需字段是否均由 Core 明确提供
func HasCompleteChatroomData(input *coreport.ChatroomData) bool {
	return hasCompleteChatroomData(input)
}

// hasCompleteChatroomData 拒绝用缺失字段构造不完整的 SDK 群资料
func hasCompleteChatroomData(input *coreport.ChatroomData) bool {
	return input != nil && input.Owner != nil && input.MemberCount != nil && input.Announcement != nil
}

// contactValue 在指针字段缺失时返回指定默认值
func contactValue[T any](value *T, fallback T) T {
	if value == nil {
		return fallback
	}
	return *value
}
