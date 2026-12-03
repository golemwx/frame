package syncstream

import (
	"strings"
	"testing"

	"github.com/golemwx/frame/internal/coreport"
)

// mustConvert 解码并转换一条推送，要求得到已识别事件
func mustConvert(t *testing.T, payload string) coreport.Event {
	t.Helper()

	push, err := parsePush(payload)
	if err != nil {
		t.Fatalf("解码推送失败: %v", err)
	}

	event, ok, err := convert(push)
	if err != nil || !ok {
		t.Fatalf("转换推送失败: ok=%v err=%v", ok, err)
	}

	return event
}

// TestConvertMessage 验证新消息保留精确 ID、wrapper 文本和完整来源
func TestConvertMessage(t *testing.T) {
	event := mustConvert(t, `{"type":"sync::new_message","data":{
		"id":2147483647,"new_id":18446744073709551615,
		"sender":{"value":"wxid_a"},"receiver":{"value":"wxid_b"},
		"type":49,"content":{"value":"<msg/>"},"create_time":1700000000,
		"source":"<msgsource/>","push_content":"A: hi","sequence":4294967295,
		"image_buffer":{"size":3,"data":"AQID"}}}`)

	message := event.Message
	if event.Kind != coreport.EventNewMessage || message == nil {
		t.Fatalf("事件种类或载荷不符: %+v", event)
	}

	// 64 位 ID 不能经过 float64 丢失精度
	if message.ID != 2147483647 || message.NewID != 18446744073709551615 {
		t.Fatalf("消息 ID 不精确: %d %d", message.ID, message.NewID)
	}
	if message.Sender != "wxid_a" || message.Receiver != "wxid_b" || message.Type != 49 {
		t.Fatalf("消息身份字段不符: %+v", message)
	}
	if message.Content != "<msg/>" || message.Source != "<msgsource/>" || message.PushContent != "A: hi" {
		t.Fatalf("消息内容字段不符: %+v", message)
	}
	if message.CreateTime != 1700000000 {
		t.Fatalf("消息时间不符: %d", message.CreateTime)
	}

	// 投影没有的字段仍可从完整来源读取
	raw := message.Raw
	if raw == nil || raw.Sequence == nil || *raw.Sequence != 4294967295 {
		t.Fatalf("完整来源缺少序列号: %+v", raw)
	}
	if raw.ImageBuffer == nil || string(raw.ImageBuffer.Data) != "\x01\x02\x03" {
		t.Fatalf("完整来源的 Base64 字节不符: %+v", raw.ImageBuffer)
	}
	if raw.Status != nil {
		t.Fatalf("缺失的可选字段不应出现: %v", *raw.Status)
	}
}

// TestConvertMessageKeepsNewIDOnly 验证只有新消息 ID 时仍可转换
func TestConvertMessageKeepsNewIDOnly(t *testing.T) {
	event := mustConvert(t, `{"type":"sync::new_message","data":{"new_id":7,"sender":{"value":"wxid_a"}}}`)

	if event.Message.ID != 0 || event.Message.NewID != 7 || event.Message.Raw.ID != nil {
		t.Fatalf("消息 ID 出现性不符: %+v", event.Message)
	}
}

// TestConvertContact 验证联系人变化按出现性保留字段，不识别联系人类别
func TestConvertContact(t *testing.T) {
	event := mustConvert(t, `{"type":"sync::modify_contact","data":{
		"username":{"value":"wxid_c"},"nickname":{},"gender":0,
		"contact_type":3,"avatar_buffer":{"size":0,"data":""}}}`)

	data := event.Contact
	if data == nil || data.Username != "wxid_c" {
		t.Fatalf("联系人用户名不符: %+v", data)
	}

	// 空 wrapper 外壳和明确的零值都要保留为出现
	if data.Nickname == nil || *data.Nickname != "" {
		t.Fatalf("空昵称外壳应保留: %v", data.Nickname)
	}
	if data.Gender == nil || *data.Gender != 0 {
		t.Fatalf("明确的零值性别应保留: %v", data.Gender)
	}
	if data.Remark != nil || data.Alias != nil || data.Chatroom != nil {
		t.Fatalf("缺失字段不应出现: %+v", data)
	}
	if data.ContactType == nil || *data.ContactType != 3 {
		t.Fatalf("联系人类型原值不符: %v", data.ContactType)
	}
	if data.AvatarData == nil || len(data.AvatarData) != 0 {
		t.Fatalf("明确的空头像应保持非 nil: %v", data.AvatarData)
	}
}

