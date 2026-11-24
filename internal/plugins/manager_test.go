package plugins

import (
	"bytes"
	"encoding/json"
	"errors"
	"log/slog"
	"os"
	"path/filepath"
	"runtime"
	"sync"
	"testing"

	"github.com/golemwx/frame/internal/cache"
	sdkframe "github.com/golemwx/sdk/frame"
	capabilitytype "github.com/golemwx/sdk/types/capability"
	commandtype "github.com/golemwx/sdk/types/command"
	plugintype "github.com/golemwx/sdk/types/plugin"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
	"google.golang.org/protobuf/proto"
)

// managerTestOwner 提供尚未绑定 username 的共享管理员身份
type managerTestOwner struct {
	username string // 已绑定的管理员 username
}

// Username 返回测试管理员的当前身份
func (owner *managerTestOwner) Username() string {
	return owner.username
}

// TestNew 验证构造保留共享依赖、允许管理员未绑定且不创建部署文件
func TestNew(t *testing.T) {
	manager := newManagerTestManager(t)
	if manager.logger != slog.Default() || manager.owner.Username() != "" {
		t.Fatal("默认日志或未绑定管理员身份不符合约定")
	}
	for _, path := range []string{manager.directory, filepath.Join(manager.directory, "config.toml")} {
		if _, err := os.Stat(path); !errors.Is(err, os.ErrNotExist) {
			t.Fatalf("构造阶段改动了部署路径 %q: %v", path, err)
		}
	}

	logger := slog.Default().With("component", "plugins")
	options := Options{Logger: logger, Owner: manager.owner, Contacts: manager.contacts}
	other, err := New(manager.directory, manager.services, options)
	if err != nil {
		t.Fatal(err)
	}
	if other.services != manager.services || other.owner != manager.owner ||
		other.contacts != manager.contacts || other.logger != logger {
		t.Fatal("构造未复用传入的共享依赖")
	}
}

// TestNewInvalidArguments 验证绝对路径和必需依赖校验，包括接口中的 nil 指针
func TestNewInvalidArguments(t *testing.T) {
	manager := newManagerTestManager(t)
	options := Options{Owner: manager.owner, Contacts: manager.contacts}
	var nilOwner *managerTestOwner
	tests := []struct {
		name      string             // 测试场景名称
		directory string             // 插件目录参数
		services  *sdkframe.Services // SDK 服务参数
		options   Options            // 共享依赖参数
	}{
		{"空目录", "", manager.services, options},
		{"相对目录", "plugins", manager.services, options},
		{"缺少 SDK 服务", manager.directory, nil, options},
		{"缺少管理员身份", manager.directory, manager.services, Options{Contacts: manager.contacts}},
		{"管理员为 nil 指针", manager.directory, manager.services, Options{Owner: nilOwner, Contacts: manager.contacts}},
		{"缺少联系人缓存", manager.directory, manager.services, Options{Owner: manager.owner}},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			actual, err := New(test.directory, test.services, test.options)
			if actual != nil || status.Code(err) != codes.InvalidArgument {
				t.Fatalf("New() = %v, %v，期望 InvalidArgument", actual, err)
			}
		})
	}
}

// TestManagerList 验证启动前查询、精确 ID 排序及无描述故障记录
func TestManagerList(t *testing.T) {
	manager := newManagerTestManager(t)
	manager.configs["uninstalled"] = &Config{}
	if len(manager.List()) != 0 {
		t.Fatal("启动前应返回空列表，未安装配置不应生成运行记录")
	}
	if _, err := manager.Info("uninstalled"); status.Code(err) != codes.NotFound {
		t.Fatalf("仅有配置的 ID 应返回 NotFound: %v", err)
	}
	manager.started = true
	manager.plugins["zeta"] = &plugin{state: StateAwaitingConfig, lastError: "配置尚未应用"}
	manager.plugins["alpha"] = &plugin{state: StateLoaded}
	manager.plugins["Alpha"] = &plugin{state: StateFailed}
	infos := manager.List()
	if len(infos) != 3 || infos[0].ID != "Alpha" || infos[1].ID != "alpha" || infos[2].ID != "zeta" {
		t.Fatalf("列表未按精确 ID 排序: %v", infos)
	}
	if _, err := manager.Info("ALPHA"); status.Code(err) != codes.NotFound {
		t.Fatalf("ID 查询必须区分大小写: %v", err)
	}
	info := infos[2]
	expectedFile := "golem-plugin-zeta"
	if runtime.GOOS == "windows" {
		expectedFile += ".exe"
	}
	if info.File != expectedFile || info.Metadata != nil || info.Commands != nil || info.HasConfig ||
		!info.DesiredEnabled || info.EffectivePriority != 0 || info.EffectiveNext ||
		info.State != StateAwaitingConfig || info.LastError != "配置尚未应用" {
		t.Fatalf("未取得描述的记录查询结果错误: %+v", info)
	}
	if len(manager.configs) != 1 {
		t.Fatal("查询不应填入默认配置")
	}
}

