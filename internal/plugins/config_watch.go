package plugins

import (
	"bytes"
	"context"
	"os"
	"path/filepath"
	"time"
)

const (
	configPollInterval = 100 * time.Millisecond // 完整读取配置文件的轮询间隔
	configMergeWindow  = 300 * time.Millisecond // 连续保存后等待文件稳定的合并窗口
)

// watchConfig 用一个任务检测完整文件内容变化，兼容编辑器原子替换
func (manager *Manager) watchConfig(ctx context.Context) {
	defer close(manager.watchDone)
	ticker := time.NewTicker(configPollInterval)
	defer ticker.Stop()
	timer := time.NewTimer(configMergeWindow)
	defer timer.Stop()
	timer.Stop()

	var previous []byte
	var apply <-chan time.Time
	readable := false
	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			data, err := os.ReadFile(filepath.Join(manager.directory, "config.toml"))
			if err != nil {
				if readable {
					manager.logger.WarnContext(ctx, "插件配置文件暂不可读，保留已接受配置")
				}
				readable = false
				continue
			}
			if readable && bytes.Equal(data, previous) {
				continue
			}
			previous, readable = data, true
			timer.Reset(configMergeWindow)
			apply = timer.C
		case <-apply:
			apply = nil
			results, err := manager.reloadChangedConfig(ctx)
			if ctx.Err() != nil {
				return
			}
			if err != nil {
				manager.logger.WarnContext(ctx, "插件配置文件未应用，保留已接受配置", "reason", err)
			}
			for _, result := range results {
				if result.Error != nil {
					manager.logger.WarnContext(ctx, "插件文件配置未应用", "plugin", result.ID, "reason", result.Error)
				}
			}

			// SDK 主动应用中的目标留给其 worker，稍后复读文件而不占入口等待回调
			manager.mu.RLock()
			pending := false
			for _, record := range manager.plugins {
				pending = pending || record.pending
			}
			manager.mu.RUnlock()
			if pending {
				timer.Reset(configMergeWindow)
				apply = timer.C
			}
		}
	}
}
