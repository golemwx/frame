package parser

import (
	"context"
	"fmt"
	"strings"
	"testing"

	"github.com/golemwx/frame/internal/cache"
	"github.com/golemwx/frame/internal/coreport"
	"github.com/golemwx/sdk/topic"
	contacttype "github.com/golemwx/sdk/types/contact"
	messagetype "github.com/golemwx/sdk/types/message"
)

// TestHandleMessageParsesApplicationCards 验证应用子类型映射及其可确认载荷
func TestHandleMessageParsesApplicationCards(t *testing.T) {
	tests := []struct {
		name      string
		subtype   int
		content   string
		code      int32
		topic     string
		dataCheck func(*testing.T, *messagetype.Message)
	}{
		{
			name:    "链接",
			subtype: 5,
			content: `<msg><appmsg><type>5</type><title>标题</title><des>说明</des>` +
				`<url>https://example.com</url><thumburl>thumb</thumburl></appmsg></msg>`,
			code:  4905,
			topic: topic.MessageLink,
			dataCheck: func(t *testing.T, message *messagetype.Message) {
				link := message.GetLink()
				if link == nil || link.GetTitle() != "标题" || link.GetDesc() != "说明" ||
					link.GetURL() != "https://example.com" || link.GetThumbURL() != "thumb" {
					t.Fatalf("链接载荷错误: %v", link)
				}
			},
		},
		{
			name:    "文件附件",
			subtype: 6,
			content: `<appmsg><type>6</type><title>报告.pdf</title><md5>digest</md5><appattach>` +
				`<totallen>12</totallen><cdnattachurl>file-id</cdnattachurl><aeskey>key</aeskey>` +
				`<fileext>pdf</fileext><encryver>1</encryver></appattach></appmsg>`,
			code:  4906,
			topic: topic.MessageFileAttach,
			dataCheck: func(t *testing.T, message *messagetype.Message) {
				file := message.GetFile()
				if file == nil || file.GetName() != "报告.pdf" || file.GetMedia().GetFileID() != "file-id" ||
					file.GetMedia().GetAesKey() != "key" || file.GetMedia().GetSize() != 12 ||
					file.GetMedia().GetFormat() != "pdf" || file.GetMedia().GetMD5() != "digest" ||
					file.GetMedia().GetEncryptVersion() != 1 {
					t.Fatalf("文件载荷错误: %v", file)
				}
			},
		},
		{
			name:    "聊天记录",
			subtype: 19,
			content: `<appmsg><type>19</type><title>记录</title><des>摘要</des></appmsg>`,
			code:    4919,
			topic:   topic.MessageRecord,
			dataCheck: func(t *testing.T, message *messagetype.Message) {
				record := message.GetRecord()
				if record == nil || record.GetTitle() != "记录" || record.GetDescription() != "摘要" {
					t.Fatalf("聊天记录载荷错误: %v", record)
				}
			},
		},
		{
			name:    "笔记",
			subtype: 24,
			content: `<appmsg><type>24</type><title>笔记</title><des>摘要</des></appmsg>`,
			code:    4924,
			topic:   topic.MessageNote,
			dataCheck: func(t *testing.T, message *messagetype.Message) {
				note := message.GetNote()
				if note == nil || note.GetTitle() != "笔记" || note.GetDescription() != "摘要" {
					t.Fatalf("笔记载荷错误: %v", note)
				}
			},
		},
		{
			name:    "小程序",
			subtype: 33,
			content: `<appmsg><type>33</type><title>小程序</title><des>说明</des><url>page</url>` +
				`<thumburl>thumb</thumburl><weappinfo><username>wxid_app</username>` +
				`<appid>app-id</appid><type>2</type></weappinfo></appmsg>`,
			code:  4933,
			topic: topic.MessageMiniProgram,
			dataCheck: func(t *testing.T, message *messagetype.Message) {
				miniProgram := message.GetMiniProgram()
				if miniProgram == nil || miniProgram.GetTitle() != "小程序" ||
					miniProgram.GetDescription() != "说明" || miniProgram.GetURL() != "page" ||
					miniProgram.GetThumbURL() != "thumb" || miniProgram.GetUsername() != "wxid_app" ||
					miniProgram.GetAppID() != "app-id" || miniProgram.GetAppServiceType() != 2 {
					t.Fatalf("小程序载荷错误: %v", miniProgram)
				}
			},
		},
		{
			name:    "小程序视频页",
			subtype: 36,
			content: `<appmsg><type>36</type><title>视频页</title></appmsg>`,
			code:    4933,
			topic:   topic.MessageMiniProgram,
			dataCheck: func(t *testing.T, message *messagetype.Message) {
				if message.GetMiniProgram() == nil || message.GetMiniProgram().GetTitle() != "视频页" {
					t.Fatalf("36 子类型未归为小程序: %v", message.GetData())
				}
			},
		},
		{
			name:    "视频号",
			subtype: 51,
			content: `<appmsg><type>51</type><title>视频</title><des>说明</des><url>feed</url></appmsg>`,
			code:    4951,
			topic:   topic.MessageFinder,
			dataCheck: func(t *testing.T, message *messagetype.Message) {
				finder := message.GetFinder()
				if finder == nil || finder.GetTitle() != "视频" || finder.GetDescription() != "说明" || finder.GetURL() != "feed" {
					t.Fatalf("视频号载荷错误: %v", finder)
				}
			},
		},
		{
			name:    "引用消息",
			subtype: 57,
			content: `<appmsg><type>57</type><title>回复</title><refermsg>` +
				`<type>1</type><svrid>9007199254740993</svrid><fromusr>chatroom</fromusr><chatusr>alice</chatusr>` +
				`<displayname>群昵称</displayname><content>原消息</content><createtime>1700000000</createtime></refermsg></appmsg>`,
			code:  4957,
			topic: topic.MessageQuote,
			dataCheck: func(t *testing.T, message *messagetype.Message) {
				quote := message.GetQuote()
				if quote == nil || quote.GetID() != 9_007_199_254_740_993 || quote.GetContent() != "原消息" ||
					quote.GetSender().GetUsername() != "chatroom" || quote.GetMember().GetUsername() != "alice" ||
					quote.GetMember().GetDisplayName() != "群昵称" || quote.GetType().GetCode() != 1 ||
					quote.GetTimestamp().GetSeconds() != 1700000000 || quote.GetText().GetContent() != "原消息" {
					t.Fatalf("引用载荷错误: %v", quote)
				}
			},
		},
		{
			name:    "文件通知",
			subtype: 74,
			content: `<appmsg><type>74</type><title>上传完成</title></appmsg>`,
			code:    4974,
			topic:   topic.MessageFileNotify,
			dataCheck: func(t *testing.T, message *messagetype.Message) {
				if message.GetFile() == nil || message.GetFile().GetName() != "上传完成" {
					t.Fatalf("文件通知载荷错误: %v", message.GetData())
				}
			},
		},
		{
			name:    "音乐",
			subtype: 76,
			content: `<appmsg appid="music-app"><type>76</type><title>歌曲</title><des>专辑说明</des>` +
				`<url>page</url><dataurl>audio</dataurl><songalbumurl>cover</songalbumurl>` +
				`<songlyric>歌词</songlyric><musicShareItem><mvCoverUrl>share-cover</mvCoverUrl>` +
				`<mvSingerName>歌手</mvSingerName><mid>music-id</mid></musicShareItem></appmsg>`,
			code:  4976,
			topic: topic.MessageMusic,
			dataCheck: func(t *testing.T, message *messagetype.Message) {
				music := message.GetMusic()
				if music == nil || music.GetAppID() != "music-app" || music.GetTitle() != "歌曲" ||
					music.GetArtist() != "歌手" || music.GetURL() != "page" || music.GetAudioURL() != "audio" ||
					music.GetCoverURL() != "share-cover" || music.GetLyric() != "歌词" || music.GetMid() != "music-id" {
					t.Fatalf("音乐载荷错误: %v", music)
				}
			},
		},
	}

	for _, testCase := range tests {
		t.Run(testCase.name, func(t *testing.T) {
			publisher := &parserTestPublisher{}
			parser := newMessageTestParser(
				t,
				cache.NewContactCache(),
				publisher,
				&contacttype.Contact{Username: "self"},
			)
			createdAt := int64(1)
			err := parser.Handle(context.Background(), coreport.Event{
				Kind: coreport.EventNewMessage,
				Message: &coreport.IncomingMessage{
					ID: 1, Sender: "alice", Receiver: "self", Type: 49,
					CreateTime: createdAt, Content: testCase.content,
					Raw: &coreport.IncomingMessageData{CreateTime: &createdAt},
				},
			})
			if err != nil {
				t.Fatal(err)
			}
			if len(publisher.events) != 1 || publisher.events[0].GetTopic() != testCase.topic {
				t.Fatalf("主题错误: %v", publisher.events)
			}

			message := publisher.events[0].GetMessage()
			if message.GetType().GetCode() != testCase.code || message.GetRaw() != testCase.content {
				t.Fatalf("消息类型或原文错误: %v", message)
			}
			testCase.dataCheck(t, message)
		})
	}
}

