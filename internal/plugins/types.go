package plugins

import (
	"log/slog"

	"github.com/golemwx/frame/internal/cache"
	sdkframe "github.com/golemwx/sdk/frame"
	sdkplugin "github.com/golemwx/sdk/plugin"
	capabilitytype "github.com/golemwx/sdk/types/capability"
	commandtype "github.com/golemwx/sdk/types/command"
	messagetype "github.com/golemwx/sdk/types/message"
	plugintype "github.com/golemwx/sdk/types/plugin"
)

// OwnerSource 提供本次运行已绑定的管理员身份
type OwnerSource interface {
	// Username 查询已绑定管理员的 username，尚未绑定时返回空字符串
	Username() string
}

// Options 注入日志、共享管理员身份和联系人缓存
type Options struct {
	Logger   *slog.Logger        // 共用日志，nil 使用 slog.Default
	Owner    OwnerSource         // app 的共享身份对象，构造时必须提供
	Contacts *cache.ContactCache // 名单查询使用的共享联系人缓存
}

// plugin 保存一次插件进程连接的运行状态，由 Manager 单向管理
type plugin struct {
	kind            Kind                   // 插件来源
	builtin         BuiltinPlugin          // 内建插件实现
	builtinCommands *builtinCommandSet     // 从内建插件声明构造的本地命令执行器
	descriptor      *plugintype.Descriptor // SDK 描述，只读保存
	client          *sdkframe.Client       // 当前连接，关闭完成后置 nil
	state           State                  // 实际生命周期状态
	pending         bool                   // 主动更新已保存，等待 SDK 应用完成
	applyHeld       bool                   // BeforeApply 已取得入口，由 AfterApply 释放
	savedNotApplied bool                   // 新配置已保存或接受，尚未成功应用
	lastOperation   string                 // 最近一次管理或配置操作
	lastError       string                 // 不含配置值的最近一次诊断
}

// Kind 区分内建和外部插件来源
type Kind uint8

const (
	KindThirdParty Kind = iota // 未经官方发行清单确认的外部插件
	KindBuiltin                // 由 Frame 启动前注册的内建插件
	KindOfficial               // 匹配官方发行清单的外部插件
)

// CommandResult 保存一次命令待发送的用法提示或业务消息，两者互斥
type CommandResult struct {
	Notice  string               // 帮助或用法提示
	Message *messagetype.Message // 文本或聊天记录的业务载荷
}

// BuiltinPlugin 声明由 Frame 进程内构造的 SDK 插件
type BuiltinPlugin interface {
	sdkplugin.Plugin
	sdkplugin.CommandProvider
}

// State 记录插件最近一次已知的生命周期状态，不代表实时健康
type State uint8

const (
	// StateUnknown 尚未登记生命周期状态
	StateUnknown State = iota
	// StateStarting 正在建立连接、初始化、首次配置或加载
	StateStarting
	// StateLoaded 已加载，尚未启用或已成功停用
	StateLoaded
	// StateEnabled 最近一次 SDK 启用成功，且未被管理流程撤下
	StateEnabled
	// StateApplying 正在应用配置，暂停业务路由
	StateApplying
	// StateAwaitingConfig 初始或默认配置无效，连接已关闭，等待修正
	StateAwaitingConfig
	// StateFailed 加载或生命周期控制失败，连接正在或已经清理
	StateFailed
)

// Info 提供不含业务配置的插件管理快照
type Info struct {
	ID                       string                     // 精确插件标识
	Kind                     Kind                       // 插件来源
	File                     string                     // 根据 ID 推导的规范文件名
	Metadata                 *plugintype.Metadata       // 安全元数据副本
	Subscriptions            []*plugintype.Subscription // 订阅清单副本
	Commands                 *commandtype.Spec          // 命令树副本
	Capabilities             []*capabilitytype.Spec     // 能力声明副本
	HasConfig                bool                       // 是否声明业务配置
	State                    State                      // 最近一次已知生命周期状态
	DesiredEnabled           bool                       // 已接受配置中的期望启用状态
	EffectivePriority        int32                      // 本次查询计算的路由优先级
	EffectiveNext            bool                       // 本次查询计算的消费链继续策略
	ConfigPending            bool                       // 是否等待 SDK 自动应用
	ConfigSavedButNotApplied bool                       // 已接受配置尚未成功应用
	LastOperation            string                     // 最近一次管理或配置操作
	LastError                string                     // 不含配置值的诊断
}

// Result 记录一次批量管理中的单插件结果
type Result struct {
	ID        string // 本次处理的插件标识
	Operation string // 内部配置应用的诊断名称，不是聊天命令
	Error     error  // 单项失败原因，nil 代表该项完成
}
