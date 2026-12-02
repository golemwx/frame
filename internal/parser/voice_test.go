package parser

import (
	"context"
	"errors"
	"strings"
	"testing"

	"github.com/golemwx/frame/internal/cache"
	"github.com/golemwx/frame/internal/coreport"
	contacttype "github.com/golemwx/sdk/types/contact"
)

// TestHandleMessageTranscribesVoice 验证 Core 收到精确语音参数且识别文本进入事件
func TestHandleMessageTranscribesVoice(t *testing.T) {
	transcriber := &parserTestTranscriber{text: "识别结果"}
	publisher := &parserTestPublisher{}
	account := &contacttype.Contact{Username: "self"}
	parser, err := New(
		cache.NewContactCache(), cache.NewMemberCache(), publisher,
		&parserTestAccountSource{account: account}, transcriber,
	)
	if err != nil {
		t.Fatal(err)
	}

	const newID = uint64(9_007_199_254_740_993)
	createdAt := int64(1)
	input := &coreport.IncomingMessage{
		ID: 42, NewID: newID, Sender: "alice", Receiver: "self", Type: 34, CreateTime: createdAt,
		Content: `<msg><voicemsg voiceurl="voice-id" length="12345" voicelength="2500" voiceformat="4"/></msg>`,
		Raw:     &coreport.IncomingMessageData{CreateTime: &createdAt},
	}
	if err := parser.Handle(t.Context(), coreport.Event{Kind: coreport.EventNewMessage, Message: input}); err != nil {
		t.Fatal(err)
	}

	if transcriber.params != (coreport.VoiceTranscribeParams{ID: 42, NewID: newID, Size: 12345, Format: 4}) ||
		transcriber.ctx != t.Context() {
		t.Fatalf("Core 转写参数或 context 错误: params=%+v", transcriber.params)
	}
	if len(publisher.events) != 1 {
		t.Fatalf("成功转写的语音应只发布一条事件: %v", publisher.events)
	}
	message := publisher.events[0].GetMessage()
	if message.GetRaw() != input.Content || message.GetVoice().GetContent() != "识别结果" ||
		!strings.Contains(message.GetContent(), "识别结果") || !strings.Contains(message.GetContent(), "2.5s") {
		t.Fatalf("转写文本、可读摘要或原文错误: %v", message)
	}
}

// TestHandleMessageKeepsVoiceWithoutTranscript 验证服务器空结果仍发布媒体摘要且不改造 Raw
func TestHandleMessageKeepsVoiceWithoutTranscript(t *testing.T) {
	transcriber := &parserTestTranscriber{}
	publisher := &parserTestPublisher{}
	parser, err := New(
		cache.NewContactCache(), cache.NewMemberCache(), publisher,
		&parserTestAccountSource{account: &contacttype.Contact{Username: "self"}}, transcriber,
	)
	if err != nil {
		t.Fatal(err)
	}
	createdAt := int64(1)
	input := &coreport.IncomingMessage{
		ID: 42, Sender: "alice", Receiver: "self", Type: 34, CreateTime: createdAt,
		Content: `<voicemsg length="1200" voicelength="1500" voiceformat="0"/>`,
		Raw:     &coreport.IncomingMessageData{CreateTime: &createdAt},
	}
	if err := parser.Handle(t.Context(), coreport.Event{Kind: coreport.EventNewMessage, Message: input}); err != nil {
		t.Fatal(err)
	}
	message := publisher.events[0].GetMessage()
	if message.GetRaw() != input.Content || message.GetVoice().GetContent() != "" ||
		message.GetContent() != "[1.5s] 1.2 kB" {
		t.Fatalf("空转写结果应保留媒体摘要和 XML 原文: %v", message)
	}
}

// TestHandleMessageRejectsVoiceTranscriptionFailure 验证 Core 失败时不发布半解析消息
func TestHandleMessageRejectsVoiceTranscriptionFailure(t *testing.T) {
	transcribeErr := errors.New("转写失败")
	transcriber := &parserTestTranscriber{err: transcribeErr}
	publisher := &parserTestPublisher{}
	parser, err := New(
		cache.NewContactCache(), cache.NewMemberCache(), publisher,
		&parserTestAccountSource{account: &contacttype.Contact{Username: "self"}}, transcriber,
	)
	if err != nil {
		t.Fatal(err)
	}
	createdAt := int64(1)
	err = parser.Handle(t.Context(), coreport.Event{
		Kind: coreport.EventNewMessage,
		Message: &coreport.IncomingMessage{
			ID: 42, Sender: "alice", Receiver: "self", Type: 34, CreateTime: createdAt,
			Content: `<voicemsg length="12" voicelength="1000" voiceformat="1"/>`,
			Raw:     &coreport.IncomingMessageData{CreateTime: &createdAt},
		},
	})
	if !errors.Is(err, transcribeErr) || len(publisher.events) != 0 {
		t.Fatalf("Core 转写失败应返回错误且不发布事件: err=%v events=%v", err, publisher.events)
	}
}

// TestHandleMessageCancelsVoiceTranscription 验证输入 context 可取消 Core 语音转写
func TestHandleMessageCancelsVoiceTranscription(t *testing.T) {
	started := make(chan struct{})
	transcriber := &blockingParserTestTranscriber{started: started}
	publisher := &parserTestPublisher{}
	parser, err := New(
		cache.NewContactCache(), cache.NewMemberCache(), publisher,
		&parserTestAccountSource{account: &contacttype.Contact{Username: "self"}}, transcriber,
	)
	if err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithCancel(t.Context())
	result := make(chan error, 1)
	createdAt := int64(1)
	go func() {
		result <- parser.Handle(ctx, coreport.Event{
			Kind: coreport.EventNewMessage,
			Message: &coreport.IncomingMessage{
				ID: 42, Sender: "alice", Receiver: "self", Type: 34, CreateTime: createdAt,
				Content: `<voicemsg length="12" voicelength="1000" voiceformat="1"/>`,
				Raw:     &coreport.IncomingMessageData{CreateTime: &createdAt},
			},
		})
	}()
	<-started
	cancel()
	if err := <-result; !errors.Is(err, context.Canceled) {
		t.Fatalf("转写取消未向调用方返回: %v", err)
	}
	if len(publisher.events) != 0 {
		t.Fatalf("已取消转写不应发布消息: %v", publisher.events)
	}
}

// blockingParserTestTranscriber 在收到调用后等待同一 context 取消
type blockingParserTestTranscriber struct {
	started chan struct{} // 转写已开始通知
}

// TranscribeVoice 等待调用方取消 context
func (transcriber *blockingParserTestTranscriber) TranscribeVoice(ctx context.Context, _ coreport.VoiceTranscribeParams) (string, error) {
	close(transcriber.started)
	<-ctx.Done()
	return "", ctx.Err()
}
