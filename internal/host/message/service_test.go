package message

import (
	"context"
	"io"
	"log/slog"
	"testing"

	"github.com/golemwx/frame/internal/coreport"
	sdkmessage "github.com/golemwx/sdk/business/message"
	chatroomtype "github.com/golemwx/sdk/types/chatroom"
	contacttype "github.com/golemwx/sdk/types/contact"
	eventtype "github.com/golemwx/sdk/types/event"
	messagetype "github.com/golemwx/sdk/types/message"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
	"google.golang.org/protobuf/types/known/timestamppb"
)

// TestNew 验证构造参数与 SDK 能力实现
func TestNew(t *testing.T) {
	if _, err := New(Dependencies{
		Core: &messageCore{}, Publisher: &messagePublisher{}, State: messageState(true),
		Logger: slog.New(slog.NewTextHandler(io.Discard, nil)),
	}); err != nil {
		t.Fatalf("New() error = %v", err)
	}
	if _, err := New(Dependencies{}); status.Code(err) != codes.InvalidArgument {
		t.Fatalf("New(empty) error = %v, want InvalidArgument", err)
	}
	if _, err := New(Dependencies{
		Core: &messageCore{}, State: messageState(true), Logger: slog.New(slog.NewTextHandler(io.Discard, nil)),
	}); status.Code(err) != codes.InvalidArgument {
		t.Fatalf("New(without publisher) error = %v, want InvalidArgument", err)
	}
}

type messagePublisher struct {
	events []*eventtype.Event // 已接纳的 SDK 事件
	err    error              // 测试发布错误
}

// Publish 记录测试事件或返回指定的发布错误
func (publisher *messagePublisher) Publish(_ context.Context, event *eventtype.Event) error {
	if publisher.err != nil {
		return publisher.err
	}
	publisher.events = append(publisher.events, event)
	return nil
}

// TestSendMapsTextAndReceipt 验证文本提及与准确消息回执映射
func TestSendMapsTextAndReceipt(t *testing.T) {
	core := &messageCore{text: func(_ context.Context, receiver, content, remind string) (coreport.SendResult, error) {
		if receiver != "room@chatroom" || content != "hello" || remind != "alice,bob" {
			t.Fatalf("SendText args = (%q, %q, %q)", receiver, content, remind)
		}
		return successfulSend(coreport.SendReceipt{
			Receiver: receiver, NewID: uint64Pointer(1<<60 + 7),
			ClientID:   coreport.ClientID{Number: uint64Pointer(1<<53 + 3)},
			CreateTime: int64Pointer(100),
		}), nil
	}}
	service := newMessageService(t, core, true)
	result, err := service.Send(t.Context(), &messagetype.Message{
		Type:      &messagetype.Type{Code: 1, Direction: messagetype.DirectionMutual},
		Direction: messagetype.DirectionOutbound,
		Receiver:  &contacttype.Contact{Username: "room@chatroom"},
		Data:      &messagetype.Message_Text{Text: &messagetype.Text{Content: "hello", Reminds: []string{"alice", "bob"}}},
	})
	if err != nil {
		t.Fatalf("Send() error = %v", err)
	}
	if result.GetID() != 1<<60+7 || result.GetClientID() != "9007199254740995" || result.GetTimestamp().GetSeconds() != 100 {
		t.Fatalf("Send() receipt = %+v", result)
	}
}

