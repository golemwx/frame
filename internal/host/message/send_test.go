package message

import (
	"bytes"
	"context"
	"errors"
	"io"
	"log/slog"
	"math"
	"strings"
	"testing"

	"github.com/golemwx/frame/internal/coreport"
	"github.com/golemwx/sdk/topic"
	chatroomtype "github.com/golemwx/sdk/types/chatroom"
	contacttype "github.com/golemwx/sdk/types/contact"
	messagetype "github.com/golemwx/sdk/types/message"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
	"google.golang.org/protobuf/types/known/timestamppb"
)

// TestSendMapsTextReference 验证省略类型、独立引用与消息自身 ID 的映射
func TestSendMapsTextReference(t *testing.T) {
	quote := &messagetype.Message{
		ID: math.MaxUint64, Type: &messagetype.Type{Code: 1}, Content: "原消息",
		Sender:    &contacttype.Contact{Username: "wxid_from", Nickname: "发送者昵称"},
		Member:    &chatroomtype.Member{Username: "wxid_member", DisplayName: "群昵称"},
		Timestamp: &timestamppb.Timestamp{Seconds: 1700000000},
	}
	wantRefer := coreport.QuoteReference{
		Type: 1, NewID: math.MaxUint64, FromUser: "wxid_from", ChatUser: "wxid_member",
		DisplayName: "群昵称", Content: "原消息", CreateTime: 1700000000,
	}
	for _, test := range []struct {
		name     string               // 用例名称
		typeInfo *messagetype.Type    // 调用方明确提供的类型
		quote    *messagetype.Message // 独立的引用目标
		topic    string               // 规范出站主题
	}{
		{name: "省略类型的文本", topic: topic.MessageText},
		{name: "省略类型的引用", quote: quote, topic: topic.MessageQuote},
		{name: "显式文本加引用", typeInfo: &messagetype.Type{Code: 1}, quote: quote, topic: topic.MessageQuote},
		{name: "显式引用类型", typeInfo: &messagetype.Type{Code: 4957}, quote: quote, topic: topic.MessageQuote},
		{name: "显式 HTML", typeInfo: &messagetype.Type{Code: 2}, topic: topic.MessageHTML},
	} {
		t.Run(test.name, func(t *testing.T) {
			textCalls, quoteCalls := 0, 0
			core := &messageCore{
				text: func(_ context.Context, receiver, content, remind string) (coreport.SendResult, error) {
					textCalls++
					if test.quote != nil || receiver != "alice" || content != "reply" || remind != "bob" {
						t.Fatalf("SendText args = (%q, %q, %q)", receiver, content, remind)
					}
					return successfulSend(coreport.SendReceipt{Receiver: receiver, ID: uint64Pointer(9)}), nil
				},
				quote: func(_ context.Context, receiver, content string, refer coreport.QuoteReference) (coreport.SendResult, error) {
					quoteCalls++
					if test.quote == nil || receiver != "alice" || content != "reply" || refer != wantRefer {
						t.Fatalf("SendQuote args = (%q, %q, %+v)", receiver, content, refer)
					}
					return successfulSend(coreport.SendReceipt{Receiver: receiver, ID: uint64Pointer(9)}), nil
				},
			}
			publisher := &messagePublisher{}
			service := newMessageServiceWithPublisher(t, core, true, publisher)
			input := &messagetype.Message{
				ID: 123, Type: test.typeInfo, Receiver: &contacttype.Contact{Username: "alice"}, Quote: test.quote,
				Data: &messagetype.Message_Text{Text: &messagetype.Text{Content: "reply", Reminds: []string{"bob"}}},
			}
			if _, err := service.Send(t.Context(), input); err != nil {
				t.Fatal(err)
			}
			if textCalls+quoteCalls != 1 || (test.quote != nil && quoteCalls != 1) {
				t.Fatalf("Core calls: text=%d quote=%d", textCalls, quoteCalls)
			}
			if len(publisher.events) != 1 || publisher.events[0].GetTopic() != test.topic {
				t.Fatalf("outbound events = %v, want topic %q", publisher.events, test.topic)
			}
			if input.GetID() != 123 || input.GetType() != test.typeInfo {
				t.Fatalf("Send() changed input: %v", input)
			}
		})
	}
}

