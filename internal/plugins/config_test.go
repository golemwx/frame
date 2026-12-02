package plugins

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/go-playground/validator/v10"
)

// TestReadConfig 验证配置解码、字段校验及 TOML 值脱敏
func TestReadConfig(t *testing.T) {
	tests := []struct {
		name    string // 测试场景名称
		content string // TOML 输入内容
		valid   bool   // 是否预期解码成功
		secret  string // 错误中不得出现的输入值
		field   string // 校验错误中应包含的插件和字段路径
	}{
		{
			name: "保留显式零值并解码业务表",
			content: `[music]
enabled = false
priority = 0
next = false
mode = "whitelist"
limits = ["nickname::小明"]

[music.config]
prompt = "用于生成歌词"
`,
			valid: true,
		},
		{
			name:    "拒绝未知公共字段",
			content: "[music]\nenabld = true\n",
		},
		{
			name:    "拒绝未知限制模式",
			content: "[music]\nmode = \"invalid\"\n",
			field:   "[music].LimitMode",
		},
		{
			name:    "拒绝显式空限制模式",
			content: "[music]\nmode = \"\"\n",
		},
		{
			name:    "拒绝旧公共字段",
			content: "[music]\nlimit_mode = \"whitelist\"\n",
		},
		{
			name:    "拒绝空名单项",
			content: "[music]\nlimits = [\"\"]\n",
			field:   "[music].Limits[0]",
		},
		{
			name:    "拒绝 int32 溢出",
			content: "[music]\npriority = 2147483648\n",
		},
		{
			name:    "不在错误中泄露 TOML 值",
			content: "[music]\npriority = \"private-value\"\n",
			secret:  "private-value",
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			manager := newConfigTestManager(t)
			if err := os.WriteFile(filepath.Join(manager.directory, "config.toml"), []byte(test.content), 0o600); err != nil {
				t.Fatal(err)
			}

			configs, err := manager.readConfig()
			if test.valid {
				if err != nil {
					t.Fatalf("readConfig() error = %v", err)
				}
				config := configs["music"]
				if config.Enabled == nil || *config.Enabled || config.Priority == nil || *config.Priority != 0 ||
					config.Next == nil || *config.Next || config.LimitMode == nil || *config.LimitMode != "whitelist" ||
					len(config.Limits) != 1 || config.Limits[0] != "nickname::小明" || config.Config["prompt"] != "用于生成歌词" {
					t.Fatalf("解码配置不符合预期: %#v", config)
				}
				return
			}
			if err == nil {
				t.Fatal("readConfig() error = nil, want error")
			}
			if test.secret != "" && strings.Contains(err.Error(), test.secret) {
				t.Fatalf("错误泄露配置值: %v", err)
			}
			if test.field != "" && !strings.Contains(err.Error(), test.field) {
				t.Fatalf("错误缺少插件和字段路径 %q: %v", test.field, err)
			}
		})
	}
}

// TestReadConfigEmpty 验证空 TOML 文件得到空配置表
func TestReadConfigEmpty(t *testing.T) {
	manager := newConfigTestManager(t)
	if err := os.WriteFile(filepath.Join(manager.directory, "config.toml"), nil, 0o600); err != nil {
		t.Fatal(err)
	}

	configs, err := manager.readConfig()
	if err != nil {
		t.Fatalf("readConfig() error = %v", err)
	}
	if len(configs) != 0 {
		t.Fatalf("配置数 = %d, want 0", len(configs))
	}
}

// TestSaveEnabledPreservesDiskAndAcceptedConfig 验证只接受启用字段
func TestSaveEnabledPreservesDiskAndAcceptedConfig(t *testing.T) {
	manager := newConfigTestManager(t)
	if err := os.WriteFile(filepath.Join(manager.directory, "config.toml"), []byte(`[music]
priority = 9

[music.config]
prompt = "disk value"
`), 0o600); err != nil {
		t.Fatal(err)
	}

	acceptedPriority := int32(4)
	manager.configs = map[string]*Config{
		"music": {
			Priority: &acceptedPriority,
			Config:   map[string]any{"prompt": "accepted value"},
		},
	}
	if err := manager.saveEnabled("music", false); err != nil {
		t.Fatalf("saveEnabled() error = %v", err)
	}

	diskConfigs, err := manager.readConfig()
	if err != nil {
		t.Fatalf("readConfig() after save error = %v", err)
	}
	if diskConfigs["music"].Priority == nil || *diskConfigs["music"].Priority != 9 ||
		diskConfigs["music"].Config["prompt"] != "disk value" ||
		diskConfigs["music"].Enabled == nil || *diskConfigs["music"].Enabled {
		t.Fatalf("磁盘配置未按预期保留: %#v", diskConfigs["music"])
	}

	accepted := manager.configs["music"]
	if accepted.Priority == nil || *accepted.Priority != 4 ||
		accepted.Config["prompt"] != "accepted value" ||
		accepted.Enabled == nil || *accepted.Enabled {
		t.Fatalf("内存配置意外接受了其他磁盘修改: %#v", accepted)
	}
}

// TestSaveEnabledKeepsInvalidFile 验证坏文件不会被内存值覆盖
func TestSaveEnabledKeepsInvalidFile(t *testing.T) {
	manager := newConfigTestManager(t)
	original := []byte("[music\npriority = 2\n")
	configPath := filepath.Join(manager.directory, "config.toml")
	if err := os.WriteFile(configPath, original, 0o600); err != nil {
		t.Fatal(err)
	}
	manager.configs = map[string]*Config{"music": {}}

	if err := manager.saveEnabled("music", true); err == nil {
		t.Fatal("saveEnabled() error = nil, want error")
	}
	actual, err := os.ReadFile(configPath)
	if err != nil {
		t.Fatal(err)
	}
	if string(actual) != string(original) {
		t.Fatalf("坏配置文件被改写: %q", actual)
	}
}

// newConfigTestManager 构造使用临时配置文件的管理器
func newConfigTestManager(t *testing.T) *Manager {
	t.Helper()
	return &Manager{
		directory: t.TempDir(),
		validate:  validator.New(),
	}
}