// TestSendMapsQuoteTextAndReceipt 验证引用正文从文本载荷映射且转换完整引用元数据
func TestSendMapsQuoteTextAndReceipt(t *testing.T) {
	core := &messageCore{quote: func(_ context.Context, receiver, content string, refer coreport.QuoteReference) (coreport.SendResult, error) {
		want := coreport.QuoteReference{
			Type: 1, NewID: 82, FromUser: "wxid_from", ChatUser: "wxid_member",
			DisplayName: "群昵称", Content: "原消息", CreateTime: 1700000000,
		}
		if receiver != "room@chatroom" || content != "引用回复正文" || refer != want {
			t.Fatalf("SendQuote args = (%q, %q, %+v)", receiver, content, refer)
		}
		return successfulSend(coreport.SendReceipt{Receiver: receiver, ID: uint64Pointer(9)}), nil
	}}
	service := newMessageService(t, core, true)
	receipt, err := service.Send(t.Context(), &messagetype.Message{
		Type:      &messagetype.Type{Code: 4957, Direction: messagetype.DirectionMutual},
		Direction: messagetype.DirectionOutbound,
		Receiver:  &contacttype.Contact{Username: "room@chatroom"},
		Quote: &messagetype.Message{
			ID: 82, Type: &messagetype.Type{Code: 1}, Content: "原消息",
			Sender:    &contacttype.Contact{Username: "wxid_from", Nickname: "发送者昵称"},
			Member:    &chatroomtype.Member{Username: "wxid_member", DisplayName: "群昵称"},
			Timestamp: &timestamppb.Timestamp{Seconds: 1700000000},
		},
		Data: &messagetype.Message_Text{Text: &messagetype.Text{Content: "引用回复正文"}},
	})
	if err != nil {
		t.Fatalf("Send(quote) error = %v", err)
	}
	if receipt.GetID() != 9 {
		t.Fatalf("Send(quote) receipt = %v, want ID 9", receipt)
	}
}

// TestSendRejectsInvalidAndUnsupportedMessages 验证无效载荷与入站类型拒绝
func TestSendRejectsInvalidAndUnsupportedMessages(t *testing.T) {
	service := newMessageService(t, &messageCore{}, true)
	tests := []struct {
		name string               // 用例名称
		msg  *messagetype.Message // 待发送消息
		code codes.Code           // 预期错误状态
	}{
		{name: "nil", code: codes.InvalidArgument},
		{name: "inbound", msg: &messagetype.Message{Type: &messagetype.Type{Code: 4933, Direction: messagetype.DirectionInbound}, Receiver: &contacttype.Contact{Username: "r"}}, code: codes.Unimplemented},
		{name: "mismatched payload", msg: &messagetype.Message{Type: &messagetype.Type{Code: 1, Direction: messagetype.DirectionMutual}, Receiver: &contacttype.Contact{Username: "r"}, Data: &messagetype.Message_Image{Image: &messagetype.Image{}}}, code: codes.InvalidArgument},
		{name: "quote missing text", msg: &messagetype.Message{Type: &messagetype.Type{Code: 4957}, Receiver: &contacttype.Contact{Username: "r"}, Quote: &messagetype.Message{ID: 1}}, code: codes.InvalidArgument},
		{name: "quote nil text wrapper", msg: &messagetype.Message{Type: &messagetype.Type{Code: 4957}, Receiver: &contacttype.Contact{Username: "r"}, Quote: &messagetype.Message{ID: 1}, Data: (*messagetype.Message_Text)(nil)}, code: codes.InvalidArgument},
		{name: "unknown payload", msg: &messagetype.Message{Type: &messagetype.Type{Code: 1, Direction: messagetype.DirectionMutual}, Receiver: &contacttype.Contact{Username: "r"}}, code: codes.InvalidArgument},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			_, err := service.Send(t.Context(), test.msg)
			if status.Code(err) != test.code {
				t.Fatalf("Send() error = %v, want %s", err, test.code)
			}
		})
	}
}

// TestSendUsesCDNReference 验证发送直接复用已有 CDN 引用
func TestSendUsesCDNReference(t *testing.T) {
	core := &messageCore{image: func(_ context.Context, receiver string, info coreport.ImageInfo) (coreport.SendResult, error) {
		if receiver != "alice" || info.FileID != "cdn-file" || info.AESKey != "aes" || info.FileSize != 5 {
			t.Fatalf("ForwardCDNImage args = (%q, %+v)", receiver, info)
		}
		if info.ThumbID != "cdn-file" || info.ThumbAESKey != "aes" || info.ThumbSize != 24 || info.ThumbWidth != 8 || info.ThumbHeight != 6 {
			t.Fatalf("ForwardCDNImage thumbnail args = %+v", info)
		}
		return successfulSend(coreport.SendReceipt{Receiver: receiver, ID: uint64Pointer(4)}), nil
	}}
	service := newMessageService(t, core, true)
	thumb := &messagetype.Media{FileID: "cdn-file", AesKey: "aes", Size: 24, Width: 8, Height: 6}
	_, err := service.Send(t.Context(), &messagetype.Message{
		Type:     &messagetype.Type{Code: 3, Direction: messagetype.DirectionMutual},
		Receiver: &contacttype.Contact{Username: "alice"},
		Data:     &messagetype.Message_Image{Image: &messagetype.Image{Media: &messagetype.Media{FileID: "cdn-file", AesKey: "aes", Size: 5}, Thumb: thumb}},
	})
	if err != nil {
		t.Fatalf("Send(image) error = %v", err)
	}
}

