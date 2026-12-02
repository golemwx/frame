package plugins

import (
	"bytes"
	"context"
	"errors"
	"log/slog"
	"os"
	"path/filepath"
	"runtime"
	"slices"
	"strings"
	"testing"

	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

// TestStartPreparation 验证全局准备可重试、不覆盖配置且只允许成功启动一次
func TestStartPreparation(t *testing.T) {
	manager := newManagerTestManager(t)
	if _, err := manager.Load(t.Context(), "missing"); status.Code(err) != codes.FailedPrecondition {
		t.Fatalf("启动前 Load 应拒绝: %v", err)
	}
	if err := os.MkdirAll(manager.directory, 0o755); err != nil {
		t.Fatal(err)
	}
	invalid := []byte("[broken")
	configPath := filepath.Join(manager.directory, "config.toml")
	if err := os.WriteFile(configPath, invalid, 0o600); err != nil {
		t.Fatal(err)
	}
	if err := startTestManager(t, manager); err == nil || manager.started {
		t.Fatalf("坏配置不应登记 started: %v", err)
	}
	data, err := os.ReadFile(configPath)
	if err != nil || string(data) != string(invalid) {
		t.Fatalf("Start 覆盖了坏配置: %q, %v", data, err)
	}
	if err := os.WriteFile(configPath, []byte("[uninstalled]\nenabled = false\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := startTestManager(t, manager); err != nil {
		t.Fatal(err)
	}
	if len(manager.List()) != 2 || manager.configs["uninstalled"] == nil {
		t.Fatal("未安装配置应保留，但不能产生运行记录")
	}
	if err := startTestManager(t, manager); status.Code(err) != codes.FailedPrecondition {
		t.Fatalf("重复 Start 应拒绝: %v", err)
	}

	t.Run("创建缺少目录与空文件", func(t *testing.T) {
		other := newManagerTestManager(t)
		if err := startTestManager(t, other); err != nil {
			t.Fatal(err)
		}
		data, err := os.ReadFile(filepath.Join(other.directory, "config.toml"))
		if err != nil || len(data) != 0 {
			t.Fatalf("默认部署文件应为空: %q, %v", data, err)
		}
	})
}

// TestStartReportsNoExternalPlugins 验证只装有内建插件时仍记录启动摘要
func TestStartReportsNoExternalPlugins(t *testing.T) {
	manager := newManagerTestManager(t)
	var logs bytes.Buffer
	manager.logger = slog.New(slog.NewTextHandler(&logs, nil))
	if err := startTestManager(t, manager); err != nil {
		t.Fatal(err)
	}

	for _, want := range []string{"启动插件管理器", "directory=", "builtins=pm,cm", "插件管理器启动完成",
		"discovered=0", "enabled=0", "disabled=0", "failed=0", "skipped=0"} {
		if !strings.Contains(logs.String(), want) {
			t.Errorf("缺少启动日志字段 %q: %s", want, logs.String())
		}
	}
}

// TestDiscover 验证规范名称、排序、文件类型及平台可执行要求
func TestDiscover(t *testing.T) {
	manager := newManagerTestManager(t)
	if err := os.MkdirAll(manager.directory, 0o755); err != nil {
		t.Fatal(err)
	}
	names := []string{filename("zeta"), filename("alpha"), "other", "golem-plugin-", ".plugins-save.tmp"}
	if runtime.GOOS != "windows" {
		names = append(names, filename("Alpha"))
	}
	for _, name := range names {
		if err := os.WriteFile(filepath.Join(manager.directory, name), nil, 0o700); err != nil {
			t.Fatal(err)
		}
	}
	if err := os.Mkdir(filepath.Join(manager.directory, filename("directory")), 0o755); err != nil {
		t.Fatal(err)
	}
	if runtime.GOOS == "windows" {
		for _, name := range []string{"golem-plugin-upper.EXE", "golem-plugin-temp.exe.tmp", "golem-plugin-.exe"} {
			if err := os.WriteFile(filepath.Join(manager.directory, name), nil, 0o700); err != nil {
				t.Fatal(err)
			}
		}
	} else if err := os.WriteFile(filepath.Join(manager.directory, filename("non-executable")), nil, 0o600); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(filepath.Join(manager.directory, filename("alpha")), filepath.Join(manager.directory, filename("link"))); err != nil {
		t.Logf("本机不能创建符号链接，该平台场景未执行: %v", err)
	}
	ids, err := manager.discover()
	expected := []string{"alpha", "zeta"}
	if runtime.GOOS != "windows" {
		expected = []string{"Alpha", "alpha", "zeta"}
	}
	if err != nil || !slices.Equal(ids, expected) {
		t.Fatalf("discover() = %v, %v", ids, err)
	}
}

// TestLifecycleBoundaries 验证路径越界、取消、未知记录及无连接卸载
func TestLifecycleBoundaries(t *testing.T) {
	manager := newManagerTestManager(t)
	if err := startTestManager(t, manager); err != nil {
		t.Fatal(err)
	}
	for _, id := range []string{"../../escape", "nested/plugin"} {
		if _, err := manager.Load(t.Context(), id); status.Code(err) != codes.InvalidArgument {
			t.Fatalf("越界 ID %q 应拒绝: %v", id, err)
		}
		if manager.plugins[id].client != nil {
			t.Fatal("路径检查失败不应创建 SDK 连接")
		}
	}
	for _, operation := range []func(context.Context, string) error{manager.Unload, manager.Reload} {
		if err := operation(t.Context(), "unknown"); status.Code(err) != codes.NotFound {
			t.Fatalf("未知 ID 应返回 NotFound: %v", err)
		}
	}
	ctx, cancel := context.WithCancel(t.Context())
	cancel()
	if _, err := manager.Load(ctx, "cancelled"); !errors.Is(err, context.Canceled) {
		t.Fatalf("已取消 Load 应返回取消错误: %v", err)
	}
	if _, found := manager.plugins["cancelled"]; found {
		t.Fatal("入口取消不能登记新记录")
	}
	manager.plugins["failed"] = &plugin{state: StateFailed}
	manager.configs["failed"] = &Config{}
	if err := manager.Unload(t.Context(), "failed"); err != nil {
		t.Fatal(err)
	}
	if _, err := manager.Info("failed"); status.Code(err) != codes.NotFound || manager.configs["failed"] != nil {
		t.Fatal("无连接卸载成功后应清除运行和配置记录")
	}
}