// TestHandleMessagePreservesUnknownAndInvalidApplicationXML 验证未知或无效卡片保留原文
func TestHandleMessagePreservesUnknownAndInvalidApplicationXML(t *testing.T) {
	deepXML := strings.Repeat("<n>", maxMessageXMLDepth) + `<type>5</type>` +
		strings.Repeat("</n>", maxMessageXMLDepth)
	largeXML := strings.Repeat("x", maxMessageXMLSize+1)
	tokenXML := `<appmsg><type>5</type>` + strings.Repeat("<!--x-->", maxMessageXMLTokens) + `</appmsg>`
	tests := []struct {
		name    string
		content string
		appType int32
	}{
		{name: "未知子类型", content: `<appmsg><type>91</type><title>未知</title></appmsg>`, appType: 91},
		{name: "损坏 XML", content: `<appmsg><type>5</type>`, appType: 0},
		{name: "超深 XML", content: `<appmsg><type>5</type>` + deepXML + `</appmsg>`, appType: 0},
		{name: "超长 XML", content: largeXML, appType: 0},
		{name: "超多 token XML", content: tokenXML, appType: 0},
		{name: "DOCTYPE XML", content: `<!DOCTYPE msg><appmsg><type>5</type></appmsg>`, appType: 0},
		{
			name: "文件元数据无效",
			content: `<appmsg><type>6</type><title>文件</title><appattach>` +
				`<totallen>invalid</totallen></appattach></appmsg>`,
			appType: 6,
		},
	}

	for _, testCase := range tests {
		t.Run(testCase.name, func(t *testing.T) {
			publisher := &parserTestPublisher{}
			parser := newMessageTestParser(
				t,
				cache.NewContactCache(),
				publisher,
				&contacttype.Contact{Username: "self"},
			)
			createdAt := int64(1)
			if err := parser.Handle(context.Background(), coreport.Event{
				Kind: coreport.EventNewMessage,
				Message: &coreport.IncomingMessage{
					ID: 1, Sender: "alice", Receiver: "self", Type: 49,
					CreateTime: createdAt, Content: testCase.content,
					Raw: &coreport.IncomingMessageData{CreateTime: &createdAt},
				},
			}); err != nil {
				t.Fatal(err)
			}

			if len(publisher.events) != 1 || publisher.events[0].GetTopic() != topic.MessageAppCard {
				t.Fatalf("无效或未知卡片应保留应用卡片主题: %v", publisher.events)
			}
			message := publisher.events[0].GetMessage()
			appCard := message.GetAppCard()
			if appCard == nil || appCard.GetType() != testCase.appType || appCard.GetXML() != testCase.content ||
				message.GetRaw() != testCase.content {
				t.Fatalf("原始应用卡片未完整保留: message=%v app=%v", message, appCard)
			}
		})
	}
}

