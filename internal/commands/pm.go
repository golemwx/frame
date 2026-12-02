package commands

import (
	"context"
	"fmt"
	"math"
	"strings"

	"github.com/golemwx/frame/internal/plugins"
	sdkplugin "github.com/golemwx/sdk/plugin"
	messagetype "github.com/golemwx/sdk/types/message"
	plugintype "github.com/golemwx/sdk/types/plugin"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

// pmPlugin 是在 Manager 中常驻的本地插件管理命令插件
type pmPlugin struct{}

// pmCommandTree 声明内建 pm 根命令
type pmCommandTree struct {
	PM pmSubcommands `cmd:"" name:"pm" help:"插件管理" scope:"owner"` // 插件管理命令
}

// pmSubcommands 声明插件管理子命令
type pmSubcommands struct {
	List    pmListCommand    `cmd:"" name:"list" help:"列出插件状态"`    // 插件列表
	Info    pmInfoCommand    `cmd:"" name:"info" help:"查看插件详情"`    // 插件详情
	Load    pmLoadCommand    `cmd:"" name:"load" help:"加载外部插件"`    // 加载插件
	Unload  pmUnloadCommand  `cmd:"" name:"unload" help:"卸载外部插件"`  // 卸载插件
	Enable  pmEnableCommand  `cmd:"" name:"enable" help:"启用外部插件"`  // 启用插件
	Disable pmDisableCommand `cmd:"" name:"disable" help:"停用外部插件"` // 停用插件
	Reload  pmReloadCommand  `cmd:"" name:"reload" help:"重载外部插件"`  // 重载插件
}

// pmListCommand 实现 pm list 子命令
type pmListCommand struct{}

// pmInfoCommand 实现 pm info 子命令
type pmInfoCommand struct {
	ID string `arg:"" name:"id" help:"插件 ID" validate:"required"` // 目标插件 ID
}

// pmLoadCommand 实现 pm load 子命令
type pmLoadCommand struct {
	ID string `arg:"" name:"id" help:"插件 ID" validate:"required"` // 目标插件 ID
}

// pmUnloadCommand 实现 pm unload 子命令
type pmUnloadCommand struct {
	ID string `arg:"" name:"id" help:"插件 ID" validate:"required"` // 目标插件 ID
}

// pmEnableCommand 实现 pm enable 子命令
type pmEnableCommand struct {
	ID string `arg:"" name:"id" help:"插件 ID" validate:"required"` // 目标插件 ID
}

// pmDisableCommand 实现 pm disable 子命令
type pmDisableCommand struct {
	ID string `arg:"" name:"id" help:"插件 ID" validate:"required"` // 目标插件 ID
}

// pmReloadCommand 实现 pm reload 子命令
type pmReloadCommand struct {
	ID string `arg:"" name:"id" help:"插件 ID" validate:"required"` // 目标插件 ID
}

// Metadata 返回内建插件管理器的固定元数据
func (*pmPlugin) Metadata() *plugintype.Metadata {
	return &plugintype.Metadata{
		ID: "pm", Name: "插件管理", Description: "管理外部插件生命周期并查看插件状态",
		Author: "Golem Frame", Version: "builtin", Priority: math.MinInt32,
	}
}

// Commands 返回由 SDK 命令接口描述的内建管理命令树
func (*pmPlugin) Commands() any { return &pmCommandTree{} }

var (
	_ sdkplugin.Plugin          = (*pmPlugin)(nil)
	_ sdkplugin.CommandProvider = (*pmPlugin)(nil)
	_ plugins.BuiltinPlugin     = (*pmPlugin)(nil)
)

// Run 将插件列表写入 Frame 的单次结果，由 Router 统一发送
func (*pmListCommand) Run(_ context.Context, manager *plugins.Manager, result *plugins.CommandResult) error {
	result.Message = &messagetype.Message{Data: &messagetype.Message_Record{Record: pluginRecord(manager.List())}}
	return nil
}

// Run 返回指定插件的安全状态摘要
func (command *pmInfoCommand) Run(_ context.Context, manager *plugins.Manager, result *plugins.CommandResult) error {
	info, err := manager.Info(command.ID)
	if err != nil {
		result.Message = textResult("插件不存在或状态不可用").Message
		return nil
	}
	result.Message = textResult(formatInfo(info)).Message
	return nil
}

// Run 加载指定外部插件
func (command *pmLoadCommand) Run(ctx context.Context, manager *plugins.Manager, result *plugins.CommandResult) error {
	_, err := manager.Load(ctx, command.ID)
	return finishPMOperation(manager, result, "load", command.ID, err)
}

// Run 卸载指定外部插件
func (command *pmUnloadCommand) Run(ctx context.Context, manager *plugins.Manager, result *plugins.CommandResult) error {
	err := manager.Unload(ctx, command.ID)
	return finishPMOperation(manager, result, "unload", command.ID, err)
}

// Run 启用指定外部插件
func (command *pmEnableCommand) Run(ctx context.Context, manager *plugins.Manager, result *plugins.CommandResult) error {
	err := manager.Enable(ctx, command.ID)
	return finishPMOperation(manager, result, "enable", command.ID, err)
}

// Run 停用指定外部插件
func (command *pmDisableCommand) Run(ctx context.Context, manager *plugins.Manager, result *plugins.CommandResult) error {
	err := manager.Disable(ctx, command.ID)
	return finishPMOperation(manager, result, "disable", command.ID, err)
}

// Run 重载指定外部插件
func (command *pmReloadCommand) Run(ctx context.Context, manager *plugins.Manager, result *plugins.CommandResult) error {
	err := manager.Reload(ctx, command.ID)
	return finishPMOperation(manager, result, "reload", command.ID, err)
}

// finishPMOperation 把 Manager 操作结果转为本次命令的 Frame 回复
func finishPMOperation(manager *plugins.Manager, result *plugins.CommandResult, operation, id string, err error) error {
	if err != nil {
		if status.Code(err) == codes.FailedPrecondition && (id == "pm" || id == "cm") {
			result.Message = textResult("内建插件不支持此操作").Message
			return nil
		}
		if operation == "enable" || operation == "disable" {
			info, infoErr := manager.Info(id)
			desired := operation == "enable"
			if infoErr == nil && info.State == plugins.StateFailed && info.DesiredEnabled == desired && info.LastOperation == operation {
				result.Message = textResult(fmt.Sprintf("部署策略已保存，插件操作失败，请查看 /pm info %s", id)).Message
				return nil
			}
		}
		result.Message = commandError(plugins.KindBuiltin, errorCode(err)).Message
		return nil
	}
	result.Message = textResult(fmt.Sprintf("插件 %s 已%s", id, operationDone(operation))).Message
	return nil
}

// operationDone 返回与管理子命令匹配的完成语句
func operationDone(operation string) string {
	switch operation {
	case "load":
		return "加载"
	case "unload":
		return "卸载"
	case "enable":
		return "启用"
	case "disable":
		return "停用"
	default:
		return "重载"
	}
}

// pluginRecord 构造按 ID 排序、每个插件一条的聊天记录
func pluginRecord(infos []plugins.Info) *messagetype.Record {
	record := &messagetype.Record{Title: "插件列表"}
	for _, info := range infos {
		text := formatInfo(info)
		record.Items = append(record.Items, &messagetype.RecordItem{
			Message: &messagetype.Message{Data: &messagetype.Message_Text{Text: &messagetype.Text{Content: text}}},
		})
	}
	return record
}

// formatInfo 生成人可读的非敏感插件状态摘要
func formatInfo(info plugins.Info) string {
	var kind string
	switch info.Kind {
	case plugins.KindBuiltin:
		kind = "内建"
	case plugins.KindOfficial:
		kind = "官方"
	default:
		kind = "第三方"
	}
	file := info.File
	if file == "" {
		file = "无"
	}
	state := stateName(info.State)
	text := fmt.Sprintf("%s（%s）\n类型：%s\n版本：%s\n作者：%s\n说明：%s\n文件：%s\n状态：%s\n期望启用：%t\n优先级：%d\n配置待应用：%t，已保存未应用：%t\n订阅：%s\n命令：%s\n能力数：%d，声明配置：%t",
		info.ID, info.Metadata.GetName(), kind, info.Metadata.GetVersion(), info.Metadata.GetAuthor(), info.Metadata.GetDescription(), file,
		state, info.DesiredEnabled, info.EffectivePriority, info.ConfigPending, info.ConfigSavedButNotApplied,
		subscriptionSummary(info), commandRoots(info), len(info.Capabilities), info.HasConfig)
	if info.LastError != "" {
		text += "\n最近故障：" + info.LastError
	}
	return text
}

// subscriptionSummary 展示插件实际订阅的模式和主题
func subscriptionSummary(info plugins.Info) string {
	var subscriptions []string
	for _, subscription := range info.Subscriptions {
		subscriptions = append(subscriptions, subscription.GetMode().String()+":"+subscription.GetTopic())
	}
	if len(subscriptions) == 0 {
		return "无"
	}
	return strings.Join(subscriptions, ", ")
}

// stateName 将生命周期状态映射为稳定的中文摘要
func stateName(state plugins.State) string {
	switch state {
	case plugins.StateStarting:
		return "启动中"
	case plugins.StateLoaded:
		return "已加载"
	case plugins.StateEnabled:
		return "已启用"
	case plugins.StateApplying:
		return "配置应用中"
	case plugins.StateAwaitingConfig:
		return "等待配置"
	case plugins.StateFailed:
		return "故障"
	default:
		return "未知"
	}
}

// commandRoots 返回已登记的插件根命令
func commandRoots(info plugins.Info) string {
	var names []string
	for _, root := range info.Commands.GetRoots() {
		name := "/" + root.GetName()
		if aliases := root.GetAliases(); len(aliases) != 0 {
			name += "（别名：" + strings.Join(aliases, ", ") + "）"
		}
		names = append(names, name)
	}
	return strings.Join(names, ", ")
}
