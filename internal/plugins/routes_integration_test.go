//go:build integration

package plugins

import (
	"context"
	"errors"
	"fmt"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/golemwx/frame/internal/cache"
	sdkframe "github.com/golemwx/sdk/frame"
	"github.com/golemwx/sdk/topic"
	chatroomtype "github.com/golemwx/sdk/types/chatroom"
	commandtype "github.com/golemwx/sdk/types/command"
	contacttype "github.com/golemwx/sdk/types/contact"
	eventtype "github.com/golemwx/sdk/types/event"
	messagetype "github.com/golemwx/sdk/types/message"
	systemtype "github.com/golemwx/sdk/types/system"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

// routeRecorder 接收真实子进程通过 SDK 消息能力发回的调用结果
type routeRecorder struct {
	manager *Manager    // 用于验证反向 RPC 可以重入管理查询
	id      string      // 测试插件标识
	values  chan string // 实际收到的回报
}

// Send 重入管理查询后记录插件回报，验证发 RPC 时未持有 Manager 锁
func (recorder *routeRecorder) Send(ctx context.Context, message *messagetype.Message) (*messagetype.Receipt, error) {
	if _, err := recorder.manager.Info(recorder.id); err != nil {
		return nil, err
	}
	select {
	case recorder.values <- message.GetContent():
		return &messagetype.Receipt{ID: 1}, nil
	case <-ctx.Done():
		return nil, ctx.Err()
	}
}

// Revoke 补齐测试消息能力接口
func (recorder *routeRecorder) Revoke(ctx context.Context, receiver string, id uint64) error {
	return nil
}

// TestRoutesRPC 使用真实 SDK 子进程验证路由、名单、可信身份和取消
func TestRoutesRPC(t *testing.T) {
	id := fmt.Sprintf("route-%d", time.Now().UnixNano())
	binary := filepath.Join(t.TempDir(), filename(id))
	buildCtx, stopBuild := context.WithTimeout(t.Context(), time.Minute)
	defer stopBuild()
	// 继承当前 GOWORK 与 GOFLAGS，使测试插件使用同一套 SDK 依赖解析
	build := exec.CommandContext(buildCtx, "go", "build", "-ldflags", "-X main.fixtureID="+id, "-o", binary, "./testdata/plugin")
	if output, err := build.CombinedOutput(); err != nil {
		t.Fatalf("构建真实 SDK 测试插件失败: %v\n%s", err, output)
	}
	recorder := &routeRecorder{id: id, values: make(chan string, 16)}
	services, err := sdkframe.NewServices(recorder)
	if err != nil {
		t.Fatal(err)
	}
	owner := &managerTestOwner{username: "owner"}
	manager, err := New(filepath.Dir(binary), services, Options{
		Owner: owner, Contacts: cache.NewContactCache(),
	})
	if err != nil {
		t.Fatal(err)
	}
	recorder.manager = manager
	ctx, cancel := context.WithTimeout(t.Context(), 30*time.Second)
	defer cancel()
	client, err := sdkframe.Open(ctx, binary, services, sdkframe.Callbacks{})
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		if err := client.Close(); err != nil {
			t.Errorf("关闭测试插件失败: %v", err)
		}
	})
	descriptor, err := client.Describe(ctx)
	if err != nil {
		t.Fatal(err)
	}
	record := &plugin{descriptor: descriptor, client: client, state: StateLoaded}
	manager.plugins[id], manager.started = record, true
	if err := client.Initialize(ctx); err != nil {
		t.Fatal(err)
	}
	if err := client.Load(ctx); err != nil {
		t.Fatal(err)
	}
	if err := manager.claimCommands(id, record); err != nil {
		t.Fatal(err)
	}
	if err := client.Enable(ctx); err != nil {
		t.Fatal(err)
	}
	manager.mu.Lock()
	record.state = StateEnabled
	manager.mu.Unlock()
	for _, username := range []string{"alice", "bob", "owner"} {
		if _, err := manager.contacts.Apply(&contacttype.Contact{Username: username}); err != nil {
			t.Fatal(err)
		}
	}
	route := manager.Consumers(topic.MessageText)[0]
	message := &messagetype.Message{Sender: &contacttype.Contact{Username: "alice"}, Direction: messagetype.DirectionInbound}
	event := &eventtype.Event{Topic: topic.MessageText, Data: &eventtype.Event_Message{Message: message}}

	t.Run("观察消费命令与帮助", func(t *testing.T) {
		if err := route.Observe(ctx, event); err != nil {
			t.Fatal(err)
		}
		expectRouteReport(t, ctx, recorder.values, "observe")
		if handled, err := route.Consume(ctx, event); err != nil || !handled {
			t.Fatalf("消费结果错误: %v, %v", handled, err)
		}
		expectRouteReport(t, ctx, recorder.values, "consume")
		command, ok := manager.LookupCommand("route-e")
		if !ok {
			t.Fatal("真实插件的命令别名未登记")
		}
		if _, err := command.Command(ctx, &commandtype.Invocation{Raw: "/route-e", Message: message}); err != nil {
			t.Fatal(err)
		}
		expectRouteReport(t, ctx, recorder.values, "command")
		if result, err := command.Command(ctx, &commandtype.Invocation{Raw: "/route-echo --help", Message: message}); err != nil || result.Notice == "" {
			t.Fatalf("SDK 帮助文本未返回: %#v, %v", result, err)
		}
		if result, err := command.Command(ctx, &commandtype.Invocation{Raw: "/route-echo extra", Message: message}); err != nil ||
			!strings.Contains(result.Notice, "存在多余参数") || !strings.Contains(result.Notice, "用法: /route-echo") {
			t.Fatalf("SDK 参数帮助未经 Frame 路由成为命令提示: %#v, %v", result, err)
		}
		example, ok := manager.LookupCommand("example")
		if !ok {
			t.Fatal("真实插件的嵌套示例命令未登记")
		}
		if result, err := example.Command(ctx, &commandtype.Invocation{Raw: "/example call", Message: message}); err != nil ||
			!strings.Contains(result.Notice, "缺少参数 <text>") ||
			!strings.Contains(result.Notice, "用法: /example call <text>") ||
			!strings.Contains(result.Notice, "调用载荷文本") {
			t.Fatalf("嵌套命令缺参应由 SDK 返回统一帮助提示: %#v, %v", result, err)
		}
	})

	t.Run("旧路由使用最新名单并过滤三类入口", func(t *testing.T) {
		mode, priority, next := "whitelist", int32(0), false
		manager.mu.Lock()
		manager.configs[id] = &Config{LimitMode: &mode, Limits: []string{"bob"}, Priority: &priority, Next: &next}
		manager.mu.Unlock()
		if err := route.Observe(ctx, event); err != nil {
			t.Fatal(err)
		}
		if handled, err := route.Consume(ctx, event); err != nil || handled {
			t.Fatalf("白名单拒绝应返回未处理: %v, %v", handled, err)
		}
		if _, err := route.Command(ctx, &commandtype.Invocation{Raw: "/route-echo", Message: message, Owner: true}); status.Code(err) != codes.PermissionDenied {
			t.Fatalf("伪造 Owner 不能绕过名单: %v", err)
		}
		fresh := manager.Consumers(topic.MessageText)[0]
		if route.Priority != 7 || !route.Next || fresh.Priority != 0 || fresh.Next {
			t.Fatal("路由策略应保留查询快照")
		}
		select {
		case value := <-recorder.values:
			t.Fatalf("过滤后仍调用了插件: %s", value)
		default:
		}
		if err := route.Observe(ctx, &eventtype.Event{Topic: topic.SystemStart, Data: &eventtype.Event_SystemStart{SystemStart: &systemtype.Start{}}}); err != nil {
			t.Fatal(err)
		}
		expectRouteReport(t, ctx, recorder.values, "observe")
	})

	t.Run("名单查询错误逐项返回", func(t *testing.T) {
		manager.mu.Lock()
		manager.configs[id] = &Config{Limits: []string{"missing"}}
		manager.mu.Unlock()
		if err := route.Observe(ctx, event); !errors.Is(err, cache.ErrNotFound) {
			t.Fatalf("观察未返回名单错误: %v", err)
		}
		if _, err := route.Consume(ctx, event); !errors.Is(err, cache.ErrNotFound) {
			t.Fatalf("消费未返回名单错误: %v", err)
		}
		if _, err := route.Command(ctx, &commandtype.Invocation{Raw: "/route-echo", Message: message}); !errors.Is(err, cache.ErrNotFound) {
			t.Fatalf("命令未返回名单错误: %v", err)
		}
	})

	t.Run("群真实管理员与伪造授权", func(t *testing.T) {
		manager.mu.Lock()
		delete(manager.configs, id)
		manager.mu.Unlock()
		spoofed := &commandtype.Invocation{Raw: "/route-owner", Owner: true, Message: message}
		if _, err := route.Command(ctx, spoofed); status.Code(err) != codes.PermissionDenied || !spoofed.Owner {
			t.Fatalf("必须复核身份并保留调用方输入: %v", err)
		}
		trusted := &commandtype.Invocation{Raw: "/route-owner", Message: &messagetype.Message{
			Sender: &contacttype.Contact{Username: "room@chatroom", Type: contacttype.TypeChatroom},
			Member: &chatroomtype.Member{Username: "owner"},
		}}
		if _, err := route.Command(ctx, trusted); status.Code(err) != codes.PermissionDenied {
			t.Fatalf("Route 不得把未确认的 Owner 提升为 true: %v", err)
		}
		trusted.Owner = true
		if _, err := route.Command(ctx, trusted); err != nil || !trusted.Owner {
			t.Fatalf("经 Router 确认的实际管理员应通过且不修改输入: %v", err)
		}
		expectRouteReport(t, ctx, recorder.values, "owner")
	})

	t.Run("下游不可用不撤路由且诊断脱敏", func(t *testing.T) {
		if _, err := route.Command(ctx, &commandtype.Invocation{Raw: "/route-fail", Message: message}); status.Code(err) != codes.Unavailable {
			t.Fatalf("下游错误未返回: %v", err)
		}
		info, err := manager.Info(id)
		if err != nil || info.State != StateEnabled || info.LastError != "command: Unavailable" || strings.Contains(info.LastError, "secret") {
			t.Fatalf("不可用错误误判或泄露详情: %+v, %v", info, err)
		}
		if _, ok := manager.LookupCommand("route-echo"); !ok {
			t.Fatal("下游错误不应释放命令占有")
		}
		if _, err := route.Command(ctx, &commandtype.Invocation{Raw: "/route-echo", Message: message}); err != nil {
			t.Fatalf("业务错误后插件应仍可调用: %v", err)
		}
		expectRouteReport(t, ctx, recorder.values, "command")
	})

	t.Run("空输入明确拒绝", func(t *testing.T) {
		if err := route.Observe(ctx, nil); status.Code(err) != codes.InvalidArgument {
			t.Fatalf("空观察输入未拒绝: %v", err)
		}
		if _, err := route.Consume(ctx, nil); status.Code(err) != codes.InvalidArgument {
			t.Fatalf("空消费输入未拒绝: %v", err)
		}
		if _, err := route.Command(ctx, nil); status.Code(err) != codes.InvalidArgument {
			t.Fatalf("空命令输入未拒绝: %v", err)
		}
		if _, err := route.Command(ctx, &commandtype.Invocation{Raw: "/route-echo"}); status.Code(err) != codes.InvalidArgument {
			t.Fatalf("缺少来源消息未拒绝: %v", err)
		}
		for _, incomplete := range []*eventtype.Event{
			{Topic: topic.MessageText},
			{Topic: topic.MessageText, Data: &eventtype.Event_Message{}},
		} {
			if err := route.Observe(ctx, incomplete); status.Code(err) != codes.InvalidArgument {
				t.Fatalf("缺少消息载荷的观察事件未拒绝: %v", err)
			}
			if _, err := route.Consume(ctx, incomplete); status.Code(err) != codes.InvalidArgument {
				t.Fatalf("缺少消息载荷的消费事件未拒绝: %v", err)
			}
		}
	})

	t.Run("取消与旧调用诊断不能污染新记录", func(t *testing.T) {
		request, stop := context.WithCancel(ctx)
		defer stop()
		done := make(chan error, 1)
		go func() {
			_, err := route.Command(request, &commandtype.Invocation{Raw: "/route-wait", Message: message})
			done <- err
		}()
		expectRouteReport(t, ctx, recorder.values, "wait")
		replacement := &plugin{descriptor: descriptor, client: client, state: StateEnabled, lastError: "新记录诊断"}
		manager.mu.Lock()
		manager.plugins[id] = replacement
		manager.mu.Unlock()
		stop()
		select {
		case err := <-done:
			if status.Code(err) != codes.Canceled {
				t.Fatalf("取消未传播到 SDK 调用: %v", err)
			}
		case <-ctx.Done():
			t.Fatal("取消后调用未结束")
		}
		info, err := manager.Info(id)
		if err != nil || info.LastError != "新记录诊断" {
			t.Fatalf("旧调用覆盖了新记录诊断: %+v, %v", info, err)
		}
		if _, err := route.Command(ctx, &commandtype.Invocation{Raw: "/route-echo", Message: message}); status.Code(err) != codes.FailedPrecondition {
			t.Fatalf("旧路由不能转绑新记录: %v", err)
		}
	})
}

// expectRouteReport 在调用预算内等待真实插件回报，不使用 sleep 判断执行顺序
func expectRouteReport(t *testing.T, ctx context.Context, values <-chan string, expected string) {
	t.Helper()
	select {
	case actual := <-values:
		if actual != expected {
			t.Fatalf("插件回报 = %q，期望 %q", actual, expected)
		}
	case <-ctx.Done():
		t.Fatalf("等待插件回报 %q 失败: %v", expected, ctx.Err())
	}
}