// TestManagerInfoConfig 验证按已接受配置计算有效策略，并保留实际状态与诊断
func TestManagerInfoConfig(t *testing.T) {
	manager := newManagerTestManager(t)
	manager.plugins["alpha"] = &plugin{
		descriptor:      &plugintype.Descriptor{Metadata: &plugintype.Metadata{Priority: 42, Next: true}},
		state:           StateFailed,
		pending:         true,
		savedNotApplied: true,
		lastOperation:   "reload-config",
		lastError:       "配置应用失败",
	}
	disabled, zero := false, int32(0)
	tests := []struct {
		name     string  // 测试场景名称
		config   *Config // 当前已接受配置，nil 代表没有配置段
		enabled  bool    // 期望启用策略
		priority int32   // 期望路由优先级
		next     bool    // 期望消费链继续策略
	}{
		{"没有配置段", nil, true, 42, true},
		{"配置段未指定字段", &Config{}, true, 42, true},
		{"显式 false 和零", &Config{Enabled: &disabled, Priority: &zero, Next: &disabled}, false, 0, false},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			delete(manager.configs, "alpha")
			if test.config != nil {
				manager.configs["alpha"] = test.config
			}
			info, err := manager.Info("alpha")
			if err != nil {
				t.Fatal(err)
			}
			if info.DesiredEnabled != test.enabled || info.EffectivePriority != test.priority || info.EffectiveNext != test.next {
				t.Fatalf("有效配置回退错误: %+v", info)
			}
			if info.State != StateFailed || !info.ConfigPending || !info.ConfigSavedButNotApplied ||
				info.LastOperation != "reload-config" || info.LastError != "配置应用失败" {
				t.Fatalf("实际状态或诊断丢失: %+v", info)
			}
			if info.Metadata.Priority != 42 || !info.Metadata.Next {
				t.Fatal("部署策略不应修改 SDK 元数据")
			}
		})
	}
}

// TestManagerInfoCopies 验证列表和详情深复制 SDK 字段且不泄露配置正文
func TestManagerInfoCopies(t *testing.T) {
	manager := newManagerTestManager(t)
	descriptor := &plugintype.Descriptor{
		Metadata:      &plugintype.Metadata{ID: "alpha", Name: "图片插件"},
		Subscriptions: []*plugintype.Subscription{{Topic: "message.*"}},
		Commands: &commandtype.Spec{Roots: []*commandtype.Node{{
			Name: "image", Aliases: []string{"img"},
			Children: []*commandtype.Node{{Name: "create"}},
		}}},
		Capabilities:  []*capabilitytype.Spec{{Name: "text2image"}},
		HasConfig:     true,
		DefaultConfig: []byte("secret-default"),
	}
	original := proto.CloneOf(descriptor)
	manager.plugins["alpha"] = &plugin{descriptor: descriptor, state: StateEnabled}
	manager.configs["alpha"] = &Config{
		Config: map[string]any{"token": "secret-business"},
		Limits: []string{"secret-contact"},
	}
	info, err := manager.Info("alpha")
	if err != nil {
		t.Fatal(err)
	}
	for _, snapshot := range []Info{info, manager.List()[0]} {
		data, err := json.Marshal(snapshot)
		if err != nil {
			t.Fatal(err)
		}
		for _, secret := range []string{"secret-default", "secret-business", "secret-contact"} {
			if bytes.Contains(data, []byte(secret)) {
				t.Fatal("管理信息泄露配置正文")
			}
		}
		if !snapshot.HasConfig {
			t.Fatal("业务配置声明丢失")
		}
		snapshot.Metadata.Name = "changed"
		snapshot.Subscriptions[0].Topic = "changed"
		snapshot.Subscriptions[0] = nil
		snapshot.Commands.Roots[0].Aliases[0] = "changed"
		snapshot.Commands.Roots[0].Children[0].Name = "changed"
		snapshot.Capabilities[0].Name = "changed"
		snapshot.Capabilities[0] = nil
	}
	if !proto.Equal(descriptor, original) {
		t.Fatal("修改管理快照影响了运行记录中的 SDK 描述")
	}
}

// TestManagerConcurrentQueries 验证状态与配置并发更新时每条管理快照保持一致
func TestManagerConcurrentQueries(t *testing.T) {
	manager := newManagerTestManager(t)
	disabled := false
	record := &plugin{state: StateLoaded}
	manager.plugins["alpha"] = record
	manager.configs["alpha"] = &Config{Enabled: &disabled}
	var tasks sync.WaitGroup
	tasks.Go(func() {
		for iteration := range 200 {
			enabled := iteration%2 == 0
			manager.mu.Lock()
			record.state = StateLoaded
			if enabled {
				record.state = StateEnabled
			}
			manager.configs["alpha"] = &Config{Enabled: &enabled}
			manager.mu.Unlock()
		}
	})
	for range 2 {
		tasks.Go(func() {
			for range 200 {
				info, err := manager.Info("alpha")
				if err != nil {
					t.Errorf("并发查询失败: %v", err)
					return
				}
				for _, snapshot := range append(manager.List(), info) {
					if snapshot.DesiredEnabled != (snapshot.State == StateEnabled) {
						t.Errorf("查询混合了不同临界区的状态与配置: %+v", snapshot)
						return
					}
				}
			}
		})
	}
	tasks.Wait()
}

// newManagerTestManager 构造使用真实共享 SDK 服务但不创建插件进程的管理器
func newManagerTestManager(t *testing.T) *Manager {
	t.Helper()
	services, err := sdkframe.NewServices()
	if err != nil {
		t.Fatal(err)
	}
	directory := filepath.Join(t.TempDir(), "plugins")
	manager, err := New(directory, services, Options{
		Owner: &managerTestOwner{}, Contacts: cache.NewContactCache(),
	})
	if err != nil {
		t.Fatal(err)
	}
	return manager
}
