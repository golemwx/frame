package main

import (
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/golemwx/frame/internal/config"
	sdkframe "github.com/golemwx/sdk/frame"
)

// TestRunRejectsInvalidConfig 从其他目录启动，验证 Embed 使用工作目录中的配置
func TestRunRejectsInvalidConfig(t *testing.T) {
	if os.Getenv("GOLEM_TEST_EMBED_ENTRY") == "1" {
		if err := run(t.Context()); !errors.Is(err, config.ErrInvalidConfig) {
			t.Fatalf("应返回配置错误，实际为 %v", err)
		}
		return
	}
	root := t.TempDir()
	directory := filepath.Join(root, "app", "bin")
	if err := os.MkdirAll(directory, 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(filepath.Join(root, "data"), 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(root, "data", "frame.toml"), []byte("[logging"), 0o600); err != nil {
		t.Fatal(err)
	}
	executable, err := os.Executable()
	if err != nil {
		t.Fatal(err)
	}
	binary, err := os.ReadFile(executable)
	if err != nil {
		t.Fatal(err)
	}
	deployed := filepath.Join(directory, filepath.Base(executable))
	if err := os.WriteFile(deployed, binary, 0o700); err != nil {
		t.Fatal(err)
	}
	command := exec.CommandContext(t.Context(), deployed, "-test.run=^TestRunRejectsInvalidConfig$")
	command.Dir = root
	command.Env = append(os.Environ(), "GOLEM_TEST_EMBED_ENTRY=1")
	if output, err := command.CombinedOutput(); err != nil {
		t.Fatalf("部署目录启动检查失败: %v\n%s", err, output)
	}
}

// TestRunAcquiresFrameInstanceLock 验证 Embed 入口在读取配置前取得 Frame 单例锁
func TestRunAcquiresFrameInstanceLock(t *testing.T) {
	lock, err := sdkframe.AcquireInstanceLock()
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = lock.Close() }()

	err = run(t.Context())
	if err == nil || !strings.Contains(err.Error(), "获取 Frame 单例锁") {
		t.Fatalf("已有 Frame 实例时入口应在读取配置前退出: %v", err)
	}
}
