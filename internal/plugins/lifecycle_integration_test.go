//go:build integration

package plugins

import (
	"context"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/golemwx/frame/internal/cache"
	sdkframe "github.com/golemwx/sdk/frame"
	commandtype "github.com/golemwx/sdk/types/command"
	contacttype "github.com/golemwx/sdk/types/contact"
	messagetype "github.com/golemwx/sdk/types/message"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

// TestLifecycleRPC 使用真实子进程验证完整加载、卸载、故障恢复及自动配置回调
func TestLifecycleRPC(t *testing.T) {
	id := fmt.Sprintf("life-%d", time.Now().UnixNano())
	binary := filepath.Join(t.TempDir(), filename(id))
	buildCtx, stopBuild := context.WithTimeout(t.Context(), time.Minute)
	defer stopBuild()
	build := exec.CommandContext(buildCtx, "go", "build", "-ldflags", "-X main.fixtureID="+id, "-o", binary, "./testdata/lifecycle")
	if output, err := build.CombinedOutput(); err != nil {
		t.Fatalf("构建生命周期测试插件失败: %v\n%s", err, output)
	}
	invocation := &commandtype.Invocation{Raw: "life-inspect", Message: &messagetype.Message{
		Sender: &contacttype.Contact{Username: "alice"}, Direction: messagetype.DirectionInbound,
	}}

	t.Run("open 只建立连接不登记运行记录", func(t *testing.T) {
		manager, _ := newLifecycleTestManager(t, binary, id, &Config{Config: map[string]any{"token": "open-only"}})
		record, err := manager.open(t.Context(), id)
		if err != nil {
			t.Fatal(err)
		}
		if record.client == nil {
			t.Fatal("open 应返回已连接的 SDK Client")
		}
		t.Cleanup(func() { _ = record.client.Close() })
		if record.descriptor != nil || manager.plugins[id] != nil {
			t.Fatal("open 应只返回新连接，不登记 Manager 记录或读取 Descriptor")
		}
	})

	t.Run("禁用加载与卸载后重读配置", func(t *testing.T) {
		disabled := false
		manager, recorder := newLifecycleTestManager(t, binary, id, &Config{Enabled: &disabled, Config: map[string]any{"token": "first"}})
		if err := manager.Start(t.Context()); err != nil {
			t.Fatal(err)
		}
		info, err := manager.Info(id)
		if err != nil || info.State != StateLoaded || info.DesiredEnabled {
			t.Fatalf("禁用配置应只加载: %+v, %v", info, err)
		}
		if _, found := manager.LookupCommand("life-inspect"); found {
			t.Fatal("未启用插件不能提供命令")
		}
		if _, err := manager.Load(t.Context(), id); status.Code(err) != codes.AlreadyExists {
			t.Fatalf("已有连接的 Load 应拒绝: %v", err)
		}
		if err := manager.Unload(t.Context(), id); err != nil {
			t.Fatal(err)
		}
		if _, err := manager.Info(id); status.Code(err) != codes.NotFound || manager.configs[id] != nil {
			t.Fatal("成功卸载应清除内存记录")
		}
		if _, err := os.Stat(filepath.Join(manager.directory, filename(id))); err != nil {
			t.Fatal("卸载不应删除二进制")
		}
		configs, err := manager.readConfig()
		if err != nil || configs[id].Config["token"] != "first" {
			t.Fatalf("卸载不应删除磁盘配置: %v", err)
		}
		if err := manager.writeConfig(map[string]*Config{id: {Config: map[string]any{"token": "fresh"}}}); err != nil {
			t.Fatal(err)
		}
		info, err = manager.Load(t.Context(), id)
		if err != nil || info.State != StateEnabled {
			t.Fatalf("重新 Load 应读取磁盘并启用: %+v, %v", info, err)
		}
		route, found := manager.LookupCommand("life-inspect")
		if !found {
			t.Fatal("启用后应登记命令")
		}
		if _, err := route.Command(t.Context(), invocation); err != nil {
			t.Fatal(err)
		}
		expectLifecycleReport(t, recorder, "inspect:fresh:0")
		if err := manager.Unload(t.Context(), id); err != nil {
			t.Fatal(err)
		}
		if _, err := route.Command(t.Context(), invocation); status.Code(err) != codes.FailedPrecondition {
			t.Fatalf("卸载后的旧句柄应失效: %v", err)
		}
		if err := manager.Unload(t.Context(), id); status.Code(err) != codes.NotFound {
			t.Fatalf("重复卸载应返回 NotFound: %v", err)
		}
	})

	t.Run("单项启动失败隔离", func(t *testing.T) {
		manager, _ := newLifecycleTestManager(t, binary, id, &Config{Config: map[string]any{"token": "valid"}})
		if err := os.WriteFile(filepath.Join(manager.directory, filename("a-broken")), []byte("invalid executable"), 0o700); err != nil {
			t.Fatal(err)
		}
		if err := manager.Start(t.Context()); err != nil {
			t.Fatal(err)
		}
		broken, _ := manager.Info("a-broken")
		working, _ := manager.Info(id)
		if broken.State != StateFailed || !strings.HasPrefix(broken.LastError, "open: ") || working.State != StateEnabled {
			t.Fatalf("单项失败影响了其他插件: broken=%+v working=%+v", broken, working)
		}
	})

	t.Run("文件身份不一致关闭本次连接", func(t *testing.T) {
		manager, _ := newLifecycleTestManager(t, binary, id, &Config{})
		if err := os.Rename(filepath.Join(manager.directory, filename(id)), filepath.Join(manager.directory, filename("mismatch"))); err != nil {
			t.Fatal(err)
		}
		if err := manager.Start(t.Context()); err != nil {
			t.Fatal(err)
		}
		info, _ := manager.Info("mismatch")
		if info.State != StateFailed || !strings.HasPrefix(info.LastError, "describe: ") ||
			info.Metadata.GetID() != id || manager.plugins["mismatch"].client != nil {
			t.Fatalf("身份不符应关闭并留诊断: %+v", info)
		}
	})

	t.Run("预检失败保留已接受配置", func(t *testing.T) {
		accepted := &Config{Config: map[string]any{"token": "accepted", "fail_load": true}}
		manager, _ := newLifecycleTestManager(t, binary, id, accepted)
		if err := manager.Start(t.Context()); err != nil {
			t.Fatal(err)
		}
		info, _ := manager.Info(id)
		if info.State != StateFailed || !strings.HasPrefix(info.LastError, "load: ") || strings.Contains(info.LastError, "secret") {
			t.Fatalf("加载失败应保留安全诊断: %+v", info)
		}
		if err := manager.writeConfig(map[string]*Config{id: {Config: map[string]any{"count": int64(2)}}}); err != nil {
			t.Fatal(err)
		}
		info, err := manager.Load(t.Context(), id)
		if status.Code(err) != codes.InvalidArgument || info.State != StateAwaitingConfig ||
			!strings.HasPrefix(info.LastError, "check-config: ") || manager.configs[id].Config["token"] != "accepted" {
			t.Fatalf("预检失败不能接受候选: %+v, %v", info, err)
		}
		if err := manager.writeConfig(map[string]*Config{id: {Config: map[string]any{"token": "repaired"}}}); err != nil {
			t.Fatal(err)
		}
		info, err = manager.Load(t.Context(), id)
		if err != nil || info.State != StateEnabled || info.ConfigSavedButNotApplied {
			t.Fatalf("修复配置后应可以重新加载: %+v, %v", info, err)
		}
	})

	t.Run("启用失败保留阶段诊断", func(t *testing.T) {
		manager, _ := newLifecycleTestManager(t, binary, id, &Config{Config: map[string]any{
			"token": "enable-failure", "fail_enable": true,
		}})
		if err := manager.Start(t.Context()); err != nil {
			t.Fatal(err)
		}
		info, err := manager.Info(id)
		if err != nil || info.State != StateFailed || !strings.HasPrefix(info.LastError, "enable: ") ||
			strings.Contains(info.LastError, "secret") {
			t.Fatalf("启用失败应保留阶段诊断: %+v, %v", info, err)
		}
		if _, found := manager.LookupCommand("life-inspect"); found {
			t.Fatal("启用失败的插件不能保留命令占有")
		}
	})

	t.Run("卸载失败与故障重载使用已接受配置", func(t *testing.T) {
		manager, recorder := newLifecycleTestManager(t, binary, id, &Config{Config: map[string]any{"token": "accepted", "fail_unload": true}})
		if err := manager.Start(t.Context()); err != nil {
			t.Fatal(err)
		}
		oldRoute, _ := manager.LookupCommand("life-inspect")
		if err := manager.Reload(t.Context(), id); status.Code(err) != codes.FailedPrecondition {
			t.Fatalf("当前方案限制正常运行记录的 Reload: %v", err)
		}
		if err := manager.writeConfig(map[string]*Config{id: {Config: map[string]any{"token": "disk"}}}); err != nil {
			t.Fatal(err)
		}
		if err := manager.Unload(t.Context(), id); err == nil || strings.Contains(err.Error(), "secret") {
			t.Fatalf("卸载失败应返回安全错误: %v", err)
		}
		failed, _ := manager.Info(id)
		if failed.State != StateFailed || manager.plugins[id].client != nil || manager.configs[id] == nil {
			t.Fatalf("卸载失败应保留故障记录和配置: %+v", failed)
		}
		if err := manager.Reload(t.Context(), id); err != nil {
			t.Fatal(err)
		}
		route, found := manager.LookupCommand("life-inspect")
		if !found || route.plugin == oldRoute.plugin {
			t.Fatal("故障重载应创建新记录并重新登记命令")
		}
		if _, err := route.Command(t.Context(), invocation); err != nil {
			t.Fatal(err)
		}
		expectLifecycleReport(t, recorder, "inspect:accepted:0")
		if _, err := oldRoute.Command(t.Context(), invocation); status.Code(err) != codes.FailedPrecondition {
			t.Fatalf("旧句柄不能转绑重载后的连接: %v", err)
		}
	})

	t.Run("启动取消停止后续插件", func(t *testing.T) {
		manager, recorder := newLifecycleTestManager(t, binary, id, &Config{Config: map[string]any{"token": "waiting", "wait_load": true}})
		if err := os.WriteFile(filepath.Join(manager.directory, filename("z-later")), []byte("invalid executable"), 0o700); err != nil {
			t.Fatal(err)
		}
		ctx, cancel := context.WithCancel(t.Context())
		defer cancel()
		done := make(chan error, 1)
		go func() { done <- manager.Start(ctx) }()
		expectLifecycleReport(t, recorder, "load:waiting")
		cancel()
		select {
		case err := <-done:
			if !errors.Is(err, context.Canceled) {
				t.Fatalf("Start 应返回取消: %v", err)
			}
		case <-time.After(5 * time.Second):
			t.Fatal("启动取消未完成")
		}
		if !manager.started || manager.plugins["z-later"] != nil || manager.plugins[id].client != nil {
			t.Fatal("取消后应保留启动登记、关闭失败连接并停止后续启动")
		}
	})

	for _, fail := range []bool{false, true} {
		t.Run(fmt.Sprintf("命令内配置更新失败=%v", fail), func(t *testing.T) {
			manager, recorder := newLifecycleTestManager(t, binary, id, &Config{Config: map[string]any{"token": "update", "fail_update": fail}})
			if err := manager.Start(t.Context()); err != nil {
				t.Fatal(err)
			}
			route, found := manager.LookupCommand("life-update")
			if !found {
				t.Fatal("主动更新命令未登记")
			}
			ctx, cancel := context.WithTimeout(t.Context(), 5*time.Second)
			defer cancel()
			if _, err := route.Command(ctx, &commandtype.Invocation{Raw: "life-update", Message: invocation.Message}); err != nil {
				t.Fatalf("命令内 Update 不应等待自身退出: %v", err)
			}
			waitLifecycleTest(t, func() bool {
				manager.mu.RLock()
				defer manager.mu.RUnlock()
				record := manager.plugins[id]
				if fail {
					return record.state == StateFailed && !record.pending && record.client == nil
				}
				return record.state == StateEnabled && !record.pending && !record.savedNotApplied
			})
			configs, err := manager.readConfig()
			if err != nil || configs[id].Config["count"] != int64(1) {
				t.Fatalf("主动更新未持久化: %v", err)
			}
			if fail {
				if _, found := manager.LookupCommand("life-update"); found {
					t.Fatal("应用失败清理后不能保留可调用命令")
				}
				info, _ := manager.Info(id)
				if !info.ConfigSavedButNotApplied || strings.Contains(info.LastError, "secret") {
					t.Fatalf("应用失败应保留安全诊断及配置待应用标记: %+v", info)
				}
			} else {
				route, _ = manager.LookupCommand("life-inspect")
				if _, err := route.Command(t.Context(), invocation); err != nil {
					t.Fatal(err)
				}
				expectLifecycleReport(t, recorder, "inspect:update:1")
			}
		})
	}
}

// newLifecycleTestManager 在独立目录装配真实二进制、共享服务和部署文件
func newLifecycleTestManager(t *testing.T, binary, id string, config *Config) (*Manager, *routeRecorder) {
	t.Helper()
	directory := t.TempDir()
	data, err := os.ReadFile(binary)
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(directory, filename(id)), data, 0o700); err != nil {
		t.Fatal(err)
	}
	recorder := &routeRecorder{id: id, values: make(chan string, 128)}
	services, err := sdkframe.NewServices(recorder)
	if err != nil {
		t.Fatal(err)
	}
	manager, err := New(directory, services, Options{
		Owner: &managerTestOwner{}, Contacts: cache.NewContactCache(),
	})
	if err != nil {
		t.Fatal(err)
	}
	recorder.manager = manager
	if err := manager.writeConfig(map[string]*Config{id: config}); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		manager.mu.Lock()
		manager.closing = true
		clients := make([]*sdkframe.Client, 0)
		for _, record := range manager.plugins {
			if record.client != nil {
				clients = append(clients, record.client)
			}
		}
		manager.mu.Unlock()
		for _, client := range clients {
			_ = client.Close()
		}
		manager.cleanupTasks.Wait()
	})
	return manager, recorder
}

// expectLifecycleReport 等待真实反向 RPC 回报，忽略同进程其他生命周期通知
func expectLifecycleReport(t *testing.T, recorder *routeRecorder, expected string) {
	t.Helper()
	ctx, cancel := context.WithTimeout(t.Context(), 5*time.Second)
	defer cancel()
	for {
		select {
		case actual := <-recorder.values:
			if actual == expected {
				return
			}
		case <-ctx.Done():
			t.Fatalf("未收到子进程回报 %q", expected)
		}
	}
}

// waitLifecycleTest 有界等待 SDK 异步应用及清理完成
func waitLifecycleTest(t *testing.T, condition func() bool) {
	t.Helper()
	ctx, cancel := context.WithTimeout(t.Context(), 5*time.Second)
	defer cancel()
	ticker := time.NewTicker(5 * time.Millisecond)
	defer ticker.Stop()
	for !condition() {
		select {
		case <-ticker.C:
		case <-ctx.Done():
			t.Fatal("异步生命周期状态未在期限内完成")
		}
	}
}
