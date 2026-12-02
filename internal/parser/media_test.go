package parser

import (
	"strings"
	"testing"

	"github.com/golemwx/frame/internal/cache"
	"github.com/golemwx/frame/internal/coreport"
	contacttype "github.com/golemwx/sdk/types/contact"
	messagetype "github.com/golemwx/sdk/types/message"
)

// TestHandleMessageParsesMedia 验证发布的媒体载荷包含 XML 中的资源和业务字段
func TestHandleMessageParsesMedia(t *testing.T) {
	tests := []struct {
		name  string                                 // 场景名称
		code  int32                                  // Core 消息代号
		xml   string                                 // Core 正文
		check func(*testing.T, *messagetype.Message) // SDK 载荷检查
	}{
		{
			name: "图片与独立缩略图", code: 3,
			xml: `<msg><img cdnmidimgurl="mid" length="120" cdnbigimgurl="big" hdlength="240" ` +
				`aeskey="image-key" md5="image-md5" encryver="1" cdnthumburl="thumb" ` +
				`cdnthumbaeskey="thumb-key" cdnthumblength="24" cdnthumbwidth="80" cdnthumbheight="60"/></msg>`,
			check: func(t *testing.T, message *messagetype.Message) {
				image := message.GetImage()
				if image.GetMedia().GetFileID() != "mid" || image.GetMedia().GetSize() != 120 ||
					image.GetMedia().GetAesKey() != "image-key" || image.GetMedia().GetMD5() != "image-md5" ||
					image.GetMedia().GetEncryptVersion() != 1 || image.GetThumb().GetFileID() != "thumb" ||
					image.GetThumb().GetAesKey() != "thumb-key" || image.GetThumb().GetSize() != 24 ||
					image.GetThumb().GetWidth() != 80 || image.GetThumb().GetHeight() != 60 {
					t.Fatalf("图片资源未正确解析: %v", image)
				}
			},
		},
		{
			name: "图片仅依赖中图 ID 和密钥", code: 3,
			xml: `<img cdnmidimgurl="mid" aeskey="key"/>`,
			check: func(t *testing.T, message *messagetype.Message) {
				image := message.GetImage()
				if image.GetMedia().GetFileID() != "mid" || image.GetMedia().GetAesKey() != "key" || image.GetMedia().GetSize() != 0 {
					t.Fatalf("图片 ID、密钥或未知大小解析错误: %v", image)
				}
			},
		},
		{
			name: "图片仅提供中图", code: 3,
			xml: `<img cdnmidimgurl="mid" length="120" aeskey="key"/>`,
			check: func(t *testing.T, message *messagetype.Message) {
				image := message.GetImage()
				if image.GetMedia().GetFileID() != "mid" || image.GetMedia().GetSize() != 120 || image.GetThumb() != nil {
					t.Fatalf("图片字段缺失语义错误: %v", image)
				}
			},
		},
		{
			name: "缺少中图 ID 时回退原图", code: 3,
			xml: `<img cdnbigimgurl="big" hdlength="240" aeskey="key"/>`,
			check: func(t *testing.T, message *messagetype.Message) {
				image := message.GetImage()
				if image.GetMedia().GetFileID() != "big" || image.GetMedia().GetSize() != 240 {
					t.Fatalf("原图回退字段错误: %v", image)
				}
			},
		},
		{
			name: "语音时长与明确零格式", code: 34,
			xml: `<msg><voicemsg voiceurl="voice" length="1234" voicelength="2500" voiceformat="0" ` +
				`md5="voice-md5"><voicetrans>你好</voicetrans></voicemsg></msg>`,
			check: func(t *testing.T, message *messagetype.Message) {
				voice := message.GetVoice()
				if voice.GetMedia().GetFileID() != "voice" || voice.GetMedia().GetSize() != 1234 ||
					voice.GetDuration() != 2500 || voice.Format == nil || voice.GetFormat() != 0 || voice.GetContent() != "你好" {
					t.Fatalf("语音资源或单位错误: %v", voice)
				}
			},
		},
		{
			name: "视频", code: 43,
			xml: `<videomsg cdnvideourl="video" aeskey="video-key" length="900" playlength="3.5" ` +
				`md5="md5" newmd5="new-md5" cdnthumburl="cover" cdnthumblength="80"/>`,
			check: func(t *testing.T, message *messagetype.Message) {
				video := message.GetVideo()
				if video.GetMedia().GetFileID() != "video" || video.GetMedia().GetSize() != 900 ||
					video.GetMedia().GetNewMD5() != "new-md5" || video.GetDuration() != 3.5 ||
					video.GetThumb().GetFileID() != "cover" || video.GetThumb().GetAesKey() != "video-key" {
					t.Fatalf("视频或封面资源错误: %v", video)
				}
			},
		},
		{
			name: "小视频", code: 62, xml: `<msg><videomsg cdnvideourl="tiny" playlength="2"/></msg>`,
			check: func(t *testing.T, message *messagetype.Message) {
				if message.GetVideo().GetMedia().GetFileID() != "tiny" || message.GetVideo().GetDuration() != 2 {
					t.Fatalf("小视频载荷错误: %v", message)
				}
			},
		},
		{
			name: "表情", code: 47,
			xml: `<msg><emoji md5="emoji-md5" len="50" cdnurl="https://emoji.example/file?id=one&amp;format=gif" encrypturl="encrypted" aeskey="key" ` +
				`externurl="external" externmd5="external-md5" desc="开心" type="2" width="100" height="80" ` +
				`gametype="1" gamecontent="3" showrewardtips="1"/></msg>`,
			check: func(t *testing.T, message *messagetype.Message) {
				emoji := message.GetEmoji()
				if emoji.GetMedia().GetMD5() != "emoji-md5" || emoji.GetMedia().GetFileID() != "https://emoji.example/file?id=one&format=gif" ||
					emoji.GetMedia().GetSize() != 50 || emoji.GetEncryptURL() != "encrypted" ||
					emoji.GetExternMD5() != "external-md5" || emoji.GetGameContent() != 3 || emoji.GetWidth() != 100 ||
					emoji.GetHeight() != 80 || emoji.GetType() != 2 || message.GetContent() != "开心" {
					t.Fatalf("表情载荷错误: %v", emoji)
				}
			},
		},
		{
			name: "位置", code: 48,
			xml: `<msg><location x="31.25" y="121.5" scale="15" label="上海" poiname="广场" ` +
				`poiid="poi" isFromPoiList="1"/></msg>`,
			check: func(t *testing.T, message *messagetype.Message) {
				position := message.GetPosition()
				if position.GetLat() != 31.25 || position.GetLon() != 121.5 || position.GetLabel() != "上海" ||
					position.GetName() != "广场" || position.GetPoiID() != "poi" || position.GetScale() != 15 ||
					!position.GetFromPoiList() || message.GetContent() != "广场 (31.25, 121.5)" {
					t.Fatalf("位置坐标或 POI 错误: %v", position)
				}
			},
		},
		{
			name: "个人名片", code: 42,
			xml: `<msg username="wxid_card" nickname="名片昵称" alias="alias" scene="0" ticket="v4" ` +
				`smallheadimgurl="small" bigheadimgurl="large"/>`,
			check: func(t *testing.T, message *messagetype.Message) {
				card := message.GetNameCard()
				if card.GetUsername() != "wxid_card" || card.GetNickname() != "名片昵称" || card.GetAlias() != "alias" ||
					card.Scene == nil || card.GetScene() != 0 || card.GetTicket() != "v4" ||
					card.GetContact().GetAvatar().GetSmall() != "small" || message.GetContent() != "名片昵称 (alias)" {
					t.Fatalf("名片身份或票据错误: %v", card)
				}
			},
		},
	}
	for _, testCase := range tests {
		t.Run(testCase.name, func(t *testing.T) {
			message := parseContentTestMessage(t, coreport.IncomingMessage{Type: testCase.code, Content: testCase.xml})
			if message.GetRaw() != testCase.xml || message.GetType().GetCode() != testCase.code {
				t.Fatalf("消息原文或代号丢失: %v", message)
			}
			testCase.check(t, message)
		})
	}
}

