//go:build integration

package plugins

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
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

// TestLifecycleRPC 使用真实子进程验证完整加载、卸载、运行中重载、故障恢复及自动配置回调
func TestLifecycleRPC(t *testing.T) {
	id := fmt.Sprintf("life-%d", time.Now().UnixNano())
	binary := filepath.Join(t.TempDir(), filename(id))
	buildCtx, stopBuild := context.WithTimeout(t.Context(), time.Minute)
	defer stopBuild()
	build := exec.CommandContext(buildCtx, "go", "build", "-ldflags", "-X main.fixtureID="+id, "-o", binary, "./testdata/lifecycle")
	if output, err := build.CombinedOutput(); err != nil {
		t.Fatalf("构建生命周期测试插件失败: %v\n%s", err, output)
	}
	updatedBinary := filepath.Join(t.TempDir(), filename(id))
	updatedBuild := exec.CommandContext(buildCtx, "go", "build", "-ldflags", "-X main.fixtureID="+id+" -X main.fixtureVersion=updated -X main.fixtureToken=template", "-o", updatedBinary, "./testdata/lifecycle")
	if output, err := updatedBuild.CombinedOutput(); err != nil {
		t.Fatalf("构建更新版生命周期测试插件失败: %v\n%s", err, output)
	}
	t.Chdir(t.TempDir())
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
			t.Fatal("open 应只返回新连接，不登记 Manager 记录或另存 SDK 已缓存的 Descriptor")
		}
		workingDirectory, err := os.Getwd()
		if err != nil {
			t.Fatal(err)
		}
		lockPath := filepath.Join(workingDirectory, ".run", "plugin-"+id+".lock")
		if _, err := os.Stat(lockPath); err != nil {
			t.Fatalf("真实插件进程未在 Frame 工作目录下创建锁文件: %v", err)
		}
	})

	t.Run("缺少配置段时持久化默认模板并允许修复", func(t *testing.T) {
		manager, _ := newLifecycleTestManager(t, binary, id, nil)
		disabled := false
		if err := manager.writeConfig(map[string]*Config{"other": {Enabled: &disabled}}); err != nil {
			t.Fatal(err)
		}
		if err := startTestManager(t, manager); err != nil {
			t.Fatal(err)
		}
		configs, err := manager.readConfig()
		if err != nil {
			t.Fatal(err)
		}
		if configs[id] == nil || configs[id].Config["token"] != "" {
			t.Fatalf("无效默认值也应在预检前写入供用户查看: %#v", configs[id])
		}
		if configs["other"] == nil || configs["other"].Enabled == nil || *configs["other"].Enabled {
			t.Fatal("写入插件默认值时应保留其他插件配置")
		}
		info, err := manager.Info(id)
		if err != nil || info.State != StateAwaitingConfig {
			t.Fatalf("默认值缺少必填项时应等待用户配置: %+v, %v", info, err)
		}
		if err := manager.writeConfig(map[string]*Config{
			id:      {Config: map[string]any{"token": "repaired"}},
			"other": {Enabled: &disabled},
		}); err != nil {
			t.Fatal(err)
		}
		info, err = manager.Load(t.Context(), id)
		if err != nil || info.State != StateEnabled {
			t.Fatalf("用户修正默认配置后应能加载插件: %+v, %v", info, err)
		}
	})

	t.Run("热加载只补缺失的业务表", func(t *testing.T) {
		disabled := false
		for _, test := range []struct {
			name   string  // 配置初始状态
			config *Config // 加载前磁盘配置
			state  State   // 加载后的预期状态
		}{
			{"无插件段", nil, StateEnabled},
			{"仅有停用策略", &Config{Enabled: &disabled}, StateLoaded},
			{"显式空业务表", &Config{Config: map[string]any{}}, StateEnabled},
			{"已有业务配置", &Config{Config: map[string]any{"token": "user-config"}}, StateEnabled},
		} {
			t.Run(test.name, func(t *testing.T) {
				manager, recorder := newLifecycleTestManager(t, updatedBinary, id, test.config)
				path := filepath.Join(manager.directory, filename(id))
				if err := os.Rename(path, path+".staged"); err != nil {
					t.Fatal(err)
				}
				if err := startTestManager(t, manager); err != nil {
					t.Fatal(err)
				}
				if err := os.Rename(path+".staged", path); err != nil {
					t.Fatal(err)
				}
				info, err := manager.Load(t.Context(), id)
				if err != nil || info.State != test.state {
					t.Fatalf("热加载结果: %+v, %v", info, err)
				}
				expectedToken := "template"
				if test.config != nil && test.config.Config != nil && test.config.Config["token"] != nil {
					expectedToken = test.config.Config["token"].(string)
				}
				expectLifecycleReport(t, recorder, "load:"+expectedToken)
				configs, err := manager.readConfig()
				if err != nil || configs[id] == nil {
					t.Fatalf("业务表缺失: %v", err)
				}
				if test.config != nil && test.config.Config != nil {
					if len(test.config.Config) == 0 {
						data, err := os.ReadFile(filepath.Join(manager.directory, "config.toml"))
						if err != nil || !strings.Contains(string(data), "["+id+".config]") || strings.Contains(string(data), "token = \"template\"") {
							t.Fatal("显式空业务表不能被默认模板覆盖")
						}
					} else if configs[id].Config["token"] != test.config.Config["token"] {
						t.Fatal("已有业务表不能被模板覆盖")
					}
				} else if configs[id].Config["token"] != "template" {
					t.Fatal("热加载未保存插件声明的模板值")
				}
				if test.state == StateLoaded && (configs[id].Enabled == nil || *configs[id].Enabled) {
					t.Fatal("写入默认业务表不能覆盖停用策略")
				}
			})
		}
	})

	t.Run("启动占位与初始化后的真实记录可见", func(t *testing.T) {
		manager, _ := newLifecycleTestManager(t, binary, id, &Config{Config: map[string]any{"token": "starting"}})
		metadataEntered := make(chan struct{})
		metadataRelease := make(chan struct{})
		validationEntered := make(chan struct{}, 1)
		validationRelease := make(chan struct{})
		server := httptest.NewServer(http.HandlerFunc(func(writer http.ResponseWriter, request *http.Request) {
			switch request.URL.Path {
			case "/metadata":
				close(metadataEntered)
				select {
				case <-metadataRelease:
				case <-request.Context().Done():
				}
			case "/validate":
				select {
				case validationEntered <- struct{}{}:
				default:
				}
				select {
				case <-validationRelease:
				case <-request.Context().Done():
				}
			default:
				http.NotFound(writer, request)
			}
		}))
		defer server.Close()
		t.Setenv("GOLEM_LIFECYCLE_PROBE_URL", server.URL)
		ctx, cancel := context.WithTimeout(t.Context(), 10*time.Second)
		defer cancel()
		done := make(chan struct{})
		var startErr error
		go func() {
			startErr = startTestManagerContext(t, manager, ctx)
			close(done)
		}()
		// 断言失败时也先取消并等待启动结束，再让 Manager 清理连接
		defer func() {
			cancel()
			<-done
		}()

		select {
		case <-metadataEntered:
		case <-ctx.Done():
			t.Fatal("插件未进入描述准备阶段")
		}
		info, err := manager.Info(id)
		if err != nil || info.State != StateStarting || info.Metadata != nil || info.LastOperation != "start" {
			t.Fatalf("建连期间应能查询 Starting 占位: %+v, %v", info, err)
		}
		manager.mu.RLock()
		placeholder := manager.plugins[id]
		placeholderDisconnected := placeholder.client == nil
		manager.mu.RUnlock()
		if !placeholderDisconnected || len(manager.List()) != 3 {
			t.Fatal("Starting 占位不应提前持有连接，也不能从管理列表中消失")
		}
		if _, found := manager.LookupCommand("life-inspect"); found {
			t.Fatal("Starting 占位不能提供命令")
		}
		close(metadataRelease)

		select {
		case <-validationEntered:
		case <-ctx.Done():
			t.Fatal("插件未进入初始化后的配置预检")
		}
		info, err = manager.Info(id)
		if err != nil || info.State != StateStarting || info.Metadata == nil ||
			info.Metadata.GetID() != id || info.LastOperation != "start" {
			t.Fatalf("初始化后的记录应保留 Starting 并公开实际描述: %+v, %v", info, err)
		}
		manager.mu.RLock()
		connected := manager.plugins[id]
		replaced := connected != placeholder && connected.client != nil
		manager.mu.RUnlock()
		if !replaced {
			t.Fatal("初始化后的配置预检必须使用替换占位的新连接记录")
		}
		if _, found := manager.LookupCommand("life-inspect"); found {
			t.Fatal("准备阶段不能提前开放命令路由")
		}
		close(validationRelease)
		select {
		case <-done:
		case <-ctx.Done():
			t.Fatal("解除屏障后启动未完成")
		}
		info, err = manager.Info(id)
		if startErr != nil || err != nil || info.State != StateEnabled {
			t.Fatalf("准备完成后应正常启用: %+v, start=%v info=%v", info, startErr, err)
		}
		route, found := manager.LookupCommand("life-inspect")
		if !found || route.plugin != connected || route.plugin == placeholder {
			t.Fatal("启用路由必须绑定真实连接记录，而不是 Starting 占位")
		}
	})

	t.Run("初始化失败不接受候选配置", func(t *testing.T) {
		accepted := &Config{Config: map[string]any{"token": "accepted"}}
		manager, _ := newLifecycleTestManager(t, binary, id, accepted)
		record, err := manager.open(t.Context(), id)
		if err != nil {
			t.Fatal(err)
		}
		t.Cleanup(func() { _ = record.client.Close() })
		// 已关闭的真实 SDK Client 在 Initialize 时拒绝，Describe 仍可读取固定缓存
		if err := record.client.Close(); err != nil {
			t.Fatal(err)
		}
		manager.configs[id] = accepted
		candidate := &Config{Config: map[string]any{"token": "candidate"}}
		phase, configurationError, err := manager.preparePlugin(t.Context(), id, record, candidate)
		if phase != "initialize" || configurationError || status.Code(err) != codes.FailedPrecondition {
			t.Fatalf("初始化失败应归入 initialize 而非配置错误: phase=%q config=%v err=%v", phase, configurationError, err)
		}
		if record.descriptor.GetMetadata().GetID() != id || manager.configs[id] != accepted || record.savedNotApplied {
			t.Fatal("初始化失败应已核对描述，但不能接受或标记候选配置")
		}
	})

	t.Run("禁用加载与卸载后重读配置", func(t *testing.T) {
		disabled := false
		manager, recorder := newLifecycleTestManager(t, binary, id, &Config{Enabled: &disabled, Config: map[string]any{"token": "first"}})
		var logs bytes.Buffer
		manager.logger = slog.New(slog.NewTextHandler(&logs, nil))
		if err := startTestManager(t, manager); err != nil {
			t.Fatal(err)
		}
		if output := logs.String(); !strings.Contains(output, "插件已加载，未启用") ||
			!strings.Contains(output, "discovered=1 enabled=0 disabled=1 failed=0") {
			t.Fatalf("启动日志未区分加载与启用: %s", output)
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

	t.Run("持久启停和关闭管理器", func(t *testing.T) {
		manager, recorder := newLifecycleTestManager(t, binary, id, &Config{Config: map[string]any{"token": "control"}})
		if err := startTestManager(t, manager); err != nil {
			t.Fatal(err)
		}
		if _, found := manager.LookupCommand("life-inspect"); !found {
			t.Fatal("启动后应开放外部命令")
		}
		if err := manager.Disable(t.Context(), id); err != nil {
			t.Fatal(err)
		}
		info, err := manager.Info(id)
		if err != nil || info.State != StateLoaded || info.DesiredEnabled {
			t.Fatalf("Disable 状态或持久策略错误: %+v, %v", info, err)
		}
		if _, found := manager.LookupCommand("life-inspect"); found {
			t.Fatal("停用后仍开放命令路由")
		}
		if err := manager.Enable(t.Context(), id); err != nil {
			t.Fatal(err)
		}
		info, err = manager.Info(id)
		if err != nil || info.State != StateEnabled || !info.DesiredEnabled {
			t.Fatalf("Enable 状态或持久策略错误: %+v, %v", info, err)
		}
		route, found := manager.LookupCommand("life-inspect")
		if !found {
			t.Fatal("重新启用后未恢复命令路由")
		}
		if _, err := route.Command(t.Context(), invocation); err != nil {
			t.Fatal(err)
		}
		expectLifecycleReport(t, recorder, "inspect:control:0")
		configs, err := manager.readConfig()
		if err != nil || configs[id].Enabled == nil || !*configs[id].Enabled {
			t.Fatalf("Enable 未持久写入策略: %#v, %v", configs, err)
		}
		if err := manager.Close(t.Context()); err != nil {
			t.Fatal(err)
		}
		if len(manager.List()) != 0 {
			t.Fatal("Close 后插件运行记录未清除")
		}
		if _, err := route.Command(t.Context(), invocation); status.Code(err) != codes.FailedPrecondition {
			t.Fatalf("Close 后旧命令路由应失效: %v", err)
		}
	})

	t.Run("管理启停失败保留策略诊断", func(t *testing.T) {
		disabled := false
		manager, _ := newLifecycleTestManager(t, binary, id, &Config{
			Enabled: &disabled, Config: map[string]any{"token": "enable-reject", "fail_enable": true},
		})
		if err := startTestManager(t, manager); err != nil {
			t.Fatal(err)
		}
		operationErr := manager.Enable(t.Context(), id)
		if status.Code(operationErr) != codes.InvalidArgument {
			t.Fatalf("Enable 应返回安全失败状态: %v", operationErr)
		}
		info, err := manager.Info(id)
		if err != nil || info.State != StateFailed || !info.DesiredEnabled || info.LastOperation != "enable" ||
			info.LastError != "enable: InvalidArgument" || strings.Contains(operationErr.Error(), "secret") {
			t.Fatalf("启用失败后应保留已保存策略与安全诊断: %+v, %v", info, operationErr)
		}
		if _, found := manager.LookupCommand("life-inspect"); found {
			t.Fatal("启用失败后不能开放命令")
		}
	})

	t.Run("停用失败撤路由并保留策略", func(t *testing.T) {
		manager, _ := newLifecycleTestManager(t, binary, id, &Config{Config: map[string]any{
			"token": "disable-reject", "fail_disable": true,
		}})
		if err := startTestManager(t, manager); err != nil {
			t.Fatal(err)
		}
		operationErr := manager.Disable(t.Context(), id)
		if status.Code(operationErr) != codes.InvalidArgument {
			t.Fatalf("Disable 应返回安全失败状态: %v", operationErr)
		}
		info, err := manager.Info(id)
		if err != nil || info.State != StateFailed || info.DesiredEnabled || info.LastOperation != "disable" ||
			info.LastError != "disable: InvalidArgument" {
			t.Fatalf("停用失败后应保留已保存策略与安全诊断: %+v, %v", info, err)
		}
		if _, found := manager.LookupCommand("life-inspect"); found {
			t.Fatal("停用失败后仍开放命令")
		}
	})

	t.Run("单项启动失败隔离", func(t *testing.T) {
		manager, _ := newLifecycleTestManager(t, binary, id, &Config{Config: map[string]any{"token": "valid"}})
		var logs bytes.Buffer
		manager.logger = slog.New(slog.NewTextHandler(&logs, nil))
		if err := os.WriteFile(filepath.Join(manager.directory, filename("a-broken")), []byte("invalid executable"), 0o700); err != nil {
			t.Fatal(err)
		}
		if err := startTestManager(t, manager); err != nil {
			t.Fatal(err)
		}
		broken, _ := manager.Info("a-broken")
		working, _ := manager.Info(id)
		if broken.State != StateFailed || !strings.HasPrefix(broken.LastError, "open: ") || working.State != StateEnabled {
			t.Fatalf("单项失败影响了其他插件: broken=%+v working=%+v", broken, working)
		}
		if output := logs.String(); !strings.Contains(output, "插件启动失败") ||
			!strings.Contains(output, "插件已加载并启用") ||
			!strings.Contains(output, "discovered=2 enabled=1 disabled=0 failed=1") {
			t.Fatalf("启动日志未分别报告失败和成功: %s", output)
		}
	})

	t.Run("文件身份不一致关闭本次连接", func(t *testing.T) {
		manager, _ := newLifecycleTestManager(t, binary, id, &Config{})
		if err := os.Rename(filepath.Join(manager.directory, filename(id)), filepath.Join(manager.directory, filename("mismatch"))); err != nil {
			t.Fatal(err)
		}
		if err := startTestManager(t, manager); err != nil {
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
		if err := startTestManager(t, manager); err != nil {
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
		if err := startTestManager(t, manager); err != nil {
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

	t.Run("配置应用失败保留已接受候选并关闭连接", func(t *testing.T) {
		manager, _ := newLifecycleTestManager(t, binary, id, &Config{Config: map[string]any{
			"token": "accepted", "fail_load": true,
		}})
		if err := startTestManager(t, manager); err != nil {
			t.Fatal(err)
		}
		candidate := &Config{Config: map[string]any{"token": "candidate"}}
		if err := manager.writeConfig(map[string]*Config{id: candidate}); err != nil {
			t.Fatal(err)
		}
		server := httptest.NewServer(http.HandlerFunc(func(writer http.ResponseWriter, request *http.Request) {
			if request.URL.Path != "/validate" {
				return
			}
			// 以 Frame 的接受边界区分预检和应用，不按 SDK 内部校验次数制造失败
			manager.mu.RLock()
			accepted := manager.configs[id].Config["token"] == "candidate"
			manager.mu.RUnlock()
			if accepted {
				http.Error(writer, "reject", http.StatusBadRequest)
			}
		}))
		defer server.Close()
		t.Setenv("GOLEM_LIFECYCLE_PROBE_URL", server.URL)
		info, err := manager.Load(t.Context(), id)
		if status.Code(err) != codes.InvalidArgument || info.State != StateAwaitingConfig ||
			info.LastError != "apply-config: InvalidArgument" || info.LastOperation != "load" || !info.ConfigSavedButNotApplied {
			t.Fatalf("应用失败应保留阶段诊断和待应用标记: %+v, %v", info, err)
		}
		if strings.Contains(err.Error(), "secret") || strings.Contains(info.LastError, "secret") {
			t.Fatal("应用失败不能暴露插件的原始配置校验错误")
		}
		if manager.configs[id].Config["token"] != "candidate" || manager.plugins[id].client != nil {
			t.Fatal("预检成功后的应用失败不能回滚已接受候选，也不能留下连接")
		}
		if _, found := manager.LookupCommand("life-inspect"); found {
			t.Fatal("应用失败不能提供命令路由")
		}
		configs, err := manager.readConfig()
		if err != nil || configs[id].Config["token"] != "candidate" {
			t.Fatalf("应用失败不能改写磁盘候选配置: %v", err)
		}
		t.Setenv("GOLEM_LIFECYCLE_PROBE_URL", "")
		info, err = manager.Load(t.Context(), id)
		if err != nil || info.State != StateEnabled || info.ConfigSavedButNotApplied || info.LastError != "" {
			t.Fatalf("恢复校验后应能重新加载并清除失败标记: %+v, %v", info, err)
		}
	})

	t.Run("运行中重载替换实例并使用已接受配置", func(t *testing.T) {
		manager, recorder := newLifecycleTestManager(t, binary, id, &Config{Config: map[string]any{"token": "accepted"}})
		if err := startTestManager(t, manager); err != nil {
			t.Fatal(err)
		}
		oldRoute, _ := manager.LookupCommand("life-inspect")
		if err := manager.writeConfig(map[string]*Config{id: {Config: map[string]any{"token": "disk"}}}); err != nil {
			t.Fatal(err)
		}
		if runtime.GOOS != "windows" {
			pluginPath := filepath.Join(manager.directory, filename(id))
			if err := os.Rename(updatedBinary, pluginPath); err != nil {
				t.Fatalf("替换运行中插件的部署文件失败: %v", err)
			}
		}
		if err := manager.Reload(t.Context(), id); err != nil {
			t.Fatalf("正常运行的插件应能重载: %v", err)
		}
		info, err := manager.Info(id)
		if err != nil || info.State != StateEnabled || manager.configs[id].Config["token"] != "accepted" {
			t.Fatalf("重载应保持启用状态并使用已接受配置: %+v, %v", info, err)
		}
		if runtime.GOOS != "windows" && info.Metadata.GetVersion() != "updated" {
			t.Fatalf("重载未读取替换后的可执行文件，版本 = %q", info.Metadata.GetVersion())
		}
		route, found := manager.LookupCommand("life-inspect")
		if !found || route.plugin == oldRoute.plugin {
			t.Fatal("运行中重载应创建新记录并重新登记命令")
		}
		expectLifecycleReport(t, recorder, "disable")
		expectLifecycleReport(t, recorder, "unload")
		expectLifecycleReport(t, recorder, "load:accepted")
		expectLifecycleReport(t, recorder, "enable")
		if _, err := route.Command(t.Context(), invocation); err != nil {
			t.Fatal(err)
		}
		expectLifecycleReport(t, recorder, "inspect:accepted:0")
		if _, err := oldRoute.Command(t.Context(), invocation); status.Code(err) != codes.FailedPrecondition {
			t.Fatalf("旧句柄不能转绑重载后的连接: %v", err)
		}
	})

	t.Run("已加载停用插件重载后保持停用", func(t *testing.T) {
		disabled := false
		manager, recorder := newLifecycleTestManager(t, binary, id, &Config{Enabled: &disabled, Config: map[string]any{"token": "accepted"}})
		if err := startTestManager(t, manager); err != nil {
			t.Fatal(err)
		}
		oldRecord := manager.plugins[id]
		if err := manager.Reload(t.Context(), id); err != nil {
			t.Fatalf("已加载但停用的插件应能重载: %v", err)
		}
		info, err := manager.Info(id)
		if err != nil || info.State != StateLoaded || info.DesiredEnabled || manager.plugins[id] == oldRecord {
			t.Fatalf("重载应保持停用策略并创建新记录: %+v, %v", info, err)
		}
		if _, found := manager.LookupCommand("life-inspect"); found {
			t.Fatal("重载停用插件不能开放命令路由")
		}
		expectLifecycleReport(t, recorder, "unload")
		expectLifecycleReport(t, recorder, "load:accepted")
	})

	t.Run("卸载失败后的故障重载使用已接受配置", func(t *testing.T) {
		manager, recorder := newLifecycleTestManager(t, binary, id, &Config{Config: map[string]any{"token": "accepted", "fail_unload": true}})
		if err := startTestManager(t, manager); err != nil {
			t.Fatal(err)
		}
		oldRoute, _ := manager.LookupCommand("life-inspect")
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
		go func() { done <- startTestManagerContext(t, manager, ctx) }()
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
			if err := startTestManager(t, manager); err != nil {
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
	configs := make(map[string]*Config)
	if config != nil {
		configs[id] = config
	}
	if err := manager.writeConfig(configs); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		_ = manager.Close(context.Background())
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