// TestSendMapsQuoteReferenceFallbacks 验证引用缺少成员资料时按既定字段回退且不猜当前会话
func TestSendMapsQuoteReferenceFallbacks(t *testing.T) {
	for _, test := range []struct {
		name  string                  // 用例名称
		quote *messagetype.Message    // 调用方提供的引用目标
		want  coreport.QuoteReference // 应交给 Core 的引用元数据
	}{
		{
			name: "成员缺失回退发送者",
			quote: &messagetype.Message{
				ID: 3, Type: &messagetype.Type{Code: 1}, Content: "原消息",
				Sender: &contacttype.Contact{Username: "wxid_sender", Nickname: "发送者"},
			},
			want: coreport.QuoteReference{
				Type: 1, NewID: 3, FromUser: "wxid_sender", ChatUser: "wxid_sender",
				DisplayName: "发送者", Content: "原消息",
			},
		},
		{
			name:  "缺少字段保持零值",
			quote: &messagetype.Message{ID: 4},
			want:  coreport.QuoteReference{NewID: 4},
		},
	} {
		t.Run(test.name, func(t *testing.T) {
			calls := 0
			core := &messageCore{quote: func(_ context.Context, receiver, _ string, refer coreport.QuoteReference) (coreport.SendResult, error) {
				calls++
				if receiver != "alice" || refer != test.want {
					t.Fatalf("SendQuote args = (%q, %+v), want %+v", receiver, refer, test.want)
				}
				return coreport.SendResult{}, status.Error(codes.InvalidArgument, "Core rejected quote")
			}}
			service := newMessageService(t, core, true)
			_, err := service.Send(t.Context(), &messagetype.Message{
				Receiver: &contacttype.Contact{Username: "alice"}, Quote: test.quote,
				Data: &messagetype.Message_Text{Text: &messagetype.Text{Content: "reply"}},
			})
			if status.Code(err) != codes.InvalidArgument || calls != 1 {
				t.Fatalf("Send(quote) error=%v calls=%d", err, calls)
			}
		})
	}
}

// TestSendMapsEmojiReference 验证表情仅使用独立 Quote 的完整引用 ID
func TestSendMapsEmojiReference(t *testing.T) {
	for _, test := range []struct {
		name  string               // 用例名称
		quote *messagetype.Message // 独立引用目标
		want  uint64               // Core 应接收的引用 ID
	}{
		{name: "消息 ID 不构成引用"},
		{name: "最大引用 ID", quote: &messagetype.Message{ID: math.MaxUint64}, want: math.MaxUint64},
	} {
		t.Run(test.name, func(t *testing.T) {
			calls := 0
			core := &messageCore{emoji: func(_ context.Context, receiver, md5 string, source coreport.UploadSource, referID uint64) (coreport.SendResult, error) {
				calls++
				if receiver != "alice" || md5 != "emoji-md5" || source.URL != "" || referID != test.want {
					t.Fatalf("SendEmoji args = (%q, %q, %+v, %d)", receiver, md5, source, referID)
				}
				return successfulSend(coreport.SendReceipt{Receiver: receiver, ID: uint64Pointer(10)}), nil
			}}
			publisher := &messagePublisher{}
			service := newMessageServiceWithPublisher(t, core, true, publisher)
			if _, err := service.Send(t.Context(), &messagetype.Message{
				ID: 123, Receiver: &contacttype.Contact{Username: "alice"}, Quote: test.quote,
				Data: &messagetype.Message_Emoji{Emoji: &messagetype.Emoji{Media: &messagetype.Media{MD5: "emoji-md5"}}},
			}); err != nil {
				t.Fatal(err)
			}
			if calls != 1 || len(publisher.events) != 1 || publisher.events[0].GetTopic() != topic.MessageEmoji {
				t.Fatalf("Send(emoji) calls/events = (%d, %v)", calls, publisher.events)
			}
		})
	}
}