// TestHandleMessageParsesSystemNotifications 验证撤回、拍一拍和普通系统提示的区分
func TestHandleMessageParsesSystemNotifications(t *testing.T) {
	tests := []struct {
		name    string
		content string
		topic   string
		check   func(*testing.T, *messagetype.Message)
	}{
		{
			name: "撤回新消息 ID",
			content: `<sysmsg type="revokemsg"><revokemsg><session>room</session>` +
				`<msgid>42</msgid><newmsgid>9007199254740993</newmsgid></revokemsg></sysmsg>`,
			topic: topic.MessageRevoked,
			check: func(t *testing.T, message *messagetype.Message) {
				revoke := message.GetSystem().GetRevoke()
				if revoke == nil || revoke.GetConversation() != "room" || revoke.GetMessageID() != 9_007_199_254_740_993 {
					t.Fatalf("撤回载荷错误: %v", revoke)
				}
			},
		},
		{
			name:    "撤回回退旧消息 ID",
			content: `<sysmsg><revokemsg><session>alice</session><msgid>42</msgid></revokemsg></sysmsg>`,
			topic:   topic.MessageRevoked,
			check: func(t *testing.T, message *messagetype.Message) {
				if message.GetSystem().GetRevoke().GetMessageID() != 42 {
					t.Fatalf("撤回旧消息 ID 错误: %v", message.GetSystem())
				}
			},
		},
		{
			name: "拍一拍",
			content: `<msg><sysmsg type="pat"><pat><chatusername>room</chatusername>` +
				`<fromusername>alice</fromusername><pattedusername>bob</pattedusername></pat></sysmsg></msg>`,
			topic: topic.MessagePat,
			check: func(t *testing.T, message *messagetype.Message) {
				pat := message.GetPat()
				if pat == nil || pat.GetConversation() != "room" || pat.GetFrom() != "alice" || pat.GetTo() != "bob" {
					t.Fatalf("拍一拍载荷错误: %v", pat)
				}
			},
		},
		{
			name:    "普通系统提示",
			content: `<sysmsg type="notify"><content>某人加入群聊</content></sysmsg>`,
			topic:   topic.MessageSystem,
			check: func(t *testing.T, message *messagetype.Message) {
				if message.GetSystem() == nil || message.GetSystem().GetRevoke() != nil || message.GetPat() != nil {
					t.Fatalf("普通系统消息被错误分类: %v", message)
				}
			},
		},
		{
			name:    "撤回字段不足时保留普通系统消息",
			content: `<sysmsg type="revokemsg"><revokemsg><session>room</session></revokemsg></sysmsg>`,
			topic:   topic.MessageSystem,
			check: func(t *testing.T, message *messagetype.Message) {
				if message.GetSystem() == nil || message.GetSystem().GetRevoke() != nil {
					t.Fatalf("不完整撤回通知不应伪造撤回载荷: %v", message)
				}
			},
		},
	}

	for _, testCase := range tests {
		t.Run(testCase.name, func(t *testing.T) {
			publisher := &parserTestPublisher{}
			parser := newMessageTestParser(
				t,
				cache.NewContactCache(),
				publisher,
				&contacttype.Contact{Username: "self"},
			)
			createdAt := int64(1)
			if err := parser.Handle(context.Background(), coreport.Event{
				Kind: coreport.EventNewMessage,
				Message: &coreport.IncomingMessage{
					ID: 1, Sender: "room", Receiver: "self", Type: 10000,
					CreateTime: createdAt, Content: testCase.content,
					Raw: &coreport.IncomingMessageData{CreateTime: &createdAt},
				},
			}); err != nil {
				t.Fatal(err)
			}
			if len(publisher.events) != 1 || publisher.events[0].GetTopic() != testCase.topic {
				t.Fatalf("系统通知主题错误: %v", publisher.events)
			}
			message := publisher.events[0].GetMessage()
			if message.GetRaw() != testCase.content {
				t.Fatalf("系统通知原文丢失: %q", message.GetRaw())
			}
			testCase.check(t, message)
		})
	}
}