// TestSendRejectsCoreItemFailure 验证单项业务失败不返回成功回执
func TestSendRejectsCoreItemFailure(t *testing.T) {
	publisher := &messagePublisher{}
	core := &messageCore{text: func(context.Context, string, string, string) (coreport.SendResult, error) {
		result := successfulSend(coreport.SendReceipt{Receiver: "alice", ID: uint64Pointer(1)})
		result.Receipts[0].Code = -44
		return result, nil
	}}
	service := newMessageServiceWithPublisher(t, core, true, publisher)
	_, err := service.Send(t.Context(), &messagetype.Message{
		Type:     &messagetype.Type{Code: 1, Direction: messagetype.DirectionMutual},
		Receiver: &contacttype.Contact{Username: "alice"}, Data: &messagetype.Message_Text{Text: &messagetype.Text{Content: "hello"}},
	})
	if status.Code(err) != codes.Unknown {
		t.Fatalf("Send() error = %v, want Unknown", err)
	}
	if len(publisher.events) != 0 {
		t.Fatalf("failed Send() published events: %v", publisher.events)
	}
}

// TestRevokeUsesOnlyExplicitIdentifiers 验证撤回只使用明确标识且不查历史
func TestRevokeUsesOnlyExplicitIdentifiers(t *testing.T) {
	core := &messageCore{revoke: func(_ context.Context, receiver string, id, clientID, createTime uint64) (coreport.RevokeResult, error) {
		if receiver != "alice" || id != 9007199254740995 || clientID != 0 || createTime != 0 {
			t.Fatalf("Revoke args = (%q, %d, %d, %d)", receiver, id, clientID, createTime)
		}
		return coreport.RevokeResult{Raw: &coreport.RevokeMessageData{BaseResponse: &coreport.BaseResponseData{Code: int32Pointer(0)}}, Result: coreport.OperationResult{BaseResponse: &coreport.BaseResponseData{Code: int32Pointer(0)}}}, nil
	}}
	service := newMessageService(t, core, true)
	if err := service.Revoke(t.Context(), "alice", 9007199254740995); err != nil {
		t.Fatalf("Revoke() error = %v", err)
	}
	if err := service.Revoke(t.Context(), "alice", 0); status.Code(err) != codes.InvalidArgument {
		t.Fatalf("Revoke(zero) error = %v, want InvalidArgument", err)
	}
}

// newMessageService 创建带人工依赖的消息测试服务
func newMessageService(t *testing.T, core *messageCore, ready bool) *Service {
	t.Helper()
	return newMessageServiceWithPublisher(t, core, ready, &messagePublisher{})
}

// newMessageServiceWithPublisher 创建注入指定事件发布器的消息测试服务
func newMessageServiceWithPublisher(t *testing.T, core *messageCore, ready bool, publisher *messagePublisher) *Service {
	t.Helper()
	service, err := New(Dependencies{
		Core: core, Publisher: publisher, State: messageState(ready),
		Logger: slog.New(slog.NewTextHandler(io.Discard, nil)),
	})
	if err != nil {
		t.Fatal(err)
	}
	return service
}

// messageState 提供测试就绪状态
type messageState bool

// Account 返回测试账号资料
func (messageState) Account() (*contacttype.Contact, error) {
	return &contacttype.Contact{Username: "self"}, nil
}

// Ready 返回测试指定的就绪状态
func (state messageState) Ready() bool { return bool(state) }

