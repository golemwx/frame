package app

import (
	"context"
	"crypto/rand"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"path/filepath"
	"reflect"
	"sync"

	"github.com/golemwx/frame/internal/cache"
	"github.com/golemwx/frame/internal/commands"
	"github.com/golemwx/frame/internal/config"
	"github.com/golemwx/frame/internal/coreport"
	"github.com/golemwx/frame/internal/events"
	"github.com/golemwx/frame/internal/host"
	hostcdn "github.com/golemwx/frame/internal/host/cdn"
	hostchatroom "github.com/golemwx/frame/internal/host/chatroom"
	hostcontact "github.com/golemwx/frame/internal/host/contact"
	hostfavorite "github.com/golemwx/frame/internal/host/favorite"
	hostlabel "github.com/golemwx/frame/internal/host/label"
	hostmessage "github.com/golemwx/frame/internal/host/message"
	hostminiapp "github.com/golemwx/frame/internal/host/miniapp"
	hostmoments "github.com/golemwx/frame/internal/host/moments"
	hostofficial "github.com/golemwx/frame/internal/host/official"
	hostpayment "github.com/golemwx/frame/internal/host/payment"
	hostuser "github.com/golemwx/frame/internal/host/user"
	"github.com/golemwx/frame/internal/parser"
	"github.com/golemwx/frame/internal/plugins"
	"github.com/golemwx/sdk/topic"
	eventtype "github.com/golemwx/sdk/types/event"
	systemtype "github.com/golemwx/sdk/types/system"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
	"google.golang.org/protobuf/types/known/timestamppb"
)

// Dependencies 持有本次运行的 Core 能力和借用输出资源
type Dependencies struct {
	Login       coreport.Login      // 登录状态与扫码流程
	Sync        coreport.SyncSource // Core 同步输入源
	Lifecycle   coreport.Lifecycle  // Embed 模式启停 Core，Web 留空
	Contact     coreport.Contact    // 联系人底层操作
	Chatroom    coreport.Chatroom   // 群底层操作
	Message     coreport.Message    // 消息底层操作
	CDN         coreport.CDN        // 媒体上传下载
	Favorite    coreport.Favorite   // 收藏底层操作
	Label       coreport.Label      // 标签底层操作
	Miniapp     coreport.Miniapp    // 小程序底层操作
	Moments     coreport.Moments    // 朋友圈底层操作
	Official    coreport.Official   // 公众号底层操作
	Payment     coreport.Payment    // 支付底层操作
	User        coreport.User       // 当前账号底层操作
	Logger      *slog.Logger        // 共享基础日志
	LoginPrompt io.Writer           // 入口提供的扫码和人工验证提示输出
}

