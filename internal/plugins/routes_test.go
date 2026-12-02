package plugins

import (
	"errors"
	"slices"
	"testing"

	"github.com/golemwx/frame/internal/cache"
	sdkframe "github.com/golemwx/sdk/frame"
	"github.com/golemwx/sdk/topic"
	chatroomtype "github.com/golemwx/sdk/types/chatroom"
	commandtype "github.com/golemwx/sdk/types/command"
	contacttype "github.com/golemwx/sdk/types/contact"
	messagetype "github.com/golemwx/sdk/types/message"
	plugintype "github.com/golemwx/sdk/types/plugin"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

// TestRouteQueries 验证订阅模式、主题边界、去重、有效策略和稳定排序
func TestRouteQueries(t *testing.T) {
	manager := newManagerTestManager(t)
	for _, id := range []string{"zeta", "beta", "gamma", "alpha", "paused"} {
		manager.plugins[id] = &plugin{state: StateEnabled, descriptor: &plugintype.Descriptor{
			Metadata: &plugintype.Metadata{ID: id, Priority: 5, Next: true},
			Subscriptions: []*plugintype.Subscription{
				{Mode: plugintype.SubscribeModeObserver, Topic: topic.MessageAll},
				{Mode: plugintype.SubscribeModeObserver, Topic: topic.MessageText},
				{Mode: plugintype.SubscribeModeConsumer, Topic: topic.MessageText},
			},
		}}
	}
	manager.plugins["observer-only"] = &plugin{state: StateEnabled, descriptor: &plugintype.Descriptor{
		Metadata:      &plugintype.Metadata{ID: "observer-only", Priority: 9},
		Subscriptions: []*plugintype.Subscription{{Mode: plugintype.SubscribeModeObserver, Topic: topic.MessageText}},
	}}
	manager.plugins["consumer-only"] = &plugin{state: StateEnabled, descriptor: &plugintype.Descriptor{
		Metadata:      &plugintype.Metadata{ID: "consumer-only", Priority: 9},
		Subscriptions: []*plugintype.Subscription{{Mode: plugintype.SubscribeModeConsumer, Topic: topic.MessageText}},
	}}
	manager.plugins["paused"].state = StateApplying
	zero, first, next := int32(0), int32(-1), false
	manager.configs["alpha"] = &Config{Priority: &zero, Next: &next}
	manager.configs["zeta"] = &Config{Priority: &first}
	observerRoutes := manager.Observers(topic.MessageText)
	consumerRoutes := manager.Consumers(topic.MessageText)
	for _, routes := range [][]Route{observerRoutes, consumerRoutes} {
		if len(routes) < 4 || routes[0].ID != "zeta" || routes[1].ID != "alpha" || routes[2].ID != "beta" || routes[3].ID != "gamma" {
			t.Fatalf("路由排序或去重错误: %+v", routes)
		}
		if routes[1].Priority != 0 || routes[1].Next || !routes[2].Next || routes[2].Priority != 5 {
			t.Fatalf("有效策略错误: %+v", routes)
		}
	}
	observerIDs := make([]string, len(observerRoutes))
	for index, route := range observerRoutes {
		observerIDs[index] = route.ID
	}
	consumerIDs := make([]string, len(consumerRoutes))
	for index, route := range consumerRoutes {
		consumerIDs[index] = route.ID
	}
	if !slices.Equal(observerIDs, []string{"zeta", "alpha", "beta", "gamma", "observer-only"}) ||
		!slices.Equal(consumerIDs, []string{"zeta", "alpha", "beta", "gamma", "consumer-only"}) {
		t.Fatalf("共用路由构建器混淆订阅模式或返回重复项: observers=%v consumers=%v", observerIDs, consumerIDs)
	}
	if len(manager.Consumers(topic.MessageImage)) != 0 || len(manager.Consumers("message::text-extra")) != 0 ||
		len(manager.Observers("messages::text")) != 0 || len(manager.Observers("")) != 0 {
		t.Fatal("订阅匹配未遵守 SDK 主题边界或模式")
	}
	old := manager.Observers(topic.MessageText)[1]
	manager.configs["alpha"] = &Config{}
	if old.Priority != 0 || old.Next || manager.Observers(topic.MessageText)[0].ID != "zeta" {
		t.Fatal("旧路由的查询策略不应随部署配置变化")
	}
	manager.closing = true
	if len(manager.Observers(topic.MessageText)) != 0 || len(manager.Consumers(topic.MessageText)) != 0 {
		t.Fatal("关闭后不应继续返回路由")
	}
}

// TestRouteSubscriptionDirection 验证重叠主题订阅合并消息方向
func TestRouteSubscriptionDirection(t *testing.T) {
	manager := newManagerTestManager(t)
	inbound := messagetype.DirectionInbound.Enum()
	outbound := messagetype.DirectionOutbound.Enum()
	mutual := messagetype.DirectionMutual.Enum()
	manager.plugins["combined"] = &plugin{state: StateEnabled, descriptor: &plugintype.Descriptor{
		Metadata: &plugintype.Metadata{ID: "combined"},
		Subscriptions: []*plugintype.Subscription{
			{Mode: plugintype.SubscribeModeObserver, Topic: topic.MessageAll, Direction: outbound},
			{Mode: plugintype.SubscribeModeObserver, Topic: topic.MessageText, Direction: inbound},
			{Mode: plugintype.SubscribeModeConsumer, Topic: topic.MessageText, Direction: mutual},
		},
	}}
	manager.plugins["default"] = &plugin{state: StateEnabled, descriptor: &plugintype.Descriptor{
		Metadata:      &plugintype.Metadata{ID: "default"},
		Subscriptions: []*plugintype.Subscription{{Mode: plugintype.SubscribeModeObserver, Topic: topic.MessageText}},
	}}

	observers := manager.Observers(topic.MessageText)
	if len(observers) != 2 || observers[0].ID != "combined" || observers[0].Direction != messagetype.DirectionMutual ||
		observers[1].ID != "default" || observers[1].Direction != messagetype.DirectionInbound {
		t.Fatalf("观察订阅方向合并错误: %+v", observers)
	}
	consumers := manager.Consumers(topic.MessageText)
	if len(consumers) != 1 || consumers[0].Direction != messagetype.DirectionMutual {
		t.Fatalf("消费订阅方向读取错误: %+v", consumers)
	}
}

// TestActualSenderUsername 验证发言者解析在名单与命令授权之间保持一致
func TestActualSenderUsername(t *testing.T) {
	tests := []struct {
		name     string               // 场景名称
		message  *messagetype.Message // 输入消息
		expected string               // 预期的实际发言者 username
	}{
		{
			name:     "空消息",
			expected: "",
		},
		{
			name:     "私聊使用发送者",
			message:  &messagetype.Message{Sender: &contacttype.Contact{Username: "alice"}},
			expected: "alice",
		},
		{
			name: "群消息使用成员",
			message: &messagetype.Message{
				Sender: &contacttype.Contact{Username: "room@chatroom", Type: contacttype.TypeChatroom},
				Member: &chatroomtype.Member{Username: "alice"},
			},
			expected: "alice",
		},
		{
			name: "群消息缺少成员时返回未知发言者",
			message: &messagetype.Message{
				Sender: &contacttype.Contact{Username: "room@chatroom"},
			},
			expected: "",
		},
		{
			name: "入站消息有成员资料时使用成员",
			message: &messagetype.Message{
				Sender: &contacttype.Contact{Username: "sender"},
				Member: &chatroomtype.Member{Username: "member"},
			},
			expected: "member",
		},
		{
			name: "出站群消息无法确认成员",
			message: &messagetype.Message{
				Sender: &contacttype.Contact{Username: "room@chatroom", Type: contacttype.TypeChatroom},
				Member: &chatroomtype.Member{Username: "member"}, Direction: messagetype.DirectionOutbound,
			},
			expected: "",
		},
		{
			name: "出站私聊使用实际发送者",
			message: &messagetype.Message{
				Sender:   &contacttype.Contact{Username: "sender"},
				Receiver: &contacttype.Contact{Username: "receiver"},
				Member:   &chatroomtype.Member{Username: "member"}, Direction: messagetype.DirectionOutbound,
			},
			expected: "sender",
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			if actual := SenderUsername(test.message); actual != test.expected {
				t.Fatalf("SenderUsername() = %q，期望 %q", actual, test.expected)
			}
		})
	}
}

