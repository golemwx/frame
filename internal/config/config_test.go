package config_test

import (
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/golemwx/frame/internal/config"
	"github.com/pelletier/go-toml/v2"
)

// TestFirstLoad 检查首启模板、示例和已省略字段的默认值一致
func TestFirstLoad(t *testing.T) {
	t.Parallel()

	paths, err := config.ResolvePaths(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	created, err := config.Load(paths.FrameConfig)
	if err != nil {
		t.Fatal(err)
	}
	examplePath := filepath.Join("..", "..", "examples", "frame.toml")
	if _, err := os.Stat(examplePath); err != nil {
		t.Fatal(err)
	}
	example, err := config.Load(examplePath)
	if err != nil {
		t.Fatal(err)
	}
	if *created != config.Defaults() || *created != *example {
		t.Fatal("首启模板、代码默认值与配置示例不一致")
	}
	serialized, err := toml.Marshal(config.Defaults())
	if err != nil {
		t.Fatal(err)
	}
	createdBytes, err := os.ReadFile(paths.FrameConfig)
	if err != nil {
		t.Fatal(err)
	}
	if string(createdBytes) != string(serialized) {
		t.Fatal("首启配置不是由默认配置序列化生成")
	}

	// 只改动部分字段，显式的 false 和 0 不应被替换为默认值
	if err := os.WriteFile(paths.FrameConfig, []byte(`
owner = "nickname::管理员"
[core.http]
base_url = "https://[::1]:8443/"
token = "synthetic-token"
[logging]
ansi = false
max_age = 0
`), 0o600); err != nil {
		t.Fatal(err)
	}
	loaded, err := config.Load(paths.FrameConfig)
	if err != nil {
		t.Fatal(err)
	}
	want := config.Defaults()
	want.Owner = "nickname::管理员"
	want.Core.HTTP.BaseURL = "https://[::1]:8443/"
	want.Core.HTTP.Token = "synthetic-token"
	want.Logging.ANSI = false
	want.Logging.MaxAge = 0
	if *loaded != want {
		t.Fatal("部分配置没有正确覆盖默认值")
	}
}

// TestInvalidConfigIsPreserved 检查非法配置可定位、保留原文件且错误不泄漏鉴权值
func TestInvalidConfigIsPreserved(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name    string // 子测试名称
		content string // 临时配置内容
		field   string // 预期的错误字段或位置
	}{
		{name: "旧超时字段", content: "[events]\nobserver_timeout = '1s'", field: "events"},
		{name: "旧重连字段", content: "[core.http]\nreconnect_min = '1s'", field: "core.http.reconnect_min"},
		{name: "旧轮询字段", content: "[runtime]\nlogin_poll_interval = '5s'", field: "runtime"},
		{name: "旧鉴权字段", content: "[core.http]\ntoken_env = 'TOKEN'", field: "core.http.token_env"},
		{name: "旧格式字段", content: "[logging]\nformat = 'json'", field: "logging.format"},
		{name: "未知嵌套表", content: "[core.unknown]\nvalue = 10", field: "core.unknown"},
		{name: "无效语法", content: "[core.http]\ntoken = 'synthetic-secret", field: "第 2 行"},
		{name: "无效类型", content: "[core.http]\ntoken = ['synthetic-secret']", field: "第 2 行"},
		{name: "包含头部换行的鉴权值", content: "[core.http]\ntoken = \"synthetic-secret\r\n extra\"", field: "第 2 行"},
		{name: "解码后包含换行", content: "[core.http]\ntoken = \"synthetic-secret\\nextra\"", field: "core.http.token"},
		{name: "错误的轮转大小", content: "[logging]\nmax_size = 0", field: "logging.max_size"},
		{name: "错误的日志保留天数", content: "[logging]\nmax_age = 106752", field: "logging.max_age"},
		{name: "错误的日志保留数量", content: "[logging]\nmax_backups = -1", field: "logging.max_backups"},
		{name: "错误的压缩方式", content: "[logging]\ncompress = 'zip'", field: "logging.compress"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			path := filepath.Join(t.TempDir(), "frame.toml")
			if err := os.WriteFile(path, []byte(tt.content), 0o600); err != nil {
				t.Fatal(err)
			}
			cfg, err := config.Load(path)
			if cfg != nil || !errors.Is(err, config.ErrInvalidConfig) {
				t.Fatal("非法文件未返回配置错误")
			}
			if strings.Contains(err.Error(), "synthetic-secret") {
				t.Fatal("配置错误泄漏鉴权值")
			}
			if !strings.Contains(err.Error(), tt.field) {
				t.Fatalf("错误未定位 %s: %v", tt.field, err)
			}
			persisted, err := os.ReadFile(path)
			if err != nil {
				t.Fatal(err)
			}
			if string(persisted) != tt.content {
				t.Fatal("原配置被修改")
			}
		})
	}
}