// TestConvertAccountAndMemberKinds 验证其余已识别 topic 的字段转换
func TestConvertAccountAndMemberKinds(t *testing.T) {
	// 联系人删除
	deleted := mustConvert(t, `{"type":"sync::delete_contact","data":{"username":{"value":"wxid_d"},"scene":0}}`)
	if deleted.DeletedContact.Username != "wxid_d" || deleted.DeletedContact.Scene == nil {
		t.Fatalf("联系人删除不符: %+v", deleted.DeletedContact)
	}

	// 当前账号资料
	user := mustConvert(t, `{"type":"sync::modify_user_info","data":{"user_name":{"value":"wxid_me"},"signature":""}}`)
	if user.User.Username == nil || *user.User.Username != "wxid_me" {
		t.Fatalf("账号用户名不符: %+v", user.User)
	}
	if user.User.Signature == nil || user.User.Nickname != nil {
		t.Fatalf("账号资料出现性不符: %+v", user.User)
	}

	// 当前账号头像
	avatar := mustConvert(t, `{"type":"sync::modify_user_avatar","data":{"type":1,"buffer":"AQID","md5":"abc"}}`)
	if string(avatar.Avatar.Data) != "\x01\x02\x03" || *avatar.Avatar.MD5 != "abc" || *avatar.Avatar.Type != 1 {
		t.Fatalf("头像变化不符: %+v", avatar.Avatar)
	}

	// 功能开关
	function := mustConvert(t, `{"type":"sync::function_switch","data":{"id":4294967295,"value":0}}`)
	if function.Switch.ID != 4294967295 || function.Switch.Value != 0 || function.Switch.Raw.Value == nil {
		t.Fatalf("功能开关不符: %+v", function.Switch)
	}

	// 当前账号扩展资料
	extend := mustConvert(t, `{"type":"sync::user_info_extend","data":{"extend_xml":{"value":"<x/>"},"pay_setting":18446744073709551615}}`)
	if *extend.UserExtend.ExtendXML != "<x/>" || *extend.UserExtend.Raw.PaySetting != 18446744073709551615 {
		t.Fatalf("扩展资料不符: %+v", extend.UserExtend)
	}

	// 通用群成员资料，来源没有所属群
	member := mustConvert(t, `{"type":"sync::modify_chatroom_member","data":{"username":{"value":"wxid_m"},"nickname":{"value":"M"}}}`)
	if member.Member.Username != "wxid_m" || member.Member.Room != "" || *member.Member.Nickname != "M" {
		t.Fatalf("群成员资料不符: %+v", member.Member)
	}

	// 退群，成员用户名可缺失
	quit := mustConvert(t, `{"type":"sync::quit_chatroom","data":{"chatroom":{"value":"1@chatroom"}}}`)
	if quit.MemberQuit.Room != "1@chatroom" || quit.MemberQuit.Username != nil {
		t.Fatalf("退群通知不符: %+v", quit.MemberQuit)
	}

	// 群昵称变化
	name := mustConvert(t, `{"type":"sync::modify_chatroom_member_display_name","data":{"chatroom":"1@chatroom","username":"wxid_m","display_name":""}}`)
	if name.MemberDisplayName.Room != "1@chatroom" || name.MemberDisplayName.Username != "wxid_m" {
		t.Fatalf("群昵称变化不符: %+v", name.MemberDisplayName)
	}
	if name.MemberDisplayName.DisplayName == nil || *name.MemberDisplayName.DisplayName != "" {
		t.Fatalf("明确的空群昵称应保留: %v", name.MemberDisplayName.DisplayName)
	}
}

// TestConvertSkipsUnknownTopic 验证初始化聚合和未识别 topic 不产生事件也不报错
func TestConvertSkipsUnknownTopic(t *testing.T) {
	for _, payload := range []string{
		`{"type":"init","data":{"contacts":[{"username":{"value":"wxid_a"}}]}}`,
		`{"type":"sync::unknown","data":{"x":1}}`,
		`{"type":"login::status"}`,
	} {
		push, err := parsePush(payload)
		if err != nil {
			t.Fatalf("解码推送失败: %v", err)
		}

		if _, ok, err := convert(push); ok || err != nil {
			t.Fatalf("%s 不应产生事件: ok=%v err=%v", payload, ok, err)
		}
	}
}

// TestConvertRejectsMalformed 验证格式错误被拒绝且说明不包含载荷内容
func TestConvertRejectsMalformed(t *testing.T) {
	const secret = "私密正文"

	tests := []struct {
		name    string // 用例名称
		payload string // 推送内容
		reason  string // 期望的说明片段
	}{
		{"外层不是 JSON", `{"type":` + secret, "JSON 语法错误"},
		{"缺少 type", `{"data":{"content":{"value":"` + secret + `"}}}`, "JSON 无法解码"},
		{"缺少 data", `{"type":"sync::new_message"}`, "缺少 data"},
		{"data 为 null", `{"type":"sync::new_message","data":null}`, "缺少 data"},
		{"消息缺少发送者", `{"type":"sync::new_message","data":{"id":1,"content":{"value":"` + secret + `"}}}`, "缺少必要身份字段"},
		{"消息缺少 ID", `{"type":"sync::new_message","data":{"sender":{"value":"wxid_a"}}}`, "缺少必要身份字段"},
		{"ID 是小数", `{"type":"sync::new_message","data":{"id":1.5,"sender":{"value":"wxid_a"}}}`, "字段 id 无法解码为 int32"},
		{"ID 是字符串", `{"type":"sync::new_message","data":{"new_id":"` + secret + `","sender":{"value":"wxid_a"}}}`, "字段 new_id 无法解码为 uint64"},
		{"联系人缺少用户名", `{"type":"sync::modify_contact","data":{"nickname":{"value":"` + secret + `"}}}`, "缺少必要身份字段"},
		{"删除缺少用户名", `{"type":"sync::delete_contact","data":{"scene":1}}`, "缺少必要身份字段"},
		{"开关缺少 ID", `{"type":"sync::function_switch","data":{"value":1}}`, "缺少必要身份字段"},
		{"成员缺少用户名", `{"type":"sync::modify_chatroom_member","data":{}}`, "缺少必要身份字段"},
		{"退群缺少群", `{"type":"sync::quit_chatroom","data":{"username":{"value":"wxid_m"}}}`, "缺少必要身份字段"},
		{"群昵称缺少成员", `{"type":"sync::modify_chatroom_member_display_name","data":{"chatroom":"1@chatroom"}}`, "缺少必要身份字段"},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			push, err := parsePush(test.payload)
			if err == nil {
				_, _, err = convert(push)
			}
			if err == nil {
				t.Fatal("期望格式错误")
			}

			reason := describe(err)
			if !strings.Contains(reason, test.reason) {
				t.Fatalf("说明不符: %q", reason)
			}
			if strings.Contains(reason, secret) {
				t.Fatalf("说明泄露了载荷内容: %q", reason)
			}
		})
	}
}