// TestSendRejectsUnsupportedReferences 验证不支持的引用组合不会调用 Core 或发布事件
func TestSendRejectsUnsupportedReferences(t *testing.T) {
	for _, test := range []struct {
		name string               // 用例名称
		msg  *messagetype.Message // 不支持引用的正文载荷
	}{
		{name: "图片", msg: &messagetype.Message{Data: &messagetype.Message_Image{Image: &messagetype.Image{}}}},
		{name: "视频", msg: &messagetype.Message{Data: &messagetype.Message_Video{Video: &messagetype.Video{}}}},
		{name: "文件", msg: &messagetype.Message{Data: &messagetype.Message_File{File: &messagetype.File{}}}},
		{name: "语音", msg: &messagetype.Message{Data: &messagetype.Message_Voice{Voice: &messagetype.Voice{}}}},
		{name: "名片", msg: &messagetype.Message{Data: &messagetype.Message_NameCard{NameCard: &messagetype.NameCard{}}}},
		{name: "位置", msg: &messagetype.Message{Data: &messagetype.Message_Position{Position: &messagetype.Position{}}}},
		{name: "链接", msg: &messagetype.Message{Data: &messagetype.Message_Link{Link: &messagetype.Link{}}}},
		{name: "音乐", msg: &messagetype.Message{Data: &messagetype.Message_Music{Music: &messagetype.Music{}}}},
		{name: "笔记", msg: &messagetype.Message{Data: &messagetype.Message_Note{Note: &messagetype.Note{}}}},
		{name: "记录", msg: &messagetype.Message{Data: &messagetype.Message_Record{Record: &messagetype.Record{}}}},
		{name: "应用卡片", msg: &messagetype.Message{Data: &messagetype.Message_AppCard{AppCard: &messagetype.AppCard{}}}},
		{name: "拍一拍", msg: &messagetype.Message{Data: &messagetype.Message_Pat{Pat: &messagetype.Pat{To: "bob"}}}},
	} {
		t.Run(test.name, func(t *testing.T) {
			publisher := &messagePublisher{}
			service := newMessageServiceWithPublisher(t, &messageCore{}, true, publisher)
			test.msg.Receiver = &contacttype.Contact{Username: "alice"}
			test.msg.Quote = &messagetype.Message{ID: 12}
			if _, err := service.Send(t.Context(), test.msg); status.Code(err) != codes.Unimplemented {
				t.Fatalf("Send(%s + Quote) error = %v, want Unimplemented", test.name, err)
			}
			if len(publisher.events) != 0 {
				t.Fatalf("unsupported reference published events: %v", publisher.events)
			}
		})
	}
}

// TestSendDelegatesInvalidReference 验证无效引用 ID 交由 Core 校验并透传错误
func TestSendDelegatesInvalidReference(t *testing.T) {
	for _, test := range []struct {
		name string               // 用例名称
		msg  *messagetype.Message // 携带无效引用的消息
	}{
		{name: "文本零引用", msg: &messagetype.Message{Data: &messagetype.Message_Text{Text: &messagetype.Text{Content: "reply"}}, Quote: &messagetype.Message{}}},
		{name: "引用类型缺少目标", msg: &messagetype.Message{Type: &messagetype.Type{Code: 4957}, Data: &messagetype.Message_Text{Text: &messagetype.Text{Content: "reply"}}}},
	} {
		t.Run(test.name, func(t *testing.T) {
			test.msg.Receiver = &contacttype.Contact{Username: "alice"}
			calls := 0
			core := &messageCore{
				quote: func(_ context.Context, receiver, _ string, refer coreport.QuoteReference) (coreport.SendResult, error) {
					calls++
					if receiver != "alice" || refer != (coreport.QuoteReference{}) {
						t.Fatalf("SendQuote args = (%q, %+v), want zero reference", receiver, refer)
					}
					return coreport.SendResult{}, status.Error(codes.InvalidArgument, "Core rejected quote ID")
				},
			}
			service := newMessageService(t, core, true)
			if _, err := service.Send(t.Context(), test.msg); status.Code(err) != codes.InvalidArgument {
				t.Fatalf("Send(empty Quote) error = %v, want Core InvalidArgument", err)
			}
			if calls != 1 {
				t.Fatalf("Core calls = %d, want 1", calls)
			}
		})
	}
}

