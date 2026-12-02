package plugins

import (
	"context"
	"log/slog"
	"path/filepath"
	"reflect"
	"slices"
	"sync"

	"github.com/go-playground/validator/v10"
	"github.com/golemwx/frame/internal/cache"
	sdkframe "github.com/golemwx/sdk/frame"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
	"google.golang.org/protobuf/proto"
)

// Manager 协调插件配置、运行记录和业务路由
type Manager struct {
	directory string              // 插件部署目录的绝对路径
	services  *sdkframe.Services  // 所有插件共用的 SDK 服务
	logger    *slog.Logger        // 注入的结构化日志
	owner     OwnerSource         // 已绑定管理员身份的查询入口
	contacts  *cache.ContactCache // 名单查询使用的共享联系人缓存
	validate  *validator.Validate // 公共配置结构体校验器

	mu       sync.RWMutex       // 保护内存状态及配置文件读改写，不覆盖 RPC
	configs  map[string]*Config // 按 ID 保存的唯一已接受配置表
	plugins  map[string]*plugin // 按 ID 保存的运行记录与故障诊断
	commands map[string]*plugin // 根名称和别名的占有者
	started  bool               // 是否已经登记目录级启动
	closing  bool               // 是否已经开始关闭
	managing bool               // 是否有控制流程占有全局管理入口

	controlGate  chan struct{}      // 容量一的可取消管理入口，发送令牌占用，接收令牌释放
	cleanupTasks sync.WaitGroup     // 跟踪回调触发的异步清理
	watchCancel  context.CancelFunc // 停止唯一的配置文件轮询任务
	watchDone    chan struct{}      // 配置文件轮询任务的退出通知
	closeDone    chan struct{}      // 首次关闭与清理全部完成的通知
	closeErr     error              // 首次关闭的汇总结果
}

// New 使用绝对插件目录和唯一 SDK 服务构造管理器，不启动插件
func New(directory string, services *sdkframe.Services, options Options) (*Manager, error) {
	// 绝对路径使用标准库判定，构造时不检查部署文件是否存在
	if !filepath.IsAbs(directory) {
		return nil, status.Error(codes.InvalidArgument, "插件目录必须使用绝对路径")
	}
	if services == nil || options.Owner == nil || options.Contacts == nil {
		return nil, status.Error(codes.InvalidArgument, "必须提供 Services、Owner 和 Contacts")
	}
	// 接口不等于 nil 时，仍可能装入 nil 指针等值
	switch owner := reflect.ValueOf(options.Owner); owner.Kind() {
	case reflect.Chan, reflect.Func, reflect.Interface, reflect.Map, reflect.Pointer, reflect.Slice:
		if owner.IsNil() {
			return nil, status.Error(codes.InvalidArgument, "必须提供 Services、Owner 和 Contacts")
		}
	}

	logger := options.Logger
	if logger == nil {
		logger = slog.Default()
	}
	return &Manager{
		directory:   filepath.Clean(directory),
		services:    services,
		logger:      logger,
		owner:       options.Owner,
		contacts:    options.Contacts,
		validate:    validator.New(),
		configs:     make(map[string]*Config),
		plugins:     make(map[string]*plugin),
		commands:    make(map[string]*plugin),
		controlGate: make(chan struct{}, 1),
		closeDone:   make(chan struct{}),
	}, nil
}

// List 按 ID 排序返回安全管理信息副本
func (manager *Manager) List() []Info {
	manager.mu.RLock()
	ids := make([]string, 0, len(manager.plugins))
	for id := range manager.plugins {
		ids = append(ids, id)
	}
	manager.mu.RUnlock()
	slices.Sort(ids)

	// 释放读锁后逐项查询，避免递归加锁；并发卸载的条目跳过
	infos := make([]Info, 0, len(ids))
	for _, id := range ids {
		info, err := manager.Info(id)
		if err == nil {
			infos = append(infos, info)
		}
	}
	return infos
}

// Info 查询精确 ID 的安全管理信息
func (manager *Manager) Info(id string) (Info, error) {
	manager.mu.RLock()
	defer manager.mu.RUnlock()

	record, ok := manager.plugins[id]
	if !ok {
		return Info{}, status.Errorf(codes.NotFound, "插件 %q 未登记", id)
	}
	descriptor := record.descriptor
	metadata := descriptor.GetMetadata()
	info := Info{
		ID:                       id,
		Kind:                     record.kind,
		Metadata:                 proto.CloneOf(metadata),
		Commands:                 proto.CloneOf(descriptor.GetCommands()),
		HasConfig:                descriptor.GetHasConfig(),
		State:                    record.state,
		DesiredEnabled:           true,
		EffectivePriority:        metadata.GetPriority(),
		EffectiveNext:            metadata.GetNext(),
		ConfigPending:            record.pending,
		ConfigSavedButNotApplied: record.savedNotApplied,
		LastOperation:            record.lastOperation,
		LastError:                record.lastError,
	}
	if record.kind != KindBuiltin {
		info.File = filename(id)
	}
	for _, subscription := range descriptor.GetSubscriptions() {
		info.Subscriptions = append(info.Subscriptions, proto.CloneOf(subscription))
	}
	for _, capability := range descriptor.GetCapabilities() {
		info.Capabilities = append(info.Capabilities, proto.CloneOf(capability))
	}
	if config := manager.configs[id]; record.kind != KindBuiltin && config != nil {
		if config.Enabled != nil {
			info.DesiredEnabled = *config.Enabled
		}
		if config.Priority != nil {
			info.EffectivePriority = *config.Priority
		}
		if config.Next != nil {
			info.EffectiveNext = *config.Next
		}
	}
	return info, nil
}