// Run 使用已解析配置和 Core 接入能力装配并运行 Frame
func Run(ctx context.Context, cfg *config.Config, paths config.Paths, dependencies Dependencies) error {
	if err := validateRun(ctx, cfg, paths, dependencies); err != nil {
		return err
	}
	if err := cfg.Validate(); err != nil {
		return fmt.Errorf("校验 Frame 配置: %w", err)
	}
	logger := dependencies.Logger
	if ctx.Err() != nil {
		return nil
	}

	contacts := cache.NewContactCacheWithCore(dependencies.Contact)
	members := cache.NewMemberCache()
	state := new(runState)
	dispatcher, err := events.New(events.Options{Logger: logger})
	if err != nil {
		return fmt.Errorf("构造事件分发器: %w", err)
	}

	messagePublisher := messageLogPublisher{publisher: dispatcher, logger: logger, contacts: contacts}
	messageParser, err := parser.New(contacts, members, messagePublisher, state, dependencies.Message)
	if err != nil {
		return fmt.Errorf("构造同步事件解析器: %w", err)
	}
	contactService, err := hostcontact.New(hostcontact.Dependencies{
		Core: dependencies.Contact, Contacts: contacts, State: state, Owner: state, Logger: logger,
	})
	if err != nil {
		return fmt.Errorf("构造联系人宿主: %w", err)
	}
	chatroomService, err := hostchatroom.New(hostchatroom.Dependencies{
		Core: dependencies.Chatroom, ContactCore: dependencies.Contact,
		Contacts: contacts, Members: members, State: state, Logger: logger,
	})
	if err != nil {
		return fmt.Errorf("构造群聊宿主: %w", err)
	}
	messageService, err := hostmessage.New(hostmessage.Dependencies{
		Core: dependencies.Message, Publisher: messagePublisher, State: state, Logger: logger,
	})
	if err != nil {
		return fmt.Errorf("构造消息宿主: %w", err)
	}
	cdnService, err := hostcdn.New(hostcdn.Dependencies{
		Core: dependencies.CDN, State: state, Logger: logger,
	})
	if err != nil {
		return fmt.Errorf("构造 CDN 宿主: %w", err)
	}
	favoriteService, err := hostfavorite.New(hostfavorite.Dependencies{Core: dependencies.Favorite, State: state})
	if err != nil {
		return fmt.Errorf("构造收藏宿主: %w", err)
	}
	labelService, err := hostlabel.New(hostlabel.Dependencies{Core: dependencies.Label, State: state})
	if err != nil {
		return fmt.Errorf("构造标签宿主: %w", err)
	}
	miniappService, err := hostminiapp.New(hostminiapp.Dependencies{Core: dependencies.Miniapp, State: state})
	if err != nil {
		return fmt.Errorf("构造小程序宿主: %w", err)
	}
	momentsService, err := hostmoments.New(hostmoments.Dependencies{Core: dependencies.Moments, State: state})
	if err != nil {
		return fmt.Errorf("构造朋友圈宿主: %w", err)
	}
	officialService, err := hostofficial.New(hostofficial.Dependencies{Core: dependencies.Official, State: state})
	if err != nil {
		return fmt.Errorf("构造公众号宿主: %w", err)
	}
	paymentService, err := hostpayment.New(hostpayment.Dependencies{Core: dependencies.Payment, State: state})
	if err != nil {
		return fmt.Errorf("构造支付宿主: %w", err)
	}
	userService, err := hostuser.New(hostuser.Dependencies{Core: dependencies.User, State: state})
	if err != nil {
		return fmt.Errorf("构造用户宿主: %w", err)
	}
	services, err := host.Register(
		contactService, chatroomService, messageService, cdnService, favoriteService, labelService,
		miniappService, momentsService, officialService, paymentService, userService,
	)
	if err != nil {
		return fmt.Errorf("注册 SDK 宿主服务: %w", err)
	}
	manager, err := plugins.New(paths.PluginDirectory, services, plugins.Options{
		Logger: logger, Owner: state, Contacts: contacts,
	})
	if err != nil {
		return fmt.Errorf("构造插件管理器: %w", err)
	}
	router, err := commands.New(manager, contactService, chatroomService, &replyService{
		state: state, capabilities: services, cdn: cdnService, messages: messageService,
	}, commands.Options{Logger: logger})
	if err != nil {
		return fmt.Errorf("构造命令路由: %w", err)
	}
	if err := dispatcher.Bind(manager, services, router); err != nil {
		return fmt.Errorf("绑定事件分发依赖: %w", err)
	}

	app := &application{
		config: cfg, paths: paths, dependencies: dependencies, logger: logger, prompt: dependencies.LoginPrompt,
		contacts: contacts, members: members, state: state, parser: messageParser,
		dispatcher: dispatcher, publisher: dispatcher, manager: manager,
	}
	return app.run(ctx)
}

// application 的登录轮与保存任务由运行协程独占，只有账号状态由宿主并发读取
type application struct {
	config       *config.Config      // 已解析的配置
	paths        config.Paths        // 部署路径
	dependencies Dependencies        // 当前模式的接入能力
	logger       *slog.Logger        // 共享诊断日志
	prompt       io.Writer           // 专用扫码与人工验证提示流
	contacts     *cache.ContactCache // 共享联系人缓存
	members      *cache.MemberCache  // 共享群成员缓存
	state        *runState           // 账号和授权状态
	parser       *parser.Parser      // 唯一同步事件入口
	dispatcher   *events.Dispatcher  // 事件分发与排空
	publisher    parser.Publisher    // 系统事件与解析器共用的队列
	manager      *plugins.Manager    // 插件生命周期

	loginCancel      context.CancelFunc // 当前扫码轮的取消入口
	loginDone        <-chan error       // 当前扫码轮的完成结果
	saveCancel       context.CancelFunc // 两个周期保存任务的停止入口
	saveWait         sync.WaitGroup     // 等待周期保存任务结束
	contactFileReady bool               // 已处理联系人缓存文件，可以保存
	memberFileReady  bool               // 已处理成员缓存文件，可以保存
	loggedIn         bool               // 本轮已发布 LoggedIn
	readyAnnounced   bool               // 本轮已发布 Ready
}

