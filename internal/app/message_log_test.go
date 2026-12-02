package app

import (
	"bytes"
	"context"
	"errors"
	"log/slog"
	"strings"
	"testing"

	"github.com/golemwx/frame/internal/cache"
	"github.com/golemwx/sdk/topic"
	chatroomtype "github.com/golemwx/sdk/types/chatroom"
	contacttype "github.com/golemwx/sdk/types/contact"
	eventtype "github.com/golemwx/sdk/types/event"
	messagetype "github.com/golemwx/sdk/types/message"
)

// TestMessageLogPublisherLogsInboundAndOutboundMessages 验证摘要日志覆盖私聊和群聊的收发消息
func TestMessageLogPublisherLogsInboundAndOutboundMessages(t *testing.T) {
	tests := []struct {
		name     string
		message  *messagetype.Message
		contacts []*contacttype.Contact
		want     []string
	}{
		{
			name: "私聊",
			message: &messagetype.Message{
				Direction: messagetype.DirectionInbound,
				Sender:    &contacttype.Contact{Username: "wxid_sender", Nickname: "发言者"},
				Receiver:  &contacttype.Contact{Username: "self", Nickname: "本人"},
				Type:      &messagetype.Type{Desc: "文本"},
				Content:   "你好",
			},
			want: []string{`msg="私聊：发言者 -> 本人: [文本] 你好"`},
		},
		{
			name: "入站群聊",
			message: &messagetype.Message{
				Direction: messagetype.DirectionInbound,
				Sender:    &contacttype.Contact{Username: "room@chatroom", Nickname: "测试群"},
				Receiver:  &contacttype.Contact{Username: "self", Nickname: "本人"},
				Member:    &chatroomtype.Member{Username: "wxid_member", Nickname: "成员昵称", DisplayName: "群内名称"},
				Type:      &messagetype.Type{Desc: "文本"},
				Content:   "群消息",
			},
			want: []string{`msg="群聊：成员昵称 -> 测试群: [文本] 群消息"`},
		},
		{
			name: "出站私聊",
			message: &messagetype.Message{
				Direction: messagetype.DirectionOutbound,
				Sender:    &contacttype.Contact{Username: "self", Nickname: "x"},
				Receiver:  &contacttype.Contact{Username: "wxid_receiver"},
				Type:      &messagetype.Type{Desc: "文本"},
				Content:   "发送的消息",
			},
			contacts: []*contacttype.Contact{{Username: "wxid_receiver", Nickname: "联系人昵称"}},
			want:     []string{`msg="私聊：x -> 联系人昵称: [文本] 发送的消息"`},
		},
		{
			name: "出站群聊",
			message: &messagetype.Message{
				Direction: messagetype.DirectionOutbound,
				Sender:    &contacttype.Contact{Username: "self", Nickname: "本人"},
				Receiver:  &contacttype.Contact{Username: "room@chatroom"},
				Type:      &messagetype.Type{Desc: "文本"},
				Content:   "发送的群消息",
			},
			contacts: []*contacttype.Contact{{Username: "room@chatroom", Nickname: "测试群"}},
			want:     []string{`msg="群聊：本人 -> 测试群: [文本] 发送的群消息"`},
		},
		{
			name: "消息昵称优先于缓存",
			message: &messagetype.Message{
				Direction: messagetype.DirectionOutbound,
				Sender:    &contacttype.Contact{Username: "self", Nickname: "本人"},
				Receiver:  &contacttype.Contact{Username: "wxid_receiver", Nickname: "消息昵称"},
				Type:      &messagetype.Type{Desc: "文本"},
				Content:   "发送的消息",
			},
			contacts: []*contacttype.Contact{{Username: "wxid_receiver", Nickname: "缓存昵称"}},
			want:     []string{`msg="私聊：本人 -> 消息昵称: [文本] 发送的消息"`},
		},
		{
			name: "缓存未命中回退 username",
			message: &messagetype.Message{
				Direction: messagetype.DirectionOutbound,
				Sender:    &contacttype.Contact{Username: "self", Nickname: "本人"},
				Receiver:  &contacttype.Contact{Username: "wxid_missing"},
				Type:      &messagetype.Type{Desc: "文本"},
				Content:   "发送的消息",
			},
			want: []string{`msg="私聊：本人 -> wxid_missing: [文本] 发送的消息"`},
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			var output bytes.Buffer
			contacts := cache.NewContactCache()
			for _, contact := range test.contacts {
				if _, err := contacts.Apply(contact); err != nil {
					t.Fatal(err)
				}
			}
			publisher := messageLogPublisher{
				publisher: new(eventRecorder),
				logger:    slog.New(slog.NewTextHandler(&output, nil)),
				contacts:  contacts,
			}
			event := &eventtype.Event{ID: "event-1", Topic: topic.MessageText,
				Data: &eventtype.Event_Message{Message: test.message}}
			if err := publisher.Publish(context.Background(), event); err != nil {
				t.Fatal(err)
			}
			for _, want := range test.want {
				if !strings.Contains(output.String(), want) {
					t.Errorf("日志缺少 %q: %s", want, output.String())
				}
			}
		})
	}
}

// TestMessageLogPublisherSkipsUnspecifiedDirection 验证方向未知的消息不产生收发日志
func TestMessageLogPublisherSkipsUnspecifiedDirection(t *testing.T) {
	var output bytes.Buffer
	publisher := messageLogPublisher{
		publisher: new(eventRecorder),
		logger:    slog.New(slog.NewTextHandler(&output, nil)),
	}
	event := &eventtype.Event{Data: &eventtype.Event_Message{Message: &messagetype.Message{
		Content: "方向未知的消息",
	}}}

	if err := publisher.Publish(context.Background(), event); err != nil {
		t.Fatal(err)
	}
	if output.Len() != 0 {
		t.Fatalf("方向未知的消息不应输出摘要日志: %s", output.String())
	}
}

// TestMessageLogPublisherReturnsPublishError 验证队列拒绝事件时不输出成功日志
func TestMessageLogPublisherReturnsPublishError(t *testing.T) {
	wantErr := errors.New("queue closed")
	var output bytes.Buffer
	publisher := messageLogPublisher{
		publisher: failingPublisher{err: wantErr},
		logger:    slog.New(slog.NewTextHandler(&output, nil)),
	}
	event := &eventtype.Event{Data: &eventtype.Event_Message{Message: &messagetype.Message{
		Direction: messagetype.DirectionInbound,
		Content:   "未接纳消息",
	}}}

	if err := publisher.Publish(context.Background(), event); !errors.Is(err, wantErr) {
		t.Fatalf("Publish() error = %v, want %v", err, wantErr)
	}
	if output.Len() != 0 {
		t.Fatalf("事件未接纳时不应输出成功日志: %s", output.String())
	}
}

type failingPublisher struct {
	err error
}

func (publisher failingPublisher) Publish(context.Context, *eventtype.Event) error {
	return publisher.err
}