// TestHandleMessagePreservesGenericSystemTypeCodes 验证未识别系统 XML 不会改变系统消息类型
func TestHandleMessagePreservesGenericSystemTypeCodes(t *testing.T) {
	for _, code := range []int32{9999, 10000, 10002} {
		t.Run(fmt.Sprintf("类型 %d", code), func(t *testing.T) {
			publisher := &parserTestPublisher{}
			parser := newMessageTestParser(
				t,
				cache.NewContactCache(),
				publisher,
				&contacttype.Contact{Username: "self"},
			)
			createdAt := int64(1)
			if err := parser.Handle(context.Background(), coreport.Event{
				Kind: coreport.EventNewMessage,
				Message: &coreport.IncomingMessage{
					ID: 1, Sender: "alice", Receiver: "self", Type: code,
					CreateTime: createdAt, Content: "普通提示",
					Raw: &coreport.IncomingMessageData{CreateTime: &createdAt},
				},
			}); err != nil {
				t.Fatal(err)
			}
			got := publisher.events[0].GetMessage()
			if got.GetType().GetCode() != code || got.GetType().GetTopic() != topic.MessageSystem ||
				got.GetSystem() == nil || got.GetSystem().GetRevoke() != nil {
				t.Fatalf("系统类型被错误推断: %v", got)
			}
		})
	}
}

