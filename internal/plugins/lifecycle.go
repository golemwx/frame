package plugins

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"runtime"
	"slices"
	"strings"

	sdkframe "github.com/golemwx/sdk/frame"
	"github.com/pelletier/go-toml/v2"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

// Start 准备部署目录和配置，按规范文件名启动插件并隔离单项失败
func (manager *Manager) Start(ctx context.Context) error {
	if err := manager.acquire(ctx, ""); err != nil {
		return err
	}
	defer manager.release()
	manager.mu.RLock()
	started := manager.started
	registered := manager.commands["pm"] != nil && manager.commands["cm"] != nil
	manager.mu.RUnlock()
	if started {
		return status.Error(codes.FailedPrecondition, "插件管理器已经启动")
	}
	if !registered {
		return status.Error(codes.FailedPrecondition, "尚未登记内建插件")
	}

	manager.logger.InfoContext(ctx, "启动插件管理器", "directory", manager.directory, "builtins", "pm,cm")

	// 插件配置与二进制共用部署目录
	if err := os.MkdirAll(manager.directory, 0o755); err != nil {
		return err
	}

	// 创建插件配置文件
	configPath := filepath.Join(manager.directory, "config.toml")
	file, err := os.OpenFile(configPath, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0o600)
	if err == nil {
		if err := file.Close(); err != nil {
			return err
		}
	} else if !errors.Is(err, os.ErrExist) {
		return err
	}

	// 读取配置文件
	manager.mu.Lock()
	configs, err := manager.readConfig()
	if err == nil {
		for _, id := range []string{"pm", "cm"} {
			if configs[id] != nil {
				manager.logger.WarnContext(ctx, "忽略与内建插件同 ID 的部署配置", "plugin", id)
				delete(configs, id)
			}
		}
		manager.configs = configs
	}
	manager.mu.Unlock()
	if err != nil {
		return err
	}

	// 发现插件列表
	ids, err := manager.discover()
	if err != nil {
		return err
	}
	if err := ctx.Err(); err != nil {
		return err
	}

	// 标记生命周期，加载插件
	manager.mu.Lock()
	if manager.closing {
		manager.mu.Unlock()
		return status.Error(codes.FailedPrecondition, "插件管理器正在关闭")
	}
	manager.started = true
	watchCtx, cancelWatch := context.WithCancel(context.Background())
	manager.watchCancel = cancelWatch
	manager.watchDone = make(chan struct{})
	go manager.watchConfig(watchCtx)
	manager.mu.Unlock()

	var enabled, disabled, failed, skipped int
	for _, id := range ids {
		if err := ctx.Err(); err != nil {
			return err
		}
		if isBuiltinID(id) {
			skipped++
			manager.logger.WarnContext(ctx, "跳过与内建插件同 ID 的部署文件", "plugin", id)
			continue
		}

		config := configs[id]
		if _, err := manager.startPlugin(ctx, id, config, "start"); err != nil {
			if ctx.Err() != nil {
				return ctx.Err()
			}
			failed++
			// startPlugin 已过滤插件返回的原始错误，只保留失败阶段和状态码
			failure := status.Convert(err)
			manager.logger.ErrorContext(ctx, "插件启动失败", "plugin", id, "code", failure.Code().String(), "reason", failure.Message())
			continue
		}
		if config != nil && config.Enabled != nil && !*config.Enabled {
			disabled++
			manager.logger.InfoContext(ctx, "插件已加载，未启用", "plugin", id)
		} else {
			enabled++
			manager.logger.InfoContext(ctx, "插件已加载并启用", "plugin", id)
		}
	}
	if err := ctx.Err(); err != nil {
		return err
	}
	manager.logger.InfoContext(ctx, "插件管理器启动完成", "discovered", len(ids), "enabled", enabled,
		"disabled", disabled, "failed", failed, "skipped", skipped)
	return nil
}