// TestCommandClaims 验证单表命令占有、冲突原子性和重载后的旧记录释放
func TestCommandClaims(t *testing.T) {
	manager := newManagerTestManager(t)
	first := &plugin{state: StateEnabled, descriptor: &plugintype.Descriptor{
		Metadata: &plugintype.Metadata{ID: "first", Priority: 7, Next: true},
		Commands: &commandtype.Spec{Roots: []*commandtype.Node{{Name: "draw", Aliases: []string{"image"}}}},
	}}
	manager.plugins["first"] = first
	if err := manager.claimCommands("first", first); err != nil {
		t.Fatal(err)
	}
	zero, next := int32(0), false
	manager.configs["first"] = &Config{Priority: &zero, Next: &next}
	for _, name := range []string{"draw", "image"} {
		route, ok := manager.LookupCommand(name)
		if !ok || route.ID != "first" || route.Priority != 0 || route.Next {
			t.Fatalf("主命令或别名查询错误: %+v, %v", route, ok)
		}
	}
	if _, ok := manager.LookupCommand("DRAW"); ok {
		t.Fatal("命令应区分大小写")
	}
	first.state = StateApplying
	if _, ok := manager.LookupCommand("image"); ok {
		t.Fatal("应用配置期间命令占有保留，但不可调用")
	}
	second := &plugin{descriptor: &plugintype.Descriptor{
		Metadata: &plugintype.Metadata{ID: "second"},
		Commands: &commandtype.Spec{Roots: []*commandtype.Node{{Name: "free"}, {Name: "other", Aliases: []string{"image"}}}},
	}}
	manager.plugins["second"] = second
	if err := manager.claimCommands("second", second); status.Code(err) != codes.AlreadyExists {
		t.Fatalf("别名冲突应拒绝后来者: %v", err)
	}
	if manager.commands["free"] != nil || manager.commands["other"] != nil || manager.commands["image"] != first {
		t.Fatal("冲突检查失败时不应部分登记命令")
	}
	replacement := &plugin{state: StateEnabled, descriptor: &plugintype.Descriptor{
		Metadata: &plugintype.Metadata{ID: "first"},
		Commands: &commandtype.Spec{Roots: []*commandtype.Node{{Name: "draw", Aliases: []string{"new-image"}}}},
	}}
	manager.plugins["first"] = replacement
	if _, ok := manager.LookupCommand("image"); ok {
		t.Fatal("旧命令占有不能转绑同 ID 的新记录")
	}
	if err := manager.claimCommands("first", replacement); err != nil {
		t.Fatalf("同 ID 重载应允许切换原有占有: %v", err)
	}
	manager.releaseCommands(first)
	if manager.commands["draw"] != replacement || manager.commands["new-image"] != replacement || manager.commands["image"] != nil {
		t.Fatal("释放旧记录影响了新记录或遗留旧别名")
	}
	manager.closing = true
	if _, ok := manager.LookupCommand("draw"); ok {
		t.Fatal("关闭期间命令不可调用")
	}
	if err := manager.claimCommands("first", replacement); status.Code(err) != codes.FailedPrecondition {
		t.Fatalf("关闭期间不得新增命令占有: %v", err)
	}
}