// TestHandleMessageParsesExtendedCards 验证小程序、视频号和支付卡片的具体内容
func TestHandleMessageParsesExtendedCards(t *testing.T) {
	tests := []struct {
		name  string                                 // 场景名称
		xml   string                                 // 应用卡片 XML
		topic string                                 // 期望 SDK 主题
		check func(*testing.T, *messagetype.Message) // 载荷检查
	}{
		{
			name: "小程序视频页信息", topic: topic.MessageMiniProgram,
			xml: `<appmsg><type>36</type><title>视频页</title><weappinfo><appservicetype>2</appservicetype>` +
				`<secflagforsinglepagemode>3</secflagforsinglepagemode><videopageinfo><thumbwidth>320</thumbwidth>` +
				`<thumbheight>180</thumbheight><fromopensdk>1</fromopensdk></videopageinfo></weappinfo></appmsg>`,
			check: func(t *testing.T, message *messagetype.Message) {
				mini := message.GetMiniProgram()
				if mini.GetAppServiceType() != 2 || mini.GetSinglePageModeSecurityFlag() != 3 ||
					mini.GetVideoPageInfo().GetThumbWidth() != 320 || !mini.GetVideoPageInfo().GetFromOpenSdk() {
					t.Fatalf("小程序视频页信息错误: %v", mini)
				}
			},
		},
		{
			name: "视频号内容与媒体列表", topic: topic.MessageFinder,
			xml: `<appmsg><type>51</type><title>外层标题</title><finderFeed>` +
				`<objectId>9007199254740993</objectId><objectNonceId>nonce</objectNonceId><feedType>4</feedType>` +
				`<nickname>作者</nickname><username>finder-user</username><desc>视频内容</desc><mediaCount>1</mediaCount>` +
				`<mediaList><media><url>video-url</url><thumbUrl>cover</thumbUrl><videoPlayDuration>3.5</videoPlayDuration>` +
				`<width>1280</width><height>720</height></media></mediaList></finderFeed></appmsg>`,
			check: func(t *testing.T, message *messagetype.Message) {
				finder := message.GetFinder()
				if finder.GetObjectID() != "9007199254740993" || finder.GetObjectNonceID() != "nonce" ||
					finder.GetUsername() != "finder-user" || finder.GetDescription() != "视频内容" ||
					len(finder.GetMedia()) != 1 || finder.GetMedia()[0].GetURL() != "video-url" ||
					finder.GetMedia()[0].GetVideoPlayDuration() != 3.5 || finder.GetMedia()[0].GetWidth() != 1280 {
					t.Fatalf("视频号内容未完整解析: %v", finder)
				}
			},
		},
		{
			name: "转账", topic: topic.MessageTransfer,
			xml: `<appmsg><type>2000</type><title>转账</title><wcpayinfo><tousername>payer</tousername>` +
				`<transcationid>transaction</transcationid><transferid>transfer</transferid>` +
				`<invalidtime>1700000000</invalidtime></wcpayinfo></appmsg>`,
			check: func(t *testing.T, message *messagetype.Message) {
				transfer := message.GetTransfer()
				if transfer.GetTransactionID() != "transaction" || transfer.GetTransferID() != "transfer" ||
					transfer.GetToUsername() != "payer" || transfer.GetInvalidTime().GetSeconds() != 1700000000 {
					t.Fatalf("转账字段错误: %v", transfer)
				}
			},
		},
		{
			name: "红包", topic: topic.MessageRedPacket,
			xml: `<appmsg><type>2001</type><title>红包</title><wcpayinfo><paymsgid>pay-id</paymsgid>` +
				`<nativeurl><![CDATA[wxpay://c2cbizmessagehandler/hongbao/receivehongbao?sendid=pay-id]]></nativeurl>` +
				`<senderdes>祝福</senderdes><senderc2cshowsourcemd5>source-md5</senderc2cshowsourcemd5>` +
				`</wcpayinfo></appmsg>`,
			check: func(t *testing.T, message *messagetype.Message) {
				packet := message.GetRedPacket()
				if packet.GetPayMessageID() != "pay-id" || packet.GetCard().GetSenderDescription() != "祝福" ||
					packet.GetSenderC2CShowSourceMd5() != "source-md5" {
					t.Fatalf("红包字段错误: %v", packet)
				}
			},
		},
		{
			name: "群收款", topic: topic.MessageGroupCollection,
			xml: `<appmsg><type>2001</type><title>群收款</title><wcpayinfo><newaa>` +
				`<billno>bill</billno><newaatype>2</newaatype><payerlist>alice,bob</payerlist>` +
				`</newaa></wcpayinfo></appmsg>`,
			check: func(t *testing.T, message *messagetype.Message) {
				collection := message.GetGroupCollection()
				if collection.GetDetail().GetBillNo() != "bill" || collection.GetDetail().GetType() != 2 ||
					collection.GetDetail().GetPayerList() != "alice,bob" {
					t.Fatalf("群收款明细错误: %v", collection)
				}
			},
		},
		{
			name: "引用图片", topic: topic.MessageQuote,
			xml: `<appmsg><type>57</type><title>回复图片</title><refermsg><type>3</type><svrid>123</svrid>` +
				`<content>&lt;img cdnmidimgurl="quoted-image" length="12"/&gt;</content></refermsg></appmsg>`,
			check: func(t *testing.T, message *messagetype.Message) {
				quote := message.GetQuote()
				if quote.GetImage().GetMedia().GetFileID() != "quoted-image" ||
					quote.GetImage().GetMedia().GetSize() != 12 ||
					quote.GetType().GetCode() != 3 ||
					quote.GetContent() != `<img cdnmidimgurl="quoted-image" length="12"/>` {
					t.Fatalf("引用图片内容未解析: %v", message.GetQuote())
				}
			},
		},
		{
			name: "引用表情嵌套 XML", topic: topic.MessageQuote,
			xml: `<appmsg><type>57</type><title>收藏表情</title><refermsg><type>47</type><svrid>124</svrid>` +
				`<content><msg><emoji md5="emoji-md5" len="50" cdnurl="https://emoji.example/file?id=one&amp;format=gif" ` +
				`aeskey="emoji-key" externmd5="external-md5" desc="开心"/></msg></content></refermsg></appmsg>`,
			check: func(t *testing.T, message *messagetype.Message) {
				sticker := message.GetQuote().GetEmoji()
				if sticker.GetMedia().GetFileID() != "https://emoji.example/file?id=one&format=gif" ||
					sticker.GetMedia().GetAesKey() != "emoji-key" || sticker.GetMedia().GetSize() != 50 ||
					sticker.GetMedia().GetMD5() != "emoji-md5" || sticker.GetExternMD5() != "external-md5" {
					t.Fatalf("引用表情 CDN 元数据未解析: %v", message.GetQuote())
				}
			},
		},
		{
			name: "引用表情 CDATA", topic: topic.MessageQuote,
			xml: `<appmsg><type>57</type><title>收藏表情</title><refermsg><type>47</type><svrid>125</svrid>` +
				`<content><![CDATA[<msg><emoji md5="emoji-md5" len="50" cdnurl="https://emoji.example/file?id=one&amp;format=gif" ` +
				`aeskey="emoji-key" externmd5="external-md5" desc="开心"/></msg>]]></content></refermsg></appmsg>`,
			check: func(t *testing.T, message *messagetype.Message) {
				sticker := message.GetQuote().GetEmoji()
				if sticker.GetMedia().GetFileID() != "https://emoji.example/file?id=one&format=gif" ||
					sticker.GetMedia().GetAesKey() != "emoji-key" || sticker.GetMedia().GetSize() != 50 ||
					sticker.GetMedia().GetMD5() != "emoji-md5" || sticker.GetExternMD5() != "external-md5" {
					t.Fatalf("CDATA 引用表情 CDN 元数据未解析: %v", message.GetQuote())
				}
			},
		},
		{
			name: "引用表情转义载荷和尾标记", topic: topic.MessageQuote,
			xml: `<msg><appmsg><type>57</type><refermsg><type>47</type><svrid>126</svrid>` +
				`<fromusr>wxid_not_sender</fromusr><chatusr>wxid_original_sender</chatusr><displayname>Ooops</displayname>` +
				`<content>&lt;msg&gt;&lt;emoji md5="emoji-md5" len="50" ` +
				`cdnurl = "http*#*//emoji.example/file?id=one&amp;amp;format=gif" ` +
				`aeskey= "emoji-key" externmd5 = "external-md5" desc = "开心" &gt;&lt;/emoji&gt;&lt;/msg&gt;:0` +
				`</content><createtime>1796120357</createtime></refermsg></appmsg>` +
				`<fromusername>wxid_current_sender</fromusername></msg>`,
			check: func(t *testing.T, message *messagetype.Message) {
				quote := message.GetQuote()
				sticker := quote.GetEmoji()
				if sticker.GetMedia().GetFileID() != "http://emoji.example/file?id=one&format=gif" ||
					sticker.GetMedia().GetAesKey() != "emoji-key" || sticker.GetMedia().GetMD5() != "emoji-md5" ||
					sticker.GetExternMD5() != "external-md5" ||
					quote.GetSender().GetUsername() != "wxid_not_sender" ||
					quote.GetMember().GetUsername() != "wxid_original_sender" ||
					quote.GetMember().GetDisplayName() != "Ooops" ||
					quote.GetTimestamp().GetSeconds() != 1796120357 ||
					quote.GetType().GetCode() != 47 {
					t.Fatalf("引用表情媒体或发送者解析错误: %v", quote)
				}
			},
		},
		{
			name: "引用表情紧凑 MD5", topic: topic.MessageQuote,
			xml: `<appmsg><type>57</type><refermsg><type>47</type><svrid>127</svrid>` +
				`<fromusr>wxid_not_sender</fromusr><chatusr>wxid_original_sender</chatusr>` +
				`<content>wxid_ge1k25oezgv922:1796133545327:0:29188ac4b23fc60254c924e1dd858831::0` +
				`</content></refermsg></appmsg>`,
			check: func(t *testing.T, message *messagetype.Message) {
				quote := message.GetQuote()
				sticker := quote.GetEmoji()
				if sticker.GetMedia().GetMD5() != "29188ac4b23fc60254c924e1dd858831" ||
					sticker.GetExternMD5() != "29188ac4b23fc60254c924e1dd858831" ||
					sticker.GetMedia().GetFileID() != "" ||
					quote.GetSender().GetUsername() != "wxid_not_sender" ||
					quote.GetMember().GetUsername() != "wxid_original_sender" {
					t.Fatalf("紧凑引用表情标识解析错误: %v", quote)
				}
			},
		},
		{
			name: "缺少支付依据", topic: topic.MessageAppCard,
			xml: `<appmsg><type>2001</type><title>支付卡片</title><wcpayinfo><paymsgid>unknown</paymsgid></wcpayinfo></appmsg>`,
			check: func(t *testing.T, message *messagetype.Message) {
				if message.GetAppCard().GetType() != 2001 || message.GetRedPacket() != nil || message.GetGroupCollection() != nil {
					t.Fatalf("支付依据不足时应保留应用卡片: %v", message)
				}
			},
		},
	}
	for _, testCase := range tests {
		t.Run(testCase.name, func(t *testing.T) {
			message := parseContentTestMessage(t, coreport.IncomingMessage{Type: 49, Content: testCase.xml})
			if message.GetRaw() != testCase.xml || message.GetType().GetTopic() != testCase.topic {
				t.Fatalf("卡片原文或主题错误: %v", message)
			}
			testCase.check(t, message)
		})
	}
}

