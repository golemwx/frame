package main

import (
	"context"
	"fmt"
	"log/slog"
	"net/http"
	"os"
	"time"

	messagebusiness "github.com/golemwx/sdk/business/message"
	"github.com/golemwx/sdk/plugin"
	messagetype "github.com/golemwx/sdk/types/message"
	plugintype "github.com/golemwx/sdk/types/plugin"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

// fixtureID 在构建时注入真实测试进程的唯一身份
var fixtureID = "frame-lifecycle-fixture"
var fixtureVersion = "initial"
var fixtureToken string

// settings 为 SDK 提供字段规则和可控的生命周期失败场景
type settings struct {
	Token       string `toml:"token" validate:"required"` // 必须由部署配置提供的测试值
	Count       int    `toml:"count"`                     // 主动配置更新计数
	FailLoad    bool   `toml:"fail_load"`                 // 是否使加载回调失败
	FailUnload  bool   `toml:"fail_unload"`               // 是否使卸载回调失败
	FailUpdate  bool   `toml:"fail_update"`               // 是否让主动更新后的重新加载失败
	WaitLoad    bool   `toml:"wait_load"`                 // 是否在加载回调等待取消
	FailEnable  bool   `toml:"fail_enable"`               // 是否使启用回调失败
	FailDisable bool   `toml:"fail_disable"`              // 是否使停用回调失败
}

// Validate 通过测试进程的同步屏障控制预检及应用阶段的业务校验结果
func (config *settings) Validate() error {
	return probe("validate")
}

// fixture 使用真实配置句柄和反向消息能力回报生命周期
type fixture struct {
	Config                  *plugin.Config[settings] // SDK 管理的业务配置
	messagebusiness.Ability                          // 回报生命周期的反向消息入口
}

// Metadata 返回由测试构建注入的精确身份
func (instance *fixture) Metadata() *plugintype.Metadata {
	if err := probe("metadata"); err != nil {
		panic(err)
	}
	return &plugintype.Metadata{ID: fixtureID, Version: fixtureVersion}
}

// OnLoad 回报加载，并执行配置指定的失败或取消场景
func (instance *fixture) OnLoad(ctx context.Context) error {
	if _, err := instance.Send(ctx, &messagetype.Message{Content: "load:" + instance.Config.Snapshot.Token}); err != nil {
		return err
	}
	if instance.Config.Snapshot.FailLoad {
		return status.Error(codes.InvalidArgument, "secret-lifecycle-load-value")
	}
	if instance.Config.Snapshot.WaitLoad {
		<-ctx.Done()
		return ctx.Err()
	}
	return nil
}

// OnUnload 回报卸载，并允许验证卸载失败后的诊断保留
func (instance *fixture) OnUnload(ctx context.Context) error {
	if _, err := instance.Send(ctx, &messagetype.Message{Content: "unload"}); err != nil {
		return err
	}
	if instance.Config.Snapshot.FailUnload {
		return status.Error(codes.Internal, "secret-lifecycle-unload-value")
	}
	return nil
}

// OnEnable 回报启用，验证启用期 context 不随控制 RPC 返回而取消
func (instance *fixture) OnEnable(ctx context.Context) error {
	if _, err := instance.Send(ctx, &messagetype.Message{Content: "enable"}); err != nil {
		return err
	}
	if instance.Config.Snapshot.FailEnable {
		return status.Error(codes.InvalidArgument, "secret-lifecycle-enable-value")
	}
	return nil
}

// OnDisable 回报启用期资源已排空
func (instance *fixture) OnDisable(ctx context.Context) error {
	if _, err := instance.Send(ctx, &messagetype.Message{Content: "disable"}); err != nil {
		return err
	}
	if instance.Config.Snapshot.FailDisable {
		return status.Error(codes.InvalidArgument, "secret-lifecycle-disable-value")
	}
	return nil
}

// commands 提供配置主动更新和正式快照查询
type commands struct {
	Update  updateCommand  `cmd:"" name:"life-update"`  // 在命令内保存并异步应用配置
	Inspect inspectCommand `cmd:"" name:"life-inspect"` // 回报加载后的正式工作副本
}

// Commands 返回 SDK 负责解释的命令声明
func (instance *fixture) Commands() any { return &commands{} }

// updateCommand 在在途命令内调用配置更新
type updateCommand struct{}

// Run 保存新配置后立即返回，由 SDK worker 排空当前命令再应用
func (command *updateCommand) Run(ctx context.Context, instance *fixture) error {
	return instance.Config.Update(ctx, func(candidate *settings) error {
		candidate.Count++
		candidate.FailLoad = candidate.FailUpdate
		return nil
	})
}

// inspectCommand 查询 SDK 最近一次安装的配置副本
type inspectCommand struct{}

// Run 回报正式配置，避免从测试内存推测子进程的配置状态
func (command *inspectCommand) Run(ctx context.Context, instance *fixture) error {
	content := fmt.Sprintf("inspect:%s:%d", instance.Config.Snapshot.Token, instance.Config.Snapshot.Count)
	_, err := instance.Send(ctx, &messagetype.Message{Content: content})
	return err
}

// probe 仅在测试显式提供地址时同步通知宿主，不依赖 SDK 内部校验调用次数
func probe(phase string) error {
	address := os.Getenv("GOLEM_LIFECYCLE_PROBE_URL")
	if address == "" {
		return nil
	}
	client := &http.Client{Timeout: 5 * time.Second, Transport: &http.Transport{}}
	response, err := client.Get(address + "/" + phase)
	if err != nil {
		return err
	}
	defer func() { _ = response.Body.Close() }()
	if response.StatusCode != http.StatusOK {
		return status.Error(codes.InvalidArgument, "secret-lifecycle-validation-value")
	}
	return nil
}

// main 构造真实 SDK 配置并启动测试插件
func main() {
	config, err := plugin.NewConfig(settings{Token: fixtureToken})
	if err == nil {
		err = plugin.Serve(&fixture{Config: config})
	}
	if err != nil {
		slog.Error("生命周期测试插件启动失败", "error", err)
		os.Exit(1)
	}
}