// run 按接入模式启动 Core、插件和输入源，并在返回前完成有界清理
func (app *application) run(ctx context.Context) (runErr error) {
	dispatchCtx, stopDispatch := context.WithCancel(context.WithoutCancel(ctx))
	defer stopDispatch()
	go app.dispatcher.Run(dispatchCtx)
	startPublished := false
	var stopSync, stopCore func() error
	inputCtx, stopInput := context.WithCancel(ctx)
	defer func() {
		stopInput()
		cleanupCtx, cancel := context.WithTimeout(context.Background(), shutdownTimeout)
		defer cancel()
		if ctx.Err() != nil && (errors.Is(runErr, ctx.Err()) || status.Code(runErr) == status.FromContextError(ctx.Err()).Code()) {
			runErr = nil
		}
		cleanupErr := app.shutdown(cleanupCtx, stopDispatch, stopSync, stopCore, startPublished)
		runErr = errors.Join(runErr, cleanupErr)
	}()

	startSync := func() error {
		stop, err := app.dependencies.Sync.Start(inputCtx, app.parser.Handle)
		stopSync = stop
		if err != nil {
			return fmt.Errorf("启动 Core 同步源: %w", err)
		}
		if stop == nil {
			return errors.New("Core 同步源未返回停止函数")
		}
		return nil
	}
	startCore := func() error {
		coreCtx, cancelCore := context.WithCancel(context.WithoutCancel(ctx))
		stopCore = func() error {
			cancelCore()
			return app.dependencies.Lifecycle.Stop()
		}
		// 启动期间可由调用方取消；启动成功后由停止流程在插件排空后关闭 Core
		stopInitCancel := context.AfterFunc(inputCtx, cancelCore)
		err := app.dependencies.Lifecycle.Start(coreCtx)
		stopInitCancel()
		if err != nil {
			return fmt.Errorf("启动 Embed Core: %w", err)
		}
		return nil
	}

	if app.dependencies.Lifecycle != nil {
		if err := startSync(); err != nil {
			return err
		}
		if err := startCore(); err != nil {
			return err
		}
	}
	if err := app.manager.Start(inputCtx); err != nil {
		return fmt.Errorf("启动插件管理器: %w", err)
	}
	if err := app.publish(inputCtx, &eventtype.Event{
		Topic: topic.SystemStart, Data: &eventtype.Event_SystemStart{SystemStart: &systemtype.Start{}},
	}); err != nil {
		return fmt.Errorf("发布启动事件: %w", err)
	}
	startPublished = true

	if app.dependencies.Lifecycle == nil {
		if err := startSync(); err != nil {
			return err
		}
	}

	app.logger.InfoContext(inputCtx, "Frame 应用已启动，开始检查 Core 状态")
	return app.monitor(inputCtx)
}

// validateRun 拒绝缺少接入能力、路径或已取消上下文的运行请求
func validateRun(ctx context.Context, cfg *config.Config, paths config.Paths, dependencies Dependencies) error {
	if ctx == nil {
		return errors.New("Frame 运行上下文不能为空")
	}
	if cfg == nil {
		return errors.New("Frame 配置不能为空")
	}
	if dependencies.Logger == nil || nilDependency(dependencies.LoginPrompt) {
		return status.Error(codes.InvalidArgument, "必须提供共享日志和登录提示输出")
	}
	for _, path := range []string{paths.Contacts, paths.Members, paths.PluginDirectory} {
		if path == "" || !filepath.IsAbs(path) {
			return errors.New("缓存和插件目录必须使用已解析的绝对路径")
		}
	}
	for name, dependency := range map[string]any{
		"登录": dependencies.Login, "同步源": dependencies.Sync, "联系人": dependencies.Contact,
		"群聊": dependencies.Chatroom, "消息": dependencies.Message, "CDN": dependencies.CDN,
		"收藏": dependencies.Favorite, "标签": dependencies.Label, "小程序": dependencies.Miniapp,
		"朋友圈": dependencies.Moments, "公众号": dependencies.Official, "支付": dependencies.Payment,
		"用户": dependencies.User,
	} {
		if nilDependency(dependency) {
			return fmt.Errorf("%s Core 接口不能为空", name)
		}
	}
	if dependencies.Lifecycle != nil && nilDependency(dependencies.Lifecycle) {
		return errors.New("Embed Core 生命周期接口不能为空")
	}
	return nil
}