// TestHandleMessagePreservesInvalidExtendedCards 验证应用媒体的越界数值和重复节点保留原文
func TestHandleMessagePreservesInvalidExtendedCards(t *testing.T) {
	for _, testCase := range []struct {
		name string // 场景名称
		xml  string // 无效 XML
	}{
		{name: "重复卡片", xml: `<msg><appmsg><type>5</type></appmsg><appmsg><type>6</type></appmsg></msg>`},
		{name: "视频号无限时长", xml: `<appmsg><type>51</type><finderFeed><mediaList><media><videoPlayDuration>Inf</videoPlayDuration></media></mediaList></finderFeed></appmsg>`},
		{name: "小程序负数尺寸", xml: `<appmsg><type>36</type><weappinfo><videopageinfo><thumbwidth>-1</thumbwidth></videopageinfo></weappinfo></appmsg>`},
	} {
		t.Run(testCase.name, func(t *testing.T) {
			message := parseContentTestMessage(t, coreport.IncomingMessage{Type: 49, Content: testCase.xml})
			if message.GetType().GetTopic() != topic.MessageAppCard || message.GetAppCard().GetXML() != testCase.xml ||
				message.GetRaw() != testCase.xml || message.GetFinder() != nil || message.GetMiniProgram() != nil {
				t.Fatalf("无效应用卡片应保留原文: %v", message)
			}
		})
	}
}

