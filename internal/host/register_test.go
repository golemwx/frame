package host

import (
	"context"
	"testing"

	sdkcdn "github.com/golemwx/sdk/business/cdn"
	sdkchatroom "github.com/golemwx/sdk/business/chatroom"
	sdkcontact "github.com/golemwx/sdk/business/contact"
	sdkfavorite "github.com/golemwx/sdk/business/favorite"
	sdklabel "github.com/golemwx/sdk/business/label"
	sdkmessage "github.com/golemwx/sdk/business/message"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

// TestRegister 验证六类能力注册与空依赖拒绝
func TestRegister(t *testing.T) {
	var nilContact *testContact
	var nilChatroom *testChatroom
	var nilMessage *testMessage
	var nilCDN *testCDN
	var nilFavorite *testFavorite
	var nilLabel *testLabel
	for _, test := range []struct {
		name      string              // 用例名称
		contacts  sdkcontact.Ability  // 联系人能力
		rooms     sdkchatroom.Ability // 群聊能力
		messages  sdkmessage.Ability  // 消息能力
		media     sdkcdn.Ability      // CDN 能力
		favorites sdkfavorite.Ability // 收藏能力
		labels    sdklabel.Ability    // 标签能力
	}{
		{name: "nil contact", rooms: &testChatroom{}, messages: &testMessage{}, media: &testCDN{}, favorites: &testFavorite{}, labels: &testLabel{}},
		{name: "typed nil contact", contacts: nilContact, rooms: &testChatroom{}, messages: &testMessage{}, media: &testCDN{}, favorites: &testFavorite{}, labels: &testLabel{}},
		{name: "nil chatroom", contacts: &testContact{}, messages: &testMessage{}, media: &testCDN{}, favorites: &testFavorite{}, labels: &testLabel{}},
		{name: "typed nil chatroom", contacts: &testContact{}, rooms: nilChatroom, messages: &testMessage{}, media: &testCDN{}, favorites: &testFavorite{}, labels: &testLabel{}},
		{name: "nil message", contacts: &testContact{}, rooms: &testChatroom{}, media: &testCDN{}, favorites: &testFavorite{}, labels: &testLabel{}},
		{name: "typed nil message", contacts: &testContact{}, rooms: &testChatroom{}, messages: nilMessage, media: &testCDN{}, favorites: &testFavorite{}, labels: &testLabel{}},
		{name: "nil CDN", contacts: &testContact{}, rooms: &testChatroom{}, messages: &testMessage{}, favorites: &testFavorite{}, labels: &testLabel{}},
		{name: "typed nil CDN", contacts: &testContact{}, rooms: &testChatroom{}, messages: &testMessage{}, media: nilCDN, favorites: &testFavorite{}, labels: &testLabel{}},
		{name: "nil favorite", contacts: &testContact{}, rooms: &testChatroom{}, messages: &testMessage{}, media: &testCDN{}, labels: &testLabel{}},
		{name: "typed nil favorite", contacts: &testContact{}, rooms: &testChatroom{}, messages: &testMessage{}, media: &testCDN{}, favorites: nilFavorite, labels: &testLabel{}},
		{name: "nil label", contacts: &testContact{}, rooms: &testChatroom{}, messages: &testMessage{}, media: &testCDN{}, favorites: &testFavorite{}},
		{name: "typed nil label", contacts: &testContact{}, rooms: &testChatroom{}, messages: &testMessage{}, media: &testCDN{}, favorites: &testFavorite{}, labels: nilLabel},
	} {
		t.Run(test.name, func(t *testing.T) {
			services, err := Register(test.contacts, test.rooms, test.messages, test.media, test.favorites, test.labels)
			if services != nil || status.Code(err) != codes.InvalidArgument {
				t.Fatalf("Register() = (%v, %v), want nil services and InvalidArgument", services, err)
			}
		})
	}

	t.Run("registers all abilities once", func(t *testing.T) {
		services, err := Register(&testContact{}, &testChatroom{}, &testMessage{}, &testCDN{}, &testFavorite{}, &testLabel{})
		if err != nil {
			t.Fatalf("Register() error = %v", err)
		}
		if services == nil {
			t.Fatal("Register() services = nil")
		}
	})

	t.Run("reports duplicate abilities", func(t *testing.T) {
		shared := &testFavoriteAndLabel{}
		_, err := Register(&testContact{}, &testChatroom{}, &testMessage{}, &testCDN{}, shared, shared)
		if status.Code(err) != codes.AlreadyExists {
			t.Fatalf("Register() error = %v, want AlreadyExists", err)
		}
	})
}

// testContact 用于能力注册测试
type testContact struct {
	sdkcontact.Ability // 联系人测试能力
}

// testChatroom 用于能力注册测试
type testChatroom struct {
	sdkchatroom.Ability // 群聊测试能力
}

// testMessage 用于能力注册测试
type testMessage struct {
	sdkmessage.Ability // 消息测试能力
}

// testCDN 用于能力注册测试
type testCDN struct {
	sdkcdn.Ability // CDN 测试能力
}

// testFavorite 用于收藏能力注册测试
type testFavorite struct {
	sdkfavorite.Ability // 收藏测试能力
}

// testLabel 用于标签能力注册测试
type testLabel struct {
	sdklabel.Ability // 标签测试能力
}

// testAllAbilities 模拟一个对象同时实现全部能力
type testAllAbilities struct {
	testContact  // 联系人测试能力
	testChatroom // 群聊测试能力
	testMessage  // 消息测试能力
	testCDN      // CDN 测试能力
}

// testFavoriteAndLabel 同时实现收藏与标签能力
type testFavoriteAndLabel struct {
	testFavorite // 收藏测试能力
	testLabel    // 标签测试能力
}

// SetRemark 返回测试备注设置结果
func (*testAllAbilities) SetRemark(context.Context, string, string) error { return nil }
