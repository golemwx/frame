package plugins

import (
	"cmp"
	"context"
	"slices"
	"strings"

	sdkframe "github.com/golemwx/sdk/frame"
	"github.com/golemwx/sdk/topic"
	commandtype "github.com/golemwx/sdk/types/command"
	contacttype "github.com/golemwx/sdk/types/contact"
	eventtype "github.com/golemwx/sdk/types/event"
	messagetype "github.com/golemwx/sdk/types/message"
	plugintype "github.com/golemwx/sdk/types/plugin"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
	"google.golang.org/protobuf/proto"
)

// Route 绑定查询时的具体插件记录，调用时重新检查连接与名单
type Route struct {
	ID        string                // 精确插件标识
	Kind      Kind                  // 插件来源
	Priority  int32                 // 查询时计算的有效路由优先级
	Next      bool                  // 查询时计算的消费链继续策略
	Direction messagetype.Direction // 匹配订阅合并后的消息方向
	manager   *Manager              // 调用时复核记录和读取最新名单的管理器
	plugin    *plugin               // 查询时绑定的具体运行记录
}

// Observe 复核连接和名单后投递观察事件
func (route Route) Observe(ctx context.Context, event *eventtype.Event) (err error) {
	client, config, err := route.target()
	if err != nil {
		return err
	}
	defer func() {
		if err != nil {
			route.manager.mu.Lock()
			if route.manager.plugins[route.ID] == route.plugin {
				route.plugin.lastError = "observe: " + status.Code(err).String()
			}
			route.manager.mu.Unlock()
		}
	}()
	if event == nil {
		return status.Error(codes.InvalidArgument, "观察事件不能为空")
	}
	if topic.Match(topic.MessageAll, event.GetTopic()) {
		if event.GetMessage() == nil {
			return status.Error(codes.InvalidArgument, "消息事件缺少消息载荷")
		}
	}
	allowed, err := route.manager.allows(ctx, config, event.GetMessage(), route.manager.owner.Username())
	if err != nil || !allowed {
		return err
	}
	return client.Observe(ctx, event)
}

// Consume 复核连接和名单后返回消费结果
func (route Route) Consume(ctx context.Context, event *eventtype.Event) (handled bool, err error) {
	client, config, err := route.target()
	if err != nil {
		return false, err
	}
	defer func() {
		if err != nil {
			route.manager.mu.Lock()
			if route.manager.plugins[route.ID] == route.plugin {
				route.plugin.lastError = "consume: " + status.Code(err).String()
			}
			route.manager.mu.Unlock()
		}
	}()
	if event == nil {
		return false, status.Error(codes.InvalidArgument, "消费事件不能为空")
	}
	if topic.Match(topic.MessageAll, event.GetTopic()) {
		if event.GetMessage() == nil {
			return false, status.Error(codes.InvalidArgument, "消息事件缺少消息载荷")
		}
	}
	allowed, err := route.manager.allows(ctx, config, event.GetMessage(), route.manager.owner.Username())
	if err != nil || !allowed {
		return false, err
	}
	return client.Consume(ctx, event)
}

// Command 复核连接、名单和真实管理员身份后调用唯一命令入口
func (route Route) Command(ctx context.Context, invocation *commandtype.Invocation) (result CommandResult, err error) {
	if route.plugin != nil && route.plugin.kind == KindBuiltin {
		return route.commandBuiltin(ctx, invocation)
	}
	client, config, err := route.target()
	if err != nil {
		return CommandResult{}, err
	}
	defer func() {
		if err != nil {
			route.manager.mu.Lock()
			if route.manager.plugins[route.ID] == route.plugin {
				route.plugin.lastError = "command: " + status.Code(err).String()
			}
			route.manager.mu.Unlock()
		}
	}()
	if invocation == nil || invocation.GetMessage() == nil {
		return CommandResult{}, status.Error(codes.InvalidArgument, "命令输入和来源消息不能为空")
	}
	owner := route.manager.owner.Username()
	allowed, err := route.manager.allows(ctx, config, invocation.GetMessage(), owner)
	if err != nil {
		return CommandResult{}, err
	}
	if !allowed {
		return CommandResult{}, status.Error(codes.PermissionDenied, "消息发言者不符合插件名单策略")
	}

	// 仅修改本次调用副本，不能将调用方填写的 Owner 当作授权事实
	trusted := proto.CloneOf(invocation)
	trusted.Owner = invocation.GetOwner() && owner != "" && SenderUsername(invocation.GetMessage()) == owner
	text, err := client.Command(ctx, trusted)
	return CommandResult{Notice: text}, err
}