// TestSendRejectsEmptyEmojiReference 验证显式空引用不会被 Core 当成无引用表情发送
func TestSendRejectsEmptyEmojiReference(t *testing.T) {
	calls := 0
	core := &messageCore{emoji: func(context.Context, string, string, coreport.UploadSource, uint64) (coreport.SendResult, error) {
		calls++
		return successfulSend(coreport.SendReceipt{Receiver: "alice", ID: uint64Pointer(1)}), nil
	}}
	publisher := &messagePublisher{}
	service := newMessageServiceWithPublisher(t, core, true, publisher)
	_, err := service.Send(t.Context(), &messagetype.Message{
		Receiver: &contacttype.Contact{Username: "alice"}, Quote: &messagetype.Message{},
		Data: &messagetype.Message_Emoji{Emoji: &messagetype.Emoji{Media: &messagetype.Media{MD5: "md5"}}},
	})
	if status.Code(err) != codes.InvalidArgument || calls != 0 || len(publisher.events) != 0 {
		t.Fatalf("Send(empty emoji Quote) = %v, Core calls=%d events=%d", err, calls, len(publisher.events))
	}
}

// TestSendDelegatesRecipientValidation 验证无效接收者交由 Core 校验
func TestSendDelegatesRecipientValidation(t *testing.T) {
	calls := 0
	core := &messageCore{text: func(_ context.Context, receiver, _, _ string) (coreport.SendResult, error) {
		calls++
		if receiver != "" {
			t.Fatalf("Core receiver = %q, want empty input", receiver)
		}
		return coreport.SendResult{}, status.Error(codes.InvalidArgument, "Core rejected receiver")
	}}
	service := newMessageService(t, core, true)
	_, err := service.Send(t.Context(), &messagetype.Message{
		Type: &messagetype.Type{Code: 1}, Data: &messagetype.Message_Text{Text: &messagetype.Text{}},
	})
	if status.Code(err) != codes.InvalidArgument || calls != 1 {
		t.Fatalf("Core 参数错误未透传: calls=%d err=%v", calls, err)
	}
}

// TestSendInfersMediaTypes 验证省略 Type 的图片和视频保持 CDN 映射及规范事件
func TestSendInfersMediaTypes(t *testing.T) {
	for _, test := range []struct {
		name  string               // 用例名称
		msg   *messagetype.Message // 不带 Type 的媒体消息
		topic string               // 规范事件主题
	}{
		{name: "图片", msg: &messagetype.Message{Data: &messagetype.Message_Image{Image: &messagetype.Image{
			Media: &messagetype.Media{FileID: "image", AesKey: "image-key", Size: 12},
		}}}, topic: topic.MessageImage},
		{name: "视频", msg: &messagetype.Message{Data: &messagetype.Message_Video{Video: &messagetype.Video{
			Media: &messagetype.Media{FileID: "video", AesKey: "video-key", Size: 24}, Duration: 3,
		}}}, topic: topic.MessageVideo},
	} {
		t.Run(test.name, func(t *testing.T) {
			calls := 0
			core := &messageCore{
				image: func(_ context.Context, receiver string, info coreport.ImageInfo) (coreport.SendResult, error) {
					calls++
					if receiver != "alice" || info.FileID != "image" || info.AESKey != "image-key" || info.FileSize != 12 {
						t.Fatalf("ForwardCDNImage args = (%q, %+v)", receiver, info)
					}
					return successfulSend(coreport.SendReceipt{Receiver: receiver, ID: uint64Pointer(9)}), nil
				},
				video: func(_ context.Context, receiver string, info coreport.VideoInfo) (coreport.SendResult, error) {
					calls++
					if receiver != "alice" || info.FileID != "video" || info.AESKey != "video-key" || info.FileSize != 24 || info.Duration != 3 {
						t.Fatalf("ForwardCDNVideo args = (%q, %+v)", receiver, info)
					}
					return successfulSend(coreport.SendReceipt{Receiver: receiver, ID: uint64Pointer(9)}), nil
				},
			}
			publisher := &messagePublisher{}
			service := newMessageServiceWithPublisher(t, core, true, publisher)
			test.msg.Receiver = &contacttype.Contact{Username: "alice"}
			if _, err := service.Send(t.Context(), test.msg); err != nil {
				t.Fatal(err)
			}
			if calls != 1 || len(publisher.events) != 1 || publisher.events[0].GetTopic() != test.topic {
				t.Fatalf("Send() calls/events = (%d, %v)", calls, publisher.events)
			}
		})
	}
}