// TestHandleMessageParsesTextReminds 验证群正文去除发言者前缀后仍解析提及列表
func TestHandleMessageParsesTextReminds(t *testing.T) {
	message := parseContentTestMessage(t, coreport.IncomingMessage{
		Type: 1, Sender: "room@chatroom", Content: "alice:\n@张三 你好",
		Source: `<msgsource><atuserlist><![CDATA[wxid_one,wxid_two]]></atuserlist></msgsource>`,
	})
	if message.GetText().GetContent() != "@张三 你好" || message.GetRaw() != "alice:\n@张三 你好" ||
		len(message.GetText().GetReminds()) != 2 || message.GetText().GetReminds()[1] != "wxid_two" {
		t.Fatalf("群正文或提及列表错误: %v", message)
	}
}

// parseContentTestMessage 经唯一同步入口取得已发布的 SDK 消息
func parseContentTestMessage(t *testing.T, input coreport.IncomingMessage) *messagetype.Message {
	t.Helper()
	publisher := &parserTestPublisher{}
	parser := newMessageTestParser(t, cache.NewContactCache(), publisher, &contacttype.Contact{Username: "self"})
	input.NewID = 1
	input.CreateTime = 1700000000
	if input.Sender == "" {
		input.Sender = "alice"
	}
	input.Receiver = "self"
	if input.Raw == nil {
		input.Raw = &coreport.IncomingMessageData{CreateTime: &input.CreateTime}
	}
	if err := parser.Handle(t.Context(), coreport.Event{Kind: coreport.EventNewMessage, Message: &input}); err != nil {
		t.Fatal(err)
	}
	if len(publisher.events) != 1 {
		t.Fatalf("消息应发布一次: %v", publisher.events)
	}
	return publisher.events[0].GetMessage()
}