// TestReservedCommands 验证保留词用于主命令或根别名时均拒绝整次登记
func TestReservedCommands(t *testing.T) {
	for _, name := range []string{"pm", "cm", "golem"} {
		for _, alias := range []bool{false, true} {
			kind := "主命令"
			if alias {
				kind = "别名"
			}
			t.Run(name+kind, func(t *testing.T) {
				manager := newManagerTestManager(t)
				root := &commandtype.Node{Name: name}
				if alias {
					root = &commandtype.Node{Name: "valid", Aliases: []string{name}}
				}
				record := &plugin{descriptor: &plugintype.Descriptor{
					Metadata: &plugintype.Metadata{ID: "reserved"},
					Commands: &commandtype.Spec{Roots: []*commandtype.Node{{Name: "free"}, root}},
				}}
				manager.plugins["reserved"] = record
				if err := manager.claimCommands("reserved", record); status.Code(err) != codes.AlreadyExists || len(manager.commands) != 0 {
					t.Fatalf("保留词应拒绝整次登记: %v, %v", err, manager.commands)
				}
			})
		}
	}
}

// TestRouteTarget 验证最新名单副本、状态暂停与旧句柄失效，不调用 SDK RPC
func TestRouteTarget(t *testing.T) {
	manager := newManagerTestManager(t)
	record := &plugin{state: StateEnabled, client: &sdkframe.Client{}}
	manager.plugins["alpha"] = record
	route := Route{ID: "alpha", manager: manager, plugin: record}
	mode := "whitelist"
	manager.configs["alpha"] = &Config{LimitMode: &mode, Limits: []string{"alice"}, Config: map[string]any{"token": "secret"}}
	client, config, err := route.target()
	if err != nil || client != record.client || config.Config != nil || config.Enabled != nil || config.Priority != nil || config.Next != nil {
		t.Fatalf("目标查询错误或携带了无关配置: %v, %+v", err, config)
	}
	config.Limits[0], *config.LimitMode = "changed", "blacklist"
	if manager.configs["alpha"].Limits[0] != "alice" || *manager.configs["alpha"].LimitMode != "whitelist" {
		t.Fatal("目标查询泄露名单引用")
	}
	manager.configs["alpha"] = &Config{Limits: []string{"bob"}}
	_, config, err = route.target()
	if err != nil || config.Limits[0] != "bob" {
		t.Fatalf("旧句柄应读取最新名单: %v, %+v", err, config)
	}
	delete(manager.configs, "alpha")
	if _, config, err := route.target(); err != nil || config != nil {
		t.Fatalf("无配置段应使用缺省值: %v, %+v", err, config)
	}
	for _, state := range []State{StateUnknown, StateStarting, StateLoaded, StateApplying, StateAwaitingConfig, StateFailed} {
		record.state = state
		if _, _, err := route.target(); status.Code(err) != codes.FailedPrecondition {
			t.Fatalf("状态 %v 不应允许调用: %v", state, err)
		}
	}
	record.state = StateEnabled
	manager.plugins["alpha"] = &plugin{state: StateEnabled, client: record.client}
	if err := route.Observe(t.Context(), nil); status.Code(err) != codes.FailedPrecondition {
		t.Fatalf("旧句柄不能调用新记录: %v", err)
	}
	if _, err := route.Consume(t.Context(), nil); status.Code(err) != codes.FailedPrecondition {
		t.Fatalf("旧消费句柄不能调用新记录: %v", err)
	}
	if _, err := route.Command(t.Context(), nil); status.Code(err) != codes.FailedPrecondition {
		t.Fatalf("旧命令句柄不能调用新记录: %v", err)
	}
	for _, invalid := range []Route{{}, {ID: "alpha", manager: manager}, {ID: "missing", manager: manager, plugin: record}} {
		if _, _, err := invalid.target(); status.Code(err) != codes.FailedPrecondition {
			t.Fatalf("无效路由应明确拒绝: %v", err)
		}
	}
	manager.plugins["alpha"] = record
	record.client = nil
	if _, _, err := route.target(); status.Code(err) != codes.FailedPrecondition {
		t.Fatalf("缺少连接应拒绝: %v", err)
	}
	record.client = client
	manager.closing = true
	if _, _, err := route.target(); status.Code(err) != codes.FailedPrecondition {
		t.Fatalf("关闭期间应拒绝: %v", err)
	}
}

