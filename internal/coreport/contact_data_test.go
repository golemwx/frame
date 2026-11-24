package coreport

import (
	"encoding/json"
	"testing"
)

// TestContactQueryPresence 验证联系人响应保留 wrapper、图片及逐项状态的独立存在性
func TestContactQueryPresence(t *testing.T) {
	const input = `{
		"base_response":{"code":0,"message":{}},
		"contact_count":3,
		"contact_list":[
			{"username":{"value":"alice"},"nickname":{},"avatar_buffer":{}},
			{"username":{"value":"bob"},"remark":{"value":""},"avatar_buffer":{"size":0,"data":""}},
			{"username":{"value":"carol"},"bit_mask":0,"bit_value":0,"contact_type":0,"verify_flag":0}
		],
		"code":[0,-44,0],
		"ticket":[{"username":"bob","ticket":""},{"username":"alice","ticket":"ticket-a"}],
		"send_message_ticket_list":["AQI="]
	}`

	var got ContactQueryData
	if err := json.Unmarshal([]byte(input), &got); err != nil {
		t.Fatal(err)
	}
	if got.BaseResponse == nil || got.BaseResponse.Message == nil || got.BaseResponse.Message.Value != "" {
		t.Fatal("空 message wrapper 丢失")
	}
	if len(got.ContactList) != 3 || len(got.Code) != 3 || got.Code[1] != -44 {
		t.Fatal("原始资料或独立返回码丢失")
	}
	alice, bob, carol := got.ContactList[0], got.ContactList[1], got.ContactList[2]
	if alice.Nickname == nil || alice.Nickname.Value != "" || alice.Remark != nil {
		t.Fatal("空 wrapper 与缺失 wrapper 未区分")
	}
	if alice.AvatarBuffer == nil || alice.AvatarBuffer.Data != nil {
		t.Fatal("仅有 Buffer 外壳时不应产生图片清空")
	}
	if bob.AvatarBuffer == nil || bob.AvatarBuffer.Data == nil || len(bob.AvatarBuffer.Data) != 0 {
		t.Fatal("明确的空图片 data 丢失")
	}
	if carol.AvatarBuffer != nil || carol.BitMask == nil || carol.BitValue == nil ||
		carol.ContactType == nil || carol.VerifyFlag == nil {
		t.Fatal("原始零值标志与缺失头像未独立保留")
	}
	if len(got.Ticket) != 2 || got.Ticket[0].Username == nil || *got.Ticket[0].Username != "bob" ||
		got.Ticket[0].Ticket == nil || *got.Ticket[0].Ticket != "" {
		t.Fatal("票据用户名、原始顺序或明确空票据丢失")
	}
	if len(got.SendMessageTicketList) != 1 || string(got.SendMessageTicketList[0]) != "\x01\x02" {
		t.Fatal("发送票据被丢弃或混入好友申请票据")
	}
}

// TestContactSourceFlags 验证搜索外壳和搜索条目保留各自的整数符号
func TestContactSourceFlags(t *testing.T) {
	var got SearchContactData
	if err := json.Unmarshal([]byte(`{
		"verify_flag":-1,"weibo_flag":-2,
		"contact_list":[{"verify_flag":4294967295,"weibo_flag":4294967295}],
		"response_buffer":{"size":0}
	}`), &got); err != nil {
		t.Fatal(err)
	}
	if got.VerifyFlag == nil || *got.VerifyFlag != -1 || got.WeiboFlag == nil || *got.WeiboFlag != -2 {
		t.Fatal("搜索响应的有符号标志丢失")
	}
	if len(got.ContactList) != 1 || got.ContactList[0].VerifyFlag == nil ||
		*got.ContactList[0].VerifyFlag != 4294967295 {
		t.Fatal("搜索条目的无符号标志被裁剪")
	}
	if got.ResponseBuffer == nil || got.ResponseBuffer.Size == nil || *got.ResponseBuffer.Size != 0 || got.ResponseBuffer.Data != nil {
		t.Fatal("响应 Buffer 元数据或 data 出现性丢失")
	}
}
