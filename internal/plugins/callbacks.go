package plugins

import (
	"context"

	sdkframe "github.com/golemwx/sdk/frame"
	"github.com/pelletier/go-toml/v2"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

// callbacks 将配置通知绑定到本次连接的具体记录
func (manager *Manager) callbacks(id string, record *plugin) sdkframe.Callbacks {
	return sdkframe.Callbacks{
		SaveConfig: func(ctx context.Context, data []byte) error {
			return manager.saveConfig(ctx, id, record, data)
		},
		BeforeApply: func(ctx context.Context) error {
			return manager.beforeApply(ctx, id, record)
		},
		AfterApply: func(err error) {
			manager.afterApply(id, record, err)
		},
	}
}

// saveConfig 只保存所属插件的业务表，不等待管理入口或自动应用
func (manager *Manager) saveConfig(ctx context.Context, id string, record *plugin, data []byte) (err error) {
	if err := ctx.Err(); err != nil {
		return err
	}
	business := make(map[string]any)
	if err := toml.Unmarshal(data, &business); err != nil {
		return configDecodeError(err)
	}
	manager.mu.Lock()
	defer manager.mu.Unlock()
	if err := ctx.Err(); err != nil {
		return err
	}
	if manager.closing || manager.managing || record == nil || manager.plugins[id] != record ||
		record.state != StateEnabled || record.pending || !record.descriptor.GetHasConfig() {
		return status.Error(codes.FailedPrecondition, "插件当前不能保存业务配置")
	}
	record.pending = true
	defer func() {
		if err != nil {
			record.pending = false
		}
	}()

	diskConfigs, err := manager.readConfig()
	if err != nil {
		return err
	}
	if diskConfigs[id] == nil {
		diskConfigs[id] = &Config{}
	}
	diskConfigs[id].Config = business
	if err := manager.writeConfig(diskConfigs); err != nil {
		return err
	}
	accepted := Config{}
	if current := manager.configs[id]; current != nil {
		accepted = *current
	}
	accepted.Config = business
	manager.configs[id] = &accepted
	record.savedNotApplied = true
	record.lastOperation = "update-config"
	return nil
}

// beforeApply 由 SDK worker 取得入口，持有到对应的应用完成通知
func (manager *Manager) beforeApply(ctx context.Context, id string, record *plugin) error {
	manager.mu.RLock()
	closing := manager.closing
	manager.mu.RUnlock()
	if closing {
		return status.Error(codes.FailedPrecondition, "插件管理器正在关闭")
	}
	select {
	case manager.controlGate <- struct{}{}:
	case <-ctx.Done():
		return ctx.Err()
	}
	manager.mu.Lock()
	err := ctx.Err()
	if err == nil {
		if manager.closing || record == nil || manager.plugins[id] != record || !record.pending {
			err = status.Error(codes.FailedPrecondition, "插件配置应用记录已失效")
		} else {
			manager.managing = true
			record.applyHeld = true
			record.state = StateApplying
		}
	}
	manager.mu.Unlock()
	if err != nil {
		<-manager.controlGate
	}
	return err
}

// afterApply 更新本次应用结果，失败清理由独立任务完成以免 SDK worker 等待自身
func (manager *Manager) afterApply(id string, record *plugin, err error) {
	manager.mu.Lock()
	held := record.applyHeld
	record.applyHeld = false
	record.pending = false
	current := manager.plugins[id] == record
	cleanup := current && err != nil && !manager.closing
	if current {
		if err != nil {
			record.state = StateFailed
			record.savedNotApplied = true
			record.lastError = "update-config: " + status.Code(err).String()
		} else {
			record.savedNotApplied = false
			record.lastError = ""
			if !manager.closing {
				record.state = StateEnabled
			}
		}
	}
	// 登记与 closing 检查共用 mu，关闭开始后不会再增加清理任务
	if cleanup {
		manager.cleanupTasks.Add(1)
	}
	manager.mu.Unlock()
	if held {
		manager.release()
	}
	if cleanup {
		go func() {
			defer manager.cleanupTasks.Done()
			manager.cleanup(id, record)
		}()
	}
}

// cleanup 在独立任务中关闭故障旧记录，不操作同 ID 的替换记录
func (manager *Manager) cleanup(id string, record *plugin) {
	ctx, cancel := context.WithTimeout(context.Background(), controlTimeout)
	defer cancel()
	if err := manager.acquire(ctx, id); err != nil {
		return
	}
	defer manager.release()
	manager.mu.RLock()
	current := manager.plugins[id] == record && record.client != nil
	manager.mu.RUnlock()
	if !current {
		return
	}
	_ = manager.closePlugin(ctx, record)
	manager.releaseCommands(record)
}
