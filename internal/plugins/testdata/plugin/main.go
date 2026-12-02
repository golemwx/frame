package main

import (
	"context"
	"log/slog"
	"os"

	messagebusiness "github.com/golemwx/sdk/business/message"
	"github.com/golemwx/sdk/plugin"
	"github.com/golemwx/sdk/topic"
	eventtype "github.com/golemwx/sdk/types/event"
	messagetype "github.com/golemwx/sdk/types/message"
	plugintype "github.com/golemwx/sdk/types/plugin"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

// fixtureID 在测试构建时注入，避免不同测试进程争用同一插件锁
var fixtureID = "frame-route-fixture"

// fixture 通过公开消息能力回报实际收到的路由调用
type fixture struct {
	messagebusiness.Ability // 回报消息使用的反向业务能力
}

// Metadata 返回测试插件的固定声明
func (instance *fixture) Metadata() *plugintype.Metadata {
	return &plugintype.Metadata{ID: fixtureID, Priority: 7, Next: true}
}

// Subscriptions 声明观察与消费模式，并保留重叠主题供去重测试
func (instance *fixture) Subscriptions() []*plugintype.Subscription {
	var subscriptions []*plugintype.Subscription
	for _, mode := range []plugintype.SubscribeMode{plugintype.SubscribeModeObserver, plugintype.SubscribeModeConsumer} {
		for _, name := range []string{topic.MessageAll, topic.MessageText, topic.SystemAll} {
			subscriptions = append(subscriptions, &plugintype.Subscription{Mode: mode, Topic: name})
		}
	}
	return subscriptions
}

// OnObserve 通过反向 RPC 回报观察投递
func (instance *fixture) OnObserve(ctx context.Context, event *eventtype.Event) {
	if _, err := instance.Send(ctx, &messagetype.Message{Content: "observe"}); err != nil {
		slog.ErrorContext(ctx, "回报观察事件失败", "error", err)
	}
}

// OnConsume 回报消费投递并返回处理成功
func (instance *fixture) OnConsume(ctx context.Context, event *eventtype.Event) bool {
	_, err := instance.Send(ctx, &messagetype.Message{Content: "consume"})
	return err == nil
}

// commands 声明普通、管理员、失败与等待命令
type commands struct {
	Echo    echoCommand        `cmd:"" name:"route-echo" aliases:"route-e"` // 普通回报命令
	Owner   ownerCommand       `cmd:"" name:"route-owner" scope:"owner"`    // 管理员身份验证命令
	Fail    unavailableCommand `cmd:"" name:"route-fail"`                   // 下游故障模拟命令
	Wait    waitCommand        `cmd:"" name:"route-wait"`                   // 取消传播验证命令
	Example exampleCommand     `cmd:"" name:"example"`                      // 嵌套参数帮助验证命令
}

// Commands 返回结构体命令声明
func (instance *fixture) Commands() any { return &commands{} }

// echoCommand 回报普通命令实际执行
type echoCommand struct{}

// Run 通过反向 RPC 回报命令投递
func (command *echoCommand) Run(ctx context.Context, instance *fixture) error {
	_, err := instance.Send(ctx, &messagetype.Message{Content: "command"})
	return err
}

// exampleCommand 声明 /example 前缀和 call 子命令
type exampleCommand struct {
	Call exampleCallCommand `cmd:"" name:"call" help:"调用示例能力"` // 必需文本参数
}

// exampleCallCommand 保存 call 子命令文本
type exampleCallCommand struct {
	Text string `arg:"" help:"调用载荷文本"` // 能力请求载荷
}

// Run 在提供文本参数后回报子命令已执行
func (command *exampleCallCommand) Run(ctx context.Context, instance *fixture) error {
	_, err := instance.Send(ctx, &messagetype.Message{Content: "example-call:" + command.Text})
	return err
}

// ownerCommand 验证 SDK 使用 Frame 确认的管理员身份
type ownerCommand struct{}

// Run 仅在 SDK 管理员检查通过后回报执行
func (command *ownerCommand) Run(ctx context.Context, instance *fixture) error {
	_, err := instance.Send(ctx, &messagetype.Message{Content: "owner"})
	return err
}

// unavailableCommand 模拟插件转发下游错误
type unavailableCommand struct{}

// Run 返回带敏感详情的下游不可用错误，验证管理诊断脱敏
func (command *unavailableCommand) Run(ctx context.Context) error {
	return status.Error(codes.Unavailable, "secret-downstream-value")
}

// waitCommand 验证 Frame 取消能够传播至插件任务
type waitCommand struct{}

// Run 回报已进入命令后等待调用方取消
func (command *waitCommand) Run(ctx context.Context, instance *fixture) error {
	if _, err := instance.Send(ctx, &messagetype.Message{Content: "wait"}); err != nil {
		return err
	}
	<-ctx.Done()
	return ctx.Err()
}

// main 使用公开 SDK 启动测试插件
func main() {
	if err := plugin.Serve(&fixture{}); err != nil {
		slog.Error("测试插件启动失败", "error", err)
		os.Exit(1)
	}
}