// Load 重新读取磁盘目标配置并按精确 ID 创建插件进程
func (manager *Manager) Load(ctx context.Context, id string) (Info, error) {
	if err := checkExternalID(id); err != nil {
		return Info{}, err
	}
	if err := manager.acquire(ctx, id); err != nil {
		return Info{}, err
	}
	defer manager.release()

	manager.mu.RLock()
	record := manager.plugins[id]
	if record != nil && record.client != nil {
		manager.mu.RUnlock()
		return Info{}, status.Error(codes.AlreadyExists, "插件已有进程连接")
	}

	configs, err := manager.readConfig()
	manager.mu.RUnlock()
	if err != nil {
		return Info{}, err
	}

	record, err = manager.startPlugin(ctx, id, configs[id], "load")
	if record == nil {
		return Info{}, err
	}
	info, infoErr := manager.Info(id)
	if infoErr != nil {
		return Info{}, infoErr
	}
	return info, err
}

// Unload 关闭指定插件并清除内存记录，保留二进制和磁盘配置
func (manager *Manager) Unload(ctx context.Context, id string) error {
	if err := checkExternalID(id); err != nil {
		return err
	}
	if err := manager.acquire(ctx, id); err != nil {
		return err
	}
	defer manager.release()

	manager.mu.Lock()
	record := manager.plugins[id]
	if record == nil {
		manager.mu.Unlock()
		return status.Error(codes.NotFound, "插件未登记")
	}
	record.lastOperation = "unload"
	manager.mu.Unlock()
	err := manager.closePlugin(ctx, record)
	manager.releaseCommands(record)
	if err == nil {
		manager.mu.Lock()
		delete(manager.plugins, id)
		delete(manager.configs, id)
		manager.mu.Unlock()
	}
	return err
}

// Reload 关闭已登记的插件进程，再从部署路径启动新进程
func (manager *Manager) Reload(ctx context.Context, id string) error {
	if err := checkExternalID(id); err != nil {
		return err
	}
	if err := manager.acquire(ctx, id); err != nil {
		return err
	}
	defer manager.release()

	manager.mu.Lock()
	previous := manager.plugins[id]
	if previous == nil {
		manager.mu.Unlock()
		return status.Error(codes.NotFound, "插件未登记")
	}
	switch previous.state {
	case StateAwaitingConfig, StateFailed, StateLoaded, StateEnabled:
	default:
		manager.mu.Unlock()
		return status.Error(codes.FailedPrecondition, "插件当前状态不支持重载")
	}
	config := manager.configs[id]
	previous.lastOperation = "reload"
	manager.mu.Unlock()

	// 旧命令占有保留到新描述核对结束，释放时只删除仍指向旧记录的键
	defer manager.releaseCommands(previous)

	if err := manager.closePlugin(ctx, previous); err != nil {
		return err
	}

	_, err := manager.startPlugin(ctx, id, config, "reload")
	return err
}

// startPlugin 共用启动登记、分阶段执行与失败清理，调用方已取得管理入口
func (manager *Manager) startPlugin(ctx context.Context, id string, config *Config, operation string) (record *plugin, err error) {
	// 发布占位之前检查取消，Info 在连接建立期间也能查询启动状态
	if err := ctx.Err(); err != nil {
		return nil, err
	}

	record = &plugin{state: StateStarting, lastOperation: operation}
	manager.mu.Lock()
	manager.plugins[id] = record
	manager.mu.Unlock()

	phase := "open"
	configurationError := false
	defer func() {
		if err == nil {
			return
		}

		// 连接失败时只清理本次创建的记录和命令占有
		if record.client != nil {
			_ = record.client.Close()
		}
		manager.releaseCommands(record)
		manager.mu.Lock()
		record.client = nil
		record.state = StateFailed
		if configurationError {
			record.state = StateAwaitingConfig
		}
		record.lastError = phase + ": " + status.Code(err).String()
		manager.mu.Unlock()
		// 管理结果也不返回插件提供的原始错误，避免配置值进入回复或日志
		if ctx.Err() == nil {
			err = status.Error(status.Code(err), "插件启动失败："+phase)
		} else {
			err = ctx.Err()
		}
	}()

	connected, err := manager.open(ctx, id)
	if err != nil {
		return record, err
	}

	// Open 尚未注册反向服务，Initialize 前必须发布回调绑定的真实记录
	manager.mu.Lock()
	record = connected
	record.state = StateStarting
	record.lastOperation = operation
	manager.plugins[id] = record
	manager.mu.Unlock()

	phase, configurationError, err = manager.preparePlugin(ctx, id, record, config)
	if err != nil {
		return record, err
	}
	phase, err = manager.activatePlugin(ctx, id, record, config)
	return record, err
}

