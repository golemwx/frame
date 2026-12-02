package parser

import (
	"context"
	"errors"
	"testing"

	"github.com/golemwx/frame/internal/cache"
	"github.com/golemwx/frame/internal/coreport"
	"github.com/golemwx/sdk/topic"
	contacttype "github.com/golemwx/sdk/types/contact"
)

// TestHandleUserUpdateUpdatesCurrentAccount 验证本人资料通知只更新 SDK 联系人公开字段
func TestHandleUserUpdateUpdatesCurrentAccount(t *testing.T) {
	contacts := cache.NewContactCache()
	publisher := &parserTestPublisher{}
	parser, err := New(
		contacts,
		cache.NewMemberCache(),
		publisher,
		&parserTestAccountSource{account: &contacttype.Contact{
			Username: "self",
			Nickname: "旧昵称",
			Type:     contacttype.TypeSelf,
		}},
		&parserTestTranscriber{},
	)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := contacts.Apply(&contacttype.Contact{
		Username: "self", Nickname: "旧昵称", Type: contacttype.TypeSelf,
	}); err != nil {
		t.Fatal(err)
	}

	username := "self"
	nickname := "新昵称"
	avatarData := []byte("avatar")
	if err := parser.Handle(context.Background(), coreport.Event{
		Kind: coreport.EventModifyUserInfo,
		User: &coreport.UserData{
			Username: &username,
			Nickname: &nickname,
			Country:  stringPointer("不会映射到本人联系人载荷"),
			Raw:      &coreport.UserRecord{AvatarBuffer: avatarData},
		},
	}); err != nil {
		t.Fatal(err)
	}

	if len(publisher.events) != 1 || publisher.events[0].GetTopic() != topic.ContactUpdated {
		t.Fatalf("本人资料变化事件错误: %v", publisher.events)
	}
	change := publisher.events[0].GetContactUpdated()
	if change.GetBefore().GetNickname() != "旧昵称" || change.GetAfter().GetNickname() != nickname ||
		change.GetAfter().GetType() != contacttype.TypeSelf || string(change.GetAfter().GetAvatar().GetData()) != "avatar" {
		t.Fatalf("本人资料变化内容错误: %v", change)
	}
	avatarData[0] = 'X'
	if string(change.GetAfter().GetAvatar().GetData()) != "avatar" {
		t.Fatal("事件头像数据引用了可变的 Core 输入")
	}
}

// TestHandleUserUpdateRejectsUnconfirmedIdentity 验证本人资料通知需要已确认且匹配的账号
func TestHandleUserUpdateRejectsUnconfirmedIdentity(t *testing.T) {
	tests := []struct {
		name    string
		account *contacttype.Contact
		err     error
		user    *coreport.UserData
	}{
		{
			name: "账号未确认",
			user: &coreport.UserData{Nickname: stringPointer("新昵称")},
		},
		{
			name:    "资料账号不匹配",
			account: &contacttype.Contact{Username: "self", Type: contacttype.TypeSelf},
			user:    &coreport.UserData{Username: stringPointer("other")},
		},
		{
			name:    "账号来源失败",
			account: &contacttype.Contact{Username: "self", Type: contacttype.TypeSelf},
			err:     errors.New("账号状态不可用"),
			user:    &coreport.UserData{Username: stringPointer("self")},
		},
	}

	for _, testCase := range tests {
		t.Run(testCase.name, func(t *testing.T) {
			contacts := cache.NewContactCache()
			publisher := &parserTestPublisher{}
			parser, err := New(
				contacts,
				cache.NewMemberCache(),
				publisher,
				&parserTestAccountSource{account: testCase.account, err: testCase.err},
				&parserTestTranscriber{},
			)
			if err != nil {
				t.Fatal(err)
			}
			err = parser.Handle(context.Background(), coreport.Event{
				Kind: coreport.EventModifyUserInfo,
				User: testCase.user,
			})
			if err == nil {
				t.Fatal("Handle() 未拒绝未确认或不匹配的账号")
			}
			if len(publisher.events) != 0 {
				t.Fatalf("无效账号不应发布事件: %v", publisher.events)
			}
			if _, err := contacts.Get("self"); !errors.Is(err, cache.ErrNotFound) {
				t.Fatalf("无效账号不应写入联系人缓存: %v", err)
			}
		})
	}
}

// TestHandleUserUpdateSeedsMissingSelfContact 验证缓存缺少本人资料时从已确认账号建立基线
func TestHandleUserUpdateSeedsMissingSelfContact(t *testing.T) {
	contacts := cache.NewContactCache()
	publisher := &parserTestPublisher{}
	parser, err := New(
		contacts,
		cache.NewMemberCache(),
		publisher,
		&parserTestAccountSource{account: &contacttype.Contact{
			Username: "self",
			Nickname: "旧昵称",
			Type:     contacttype.TypeSelf,
		}},
		&parserTestTranscriber{},
	)
	if err != nil {
		t.Fatal(err)
	}

	nickname := "新昵称"
	if err := parser.Handle(context.Background(), coreport.Event{
		Kind: coreport.EventModifyUserInfo,
		User: &coreport.UserData{Nickname: &nickname},
	}); err != nil {
		t.Fatal(err)
	}

	current, err := contacts.Get("self")
	if err != nil {
		t.Fatal(err)
	}
	if current.GetNickname() != nickname || current.GetType() != contacttype.TypeSelf {
		t.Fatalf("本人联系人基线或更新错误: %v", current)
	}
	if len(publisher.events) != 1 || publisher.events[0].GetTopic() != topic.ContactUpdated {
		t.Fatalf("基线后的实际资料变化应发布一次更新: %v", publisher.events)
	}
	change := publisher.events[0].GetContactUpdated()
	if change.GetBefore().GetNickname() != "旧昵称" || change.GetAfter().GetNickname() != nickname {
		t.Fatalf("本人资料差异没有使用已确认账号快照: %v", change)
	}
}