// TestResolvePaths 检查路径基于工作目录而且只做解析
func TestResolvePaths(t *testing.T) {
	t.Parallel()

	paths, err := config.ResolvePaths(".")
	if err != nil {
		t.Fatal(err)
	}
	cwd, err := os.Getwd()
	if err != nil {
		t.Fatal(err)
	}
	if paths.Workdir != cwd {
		t.Fatalf("工作目录为 %q，预期 %q", paths.Workdir, cwd)
	}
	workdir := filepath.Join(t.TempDir(), "run")
	paths, err = config.ResolvePaths(workdir)
	if err != nil {
		t.Fatal(err)
	}
	want := config.Paths{
		Workdir:         workdir,
		FrameConfig:     filepath.Join(workdir, "data", "frame.toml"),
		Contacts:        filepath.Join(workdir, "data", "contacts.json"),
		Members:         filepath.Join(workdir, "data", "members.json"),
		Logs:            filepath.Join(workdir, "data", "logs"),
		PluginDirectory: filepath.Join(workdir, "plugins"),
		PluginConfig:    filepath.Join(workdir, "plugins", "config.toml"),
	}
	if paths != want {
		t.Fatalf("路径为 %+v，预期 %+v", paths, want)
	}
	if _, err := os.Stat(workdir); !errors.Is(err, os.ErrNotExist) {
		t.Fatalf("路径解析产生了文件系统副作用: %v", err)
	}
}

// TestHTTPAddressValidation 检查正常服务地址和无法安全装配的地址
func TestHTTPAddressValidation(t *testing.T) {
	t.Parallel()

	tests := []struct {
		address string // 待检查的服务地址
		valid   bool   // 是否满足 HTTP 地址约束
	}{
		{address: "http://127.0.0.1:8080", valid: true},
		{address: "https://localhost/", valid: true},
		{address: "http://[::1]:8080", valid: true},
		{address: "http://example.invalid:65535", valid: true},
		{address: "http://example.invalid/path?query=value#fragment", valid: true},
		{address: "localhost:8080"},
		{address: "ftp://example.invalid"},
		{address: "http:///"},
		{address: "http://::1"},
	}
	for _, tt := range tests {
		t.Run(tt.address, func(t *testing.T) {
			cfg := config.Defaults()
			cfg.Core.HTTP.BaseURL = tt.address
			err := cfg.Validate()
			if tt.valid && err != nil {
				t.Fatalf("有效地址校验失败: %v", err)
			}
			if !tt.valid && !errors.Is(err, config.ErrInvalidConfig) {
				t.Fatal("无效地址未被拒绝")
			}
		})
	}
}

// TestLoadIOFailures 检查目录冲突保留底层错误，且已有文件不被覆盖
func TestLoadIOFailures(t *testing.T) {
	t.Parallel()

	if _, err := config.Load(""); err == nil {
		t.Fatal("空配置路径未被拒绝")
	}
	dir := t.TempDir()
	if _, err := config.Load(dir); err == nil {
		t.Fatal("目录被当成配置文件")
	}
	blocker := filepath.Join(dir, "blocker")
	if err := os.WriteFile(blocker, []byte("original"), 0o600); err != nil {
		t.Fatal(err)
	}
	_, err := config.Load(filepath.Join(blocker, "frame.toml"))
	if _, ok := errors.AsType[*os.PathError](err); !ok {
		t.Fatalf("目录冲突未保留底层文件错误: %v", err)
	}
	data, err := os.ReadFile(blocker)
	if err != nil {
		t.Fatal(err)
	}
	if string(data) != "original" {
		t.Fatal("目录冲突覆盖了已有文件")
	}
}
