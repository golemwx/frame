package message

import (
	"testing"

	messagetype "github.com/golemwx/sdk/types/message"
)

// TestRecordItemsMapsCoreTypesAndMedia 验证记录类型、超大标识与独立媒体映射
func TestRecordItemsMapsCoreTypesAndMedia(t *testing.T) {
	largeID := uint64(1<<60 + 7)
	items := []*messagetype.RecordItem{
		{Message: &messagetype.Message{
			ID: largeID, Type: &messagetype.Type{Code: 1},
			Data: &messagetype.Message_Text{Text: &messagetype.Text{Content: "正文"}},
		}, Description: "旧摘要"},
		{Message: &messagetype.Message{
			Data: &messagetype.Message_Image{Image: &messagetype.Image{
				Media: &messagetype.Media{FileID: "image", AesKey: "image-key", Size: 10},
				Thumb: &messagetype.Media{FileID: "thumb", AesKey: "thumb-key", Size: 3, Width: 20, Height: 30},
			}},
		}},
		{Message: &messagetype.Message{
			Type: &messagetype.Type{Code: 43},
			Data: &messagetype.Message_Video{Video: &messagetype.Video{
				Media: &messagetype.Media{FileID: "video", AesKey: "video-key", Size: 100},
				Thumb: &messagetype.Media{FileID: "cover", AesKey: "cover-key", Size: 4}, Duration: 3.5,
			}},
		}},
		{Message: &messagetype.Message{
			Type: &messagetype.Type{Code: 6},
			Data: &messagetype.Message_File{File: &messagetype.File{Media: &messagetype.Media{FileID: "file", AesKey: "file-key", Size: 12}}},
		}},
		{Message: &messagetype.Message{
			Type: &messagetype.Type{Code: 48},
			Data: &messagetype.Message_Position{Position: &messagetype.Position{Lat: 31.2, Lon: 121.5, Scale: 0}},
		}},
		{Message: &messagetype.Message{
			Type: &messagetype.Type{Code: 47},
			Data: &messagetype.Message_Emoji{Emoji: &messagetype.Emoji{
				Media:     &messagetype.Media{FileID: "emoji", AesKey: "emoji-key", MD5: "media-md5"},
				ExternURL: "https://example.test/emoji", ExternMD5: "external-md5",
			}},
		}},
	}

	got, err := recordItems(items)
	if err != nil {
		t.Fatalf("recordItems() error = %v", err)
	}
	if len(got) != len(items) {
		t.Fatalf("recordItems() length = %d, want %d", len(got), len(items))
	}
	if got[0].DataType != recordText || got[0].Description != "正文" || got[0].NewMessageID != "1152921504606846983" {
		t.Fatalf("text record item = %+v", got[0])
	}
	if got[1].DataType != recordImage || got[1].Media == nil || got[1].Media.FileID != "image" ||
		got[1].Media.ThumbID != "thumb" || got[1].Media.ThumbAESKey != "thumb-key" || got[1].Media.ThumbWidth != 20 {
		t.Fatalf("image record item = %+v", got[1])
	}
	if got[2].DataType != recordVideo || got[2].Media == nil || got[2].Media.Duration != 3.5 ||
		got[2].Media.ThumbID != "cover" || got[2].Media.FileID != "video" {
		t.Fatalf("video record item = %+v", got[2])
	}
	if got[3].DataType != recordFile || got[3].Media == nil || got[3].Media.FileID != "file" {
		t.Fatalf("file record item = %+v", got[3])
	}
	if got[4].DataType != recordLocation || got[4].Location == nil || got[4].Location.Scale != 0 {
		t.Fatalf("position record item = %+v", got[4])
	}
	if got[5].DataType != recordAnimatedEmoji || got[5].Emoji == nil || got[5].Emoji.URL != "emoji" ||
		got[5].Emoji.MD5 != "media-md5" || got[5].Emoji.ExternMD5 != "external-md5" {
		t.Fatalf("emoji record item = %+v", got[5])
	}
}

// TestRecordItemsRejectsInvalidContent 验证无效或不支持的记录内容明确失败
func TestRecordItemsRejectsInvalidContent(t *testing.T) {
	tests := []struct {
		name string               // 用例名称
		data *messagetype.Message // 待转换的消息载荷
	}{
		{
			name: "mismatched type",
			data: &messagetype.Message{Type: &messagetype.Type{Code: 3}, Data: &messagetype.Message_Text{Text: &messagetype.Text{Content: "text"}}},
		},
		{
			name: "negative position scale",
			data: &messagetype.Message{Type: &messagetype.Type{Code: 48}, Data: &messagetype.Message_Position{Position: &messagetype.Position{Scale: -1}}},
		},
		{
			name: "negative emoji field",
			data: &messagetype.Message{Type: &messagetype.Type{Code: 47}, Data: &messagetype.Message_Emoji{Emoji: &messagetype.Emoji{Width: -1}}},
		},
		{
			name: "unsupported content",
			data: &messagetype.Message{Type: &messagetype.Type{Code: 4905}, Data: &messagetype.Message_Link{Link: &messagetype.Link{URL: "https://example.test"}}},
		},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			_, err := recordItems([]*messagetype.RecordItem{{Message: test.data}})
			if err == nil {
				t.Fatal("recordItems() error = nil")
			}
		})
	}
}