// TestSendRejectsMalformedPayloads 验证显式类型冲突与空 oneof 包装不会调用 Core
func TestSendRejectsMalformedPayloads(t *testing.T) {
	for _, test := range []struct {
		name string               // 用例名称
		msg  *messagetype.Message // 结构或类型冲突的消息
	}{
		{name: "显式零类型", msg: &messagetype.Message{Type: &messagetype.Type{}, Data: &messagetype.Message_Text{Text: &messagetype.Text{Content: "text"}}}},
		{name: "引用类型与表情冲突", msg: &messagetype.Message{Type: &messagetype.Type{Code: 4957}, Quote: &messagetype.Message{ID: 12}, Data: &messagetype.Message_Emoji{Emoji: &messagetype.Emoji{}}}},
		{name: "HTML 类型与文本引用冲突", msg: &messagetype.Message{Type: &messagetype.Type{Code: 2}, Quote: &messagetype.Message{ID: 12}, Data: &messagetype.Message_Text{Text: &messagetype.Text{Content: "reply"}}}},
		{name: "空文本包装", msg: &messagetype.Message{Data: (*messagetype.Message_Text)(nil)}},
		{name: "空图片包装", msg: &messagetype.Message{Data: (*messagetype.Message_Image)(nil)}},
		{name: "空视频包装", msg: &messagetype.Message{Data: (*messagetype.Message_Video)(nil)}},
		{name: "空表情包装", msg: &messagetype.Message{Data: (*messagetype.Message_Emoji)(nil)}},
		{name: "空语音包装", msg: &messagetype.Message{Data: (*messagetype.Message_Voice)(nil)}},
		{name: "空文件包装", msg: &messagetype.Message{Data: (*messagetype.Message_File)(nil)}},
		{name: "空名片包装", msg: &messagetype.Message{Data: (*messagetype.Message_NameCard)(nil)}},
		{name: "空位置包装", msg: &messagetype.Message{Data: (*messagetype.Message_Position)(nil)}},
		{name: "空链接包装", msg: &messagetype.Message{Data: (*messagetype.Message_Link)(nil)}},
		{name: "空音乐包装", msg: &messagetype.Message{Data: (*messagetype.Message_Music)(nil)}},
		{name: "空笔记包装", msg: &messagetype.Message{Data: (*messagetype.Message_Note)(nil)}},
		{name: "空记录包装", msg: &messagetype.Message{Data: (*messagetype.Message_Record)(nil)}},
		{name: "空卡片包装", msg: &messagetype.Message{Data: (*messagetype.Message_AppCard)(nil)}},
	} {
		t.Run(test.name, func(t *testing.T) {
			test.msg.Receiver = &contacttype.Contact{Username: "alice"}
			service := newMessageService(t, &messageCore{}, true)
			if _, err := service.Send(t.Context(), test.msg); status.Code(err) != codes.InvalidArgument {
				t.Fatalf("Send() error = %v, want InvalidArgument", err)
			}
		})
	}
}

// TestSendAcceptsPresentVoiceFormatZero 验证显式语音格式零值可用于发送
func TestSendAcceptsPresentVoiceFormatZero(t *testing.T) {
	core := &messageCore{
		voiceDownload: func(_ context.Context, params coreport.VoiceDownloadParams) ([]byte, error) {
			if params.NewID != 42 || params.Size != 4 {
				t.Fatalf("DownloadVoice params = %+v", params)
			}
			return []byte("data"), nil
		},
		voice: func(_ context.Context, receiver string, source coreport.UploadSource, duration, format int32) (coreport.SendResult, error) {
			if receiver != "alice" || duration != 1200 || format != 0 || source.Size != 4 {
				t.Fatalf("SendVoice args = (%q, %+v, %d, %d)", receiver, source, duration, format)
			}
			return successfulSend(coreport.SendReceipt{Receiver: receiver, ID: uint64Pointer(7)}), nil
		},
	}
	service := newMessageService(t, core, true)
	format := int32(0)
	_, err := service.Send(t.Context(), &messagetype.Message{
		ID:       42,
		Receiver: &contacttype.Contact{Username: "alice"},
		Data: &messagetype.Message_Voice{Voice: &messagetype.Voice{
			Media: &messagetype.Media{Size: 4}, Duration: 1200, Format: &format,
		}},
	})
	if err != nil {
		t.Fatalf("Send(voice) error = %v", err)
	}
}

