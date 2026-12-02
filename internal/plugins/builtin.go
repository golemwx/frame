package plugins

import (
	"reflect"

	sdkframe "github.com/golemwx/sdk/frame"
	commandtype "github.com/golemwx/sdk/types/command"
	plugintype "github.com/golemwx/sdk/types/plugin"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
	"google.golang.org/protobuf/proto"
)

// RegisterBuiltins 在启动前原子登记两个固定的内建命令插件
func (manager *Manager) RegisterBuiltins(pm, cm BuiltinPlugin) error {
	entries := []struct {
		id         string                 // 固定插件 ID 和根命令
		plugin     BuiltinPlugin          // 内建插件实现
		commands   *builtinCommandSet     // 从声明构造的命令执行器
		descriptor *plugintype.Descriptor // SDK 插件与命令描述
	}{
		{id: "pm", plugin: pm},
		{id: "cm", plugin: cm},
	}

	// 调用插件实现和读取命令声明时不持有 Manager 锁
	for index := range entries {
		if entries[index].plugin == nil {
			return status.Errorf(codes.InvalidArgument, "内建插件 %s 实现不能为空", entries[index].id)
		}
		implementation := reflect.ValueOf(entries[index].plugin)
		switch implementation.Kind() {
		case reflect.Chan, reflect.Func, reflect.Interface, reflect.Map, reflect.Pointer, reflect.Slice:
			if implementation.IsNil() {
				return status.Errorf(codes.InvalidArgument, "内建插件 %s 实现不能为空", entries[index].id)
			}
		}
		metadata := entries[index].plugin.Metadata()
		if metadata == nil || metadata.GetID() == "" {
			return status.Errorf(codes.InvalidArgument, "内建插件 %s 元数据无效", entries[index].id)
		}
		commands, err := newBuiltinCommandSet(entries[index].plugin.Commands())
		if err != nil {
			return status.Errorf(codes.InvalidArgument, "内建插件 %s 命令声明无效", entries[index].id)
		}
		descriptor := &plugintype.Descriptor{
			Metadata: proto.CloneOf(metadata),
			Commands: commands.Schema(),
		}
		roots := descriptor.GetCommands().GetRoots()
		if descriptor.GetMetadata().GetID() != entries[index].id || len(roots) != 1 ||
			roots[0].GetName() != entries[index].id || len(roots[0].GetAliases()) != 0 ||
			roots[0].GetScope() != commandtype.ScopeOwner {
			return status.Errorf(codes.InvalidArgument, "内建插件 %s 必须声明同名管理员命令", entries[index].id)
		}
		entries[index].commands = commands
		entries[index].descriptor = descriptor
	}

	manager.mu.Lock()
	defer manager.mu.Unlock()
	if manager.started || manager.closing || manager.managing {
		return status.Error(codes.FailedPrecondition, "内建插件必须在启动前登记")
	}
	for _, entry := range entries {
		if manager.plugins[entry.id] != nil || manager.commands[entry.id] != nil {
			return status.Errorf(codes.AlreadyExists, "内建插件 %s 已登记或命令名冲突", entry.id)
		}
	}
	for _, entry := range entries {
		record := &plugin{
			kind: KindBuiltin, state: StateEnabled, lastOperation: "register",
			builtin: entry.plugin, builtinCommands: entry.commands,
			descriptor: proto.CloneOf(entry.descriptor),
		}
		manager.plugins[entry.id], manager.commands[entry.id] = record, record
	}
	return nil
}

// newBuiltinCommandSet 使用 SDK Frame 公开的统一命令解析入口
func newBuiltinCommandSet(declaration any) (*builtinCommandSet, error) {
	commands, err := sdkframe.NewCommandSet(declaration)
	if err != nil {
		return nil, err
	}
	return &builtinCommandSet{commands: commands}, nil
}

// isBuiltinID 判断固定内建标识，防止在登记前发起外部管理操作
func isBuiltinID(id string) bool { return id == "pm" || id == "cm" }

// checkExternalID 拒绝空目标和对内建插件的生命周期操作
func checkExternalID(id string) error {
	if isBuiltinID(id) {
		return status.Error(codes.FailedPrecondition, "内建插件不支持此操作")
	}
	if id == "" {
		return status.Error(codes.InvalidArgument, "插件 ID 不能为空")
	}
	return nil
}