// commandBuiltin 在锁内复核运行记录，在锁外执行已授权的管理命令
func (route Route) commandBuiltin(ctx context.Context, invocation *commandtype.Invocation) (CommandResult, error) {
	manager := route.manager
	if manager == nil || route.plugin == nil || invocation == nil || invocation.GetMessage() == nil {
		return CommandResult{}, status.Error(codes.InvalidArgument, "命令路由、输入和来源消息不能为空")
	}
	manager.mu.RLock()
	valid := !manager.closing && manager.plugins[route.ID] == route.plugin && route.plugin.state == StateEnabled
	manager.mu.RUnlock()
	if !valid {
		return CommandResult{}, status.Error(codes.FailedPrecondition, "插件路由已失效或暂停")
	}
	if err := ctx.Err(); err != nil {
		return CommandResult{}, err
	}
	message := invocation.GetMessage()
	owner := manager.owner.Username()
	if !invocation.GetOwner() || message.GetDirection() != messagetype.DirectionInbound ||
		owner == "" || SenderUsername(message) != owner {
		return CommandResult{}, status.Error(codes.PermissionDenied, "仅管理员可以执行此命令")
	}
	return route.plugin.builtinCommands.Run(ctx, invocation, route.plugin.builtin, manager)
}

// SenderUsername 按消息方向和群资料返回可确认的实际发言者
func SenderUsername(message *messagetype.Message) string {
	if message == nil {
		return ""
	}

	sender := message.GetSender()
	username := sender.GetUsername()
	group := IsChatroom(sender)
	if message.GetDirection() != messagetype.DirectionOutbound && (group || message.GetMember() != nil) {
		return message.GetMember().GetUsername()
	}
	if group {
		return ""
	}
	return username
}

// IsChatroom 通过 SDK 类型、群载荷或 username 判断是否为群联系人
func IsChatroom(contact *contacttype.Contact) bool {
	return contact.GetType() == contacttype.TypeChatroom || contact.GetChatroom() != nil || strings.HasSuffix(contact.GetUsername(), "@chatroom")
}

// Observers 返回按有效优先级和 ID 排序的观察路由
func (manager *Manager) Observers(name string) []Route {
	return manager.routes(name, plugintype.SubscribeModeObserver)
}

// Consumers 返回按有效优先级和 ID 排序的消费路由
func (manager *Manager) Consumers(name string) []Route {
	return manager.routes(name, plugintype.SubscribeModeConsumer)
}

// routes 按订阅模式筛选启用插件，并生成排序后的策略快照
func (manager *Manager) routes(name string, mode plugintype.SubscribeMode) []Route {
	manager.mu.RLock()
	defer manager.mu.RUnlock()

	routes := make([]Route, 0)
	if manager.closing {
		return routes
	}
	for id, record := range manager.plugins {
		if record.state != StateEnabled {
			continue
		}
		var directionMask uint8
		matched := false
		for _, subscription := range record.descriptor.GetSubscriptions() {
			if subscription.GetMode() != mode || !topic.Match(subscription.GetTopic(), name) {
				continue
			}
			matched = true
			directionMask |= subscriptionDirectionMask(subscription.GetDirection())
		}
		if !matched {
			continue
		}

		metadata := record.descriptor.GetMetadata()
		route := Route{
			ID:        id,
			Kind:      record.kind,
			Priority:  metadata.GetPriority(),
			Next:      metadata.GetNext(),
			Direction: directionFromMask(directionMask),
			manager:   manager,
			plugin:    record,
		}
		if config := manager.configs[id]; config != nil {
			if config.Priority != nil {
				route.Priority = *config.Priority
			}
			if config.Next != nil {
				route.Next = *config.Next
			}
		}
		routes = append(routes, route)
	}
	slices.SortFunc(routes, func(left, right Route) int {
		return cmp.Or(cmp.Compare(left.Priority, right.Priority), cmp.Compare(left.ID, right.ID))
	})
	return routes
}

// subscriptionDirectionMask 返回单条订阅允许的入站和出站方向
func subscriptionDirectionMask(direction messagetype.Direction) uint8 {
	const (
		inboundMask  uint8 = 1 << iota // 订阅允许入站消息
		outboundMask                   // 订阅允许出站消息
	)
	switch direction {
	case messagetype.DirectionUnspecified, messagetype.DirectionInbound:
		return inboundMask
	case messagetype.DirectionOutbound:
		return outboundMask
	case messagetype.DirectionMutual:
		return inboundMask | outboundMask
	default:
		return 0
	}
}