// TestSendPatUsesPayloadType 验证拍一拍使用 Pat oneof 且拒绝冲突的消息类型
func TestSendPatUsesPayloadType(t *testing.T) {
	calls := 0
	publisher := &messagePublisher{}
	core := &messageCore{pat: func(_ context.Context, receiver, username string) (coreport.SendResult, error) {
		calls++
		if receiver != "room@chatroom" || username != "alice" {
			t.Fatalf("SendPat args = (%q, %q)", receiver, username)
		}
		return successfulSend(coreport.SendReceipt{Receiver: receiver, ID: uint64Pointer(8)}), nil
	}}
	service := newMessageServiceWithPublisher(t, core, true, publisher)
	pat := &messagetype.Message{Receiver: &contacttype.Contact{Username: "room@chatroom"},
		Data: &messagetype.Message_Pat{Pat: &messagetype.Pat{To: "alice"}}}
	if _, err := service.Send(t.Context(), pat); err != nil {
		t.Fatalf("Send(Pat without Type) error = %v", err)
	}

	pat.Type = &messagetype.Type{Code: 1, Direction: messagetype.DirectionMutual}
	if _, err := service.Send(t.Context(), pat); status.Code(err) != codes.InvalidArgument {
		t.Fatalf("Send(Pat with conflicting Type) error = %v, want InvalidArgument", err)
	}
	pat.Type.Direction = messagetype.DirectionInbound
	if _, err := service.Send(t.Context(), pat); status.Code(err) != codes.InvalidArgument {
		t.Fatalf("Send(Pat with inbound Type) error = %v, want InvalidArgument", err)
	}
	pat.Type = nil
	pat.Data = (*messagetype.Message_Pat)(nil)
	if _, err := service.Send(t.Context(), pat); status.Code(err) != codes.InvalidArgument {
		t.Fatalf("Send(nil Pat payload) error = %v, want InvalidArgument", err)
	}
	if calls != 1 {
		t.Fatalf("SendPat call count = %d, want 1", calls)
	}
	if len(publisher.events) != 1 || publisher.events[0].GetTopic() != topic.MessagePat {
		t.Fatalf("Send(Pat) events = %v, want one %q event", publisher.events, topic.MessagePat)
	}
	eventMessage := publisher.events[0].GetMessage()
	if eventMessage.GetDirection() != messagetype.DirectionOutbound || eventMessage.GetType() != nil ||
		eventMessage.GetPat().GetFrom() != "self" ||
		eventMessage.GetPat().GetConversation() != "room@chatroom" {
		t.Fatalf("Send(Pat) event message = %v", eventMessage)
	}
}

// TestSendPublishesOutboundMessage 验证发送成功后按回执构造出站 SDK 事件
func TestSendPublishesOutboundMessage(t *testing.T) {
	publisher := &messagePublisher{}
	core := &messageCore{text: func(_ context.Context, receiver, content, _ string) (coreport.SendResult, error) {
		if receiver != "alice" || content != "hello" {
			t.Fatalf("SendText args = (%q, %q)", receiver, content)
		}
		return successfulSend(coreport.SendReceipt{
			Receiver: receiver, ID: uint64Pointer(9), CreateTime: int64Pointer(123),
		}), nil
	}}
	service := newMessageServiceWithPublisher(t, core, true, publisher)
	input := &messagetype.Message{
		Sender: &contacttype.Contact{Username: "spoofed"}, Receiver: &contacttype.Contact{Username: "alice", Nickname: "caller value"},
		Data: &messagetype.Message_Text{Text: &messagetype.Text{Content: "hello"}},
		Type: &messagetype.Type{Code: 1},
	}
	receipt, err := service.Send(t.Context(), input)
	if err != nil {
		t.Fatalf("Send() error = %v", err)
	}
	if receipt.GetID() != 9 || len(publisher.events) != 1 {
		t.Fatalf("Send() receipt/events = (%v, %d)", receipt, len(publisher.events))
	}
	event := publisher.events[0]
	if event.GetID() == "" || event.GetTopic() != topic.MessageText || event.GetTimestamp() == nil {
		t.Fatalf("outbound event metadata = %v", event)
	}
	message := event.GetMessage()
	if message.GetID() != 9 || message.GetDirection() != messagetype.DirectionOutbound ||
		message.GetSender().GetUsername() != "self" || message.GetReceiver().GetUsername() != "alice" ||
		message.GetReceiver().GetNickname() != "" || message.GetType().GetTopic() != topic.MessageText ||
		message.GetContent() != "hello" || message.GetRaw() != "hello" || message.GetTimestamp().GetSeconds() != 123 {
		t.Fatalf("outbound event message = %v", message)
	}
	if input.GetID() != 0 || input.GetDirection() != messagetype.DirectionUnspecified || input.GetSender().GetUsername() != "spoofed" {
		t.Fatalf("Send() mutated input message: %v", input)
	}
}