// open 只校验规范文件并建立 SDK 连接，不登记记录或执行后续生命周期
func (manager *Manager) open(ctx context.Context, id string) (*plugin, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}

	// 先检查直属路径及普通可执行属性，禁止链接或路径越界
	name := filename(id)
	if !filepath.IsLocal(name) || filepath.Base(name) != name {
		return nil, status.Error(codes.InvalidArgument, "插件文件必须位于部署目录直属位置")
	}
	path := filepath.Join(manager.directory, name)
	file, err := os.Lstat(path)
	if err != nil {
		return nil, err
	}
	if !file.Mode().IsRegular() || runtime.GOOS != "windows" && file.Mode().Perm()&0o111 == 0 {
		return nil, status.Error(codes.InvalidArgument, "插件文件必须是普通可执行文件")
	}

	// 回调只绑定本次新记录，由 startPlugin 负责发布到 Manager
	record := &plugin{}
	err = manager.control(ctx, func(request context.Context) error {
		var openErr error
		record.client, openErr = sdkframe.Open(request, path, manager.services, manager.callbacks(id, record))
		return openErr
	})
	if err != nil {
		return nil, err
	}
	return record, nil
}

// preparePlugin 核对身份、初始化和预检配置，接受候选后安装业务配置
func (manager *Manager) preparePlugin(ctx context.Context, id string, record *plugin, config *Config) (phase string, configurationError bool, err error) {
	// Describe 读取 Open 已缓存的描述，不重复发起描述 RPC
	client := record.client
	err = manager.control(ctx, func(request context.Context) error {
		descriptor, describeErr := client.Describe(request)
		if describeErr == nil {
			manager.mu.Lock()
			record.descriptor = descriptor
			manager.mu.Unlock()
		}
		return describeErr
	})
	if err != nil {
		return "describe", false, err
	}
	if record.descriptor.GetMetadata().GetID() != id {
		return "describe", false, status.Error(codes.InvalidArgument, "插件声明 ID 与规范文件名不一致")
	}

	// 初始化反向服务后预检当前目标配置
	if err = manager.control(ctx, client.Initialize); err != nil {
		return "initialize", false, err
	}
	hasConfig := record.descriptor.GetHasConfig()
	data := record.descriptor.GetDefaultConfig()
	if config != nil && len(config.Config) != 0 && !hasConfig {
		return "check-config", true, status.Error(codes.InvalidArgument, "插件未声明业务配置")
	}

	if hasConfig {
		if config != nil && config.Config != nil {
			data, err = toml.Marshal(config.Config)
			if err != nil {
				return "check-config", true, err
			}
		} else {
			candidate := Config{}
			if config != nil {
				candidate = *config
			}
			candidate.Config = make(map[string]any)
			if err := toml.Unmarshal(data, &candidate.Config); err != nil {
				return "describe", false, configDecodeError(err)
			}
			if err := manager.writeDefaultConfig(id, candidate.Config); err != nil {
				return "save-config", false, err
			}
			config = &candidate
		}
		err = manager.control(ctx, func(request context.Context) error {
			_, checkErr := client.CheckConfig(request, data)
			return checkErr
		})
		if err != nil {
			configurationError = status.Code(err) == codes.InvalidArgument || status.Code(err) == codes.FailedPrecondition
			return "check-config", configurationError, err
		}
	}

	// 只有配置预检成功且调用仍有效时才接受目标配置
	manager.mu.Lock()
	if err = ctx.Err(); err == nil && manager.closing {
		err = status.Error(codes.FailedPrecondition, "插件管理器正在关闭")
	}
	if err == nil {
		if config == nil {
			delete(manager.configs, id)
		} else {
			manager.configs[id] = config
		}
		record.savedNotApplied = hasConfig
	}
	manager.mu.Unlock()
	if err != nil {
		return "check-config", false, err
	}

	// 预检成功后才安装配置；后续失败也保留已经接受的候选
	if hasConfig {
		if err = manager.control(ctx, func(request context.Context) error { return client.ApplyConfig(request, data) }); err != nil {
			configurationError = status.Code(err) == codes.InvalidArgument || status.Code(err) == codes.FailedPrecondition
			return "apply-config", configurationError, err
		}
		manager.mu.Lock()
		record.savedNotApplied = false
		manager.mu.Unlock()
	}
	return "", false, nil
}

