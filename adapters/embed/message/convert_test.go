package message

import (
	"math"
	"reflect"
	"testing"

	basev3 "github.com/golemwx/core/proto/generate/base/v3"
	messagev3 "github.com/golemwx/core/proto/generate/message/v3"
	service "github.com/golemwx/core/service/message"
	"github.com/golemwx/frame/internal/coreport"
	"google.golang.org/protobuf/types/known/wrapperspb"
)

// TestReceiptsKeepOriginalIDs 验证无符号边界、数字和字符串客户端 ID 以及逐项失败
func TestReceiptsKeepOriginalIDs(t *testing.T) {
	text := projectText(convertSendMessageData(&messagev3.SendMessageResponse{BaseResponse: &basev3.BaseResponse{Code: new(int32(0))}, List: []*messagev3.SendMessageResponseResult{
		{Code: new(int64(0)), NewID: new(uint64(math.MaxUint64)), ClientID: new(uint64(1<<53 + 17)), Receiver: wrapperspb.String("a")},
		{Code: new(int64(-44)), Receiver: wrapperspb.String("b")},
	}}), "request")
	if len(text.Receipts) != 2 || *text.Receipts[0].NewID != math.MaxUint64 || *text.Receipts[0].ClientID.Number != 1<<53+17 || text.Receipts[1].Code != -44 {
		t.Fatalf("回执丢失: %+v", text)
	}
	video := projectVideo(convertUploadVideoData(&messagev3.UploadVideoResponse{ID: new(int64(-7)), NewID: new(uint64(math.MaxUint64)), ClientID: new("000123")}), "receiver")
	if video.Receipts[0].ID != nil || video.Receipts[0].CreateTime != nil || video.Video.ID == nil || *video.Video.ID != -7 || *video.Receipts[0].ClientID.Text != "000123" {
		t.Fatal("视频缺失信息被补齐或字符串 ID 被转换")
	}
}

// TestToCoreMusicMapsUpdatedShape 验证音乐请求映射到 Core 新增的歌曲和应用信息结构
func TestToCoreMusicMapsUpdatedShape(t *testing.T) {
	params := coreport.Music{
		Title: "歌曲", Description: "歌手", URL: "分享地址", DataURL: "播放地址", AlbumURL: "封面",
		Lyric: "歌词", MID: "音乐标识", Statextstr: "不再单独传递",
		AppID: "应用标识", AppName: "应用名称", AppVersion: 54,
	}
	got := toCoreMusic(&params)
	want := &service.Music{
		Song: "歌曲", Singer: "歌手", Link: "分享地址", Url: "播放地址", Cover: "封面",
		Lyric: "歌词", MID: "音乐标识",
		App: service.AppInfo{ID: "应用标识", Name: "应用名称", Version: 54},
	}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("toCoreMusic() = %+v, want %+v", got, want)
	}
}

// TestRecordAndExistingMediaInputs 验证记录嵌套参数和非 CDN 附件原值传递
func TestRecordAndExistingMediaInputs(t *testing.T) {
	record := coreport.Record{Title: "title", Items: []coreport.RecordItem{{SourceHeadURL: "head", NewMessageID: "18446744073709551615", Media: &coreport.RecordMedia{FileID: "media", Size: math.MaxUint64, AESKey: "key", ThumbID: "thumb", ThumbAESKey: "thumb-key"}, Location: &coreport.RecordPosition{Longitude: 120.5, Latitude: 30.25}}}}
	converted := toCoreRecord(&record)
	if converted.Items[0].SourceHead != "head" || converted.Items[0].NewMsgID != record.Items[0].NewMessageID || converted.Items[0].Media.Size != math.MaxUint64 || converted.Items[0].Media.ThumbAesKey != "thumb-key" || converted.Items[0].Location.Longitude != 120.5 {
		t.Fatal("记录嵌套参数丢失")
	}
	file := toCoreFileInfo(&coreport.FileInfo{AttachID: "cgi-attachment", IsLargeFile: true, FileSize: math.MaxUint64})
	if file.FileID != "" || file.AttachID != "cgi-attachment" || !file.Large || file.Size != math.MaxUint64 {
		t.Fatal("附件被强制转换为 CDN 资源")
	}
	voice := toCoreTranscribeVoiceParams(&coreport.VoiceTranscribeParams{ID: math.MaxUint32, NewID: math.MaxUint64, Size: 7, Format: 4})
	if voice.ID != math.MaxUint32 || voice.NewID != math.MaxUint64 || voice.Size != 7 || voice.Format != 4 || voice.SampleRate != 0 {
		t.Fatal("语音参数丢失")
	}
}

// TestToCoreQuoteReference 验证引用元数据全部字段与 uint64 边界原样传给 Core
func TestToCoreQuoteReference(t *testing.T) {
	source := coreport.QuoteReference{
		Type: 49, NewID: math.MaxUint64, FromUser: "room@chatroom", ChatUser: "wxid_member",
		DisplayName: "昵称", Content: "<msg/>", Source: "<msgsource/>", CreateTime: 2147483647,
	}
	got := toCoreQuoteReference(source)
	want := service.QuoteReference{
		Type: 49, NewID: math.MaxUint64, FromUser: "room@chatroom", ChatUser: "wxid_member",
		DisplayName: "昵称", Content: "<msg/>", Source: "<msgsource/>", CreateTime: 2147483647,
	}
	if got != want {
		t.Fatalf("toCoreQuoteReference() = %+v, want %+v", got, want)
	}
}