// TestHandleUserAvatarMergesKnownFields 验证本人头像按字段出现性更新并复制图片数据
func TestHandleUserAvatarMergesKnownFields(t *testing.T) {
	contacts := cache.NewContactCache()
	publisher := &parserTestPublisher{}
	parser, err := New(
		contacts,
		cache.NewMemberCache(),
		publisher,
		&parserTestAccountSource{account: &contacttype.Contact{Username: "self", Type: contacttype.TypeSelf}},
		&parserTestTranscriber{},
	)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := contacts.Apply(&contacttype.Contact{
		Username: "self",
		Type:     contacttype.TypeSelf,
		Avatar:   &contacttype.Avatar{Small: "old-small", Large: "old-large", Data: []byte("old-data")},
	}); err != nil {
		t.Fatal(err)
	}

	data := []byte("new-data")
	emptyURL := ""
	if err := parser.Handle(context.Background(), coreport.Event{
		Kind: coreport.EventModifyUserAvatar,
		Avatar: &coreport.AvatarChange{
			SmallAvatarURL: &emptyURL,
			Data:           data,
		},
	}); err != nil {
		t.Fatal(err)
	}

	if len(publisher.events) != 1 || publisher.events[0].GetTopic() != topic.ContactUpdated {
		t.Fatalf("本人头像变化事件错误: %v", publisher.events)
	}
	avatar := publisher.events[0].GetContactUpdated().GetAfter().GetAvatar()
	if avatar.GetSmall() != "" || avatar.GetLarge() != "old-large" || string(avatar.GetData()) != "new-data" {
		t.Fatalf("头像字段合并错误: %v", avatar)
	}
	data[0] = 'X'
	if string(avatar.GetData()) != "new-data" {
		t.Fatal("头像缓存引用了可变的 Core 输入")
	}
}

// TestHandleUserExtendUpdatesOnlyPublicAvatarFields 验证扩展资料只应用 SDK 公开的头像地址
func TestHandleUserExtendUpdatesOnlyPublicAvatarFields(t *testing.T) {
	contacts := cache.NewContactCache()
	publisher := &parserTestPublisher{}
	parser, err := New(
		contacts,
		cache.NewMemberCache(),
		publisher,
		&parserTestAccountSource{account: &contacttype.Contact{Username: "self", Type: contacttype.TypeSelf}},
		&parserTestTranscriber{},
	)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := contacts.Apply(&contacttype.Contact{
		Username: "self", Type: contacttype.TypeSelf,
		Avatar: &contacttype.Avatar{Small: "old-small", Large: "old-large"},
	}); err != nil {
		t.Fatal(err)
	}

	largeURL := "new-large"
	if err := parser.Handle(context.Background(), coreport.Event{
		Kind: coreport.EventUserInfoExtend,
		UserExtend: &coreport.UserExtendData{
			SmallAvatarURL:  nil,
			BigAvatarURL:    &largeURL,
			BrandList:       stringPointer("不公开的品牌列表"),
			RegistryCountry: stringPointer("不属于 SDK Contact 的地区"),
			ExtendXML:       stringPointer("不解析扩展 XML"),
		},
	}); err != nil {
		t.Fatal(err)
	}

	if len(publisher.events) != 1 || publisher.events[0].GetTopic() != topic.ContactUpdated {
		t.Fatalf("扩展头像变化事件错误: %v", publisher.events)
	}
	got := publisher.events[0].GetContactUpdated().GetAfter()
	if got.GetAvatar().GetSmall() != "old-small" || got.GetAvatar().GetLarge() != largeURL {
		t.Fatalf("扩展资料覆盖了未提供的头像字段: %v", got.GetAvatar())
	}
	if got.GetType() != contacttype.TypeSelf || got.GetData() != nil {
		t.Fatalf("扩展资料不应伪造当前账号业务类型: %v", got)
	}
}

// TestHandleFunctionSwitchDoesNotPublishUnsupportedBusinessEvent 验证开关通知不伪造成 SDK 联系人事件
func TestHandleFunctionSwitchDoesNotPublishUnsupportedBusinessEvent(t *testing.T) {
	contacts := cache.NewContactCache()
	publisher := &parserTestPublisher{}
	parser, err := New(
		contacts,
		cache.NewMemberCache(),
		publisher,
		&parserTestAccountSource{},
		&parserTestTranscriber{},
	)
	if err != nil {
		t.Fatal(err)
	}

	if err := parser.Handle(context.Background(), coreport.Event{
		Kind:   coreport.EventFunctionSwitch,
		Switch: &coreport.FunctionSwitch{ID: 23, Value: 1},
	}); err != nil {
		t.Fatal(err)
	}
	if len(publisher.events) != 0 || len(contacts.List()) != 0 {
		t.Fatalf("功能开关通知不应伪造成业务事件或联系人资料: events=%v contacts=%v", publisher.events, contacts.List())
	}
}

// stringPointer 创建测试用字符串指针
func stringPointer(value string) *string {
	return &value
}