// activatePlugin 加载资源，并按部署策略占有命令、启用和开放路由
func (manager *Manager) activatePlugin(ctx context.Context, id string, record *plugin, config *Config) (phase string, err error) {
	client := record.client
	if err := manager.control(ctx, client.Load); err != nil {
		return "load", err
	}
	manager.mu.Lock()
	record.state = StateLoaded
	manager.mu.Unlock()

	if config == nil || config.Enabled == nil || *config.Enabled {
		if err := manager.claimCommands(id, record); err != nil {
			return "enable", err
		}
		if err := manager.control(ctx, client.Enable); err != nil {
			return "enable", err
		}
		manager.mu.Lock()
		record.state = StateEnabled
		manager.mu.Unlock()
	}
	manager.mu.Lock()
	record.savedNotApplied = false
	manager.mu.Unlock()
	return "", nil
}

// closePlugin 撤下并关闭传入的具体连接，不按 ID 重新选择关闭对象
func (manager *Manager) closePlugin(ctx context.Context, record *plugin) error {
	manager.mu.Lock()
	client := record.client
	enabled := record.state == StateEnabled
	if enabled {
		record.state = StateLoaded
	}
	manager.mu.Unlock()
	if client == nil {
		return nil
	}

	var disableErr error
	if enabled {
		disableErr = manager.control(ctx, client.Disable)
	}
	unloadErr := manager.control(ctx, client.Unload)
	closeErr := client.Close()
	err := errors.Join(disableErr, unloadErr, closeErr)

	code := status.Code(disableErr)
	if disableErr == nil {
		code = status.Code(unloadErr)
	}
	if disableErr == nil && unloadErr == nil {
		code = status.Code(closeErr)
	}
	manager.mu.Lock()
	record.client = nil
	if err != nil {
		record.state = StateFailed
		record.lastError = "close: " + code.String()
	}
	manager.mu.Unlock()
	if err != nil && ctx.Err() == nil {
		return status.Error(code, "关闭插件失败")
	}
	if err != nil && ctx.Err() != nil {
		return ctx.Err()
	}
	return err
}

// discover 仅发现直属规范普通可执行文件，并按文件名顺序返回精确 ID
func (manager *Manager) discover() ([]string, error) {
	entries, err := os.ReadDir(manager.directory)
	if err != nil {
		return nil, err
	}

	ids := make([]string, 0)
	for _, entry := range entries {
		name := entry.Name()
		id, found := strings.CutPrefix(name, "golem-plugin-")
		if !found || id == "" {
			continue
		}
		if runtime.GOOS == "windows" {
			var suffix bool
			id, suffix = strings.CutSuffix(id, ".exe")
			if !suffix || id == "" {
				continue
			}
		}
		file, err := os.Lstat(filepath.Join(manager.directory, name))
		if err != nil {
			return nil, err
		}
		if !file.Mode().IsRegular() || runtime.GOOS != "windows" && file.Mode().Perm()&0o111 == 0 {
			continue
		}
		ids = append(ids, id)
	}
	slices.Sort(ids)
	return ids, nil
}

// filename 根据插件 ID 拼接规范文件名
func filename(id string) string {
	name := "golem-plugin-" + id
	if runtime.GOOS == "windows" {
		name += ".exe"
	}
	return name
}