// TestSendKeepsReceiptWhenOutboundEventPublishFails 验证事件入队失败不掩盖已成功发送
func TestSendKeepsReceiptWhenOutboundEventPublishFails(t *testing.T) {
	var output bytes.Buffer
	publisher := &messagePublisher{err: errors.New("queue closed")}
	core := &messageCore{text: func(_ context.Context, receiver, _, _ string) (coreport.SendResult, error) {
		return successfulSend(coreport.SendReceipt{Receiver: receiver, ID: uint64Pointer(10)}), nil
	}}
	service, err := New(Dependencies{
		Core: core, Publisher: publisher, State: messageState(true),
		Logger: slog.New(slog.NewTextHandler(&output, nil)),
	})
	if err != nil {
		t.Fatal(err)
	}
	receipt, err := service.Send(t.Context(), &messagetype.Message{
		Type: &messagetype.Type{Code: 1}, Receiver: &contacttype.Contact{Username: "alice"},
		Data: &messagetype.Message_Text{Text: &messagetype.Text{Content: "hello"}},
	})
	if err != nil || receipt.GetID() != 10 {
		t.Fatalf("Send() = (%v, %v), want successful receipt", receipt, err)
	}
	if !strings.Contains(output.String(), "出站事件发布失败") {
		t.Fatalf("event publish failure not logged: %s", output.String())
	}
}

// TestSendRejectsFileMediaWithoutAESKey 验证文件 CDN 引用缺少密钥时不调用 Core
func TestSendRejectsFileMediaWithoutAESKey(t *testing.T) {
	service := newMessageService(t, &messageCore{}, true)
	name := "report.pdf"
	_, err := service.Send(t.Context(), &messagetype.Message{
		Type: &messagetype.Type{Code: 6}, Receiver: &contacttype.Contact{Username: "alice"},
		Data: &messagetype.Message_File{File: &messagetype.File{
			Name: &name, Media: &messagetype.Media{FileID: "file-id", Size: 12},
		}},
	})
	if status.Code(err) != codes.InvalidArgument {
		t.Fatalf("Send(file without AES key) error = %v, want InvalidArgument", err)
	}
}

// TestSendRequiresConfirmedAccount 验证账号未确认时拒绝发送
func TestSendRequiresConfirmedAccount(t *testing.T) {
	service, err := New(Dependencies{
		Core: &messageCore{}, Publisher: &messagePublisher{}, State: unconfirmedMessageState{},
		Logger: slog.New(slog.NewTextHandler(io.Discard, nil)),
	})
	if err != nil {
		t.Fatal(err)
	}
	_, err = service.Send(t.Context(), &messagetype.Message{
		Type: &messagetype.Type{Code: 1}, Receiver: &contacttype.Contact{Username: "alice"},
		Data: &messagetype.Message_Text{Text: &messagetype.Text{Content: "hello"}},
	})
	if status.Code(err) != codes.FailedPrecondition {
		t.Fatalf("Send() error = %v, want FailedPrecondition", err)
	}
}

// unconfirmedMessageState 模拟已就绪但账号尚未确认的异常状态
type unconfirmedMessageState struct{}

// Account 返回测试账号资料
func (unconfirmedMessageState) Account() (*contacttype.Contact, error) { return nil, nil }

// Ready 返回测试指定的就绪状态
func (unconfirmedMessageState) Ready() bool { return true }
