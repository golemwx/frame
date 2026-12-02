//go:build integration

package plugins

import (
	"context"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	commandtype "github.com/golemwx/sdk/types/command"
	contacttype "github.com/golemwx/sdk/types/contact"
	messagetype "github.com/golemwx/sdk/types/message"
	"github.com/pelletier/go-toml/v2"
)

// TestConfigWatchRPC 使用临时目录和真实插件验证文件监听、独立应用与主动更新去重
func TestConfigWatchRPC(t *testing.T) {
	id := fmt.Sprintf("watch-%d", time.Now().UnixNano())
	otherID := id + "-other"
	binaries := make(map[string]string)
	for _, pluginID := range []string{id, otherID} {
		binary := filepath.Join(t.TempDir(), filename(pluginID))
		buildCtx, cancel := context.WithTimeout(t.Context(), time.Minute)
		build := exec.CommandContext(buildCtx, "go", "build", "-ldflags", "-X main.fixtureID="+pluginID, "-o", binary, "./testdata/lifecycle")
		output, err := build.CombinedOutput()
		cancel()
		if err != nil {
			t.Fatalf("构建配置监听测试插件失败: %v\n%s", err, output)
		}
		binaries[pluginID] = binary
	}
	t.Chdir(t.TempDir())
	invocation := &commandtype.Invocation{Raw: "life-inspect", Message: &messagetype.Message{
		Sender: &contacttype.Contact{Username: "alice"}, Direction: messagetype.DirectionInbound,
	}}

	t.Run("原子替换和公共策略不重启进程", func(t *testing.T) {
		manager, recorder := newLifecycleTestManager(t, binaries[id], id, &Config{Config: map[string]any{"token": "initial"}})
		if _, err := manager.contacts.Apply(&contacttype.Contact{Username: "alice"}); err != nil {
			t.Fatal(err)
		}
		if err := startTestManager(t, manager); err != nil {
			t.Fatal(err)
		}
		client := manager.plugins[id].client
		priority, next, mode := int32(0), false, "whitelist"
		candidate := &Config{Priority: &priority, Next: &next, LimitMode: &mode,
			Limits: []string{"alice"}, Config: map[string]any{"token": "atomic"}}
		data, err := toml.Marshal(map[string]*Config{id: candidate, "unregistered": {}})
		if err != nil {
			t.Fatal(err)
		}
		temporary := filepath.Join(manager.directory, "editor.tmp")
		if err := os.WriteFile(temporary, data, 0o600); err != nil {
			t.Fatal(err)
		}
		if err := os.Rename(temporary, filepath.Join(manager.directory, "config.toml")); err != nil {
			t.Fatal(err)
		}
		waitLifecycleTest(t, func() bool {
			manager.mu.RLock()
			defer manager.mu.RUnlock()
			return manager.configs[id].Config["token"] == "atomic" && manager.plugins[id].state == StateEnabled
		})
		info, err := manager.Info(id)
		if err != nil || info.EffectivePriority != 0 || info.EffectiveNext || info.ConfigSavedButNotApplied {
			t.Fatalf("文件配置未发布公共策略: %+v, %v", info, err)
		}
		if manager.plugins[id].client != client || len(manager.List()) != 3 {
			t.Fatal("配置变化不应重建进程或启动仅有配置段的插件")
		}
		route, _ := manager.LookupCommand("life-inspect")
		if _, err := route.Command(t.Context(), invocation); err != nil {
			t.Fatal(err)
		}
		expectLifecycleReport(t, recorder, "inspect:atomic:0")

		// 仅修改公共字段应原地更新，SDK 不需要重新加载资源
		candidate = &Config{Priority: &priority, Config: map[string]any{"token": "atomic"}}
		if err := manager.writeConfig(map[string]*Config{id: candidate}); err != nil {
			t.Fatal(err)
		}
		waitLifecycleTest(t, func() bool {
			manager.mu.RLock()
			defer manager.mu.RUnlock()
			return manager.configs[id].LimitMode == nil
		})
		assertNoLifecycleReport(t, recorder, "load:", 600*time.Millisecond)
		if err := manager.Close(t.Context()); err != nil {
			t.Fatal(err)
		}
		select {
		case <-manager.watchDone:
		default:
			t.Fatal("Close 返回后配置监听任务仍未退出")
		}
	})

	t.Run("坏文件和暂时缺失保留原配置", func(t *testing.T) {
		manager, recorder := newLifecycleTestManager(t, binaries[id], id, &Config{Config: map[string]any{"token": "kept"}})
		if err := startTestManager(t, manager); err != nil {
			t.Fatal(err)
		}
		path := filepath.Join(manager.directory, "config.toml")
		broken := []byte("[broken\ntoken = 'secret-config-value'\n")
		if err := os.WriteFile(path, broken, 0o600); err != nil {
			t.Fatal(err)
		}
		time.Sleep(600 * time.Millisecond)
		actual, err := os.ReadFile(path)
		if err != nil || string(actual) != string(broken) {
			t.Fatalf("坏配置不应被改写: %v", err)
		}
		if err := os.Remove(path); err != nil {
			t.Fatal(err)
		}
		time.Sleep(600 * time.Millisecond)
		route, found := manager.LookupCommand("life-inspect")
		if !found {
			t.Fatal("坏文件或临时缺失撤下了原有路由")
		}
		if _, err := route.Command(t.Context(), invocation); err != nil {
			t.Fatal(err)
		}
		expectLifecycleReport(t, recorder, "inspect:kept:0")
		if err := manager.writeConfig(map[string]*Config{id: {Config: map[string]any{"token": "restored"}}}); err != nil {
			t.Fatal(err)
		}
		waitLifecycleTest(t, func() bool {
			manager.mu.RLock()
			defer manager.mu.RUnlock()
			return manager.configs[id].Config["token"] == "restored" && manager.plugins[id].state == StateEnabled
		})
	})

	t.Run("单项预检失败不阻断其他插件并支持故障恢复", func(t *testing.T) {
		disabled := false
		manager, recorder := newLifecycleTestManager(t, binaries[id], id, &Config{Enabled: &disabled, Config: map[string]any{"token": "old"}})
		other, err := os.ReadFile(binaries[otherID])
		if err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(manager.directory, filename(otherID)), other, 0o700); err != nil {
			t.Fatal(err)
		}
		if err := manager.writeConfig(map[string]*Config{
			id:      {Enabled: &disabled, Config: map[string]any{"token": "old"}},
			otherID: {Enabled: &disabled, Config: map[string]any{"token": "other-old"}},
		}); err != nil {
			t.Fatal(err)
		}
		if err := startTestManager(t, manager); err != nil {
			t.Fatal(err)
		}
		if err := manager.writeConfig(map[string]*Config{
			id:      {Enabled: &disabled, Config: map[string]any{"token": ""}},
			otherID: {Enabled: &disabled, Config: map[string]any{"token": "other-new"}},
		}); err != nil {
			t.Fatal(err)
		}
		expectLifecycleReport(t, recorder, "load:other-new")
		info, _ := manager.Info(id)
		if info.State != StateLoaded || !strings.HasPrefix(info.LastError, "check-config:") || info.ConfigSavedButNotApplied {
			t.Fatalf("预检拒绝应保留已加载状态并单独诊断: %+v", info)
		}
		manager.mu.RLock()
		kept := manager.configs[id].Config["token"] == "old"
		manager.mu.RUnlock()
		if !kept {
			t.Fatal("预检失败提前接受了候选配置")
		}
		if err := manager.writeConfig(map[string]*Config{
			id:      {Enabled: &disabled, Config: map[string]any{"token": "accepted", "fail_load": true}},
			otherID: {Enabled: &disabled, Config: map[string]any{"token": "other-new"}},
		}); err != nil {
			t.Fatal(err)
		}
		waitLifecycleTest(t, func() bool {
			info, _ := manager.Info(id)
			return info.State == StateFailed && info.ConfigSavedButNotApplied
		})
		if err := manager.writeConfig(map[string]*Config{
			id:      {Enabled: &disabled, Config: map[string]any{"token": "recovered"}},
			otherID: {Enabled: &disabled, Config: map[string]any{"token": "other-new"}},
		}); err != nil {
			t.Fatal(err)
		}
		waitLifecycleTest(t, func() bool {
			info, _ := manager.Info(id)
			return info.State == StateLoaded && !info.ConfigSavedButNotApplied && info.LastError == ""
		})
	})

	t.Run("连续保存合并并独立切换启用策略", func(t *testing.T) {
		manager, recorder := newLifecycleTestManager(t, binaries[id], id, &Config{Config: map[string]any{"token": "initial"}})
		if err := startTestManager(t, manager); err != nil {
			t.Fatal(err)
		}
		expectLifecycleReport(t, recorder, "enable")
		for _, token := range []string{"intermediate", "final"} {
			if err := manager.writeConfig(map[string]*Config{id: {Config: map[string]any{"token": token}}}); err != nil {
				t.Fatal(err)
			}
			time.Sleep(150 * time.Millisecond)
		}
		waitLifecycleTest(t, func() bool {
			manager.mu.RLock()
			defer manager.mu.RUnlock()
			return manager.configs[id].Config["token"] == "final" && manager.plugins[id].state == StateEnabled
		})
		reportCtx, cancel := context.WithTimeout(t.Context(), 5*time.Second)
		defer cancel()
		applied := false
		for !applied {
			select {
			case report := <-recorder.values:
				if report == "load:intermediate" {
					t.Fatal("合并窗口内的中间配置不应下发")
				}
				applied = report == "enable"
			case <-reportCtx.Done():
				t.Fatal("合并保存后未收到启用回报")
			}
		}
		disabled := false
		if err := manager.writeConfig(map[string]*Config{id: {Enabled: &disabled, Config: map[string]any{"token": "final"}}}); err != nil {
			t.Fatal(err)
		}
		waitLifecycleTest(t, func() bool {
			info, _ := manager.Info(id)
			return info.State == StateLoaded && !info.DesiredEnabled
		})
		expectLifecycleReport(t, recorder, "disable")
		if _, found := manager.LookupCommand("life-inspect"); found {
			t.Fatal("文件停用策略生效后仍可取得业务命令")
		}
		assertNoLifecycleReport(t, recorder, "load:", 500*time.Millisecond)
		if err := manager.writeConfig(map[string]*Config{id: {Config: map[string]any{"token": "final"}}}); err != nil {
			t.Fatal(err)
		}
		waitLifecycleTest(t, func() bool {
			info, _ := manager.Info(id)
			return info.State == StateEnabled && info.DesiredEnabled
		})
		expectLifecycleReport(t, recorder, "enable")
		assertNoLifecycleReport(t, recorder, "load:", 500*time.Millisecond)
	})

	t.Run("删段使用默认模板并可在文件修正后恢复", func(t *testing.T) {
		manager, _ := newLifecycleTestManager(t, binaries[id], id, &Config{Config: map[string]any{"token": "removed"}})
		if err := startTestManager(t, manager); err != nil {
			t.Fatal(err)
		}
		if err := manager.writeConfig(map[string]*Config{}); err != nil {
			t.Fatal(err)
		}
		waitLifecycleTest(t, func() bool {
			info, _ := manager.Info(id)
			return info.State == StateAwaitingConfig
		})
		manager.mu.RLock()
		keptOld := manager.configs[id] != nil
		manager.mu.RUnlock()
		if keptOld {
			t.Fatal("删段后默认配置无效时不能保留旧业务配置")
		}
		configs, err := manager.readConfig()
		if err != nil || configs[id] == nil || configs[id].Config["token"] != "" {
			t.Fatalf("删段后应写入默认模板供修正: %v", err)
		}
		if err := manager.writeConfig(map[string]*Config{id: {Config: map[string]any{"token": "repaired"}}}); err != nil {
			t.Fatal(err)
		}
		waitLifecycleTest(t, func() bool {
			info, _ := manager.Info(id)
			return info.State == StateEnabled && info.LastError == ""
		})
	})

	t.Run("总关闭失败仅汇总错误并清理运行表", func(t *testing.T) {
		manager, _ := newLifecycleTestManager(t, binaries[id], id, &Config{
			Config: map[string]any{"token": "close", "fail_unload": true},
		})
		if err := startTestManager(t, manager); err != nil {
			t.Fatal(err)
		}
		closeErr := manager.Close(t.Context())
		if closeErr == nil || strings.Contains(closeErr.Error(), "secret") {
			t.Fatalf("总关闭应返回安全汇总错误: %v", closeErr)
		}
		if len(manager.List()) != 0 || len(manager.commands) != 0 {
			t.Fatal("总关闭不应保留失败记录或重建命令状态")
		}
		if err := manager.Close(t.Context()); err != closeErr {
			t.Fatalf("重复关闭未返回首次汇总结果: %v", err)
		}
	})

	t.Run("SDK 主动更新不重复下发", func(t *testing.T) {
		var validations atomic.Int64
		server := httptest.NewServer(http.HandlerFunc(func(writer http.ResponseWriter, request *http.Request) {
			if request.URL.Path == "/validate" {
				validations.Add(1)
			}
			writer.WriteHeader(http.StatusOK)
		}))
		defer server.Close()
		t.Setenv("GOLEM_LIFECYCLE_PROBE_URL", server.URL)
		manager, recorder := newLifecycleTestManager(t, binaries[id], id, &Config{Config: map[string]any{"token": "sdk-update"}})
		if err := startTestManager(t, manager); err != nil {
			t.Fatal(err)
		}
		expectLifecycleReport(t, recorder, "enable")
		route, _ := manager.LookupCommand("life-update")
		if _, err := route.Command(t.Context(), &commandtype.Invocation{Raw: "life-update", Message: invocation.Message}); err != nil {
			t.Fatal(err)
		}
		waitLifecycleTest(t, func() bool {
			info, _ := manager.Info(id)
			return info.State == StateEnabled && !info.ConfigPending && !info.ConfigSavedButNotApplied
		})
		expectLifecycleReport(t, recorder, "enable")
		before := validations.Load()
		assertNoLifecycleReport(t, recorder, "load:", 800*time.Millisecond)
		if validations.Load() != before {
			t.Fatal("主动更新写盘触发了重复预检或配置下发")
		}
	})
}

// assertNoLifecycleReport 在文件监听窗口内确认没有重复的资源生命周期调用
func assertNoLifecycleReport(t *testing.T, recorder *routeRecorder, prefix string, duration time.Duration) {
	t.Helper()
	timer := time.NewTimer(duration)
	defer timer.Stop()
	for {
		select {
		case report := <-recorder.values:
			if strings.HasPrefix(report, prefix) {
				t.Fatalf("收到不应发生的生命周期通知 %q", report)
			}
		case <-timer.C:
			return
		}
	}
}
