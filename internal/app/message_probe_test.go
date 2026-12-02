package app

import (
	"bytes"
	"context"
	"io"
	"log/slog"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/golemwx/frame/internal/cache"
	"github.com/golemwx/frame/internal/config"
	"github.com/golemwx/frame/internal/coreport"
	chatroomtype "github.com/golemwx/sdk/types/chatroom"
	contacttype "github.com/golemwx/sdk/types/contact"
	eventtype "github.com/golemwx/sdk/types/event"
	messagetype "github.com/golemwx/sdk/types/message"
)

// TestLogPublisherFormatsPrivateMessage 验证私聊日志按发送者、接收者、类型和正文输出
func TestLogPublisherFormatsPrivateMessage(t *testing.T) {
	var output bytes.Buffer
	publisher := logPublisher{logger: slog.New(slog.NewTextHandler(&output, nil))}
	event := &eventtype.Event{
		Data: &eventtype.Event_Message{Message: &messagetype.Message{
			Sender:   &contacttype.Contact{Username: "wxid_a", Nickname: "甲"},
			Receiver: &contacttype.Contact{Username: "wxid_b", Nickname: "乙"},
			Type:     &messagetype.Type{Desc: "文本"},
			Content:  "你好",
		}},
	}

	if err := publisher.Publish(context.Background(), event); err != nil {
		t.Fatal(err)
	}
	if got, want := output.String(), `msg="私聊：甲 -> 乙: [文本] 你好"`; !strings.Contains(got, want) {
		t.Fatalf("私聊消息格式错误: got %q, want substring %q", got, want)
	}
}

// TestLogPublisherFormatsGroupMessage 验证群聊日志使用成员昵称和群昵称
func TestLogPublisherFormatsGroupMessage(t *testing.T) {
	var output bytes.Buffer
	publisher := logPublisher{logger: slog.New(slog.NewTextHandler(&output, nil))}
	event := &eventtype.Event{
		Data: &eventtype.Event_Message{Message: &messagetype.Message{
			Sender:  &contacttype.Contact{Username: "room@chatroom", Nickname: "测试群"},
			Member:  &chatroomtype.Member{Username: "wxid_member", Nickname: "成员昵称", DisplayName: "群内名称"},
			Type:    &messagetype.Type{Desc: "文本"},
			Content: "群消息",
		}},
	}

	if err := publisher.Publish(context.Background(), event); err != nil {
		t.Fatal(err)
	}
	if got, want := output.String(), `msg="群聊：成员昵称 -> 测试群: [文本] 群消息"`; !strings.Contains(got, want) {
		t.Fatalf("群聊消息格式错误: got %q, want substring %q", got, want)
	}
}

// TestLogPublisherClassifiesGroupWithoutChatroomDetails 验证群 username 缺少群扩展时仍记录为群聊
func TestLogPublisherClassifiesGroupWithoutChatroomDetails(t *testing.T) {
	var output bytes.Buffer
	publisher := logPublisher{logger: slog.New(slog.NewTextHandler(&output, nil))}
	event := &eventtype.Event{Data: &eventtype.Event_Message{Message: &messagetype.Message{
		Sender:  &contacttype.Contact{Username: "room@chatroom", Nickname: "群昵称"},
		Member:  &chatroomtype.Member{Username: "wxid_member", Nickname: "成员昵称"},
		Type:    &messagetype.Type{Desc: "文本"},
		Content: "群消息",
	}}}

	if err := publisher.Publish(context.Background(), event); err != nil {
		t.Fatal(err)
	}
	if got, want := output.String(), `msg="群聊：成员昵称 -> 群昵称: [文本] 群消息"`; !strings.Contains(got, want) {
		t.Fatalf("群消息日志分类错误: got %q, want substring %q", got, want)
	}
}

// TestRunMessageProbePersistsCachesOnStop 验证联调入口启动时加载并在停止时保存缓存文件
func TestRunMessageProbePersistsCachesOnStop(t *testing.T) {
	directory := t.TempDir()
	paths := config.Paths{
		Contacts: filepath.Join(directory, "data", "contacts.json"),
		Members:  filepath.Join(directory, "data", "members.json"),
	}
	started := make(chan struct{})
	syncSource := &probeSyncSource{started: started}
	ctx, cancel := context.WithCancel(t.Context())
	defer cancel()
	result := make(chan error, 1)
	go func() {
		result <- RunMessageProbe(ctx, MessageProbeDependencies{
			Login: probeLoginStub{state: coreport.LoginState{
				Status:  coreport.LoginOnline,
				Account: &coreport.ContactData{Username: "self", Nickname: new("本人")},
			}},
			Contact: probeContactStub{},
			Message: &probeMessageStub{},
			Sync:    syncSource,
			Logger:  slog.New(slog.NewTextHandler(io.Discard, nil)),
			Paths:   paths,
		})
	}()

	select {
	case <-started:
		cancel()
	case <-time.After(2 * time.Second):
		cancel()
		t.Fatal("同步源未启动")
	}
	if err := <-result; err != nil {
		t.Fatal(err)
	}

	contacts := cache.NewContactCache()
	if err := contacts.SetAccount("self"); err != nil {
		t.Fatal(err)
	}
	if err := contacts.Load(t.Context(), paths.Contacts); err != nil {
		t.Fatalf("联系人缓存未落盘: %v", err)
	}
	account, err := contacts.Get("self")
	if err != nil || account.GetNickname() != "本人" || account.GetType() != contacttype.TypeSelf {
		t.Fatalf("联系人缓存内容错误: contact=%v err=%v", account, err)
	}

	members := cache.NewMemberCache()
	if err := members.SetAccount("self"); err != nil {
		t.Fatal(err)
	}
	if err := members.Load(t.Context(), paths.Members); err != nil {
		t.Fatalf("群成员缓存未落盘: %v", err)
	}
}

type probeLoginStub struct {
	coreport.Login
	state coreport.LoginState
}

func (stub probeLoginStub) Status(context.Context) (coreport.LoginState, error) {
	return stub.state, nil
}

type probeContactStub struct {
	coreport.Contact
}

// probeMessageStub 提供联调测试的 Core 转写响应
type probeMessageStub struct {
	coreport.Message                                // 未使用的消息能力
	text             string                         // 转写结果
	params           coreport.VoiceTranscribeParams // 实际收到的转写参数
}

// TranscribeVoice 记录参数并返回测试文本
func (stub *probeMessageStub) TranscribeVoice(_ context.Context, params coreport.VoiceTranscribeParams) (string, error) {
	stub.params = params
	return stub.text, nil
}

type probeSyncSource struct {
	started chan struct{}
}

func (source *probeSyncSource) Start(context.Context, coreport.SyncSink) (func() error, error) {
	close(source.started)
	return func() error { return nil }, nil
}