// directionFromMask 将匹配订阅合并为 SDK 消息方向
func directionFromMask(mask uint8) messagetype.Direction {
	const (
		inboundMask  uint8 = 1 << 0 // 已匹配入站订阅
		outboundMask uint8 = 1 << 1 // 已匹配出站订阅
	)
	switch mask {
	case inboundMask:
		return messagetype.DirectionInbound
	case outboundMask:
		return messagetype.DirectionOutbound
	case inboundMask | outboundMask:
		return messagetype.DirectionMutual
	default:
		return messagetype.DirectionUnspecified
	}
}

// LookupCommand 查询不带斜杠的主命令或根别名
func (manager *Manager) LookupCommand(root string) (Route, bool) {
	manager.mu.RLock()
	defer manager.mu.RUnlock()

	record := manager.commands[root]
	if manager.closing || record == nil || record.state != StateEnabled {
		return Route{}, false
	}
	metadata := record.descriptor.GetMetadata()
	id := metadata.GetID()
	if manager.plugins[id] != record {
		return Route{}, false
	}
	route := Route{ID: id, Kind: record.kind, Priority: metadata.GetPriority(), Next: metadata.GetNext(), manager: manager, plugin: record}
	if config := manager.configs[id]; record.kind != KindBuiltin && config != nil {
		if config.Priority != nil {
			route.Priority = *config.Priority
		}
		if config.Next != nil {
			route.Next = *config.Next
		}
	}
	return route, true
}

// claimCommands 检查全部主命令与根别名后一次登记占有
func (manager *Manager) claimCommands(id string, record *plugin) error {
	manager.mu.Lock()
	defer manager.mu.Unlock()

	if manager.closing || record == nil || manager.plugins[id] != record {
		return status.Error(codes.FailedPrecondition, "插件运行记录已失效")
	}
	var names []string
	for _, root := range record.descriptor.GetCommands().GetRoots() {
		for _, name := range append([]string{root.GetName()}, root.GetAliases()...) {
			if name == "pm" || name == "cm" || name == "golem" {
				return status.Errorf(codes.AlreadyExists, "命令 %q 为框架保留名称", name)
			}
			if current := manager.commands[name]; current != nil && current != record && current.descriptor.GetMetadata().GetID() != id {
				return status.Errorf(codes.AlreadyExists, "命令 %q 已被其他插件占用", name)
			}
			names = append(names, name)
		}
	}
	for _, name := range names {
		manager.commands[name] = record
	}
	return nil
}

// releaseCommands 仅释放仍指向指定旧记录的命令占有
func (manager *Manager) releaseCommands(record *plugin) {
	manager.mu.Lock()
	defer manager.mu.Unlock()

	for name, current := range manager.commands {
		if current == record {
			delete(manager.commands, name)
		}
	}
}

// target 复核具体记录并返回连接及不含业务表的名单配置副本
func (route Route) target() (*sdkframe.Client, *Config, error) {
	if route.manager == nil || route.plugin == nil {
		return nil, nil, status.Error(codes.FailedPrecondition, "插件路由未绑定运行记录")
	}
	manager := route.manager
	manager.mu.RLock()
	defer manager.mu.RUnlock()

	if manager.closing || manager.plugins[route.ID] != route.plugin || route.plugin.state != StateEnabled || route.plugin.client == nil {
		return nil, nil, status.Error(codes.FailedPrecondition, "插件路由已失效或暂停")
	}
	var snapshot *Config
	if config := manager.configs[route.ID]; config != nil {
		snapshot = &Config{Limits: slices.Clone(config.Limits)}
		if config.LimitMode != nil {
			mode := *config.LimitMode
			snapshot.LimitMode = &mode
		}
	}
	return route.plugin.client, snapshot, nil
}

// allows 通过联系人缓存匹配实际发言者，名单查询错误直接返回调用方
func (manager *Manager) allows(ctx context.Context, config *Config, message *messagetype.Message, owner string) (bool, error) {
	if message == nil {
		return true, nil
	}
	username := SenderUsername(message)
	if owner != "" && username == owner {
		return true, nil
	}
	whitelist := config != nil && config.LimitMode != nil && *config.LimitMode == "whitelist"
	if username == "" || config == nil {
		return !whitelist, nil
	}
	matched := false
	for _, key := range config.Limits {
		contact, err := manager.contacts.Resolve(ctx, key)
		if err != nil {
			return false, err
		}
		matched = matched || contact.GetUsername() == username
	}
	if whitelist {
		return matched, nil
	}
	return !matched, nil
}
