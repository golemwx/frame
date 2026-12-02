package plugins

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"testing"

	plugintype "github.com/golemwx/sdk/types/plugin"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

// TestSaveConfigIsolation 验证业务保存保留磁盘其他段和内存已接受的公共字段
func TestSaveConfigIsolation(t *testing.T) {
	manager := newManagerTestManager(t)
	if err := startTestManager(t, manager); err != nil {
		t.Fatal(err)
	}
	priority := int32(7)
	manager.configs["plugin"] = &Config{Priority: &priority}
	record := &plugin{descriptor: &plugintype.Descriptor{HasConfig: true}, state: StateEnabled}
	manager.plugins["plugin"] = record
	disk := "[plugin]\npriority = 99\n[plugin.config]\ntoken = 'old'\n[other]\nenabled = false\n"
	if err := os.WriteFile(filepath.Join(manager.directory, "config.toml"), []byte(disk), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := manager.callbacks("plugin", record).SaveConfig(t.Context(), []byte("token = 'new'")); err != nil {
		t.Fatal(err)
	}
	if !record.pending || !record.savedNotApplied || *manager.configs["plugin"].Priority != 7 || manager.configs["plugin"].Config["token"] != "new" {
		t.Fatal("业务保存不应接受磁盘中人工修改的公共字段")
	}
	configs, err := manager.readConfig()
	if err != nil || *configs["plugin"].Priority != 99 || *configs["other"].Enabled || configs["plugin"].Config["token"] != "new" {
		t.Fatalf("业务保存没有保留磁盘其他字段: %v", err)
	}
	if err := manager.saveConfig(t.Context(), "plugin", record, []byte("token = 'again'")); status.Code(err) != codes.FailedPrecondition {
		t.Fatalf("pending 保存应拒绝: %v", err)
	}
	if err := manager.beforeApply(t.Context(), "plugin", record); err != nil {
		t.Fatal(err)
	}
	if record.state != StateApplying || !record.applyHeld || !manager.managing {
		t.Fatal("应用前应暂停路由并持有管理入口")
	}
	manager.afterApply("plugin", record, nil)
	if record.state != StateEnabled || record.pending || record.applyHeld || record.savedNotApplied || manager.managing || len(manager.controlGate) != 0 {
		t.Fatal("应用完成后应恢复状态并释放入口")
	}
}

// TestCallbacksCancellation 验证失败通知不释放他人的入口、旧回调不能保存新记录
func TestCallbacksCancellation(t *testing.T) {
	manager := newManagerTestManager(t)
	if err := startTestManager(t, manager); err != nil {
		t.Fatal(err)
	}
	record := &plugin{descriptor: &plugintype.Descriptor{HasConfig: true}, state: StateEnabled, pending: true}
	manager.plugins["plugin"] = record
	if err := manager.acquire(t.Context(), ""); err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithCancel(t.Context())
	cancel()
	err := manager.beforeApply(ctx, "plugin", record)
	if !errors.Is(err, context.Canceled) {
		t.Fatalf("worker 等待应可取消: %v", err)
	}
	manager.afterApply("plugin", record, err)
	manager.mu.RLock()
	occupied := manager.managing && len(manager.controlGate) == 1
	manager.mu.RUnlock()
	if !occupied {
		t.Fatal("未取得入口的 AfterApply 释放了其他管理流程的入口")
	}
	manager.release()
	manager.cleanupTasks.Wait()
	manager.mu.Lock()
	manager.plugins["plugin"] = &plugin{state: StateEnabled}
	manager.mu.Unlock()
	if err := manager.saveConfig(t.Context(), "plugin", record, []byte("token = 'stale'")); status.Code(err) != codes.FailedPrecondition {
		t.Fatalf("旧回调应拒绝: %v", err)
	}
}
