package coreport

import (
	"encoding/json"
	"math"
	"testing"
)

// TestMessageSourceIDs 验证不同发送来源保持原始 ID 宽度、符号和字符串形式
func TestMessageSourceIDs(t *testing.T) {
	var text SendMessageData
	if err := json.Unmarshal([]byte(`{"list":[{
		"id":9007199254740993,"new_id":18446744073709551615,"client_id":9007199254740995,
		"receiver":{},"code":-44
	}]}`), &text); err != nil {
		t.Fatal(err)
	}
	if len(text.List) != 1 || text.List[0].ID == nil || *text.List[0].ID != 9007199254740993 ||
		text.List[0].NewID == nil || *text.List[0].NewID != math.MaxUint64 ||
		text.List[0].ClientID == nil || *text.List[0].ClientID != 9007199254740995 {
		t.Fatal("无符号消息 ID 被截断或经过浮点数处理")
	}

	var video UploadVideoData
	if err := json.Unmarshal([]byte(`{"id":-9223372036854775808,"client_id":"00001234","new_id":18446744073709551615}`), &video); err != nil {
		t.Fatal(err)
	}
	if video.ID == nil || *video.ID != math.MinInt64 || video.ClientID == nil || *video.ClientID != "00001234" {
		t.Fatal("视频 ID 的符号或客户端字符串 ID 被改变")
	}

	var image UploadImageData
	if err := json.Unmarshal([]byte(`{"client_id":{},"id":0,"create_time":0}`), &image); err != nil {
		t.Fatal(err)
	}
	if image.ClientID == nil || image.ClientID.Value != "" || image.ID == nil || *image.ID != 0 {
		t.Fatal("图片客户端 ID 外壳或明确零值丢失")
	}

	if err := json.Unmarshal([]byte(`{"id":18446744073709551615}`), &video); err == nil {
		t.Fatal("超出有符号视频 ID 范围的值应解码失败")
	}
}