// messageCore 提供人工消息响应
type messageCore struct {
	coreport.Message // 未在本用例调用的 Core 能力
	// 文本发送回调
	text func(context.Context, string, string, string) (coreport.SendResult, error)
	// 引用消息发送回调
	quote func(context.Context, string, string, coreport.QuoteReference) (coreport.SendResult, error)
	// 图片发送回调
	image func(context.Context, string, coreport.ImageInfo) (coreport.SendResult, error)
	// 视频发送回调
	video func(context.Context, string, coreport.VideoInfo) (coreport.SendResult, error)
	// 表情发送回调
	emoji func(context.Context, string, string, coreport.UploadSource, uint64) (coreport.SendResult, error)
	// 语音下载回调
	voiceDownload func(context.Context, coreport.VoiceDownloadParams) ([]byte, error)
	// 语音发送回调
	voice func(context.Context, string, coreport.UploadSource, int32, int32) (coreport.SendResult, error)
	// 拍一拍回调
	pat func(context.Context, string, string) (coreport.SendResult, error)
	// 撤回回调
	revoke func(context.Context, string, uint64, uint64, uint64) (coreport.RevokeResult, error)
}

// SendText 执行测试文本发送回调
func (core *messageCore) SendText(ctx context.Context, receiver, content, remind string) (coreport.SendResult, error) {
	return core.text(ctx, receiver, content, remind)
}

// SendQuote 执行测试引用消息发送回调
func (core *messageCore) SendQuote(ctx context.Context, receiver, content string, refer coreport.QuoteReference) (coreport.SendResult, error) {
	return core.quote(ctx, receiver, content, refer)
}

// ForwardCDNImage 执行测试图片资源发送回调
func (core *messageCore) ForwardCDNImage(ctx context.Context, receiver string, info coreport.ImageInfo) (coreport.SendResult, error) {
	return core.image(ctx, receiver, info)
}

// ForwardCDNVideo 执行测试视频资源发送回调
func (core *messageCore) ForwardCDNVideo(ctx context.Context, receiver string, info coreport.VideoInfo) (coreport.SendResult, error) {
	return core.video(ctx, receiver, info)
}

// SendEmoji 执行测试表情发送回调
func (core *messageCore) SendEmoji(ctx context.Context, receiver, md5 string, source coreport.UploadSource, referID uint64) (coreport.SendResult, error) {
	return core.emoji(ctx, receiver, md5, source, referID)
}

// DownloadVoice 执行测试语音下载回调
func (core *messageCore) DownloadVoice(ctx context.Context, params coreport.VoiceDownloadParams) ([]byte, error) {
	return core.voiceDownload(ctx, params)
}

// SendVoice 执行测试语音发送回调
func (core *messageCore) SendVoice(ctx context.Context, receiver string, source coreport.UploadSource, duration, format int32) (coreport.SendResult, error) {
	return core.voice(ctx, receiver, source, duration, format)
}

// SendPat 执行测试拍一拍回调
func (core *messageCore) SendPat(ctx context.Context, receiver, username string) (coreport.SendResult, error) {
	return core.pat(ctx, receiver, username)
}

// Revoke 执行测试撤回回调
func (core *messageCore) Revoke(ctx context.Context, receiver string, id, clientID, createTime uint64) (coreport.RevokeResult, error) {
	return core.revoke(ctx, receiver, id, clientID, createTime)
}

// successfulSend 构造明确成功的单条消息回执
func successfulSend(receipt coreport.SendReceipt) coreport.SendResult {
	return coreport.SendResult{
		Result:   coreport.OperationResult{BaseResponse: &coreport.BaseResponseData{Code: int32Pointer(0)}},
		Receipts: []coreport.SendReceipt{receipt},
	}
}

// uint64Pointer 创建无符号长整型指针
func uint64Pointer(value uint64) *uint64 { return &value }

// int32Pointer 创建有符号数值指针
func int32Pointer(value int32) *int32 { return &value }

// int64Pointer 创建长整型指针
func int64Pointer(value int64) *int64 { return &value }

var _ sdkmessage.Ability = (*Service)(nil)