// TestAllows 验证联系人选择、实际发言者、Owner 绕过及名单查询错误
func TestAllows(t *testing.T) {
	manager := newManagerTestManager(t)
	for _, contact := range []*contacttype.Contact{
		{Username: "alice", Nickname: "阿明", Remark: "好友"},
		{Username: "bob", Nickname: "同名"},
		{Username: "carol", Nickname: "同名"},
		{Username: "room@chatroom", Type: contacttype.TypeChatroom},
	} {
		if _, err := manager.contacts.Apply(contact); err != nil {
			t.Fatal(err)
		}
	}
	private := &messagetype.Message{Sender: &contacttype.Contact{Username: "alice"}}
	group := &messagetype.Message{
		Sender: &contacttype.Contact{Username: "room@chatroom", Type: contacttype.TypeChatroom},
		Member: &chatroomtype.Member{Username: "alice"},
	}
	unknownGroup := &messagetype.Message{Sender: &contacttype.Contact{Username: "room@chatroom"}}
	outbound := &messagetype.Message{
		Sender: &contacttype.Contact{Username: "alice"}, Receiver: &contacttype.Contact{Username: "bob"},
		Member: &chatroomtype.Member{Username: "bob"}, Direction: messagetype.DirectionOutbound,
	}
	tests := []struct {
		name    string               // 测试场景名称
		mode    string               // 名单模式，空值使用默认
		limits  []string             // 原始名单 key
		message *messagetype.Message // 来源消息，nil 代表非消息事件
		owner   string               // 已绑定管理员身份
		allowed bool                 // 是否期望放行
		err     error                // 期望保留的缓存错误
	}{
		{"默认空黑名单", "", nil, private, "", true, nil},
		{"空白名单", "whitelist", nil, private, "", false, nil},
		{"裸 username 黑名单", "", []string{"alice"}, private, "", false, nil},
		{"username 前缀", "whitelist", []string{"username::alice"}, private, "", true, nil},
		{"nickname 前缀", "whitelist", []string{"nickname::阿明"}, private, "", true, nil},
		{"remark 前缀", "whitelist", []string{"remark::好友"}, private, "", true, nil},
		{"未命中黑名单", "blacklist", []string{"bob"}, private, "", true, nil},
		{"未命中白名单", "whitelist", []string{"bob"}, private, "", false, nil},
		{"群使用成员", "whitelist", []string{"alice"}, group, "", true, nil},
		{"群不使用群联系人", "whitelist", []string{"room@chatroom"}, group, "", false, nil},
		{"未补齐群类型不信任群 ID", "whitelist", []string{"room@chatroom"}, unknownGroup, "", false, nil},
		{"群缺成员黑名单放行", "blacklist", []string{"room@chatroom"}, unknownGroup, "", true, nil},
		{"未知发言者白名单拒绝", "whitelist", nil, &messagetype.Message{}, "", false, nil},
		{"未知发言者黑名单放行", "blacklist", nil, &messagetype.Message{}, "", true, nil},
		{"出站使用实际 Sender", "whitelist", []string{"alice"}, outbound, "", true, nil},
		{"出站不用 Receiver 或 Member", "whitelist", []string{"bob"}, outbound, "", false, nil},
		{"非消息事件不做名单", "whitelist", []string{"missing"}, nil, "", true, nil},
		{"管理员绕过名单查询", "whitelist", []string{"missing"}, group, "alice", true, nil},
		{"空 Owner 不授权", "whitelist", nil, private, "", false, nil},
		{"群联系人不能冒充 Owner", "whitelist", nil, unknownGroup, "room@chatroom", false, nil},
		{"昵称歧义向上传递", "whitelist", []string{"nickname::同名"}, private, "", false, cache.ErrAmbiguous},
		{"未找到联系人向上传递", "blacklist", []string{"missing"}, private, "", false, cache.ErrNotFound},
		{"无效选择器向上传递", "whitelist", []string{"invalid::alice"}, private, "", false, cache.ErrInvalidKey},
		{"命中后仍报告其他名单错误", "whitelist", []string{"alice", "nickname::同名"}, private, "", false, cache.ErrAmbiguous},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			config := &Config{Limits: test.limits}
			if test.mode != "" {
				config.LimitMode = &test.mode
			}
			allowed, err := manager.allows(t.Context(), config, test.message, test.owner)
			if allowed != test.allowed || !errors.Is(err, test.err) {
				t.Fatalf("allows() = %v, %v，期望 %v, %v", allowed, err, test.allowed, test.err)
			}
		})
	}
}
