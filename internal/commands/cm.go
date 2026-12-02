package commands

import (
	"context"
	"fmt"
	"math"
	"strings"

	"github.com/golemwx/frame/internal/host"
	"github.com/golemwx/frame/internal/plugins"
	sdkplugin "github.com/golemwx/sdk/plugin"
	commandtype "github.com/golemwx/sdk/types/command"
	contacttype "github.com/golemwx/sdk/types/contact"
	plugintype "github.com/golemwx/sdk/types/plugin"
)

// cmPlugin 是在 Manager 中常驻的本地缓存刷新命令插件
type cmPlugin struct {
	contacts Contacts  // 联系人查询和刷新服务
	rooms    Chatrooms // 群资料和成员刷新服务
}

// cmCommandTree 声明内建 cm 根命令
type cmCommandTree struct {
	CM cmSubcommands `cmd:"" name:"cm" help:"刷新联系人和群资料缓存" scope:"owner"` // 缓存刷新命令
}

// cmSubcommands 声明缓存刷新子命令
type cmSubcommands struct {
	Contact  cmContactCommand  `cmd:"" name:"contact" help:"刷新联系人缓存"`     // 刷新联系人
	Chatroom cmChatroomCommand `cmd:"" name:"chatroom" help:"刷新群资料和成员缓存"` // 刷新群资料和成员
}

// cmContactCommand 声明并实现 cm contact 子命令
type cmContactCommand struct {
	Selector *string `arg:"" name:"selector" optional:"" help:"联系人 selector"` // 可选联系人选择器
}

// cmChatroomCommand 声明并实现 cm chatroom 子命令
type cmChatroomCommand struct {
	Selector *string `arg:"" name:"selector" optional:"" help:"群 selector"` // 可选群选择器
}

// Metadata 返回内建缓存管理器的固定元数据
func (*cmPlugin) Metadata() *plugintype.Metadata {
	return &plugintype.Metadata{
		ID: "cm", Name: "缓存刷新", Description: "刷新联系人、群资料和群成员缓存",
		Author: "Golem Frame", Version: "builtin", Priority: math.MinInt32,
	}
}

// Commands 返回 SDK 命令接口描述的内建缓存刷新命令树
func (*cmPlugin) Commands() any { return &cmCommandTree{} }

var (
	_ sdkplugin.Plugin          = (*cmPlugin)(nil)
	_ sdkplugin.CommandProvider = (*cmPlugin)(nil)
	_ plugins.BuiltinPlugin     = (*cmPlugin)(nil)
)

// Run 刷新联系人清单或唯一选择器命中的联系人
func (command *cmContactCommand) Run(ctx context.Context, plugin *cmPlugin, invocation *commandtype.Invocation, result *plugins.CommandResult) error {
	selector := ""
	if command.Selector != nil {
		selector = *command.Selector
		if strings.TrimSpace(selector) == "" {
			result.Notice = "联系人选择器不能为空"
			return nil
		}
	}
	refresh, err := plugin.contacts.Refresh(ctx, selector)
	if err != nil {
		if ctx.Err() != nil {
			result.Message = textResult(fmt.Sprintf("联系人刷新中断：已查询 %d 个，%d 个失败", refresh.Queried, refresh.Failed)).Message
			return nil
		}
		if selector != "" {
			result.Message = textResult("联系人选择器无效或刷新失败").Message
			return nil
		}
		if refresh.Queried > 0 {
			result.Message = textResult(formatRefresh("联系人", refresh)).Message
			return nil
		}
		result.Message = textResult("联系人清单未取得，刷新失败").Message
		return nil
	}
	result.Message = textResult(formatRefresh("联系人", refresh)).Message
	return nil
}

// Run 依次刷新明确选择或来源群聊的群资料及成员
func (command *cmChatroomCommand) Run(ctx context.Context, plugin *cmPlugin, invocation *commandtype.Invocation, result *plugins.CommandResult) error {
	message := invocation.GetMessage()
	if message == nil {
		result.Message = textResult("请指定群选择器").Message
		return nil
	}
	var room *contacttype.Contact
	if command.Selector != nil {
		selector := *command.Selector
		if strings.TrimSpace(selector) == "" {
			result.Notice = "群选择器不能为空"
			return nil
		}
		selected, err := plugin.contacts.Get(ctx, selector)
		if err != nil || !plugins.IsChatroom(selected) || selected.GetUsername() == "" {
			result.Message = textResult("群选择器无效、存在歧义或目标不是群").Message
			return nil
		}
		room = selected
	} else if sender := message.GetSender(); plugins.IsChatroom(sender) && sender.GetUsername() != "" {
		room = sender
	} else {
		result.Message = textResult("请指定群选择器").Message
		return nil
	}

	key := room.GetUsername()
	roomResult, err := plugin.rooms.Refresh(ctx, key)
	if err != nil || roomResult.Failed != 0 {
		result.Message = textResult("群资料刷新失败，未刷新成员").Message
		return nil
	}
	memberResult, err := plugin.rooms.RefreshMembers(ctx, key)
	if err != nil || memberResult.Failed != 0 {
		result.Message = textResult("群资料已更新，成员刷新失败").Message
		return nil
	}
	result.Message = textResult(fmt.Sprintf("群资料和成员已刷新：%s", key)).Message
	return nil
}

// formatRefresh 汇报宿主记录的实际尝试数和失败数
func formatRefresh(subject string, result host.RefreshResult) string {
	if result.Failed != 0 {
		return fmt.Sprintf("已查询 %d 个%s，%d 个刷新失败", result.Queried, subject, result.Failed)
	}
	return fmt.Sprintf("已查询 %d 个%s", result.Queried, subject)
}