// TestHandleMessagePreservesInvalidMedia 验证损坏、越界及非目标 XML 不产生错误资源
func TestHandleMessagePreservesInvalidMedia(t *testing.T) {
	tests := []struct {
		name      string // 场景名称
		code      int32  // 消息代号
		xml       string // 无效正文
		wantError bool   // 是否应拒绝转写
	}{
		{name: "损坏图片", code: 3, xml: `<msg><img cdnmidimgurl="id"/>`},
		{name: "重复图片", code: 3, xml: `<msg><img cdnmidimgurl="one"/><img cdnmidimgurl="two"/></msg>`},
		{name: "负数字节数", code: 3, xml: `<img cdnmidimgurl="id" length="-1"/>`},
		{name: "负数缩略图尺寸", code: 3, xml: `<img cdnmidimgurl="id" cdnthumbwidth="-1"/>`},
		{name: "语音时长溢出", code: 34, xml: `<voicemsg voiceurl="id" length="12" voicelength="2147483648" voiceformat="0"/>`, wantError: true},
		{name: "语音格式缺失", code: 34, xml: `<voicemsg voiceurl="id" length="12" voicelength="1000"/>`, wantError: true},
		{name: "视频无限时长", code: 43, xml: `<videomsg cdnvideourl="id" playlength="Inf"/>`},
		{name: "视频非数字时长", code: 43, xml: `<videomsg cdnvideourl="id" playlength="NaN"/>`},
		{name: "经度越界", code: 48, xml: `<location x="30" y="181"/>`},
		{name: "其他媒体节点", code: 3, xml: `<msg><emoji md5="md5"/></msg>`},
	}
	for _, testCase := range tests {
		t.Run(testCase.name, func(t *testing.T) {
			publisher := &parserTestPublisher{}
			parser := newMessageTestParser(t, cache.NewContactCache(), publisher, &contacttype.Contact{Username: "self"})
			createdAt := int64(1)
			err := parser.Handle(t.Context(), coreport.Event{
				Kind: coreport.EventNewMessage,
				Message: &coreport.IncomingMessage{
					ID: 1, Sender: "alice", Receiver: "self", Type: testCase.code, CreateTime: createdAt,
					Content: testCase.xml, Raw: &coreport.IncomingMessageData{CreateTime: &createdAt},
				},
			})
			if testCase.wantError {
				if err == nil || len(publisher.events) != 0 {
					t.Fatalf("无效语音应返回错误且不发布事件: err=%v events=%v", err, publisher.events)
				}
				return
			}
			if err != nil {
				t.Fatal(err)
			}
			message := publisher.events[0].GetMessage()
			if message.GetRaw() != testCase.xml || strings.Contains(message.GetContent(), "<") ||
				message.GetImage().GetMedia() != nil || message.GetVoice().GetMedia() != nil ||
				message.GetVideo().GetMedia() != nil || message.GetPosition().GetLon() != 0 {
				t.Fatalf("无效媒体应保留原文，不填入错误资源: %v", message)
			}
		})
	}
}