// nilDependency 同时识别接口中的 nil 指针等空动态值
func nilDependency(dependency any) bool {
	if dependency == nil {
		return true
	}
	value := reflect.ValueOf(dependency)
	switch value.Kind() {
	case reflect.Chan, reflect.Func, reflect.Interface, reflect.Map, reflect.Pointer, reflect.Slice:
		return value.IsNil()
	default:
		return false
	}
}

// shutdown 按统一顺序停止输入、排空事件、关闭插件并保存两份缓存
func (app *application) shutdown(
	ctx context.Context,
	stopDispatch context.CancelFunc,
	stopSync, stopCore func() error,
	startPublished bool,
) error {
	var result error
	if stopSync != nil {
		if err := stopSync(); err != nil {
			result = errors.Join(result, fmt.Errorf("停止 Core 同步源: %w", err))
		}
	}
	if app.loginCancel != nil {
		app.loginCancel()
		select {
		case <-app.loginDone:
		case <-ctx.Done():
			result = errors.Join(result, fmt.Errorf("等待登录流程退出: %w", ctx.Err()))
		}
	}
	if startPublished {
		if err := app.publish(ctx, &eventtype.Event{
			Topic: topic.SystemStop, Data: &eventtype.Event_SystemStop{SystemStop: &systemtype.Stop{}},
		}); err != nil {
			result = errors.Join(result, fmt.Errorf("发布停止事件: %w", err))
		}
	}
	if err := app.dispatcher.CloseInput(ctx); err != nil {
		result = errors.Join(result, fmt.Errorf("关闭事件输入: %w", err))
	}
	if err := app.dispatcher.Drain(ctx); err != nil {
		result = errors.Join(result, fmt.Errorf("排空事件队列: %w", err))
		stopDispatch()
	}
	if err := app.manager.Close(ctx); err != nil {
		result = errors.Join(result, fmt.Errorf("关闭插件管理器: %w", err))
	}
	app.stopSaving()
	if err := app.saveCaches(ctx); err != nil {
		result = errors.Join(result, err)
	}
	if stopCore != nil {
		if err := stopCore(); err != nil {
			result = errors.Join(result, fmt.Errorf("停止 Embed Core: %w", err))
		}
	}
	return result
}

// publish 生成唯一系统事件并投递到共享队列
func (app *application) publish(ctx context.Context, event *eventtype.Event) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	event.ID = rand.Text()
	event.Timestamp = timestamppb.Now()
	return app.publisher.Publish(ctx, event)
}

// saveCaches 顺序保存已绑定账号的联系人和成员缓存
func (app *application) saveCaches(ctx context.Context) error {
	var contactErr, memberErr error
	if app.contactFileReady {
		contactErr = app.contacts.Save(ctx, app.paths.Contacts)
	}
	if app.memberFileReady {
		memberErr = app.members.Save(ctx, app.paths.Members)
	}
	if contactErr != nil {
		contactErr = fmt.Errorf("保存联系人缓存: %w", contactErr)
	}
	if memberErr != nil {
		memberErr = fmt.Errorf("保存群成员缓存: %w", memberErr)
	}
	return errors.Join(contactErr, memberErr)
}

// stopSaving 先停止两个周期任务并等待各自文件写入结束
func (app *application) stopSaving() {
	if app.saveCancel != nil {
		app.saveCancel()
	}
	app.saveWait.Wait()
}

// startSaving 为两份缓存各创建一个可停止的固定周期保存任务
func (app *application) startSaving() {
	if app.saveCancel != nil {
		return
	}
	ctx, cancel := context.WithCancel(context.Background())
	app.saveCancel = cancel
	startCacheSaveLoop(ctx, &app.saveWait, app.logger, "联系人", app.paths.Contacts, app.contacts.Save)
	startCacheSaveLoop(ctx, &app.saveWait, app.logger, "群成员", app.paths.Members, app.members.Save)
}

var _ host.State = (*runState)(nil)
var _ plugins.OwnerSource = (*runState)(nil)
