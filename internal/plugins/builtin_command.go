package plugins

import (
	"context"

	sdkframe "github.com/golemwx/sdk/frame"
	commandtype "github.com/golemwx/sdk/types/command"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

// builtinCommandSet 将 SDK 命令解析结果转换成 Frame 的统一回复
type builtinCommandSet struct {
	commands *sdkframe.CommandSet // SDK 命令声明与解析器
}

// Schema 返回 SDK 生成的命令描述副本
func (set *builtinCommandSet) Schema() *commandtype.Spec {
	if set == nil || set.commands == nil {
		return nil
	}
	return set.commands.Schema()
}

// Run 通过 SDK 解析并执行选中的内建命令节点
func (set *builtinCommandSet) Run(ctx context.Context, invocation *commandtype.Invocation, instance any, manager *Manager) (CommandResult, error) {
	if set == nil || set.commands == nil {
		return CommandResult{}, status.Error(codes.FailedPrecondition, "内建命令集尚未初始化")
	}

	result := CommandResult{}
	notice, err := set.commands.Run(ctx, invocation, instance, manager, &result)
	if err != nil {
		return result, err
	}
	if notice != "" {
		if result.Notice != "" || result.Message != nil {
			return CommandResult{}, status.Error(codes.Internal, "内建命令同时生成了提示和业务消息")
		}
		result.Notice = notice
	}
	if result.Notice != "" && result.Message != nil {
		return CommandResult{}, status.Error(codes.Internal, "内建命令同时生成了提示和业务消息")
	}
	return result, nil
}
