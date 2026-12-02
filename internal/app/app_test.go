package app

import (
	"bytes"
	"context"
	"errors"
	"io"
	"log/slog"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"testing/synctest"

	"github.com/golemwx/frame/internal/cache"
	"github.com/golemwx/frame/internal/config"
	"github.com/golemwx/frame/internal/coreport"
	"github.com/golemwx/sdk/topic"
	contacttype "github.com/golemwx/sdk/types/contact"
	eventtype "github.com/golemwx/sdk/types/event"
	systemtype "github.com/golemwx/sdk/types/system"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

type eventRecorder struct {
	events []*eventtype.Event // 按投入队列的顺序保存事件
}

// Publish 记录系统事件，不改变其内容
func (record *eventRecorder) Publish(_ context.Context, event *eventtype.Event) error {
	record.events = append(record.events, event)
	return nil
}

type contactDirectory struct {
	coreport.Contact      // 测试不调用写操作
	fail             bool // 返回联系人逐项失败
}

// List 返回测试账号通讯录中的真实身份键
func (*contactDirectory) List(context.Context) ([]string, error) { return []string{"alice"}, nil }

// Detail 模拟 HTTP 的独立资料和结果数组
func (directory *contactDirectory) Detail(_ context.Context, usernames []string) (coreport.ContactQueryResult, error) {
	result := coreport.ContactQueryResult{Raw: &coreport.ContactQueryData{}, Codes: []int32{0},
		Contacts: []coreport.ContactData{{Username: usernames[0], Nickname: new("管理员")}},
	}
	if directory.fail {
		result.Codes[0] = -1
	}
	return result, nil
}

// TestLoginTransitions 验证暂离、资料重试、管理员固定及同账号重新认证
func TestLoginTransitions(t *testing.T) {
	paths, err := config.ResolvePaths(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	record := new(eventRecorder)
	var logs bytes.Buffer
	directory := &contactDirectory{fail: true}
	login := &loginFixture{scan: func(ctx context.Context, sink coreport.LoginSink) error { <-ctx.Done(); return ctx.Err() }}
	app := &application{config: &config.Config{Owner: "nickname::管理员"}, paths: paths,
		dependencies: Dependencies{Login: login, Contact: directory}, publisher: record, logger: slog.New(slog.NewTextHandler(&logs, nil)),
		contacts: cache.NewContactCacheWithCore(directory), members: cache.NewMemberCache(), state: new(runState)}
	t.Cleanup(app.stopSaving)
	ctx := t.Context()
	if _, err := app.state.Account(); status.Code(err) != codes.FailedPrecondition {
		t.Fatalf("未登录却提供了账号: %v", err)
	}
	transition := func(state coreport.LoginStatus, ready bool) {
		t.Helper()
		if err := app.handleStatus(ctx, coreport.LoginState{Status: state, Account: &coreport.ContactData{Username: "self"}}); err != nil {
			t.Fatal(err)
		}
		if app.state.Ready() != ready {
			t.Fatalf("%s 就绪状态错误: %v", state, app.state.Ready())
		}
	}
	transition(coreport.LoginLoggedIn, false)
	transition(coreport.LoginOffline, false)
	transition(coreport.LoginOnline, false)
	if output := logs.String(); !strings.Contains(output, "Core 已在线，开始准备缓存") || strings.Contains(output, "Frame 业务已就绪") {
		t.Fatalf("缓存未完成时应报告在线但不能宣告就绪: %s", output)
	}
	if app.contacts.Loaded() || app.state.Username() != "" {
		t.Fatal("详情失败不能开放缓存或管理员权限")
	}
	directory.fail = false
	transition(coreport.LoginOnline, true)
	if app.state.Username() != "alice" || app.members.Loaded("room@chatroom") {
		t.Fatal("管理员未绑定或未查询的群被标记完整")
	}
	account, err := app.state.Account()
	if err != nil {
		t.Fatal(err)
	}
	account.Username = "changed"
	if _, err := app.contacts.Apply(&contacttype.Contact{Username: "other", Nickname: "管理员"}); err != nil {
		t.Fatal(err)
	}
	transition(coreport.LoginOffline, false)
	transition(coreport.LoginOnline, true)
	transition(coreport.LoginUnLoggedIn, false)
	transition(coreport.LoginUnLoggedIn, false)
	transition(coreport.LoginOnline, true)
	<-app.loginDone
	if output := logs.String(); strings.Count(output, "Core 已在线，开始准备缓存") != 2 || strings.Count(output, "Frame 业务已就绪") != 2 {
		t.Fatalf("应在每轮登录各报告一次在线和就绪: %s", output)
	}
	if app.state.Username() != "alice" {
		t.Fatal("昵称变化导致管理员改绑")
	}
	if err := app.handleOnline(ctx, &coreport.ContactData{Username: "different"}); err == nil || app.state.Ready() {
		t.Fatal("切换账号未关闭业务入口")
	}
	var topics []string
	ids := map[string]bool{}
	for _, event := range record.events {
		if event.ID == "" || ids[event.ID] || event.Timestamp == nil {
			t.Fatalf("无效的事件标识或时间: %v", event)
		}
		ids[event.ID] = true
		topics = append(topics, event.Topic)
	}
	if !slices.Equal(topics, []string{topic.SystemLoggedIn, topic.SystemReady, topic.SystemLogout, topic.SystemLoggedIn, topic.SystemReady}) || record.events[2].GetSystemLogout().GetReason() != systemtype.LogoutReasonSessionInvalid {
		t.Fatalf("系统事件顺序或原因错误: %v", record.events)
	}
}

// TestLoginNoticesSeparateSecrets 验证二维码、验证地址和扫码确认不会混为同一事件
func TestLoginNoticesSeparateSecrets(t *testing.T) {
	record := new(eventRecorder)
	var prompt, log bytes.Buffer
	app := &application{publisher: record, prompt: &prompt, logger: slog.New(slog.NewTextHandler(&log, nil))}
	for _, notice := range []coreport.LoginNotice{
		{Kind: coreport.LoginQRCode, QRCodeURL: "qr-only"}, {Kind: coreport.LoginVerification, VerifyURL: "private-verify"},
		{Kind: coreport.LoginScanState, ScanStatus: coreport.ScanConfirmed}, {Kind: coreport.LoginCompleted},
	} {
		if err := app.loginNotice(t.Context(), notice); err != nil {
			t.Fatal(err)
		}
	}
	if len(record.events) != 1 || record.events[0].GetSystemLogin().GetQRCodeURL() != "qr-only" || len(record.events[0].GetSystemLogin().GetQRCode()) != 0 {
		t.Fatal("只有二维码应发布给插件")
	}
	if !strings.Contains(prompt.String(), "登录二维码： qr-only") || !strings.Contains(prompt.String(), "private-verify") || log.Len() != 0 {
		t.Fatal("扫码和验证地址应出现在专用提示流，而非常规日志中")
	}
}

type loginFixture struct {
	coreport.Login                                                    // 不应被调用 Logout
	status         func(context.Context) (coreport.LoginState, error) // 查询状态入口
	scan           func(context.Context, coreport.LoginSink) error    // 一轮扫码入口
}

// Status 返回人工 Core 的状态
func (fixture *loginFixture) Status(ctx context.Context) (coreport.LoginState, error) {
	return fixture.status(ctx)
}

// Run 执行测试指定的扫码动作
func (fixture *loginFixture) Run(ctx context.Context, sink coreport.LoginSink) error {
	return fixture.scan(ctx, sink)
}

type syncFixture func(context.Context, coreport.SyncSink) (func() error, error)

// Start 登记人工同步输入
func (source syncFixture) Start(ctx context.Context, sink coreport.SyncSink) (func() error, error) {
	return source(ctx, sink)
}

type embedFixture struct {
	start func() error // 人工 Core 启动
	stop  func() error // 人工 Core 停止
}

// testDependencies 提供非目标能力的占位，任何意外业务调用都会让测试失败
func testDependencies() Dependencies {
	return Dependencies{
		Logger: slog.New(slog.NewTextHandler(io.Discard, nil)), LoginPrompt: io.Discard,
		Contact: &contactDirectory{}, Chatroom: struct{ coreport.Chatroom }{}, Message: &probeMessageStub{},
		CDN: struct{ coreport.CDN }{}, Favorite: struct{ coreport.Favorite }{}, Label: struct{ coreport.Label }{},
		Miniapp: struct{ coreport.Miniapp }{}, Moments: struct{ coreport.Moments }{}, Official: struct{ coreport.Official }{},
		Payment: struct{ coreport.Payment }{}, User: struct{ coreport.User }{},
	}
}

// Start 模拟同步完成的 Core 启动
func (fixture embedFixture) Start(context.Context) error { return fixture.start() }

// Stop 等待输入关闭后执行 Core 收尾
func (fixture embedFixture) Stop() error { return fixture.stop() }

// TestRunOrdersEmbedLifecycle 验证 Embed 源登记、Core、插件、登录状态的顺序及有序停止
func TestRunOrdersEmbedLifecycle(t *testing.T) {
	ctx, cancel := context.WithCancel(t.Context())
	defer cancel()
	paths, err := config.ResolvePaths(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	var steps []string
	scanDone := make(chan struct{})
	stopErr := errors.New("测试停止失败")
	deps := testDependencies()
	pluginConfig := filepath.Join(paths.PluginDirectory, "config.toml")
	deps.Login = &loginFixture{status: func(context.Context) (coreport.LoginState, error) {
		if _, err := os.Stat(pluginConfig); err != nil {
			t.Errorf("查询登录状态前插件管理器尚未启动: %v", err)
		}
		steps = append(steps, "plugins")
		steps = append(steps, "status")
		return coreport.LoginState{Status: coreport.LoginUnLoggedIn}, nil
	},
		scan: func(round context.Context, sink coreport.LoginSink) error {
			defer close(scanDone)
			if err := sink(round, coreport.LoginNotice{Kind: coreport.LoginQRCode, QRCode: []byte("qr")}); err != nil {
				return err
			}
			cancel()
			<-round.Done()
			return round.Err()
		}}
	deps.Sync = syncFixture(func(input context.Context, sink coreport.SyncSink) (func() error, error) {
		steps = append(steps, "subscribe")
		return func() error {
			if input.Err() == nil {
				t.Error("未先取消同步输入")
			}
			steps = append(steps, "unsubscribe")
			return nil
		}, nil
	})
	deps.Lifecycle = embedFixture{start: func() error {
		if _, err := os.Stat(pluginConfig); !os.IsNotExist(err) {
			t.Errorf("Core 启动前不应启动插件管理器，stat error: %v", err)
		}
		steps = append(steps, "core")
		return nil
	}, stop: func() error {
		select {
		case <-scanDone:
		default:
			t.Error("扫码未退出")
		}
		steps = append(steps, "stop")
		return stopErr
	}}
	cfg := config.Defaults()
	if err := Run(ctx, &cfg, paths, deps); !errors.Is(err, stopErr) {
		t.Fatalf("未返回实际停止结果: %v", err)
	}
	if !slices.Equal(steps, []string{"subscribe", "core", "plugins", "status", "unsubscribe", "stop"}) {
		t.Fatalf("生命周期顺序错误: %v", steps)
	}
	if _, err := os.Stat(paths.Contacts); !os.IsNotExist(err) {
		t.Fatalf("不应保存未绑定账号的缓存: %v", err)
	}
}

type recordSender struct {
	coreport.Message                                                // 非聊天记录发送应直接失败
	send             func(context.Context, string, coreport.Record) // 验证真实命令的会话和记录条目
}

// SendRecord 记录宿主实际发送的合并聊天记录
func (sender recordSender) SendRecord(ctx context.Context, receiver string, record coreport.Record) (coreport.SendResult, error) {
	sender.send(ctx, receiver, record)
	return coreport.SendResult{Result: coreport.OperationResult{BaseResponse: &coreport.BaseResponseData{Code: new(int32(0))}},
		Receipts: []coreport.SendReceipt{{Receiver: receiver, NewID: new(uint64(1))}}}, nil
}

// TestRunDrainsOwnerCommand 验证实际解析、命令路由及宿主发送可在外部取消后排空
func TestRunDrainsOwnerCommand(t *testing.T) {
	paths, err := config.ResolvePaths(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	synctest.Test(t, func(t *testing.T) {
		ctx, cancel := context.WithCancel(t.Context())
		defer cancel()
		var sink coreport.SyncSink
		deps := testDependencies()
		deps.Sync = syncFixture(func(_ context.Context, callback coreport.SyncSink) (func() error, error) {
			sink = callback
			return func() error { return nil }, nil
		})
		sent := 0
		deps.Message = recordSender{send: func(request context.Context, receiver string, record coreport.Record) {
			if request.Err() != nil || receiver != "alice" || len(record.Items) != 2 || record.Title != "插件列表" {
				t.Errorf("错误的命令回复: %s %v, err=%v", receiver, record, request.Err())
			}
			sent++
		}}
		polls := 0
		deps.Login = &loginFixture{status: func(input context.Context) (coreport.LoginState, error) {
			polls++
			if polls == 2 {
				created := int64(1234)
				err := sink(input, coreport.Event{Kind: coreport.EventNewMessage, Message: &coreport.IncomingMessage{
					ID: 1, NewID: 2, Sender: "alice", Receiver: "self", Type: 1, CreateTime: created, Content: "/pm list", Raw: &coreport.IncomingMessageData{CreateTime: &created}}})
				if err != nil {
					t.Error(err)
				}
				cancel()
			}
			return coreport.LoginState{Status: coreport.LoginOnline, Account: &coreport.ContactData{Username: "self"}}, nil
		}}
		cfg := config.Defaults()
		cfg.Owner = "nickname::管理员"
		if err := Run(ctx, &cfg, paths, deps); err != nil {
			t.Fatal(err)
		}
		if sent != 1 {
			t.Fatalf("期望一次 /pm list 回复，实际 %d", sent)
		}
	})
	for _, path := range []string{paths.Contacts, paths.Members} {
		if _, err := os.Stat(path); err != nil {
			t.Fatal(err)
		}
	}
}
