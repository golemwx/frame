package plugins

import (
	"context"
	"reflect"
	"slices"

	"github.com/pelletier/go-toml/v2"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

// reloadChangedConfig 读取完整部署文件，只处理已登记且配置有差异的外部插件
func (manager *Manager) reloadChangedConfig(ctx context.Context) ([]Result, error) {
	if err := manager.acquire(ctx, ""); err != nil {
		return nil, err
	}
	defer manager.release()

	manager.mu.RLock()
	configs, err := manager.readConfig()
	ids := make([]string, 0)
	if err == nil {
		for id, record := range manager.plugins {
			if record.kind != KindBuiltin && !reflect.DeepEqual(configs[id], manager.configs[id]) {
				ids = append(ids, id)
			}
		}
	}
	manager.mu.RUnlock()
	if err != nil {
		return nil, err
	}
	slices.Sort(ids)

	results := make([]Result, 0, len(ids))
	for _, id := range ids {
		err := ctx.Err()
		if err == nil {
			err = manager.applyConfig(ctx, id, configs[id])
		}
		results = append(results, Result{ID: id, Operation: "reload-config", Error: err})
	}
	return results, nil
}

// applyConfig 在既有管理入口内预检并接受目标配置，不重入 SDK 主动更新回调
func (manager *Manager) applyConfig(ctx context.Context, id string, candidate *Config) (err error) {
	manager.mu.RLock()
	record := manager.plugins[id]
	current := manager.configs[id]
	if record == nil || record.kind == KindBuiltin || record.pending {
		manager.mu.RUnlock()
		return status.Error(codes.FailedPrecondition, "插件不存在或正在主动应用配置")
	}
	state, client := record.state, record.client
	manager.mu.RUnlock()

	// 删除整个段需要重新安装默认配置，故障记录则通过原有启动流程恢复
	if candidate == nil && current != nil || state == StateFailed || state == StateAwaitingConfig {
		if err := manager.closePlugin(ctx, record); err != nil {
			return err
		}
		manager.releaseCommands(record)
		if candidate == nil {
			manager.mu.Lock()
			delete(manager.configs, id)
			manager.mu.Unlock()
		}
		_, err := manager.startPlugin(ctx, id, candidate, "reload-config")
		return err
	}
	if client == nil || state != StateLoaded && state != StateEnabled {
		return status.Error(codes.FailedPrecondition, "插件当前状态不能应用配置")
	}

	enabled := candidate == nil || candidate.Enabled == nil || *candidate.Enabled
	accepted := false
	phase := "check-config"
	defer func() {
		if err == nil {
			return
		}
		if accepted {
			manager.failControl(ctx, id, record, phase, err)
		} else if state == StateLoaded && enabled {
			manager.releaseCommands(record)
		}
		manager.mu.Lock()
		record.lastOperation = "reload-config"
		record.lastError = phase + ": " + status.Code(err).String()
		if accepted {
			record.savedNotApplied = true
		}
		manager.mu.Unlock()
		if ctx.Err() != nil {
			err = ctx.Err()
			return
		}
		err = status.Error(status.Code(err), "插件文件配置未应用："+phase)
	}()

	// Loaded 记录即使预留命令也不会开放路由，预检失败会释放预留
	if enabled {
		phase = "check-commands"
		if err = manager.claimCommands(id, record); err != nil {
			return err
		}
	}
	phase = "check-config"
	hasConfig := record.descriptor.GetHasConfig()
	data := record.descriptor.GetDefaultConfig()
	if candidate != nil && len(candidate.Config) != 0 && !hasConfig {
		return status.Error(codes.InvalidArgument, "插件未声明业务配置")
	}
	changed := false
	if hasConfig {
		if candidate != nil && candidate.Config != nil {
			data, err = toml.Marshal(candidate.Config)
			if err != nil {
				return err
			}
		}
		err = manager.control(ctx, func(request context.Context) error {
			var checkErr error
			changed, checkErr = client.CheckConfig(request, data)
			return checkErr
		})
		if err != nil {
			return err
		}
	}

	manager.mu.Lock()
	err = ctx.Err()
	if err == nil && manager.closing {
		err = status.Error(codes.FailedPrecondition, "插件管理器正在关闭")
	}
	if err == nil {
		if candidate == nil {
			delete(manager.configs, id)
		} else {
			manager.configs[id] = candidate
		}
		accepted = true
		record.lastOperation = "reload-config"
		record.lastError = ""
		record.savedNotApplied = changed || enabled != (state == StateEnabled)
		if record.savedNotApplied {
			record.state = StateApplying
		}
	}
	manager.mu.Unlock()
	if err != nil {
		return err
	}

	if !enabled && state == StateEnabled {
		phase = "disable"
		if err = manager.control(ctx, client.Disable); err != nil {
			return err
		}
	}
	if changed {
		phase = "apply-config"
		if err = manager.control(ctx, func(request context.Context) error { return client.ApplyConfig(request, data) }); err != nil {
			return err
		}
	}
	if enabled && state == StateLoaded {
		phase = "enable"
		if err = manager.control(ctx, client.Enable); err != nil {
			return err
		}
	}
	manager.mu.Lock()
	record.state = StateLoaded
	if enabled {
		record.state = StateEnabled
	}
	record.savedNotApplied = false
	manager.mu.Unlock()
	if !enabled {
		manager.releaseCommands(record)
	}
	return nil
}
