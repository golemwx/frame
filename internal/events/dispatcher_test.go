package events

import (
	"context"
	"strconv"
	"sync/atomic"
	"testing"
	"time"

	"github.com/golemwx/frame/internal/plugins"
	"github.com/golemwx/sdk/topic"
	eventtype "github.com/golemwx/sdk/types/event"
	messagetype "github.com/golemwx/sdk/types/message"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

type testRoutes struct{}

func (testRoutes) Observers(string) []plugins.Route { return nil }
func (testRoutes) Consumers(string) []plugins.Route { return nil }

type testSessions struct{}

func (testSessions) SessionHolder(string) string { return "" }

type testCommands struct {
	started chan struct{}
	release <-chan struct{}
	count   atomic.Int32
}

func (commands *testCommands) Handle(context.Context, *eventtype.Event) (bool, error) {
	commands.count.Add(1)
	if commands.started != nil {
		commands.started <- struct{}{}
	}
	if commands.release != nil {
		<-commands.release
	}
	return true, nil
}

// TestBind 验证依赖绑定完整性、唯一性和启动前置条件
func TestBind(t *testing.T) {
	dispatcher, err := New(Options{})
	if err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	if err := dispatcher.Run(ctx); status.Code(err) != codes.FailedPrecondition {
		t.Fatalf("未绑定时 Run 错误码 = %v，期望 FailedPrecondition", status.Code(err))
	}

	var nilRoutes *testRoutes
	commands := &testCommands{}
	if err := dispatcher.Bind(nilRoutes, testSessions{}, commands); status.Code(err) != codes.InvalidArgument {
		t.Fatalf("typed-nil 依赖错误码 = %v，期望 InvalidArgument", status.Code(err))
	}
	if err := dispatcher.Bind(testRoutes{}, testSessions{}, commands); err != nil {
		t.Fatalf("绑定有效依赖失败: %v", err)
	}
	if err := dispatcher.Bind(testRoutes{}, testSessions{}, commands); status.Code(err) != codes.FailedPrecondition {
		t.Fatalf("重复绑定错误码 = %v，期望 FailedPrecondition", status.Code(err))
	}
}

// TestRunCommandParallelism 验证入站命令分流且并发事件受在途名额限制
func TestRunCommandParallelism(t *testing.T) {
	dispatcher, err := New(Options{})
	if err != nil {
		t.Fatal(err)
	}
	started := make(chan struct{}, maxInflight+1)
	release := make(chan struct{})
	commands := &testCommands{started: started, release: release}
	if err := dispatcher.Bind(testRoutes{}, testSessions{}, commands); err != nil {
		t.Fatal(err)
	}

	runDone := make(chan error, 1)
	go func() { runDone <- dispatcher.Run(context.Background()) }()
	for i := 0; i < maxInflight+1; i++ {
		if err := dispatcher.Publish(context.Background(), commandEvent(i)); err != nil {
			t.Fatalf("发布第 %d 个事件失败: %v", i, err)
		}
	}
	for i := 0; i < maxInflight; i++ {
		select {
		case <-started:
		case <-time.After(3 * time.Second):
			t.Fatalf("仅启动 %d 个在途命令", i)
		}
	}
	if got := commands.count.Load(); got != maxInflight {
		t.Fatalf("阻塞期间开始命令数 = %d，期望 %d", got, maxInflight)
	}

	close(release)
	if err := dispatcher.CloseInput(context.Background()); err != nil {
		t.Fatal(err)
	}
	if err := dispatcher.Drain(context.Background()); err != nil {
		t.Fatalf("排空事件失败: %v", err)
	}
	if err := <-runDone; err != nil {
		t.Fatalf("分发循环失败: %v", err)
	}
	if got := commands.count.Load(); got != maxInflight+1 {
		t.Fatalf("总命令数 = %d，期望 %d", got, maxInflight+1)
	}
}

// TestCommandEvent 验证只有入站文本的首字符为斜杠时才进入命令路径
func TestCommandEvent(t *testing.T) {
	tests := []struct {
		name    string
		event   *eventtype.Event
		command bool
	}{
		{name: "入站斜杠文本", event: commandEvent(1), command: true},
		{
			name:  "出站斜杠文本",
			event: messageEvent(messagetype.DirectionOutbound, "/help"),
		},
		{
			name:  "入站普通文本",
			event: messageEvent(messagetype.DirectionInbound, "hello"),
		},
		{
			name:  "入站非文本主题",
			event: &eventtype.Event{ID: "image", Topic: "message::image", Data: &eventtype.Event_Message{Message: &messagetype.Message{Direction: messagetype.DirectionInbound, Content: "/help"}}},
		},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			if got := isCommandEvent(test.event); got != test.command {
				t.Fatalf("isCommandEvent() = %t，期望 %t", got, test.command)
			}
		})
	}
}

// commandEvent 构造用于验证命令分流的入站文本事件
func commandEvent(id int) *eventtype.Event {
	event := messageEvent(messagetype.DirectionInbound, "/command")
	event.ID = strconv.Itoa(id)
	return event
}

// messageEvent 构造文本消息事件
func messageEvent(direction messagetype.Direction, content string) *eventtype.Event {
	return &eventtype.Event{
		ID:    "message",
		Topic: topic.MessageText,
		Data: &eventtype.Event_Message{Message: &messagetype.Message{
			Direction: direction,
			Content:   content,
			Data:      &messagetype.Message_Text{Text: &messagetype.Text{Content: content}},
		}},
	}
}
