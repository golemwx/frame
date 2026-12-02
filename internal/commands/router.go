package commands

import (
	"context"
	"log/slog"
	"reflect"
	"strings"
	"unicode"

	"github.com/golemwx/frame/internal/host"
	"github.com/golemwx/frame/internal/plugins"
	commandtype "github.com/golemwx/sdk/types/command"
	contacttype "github.com/golemwx/sdk/types/contact"
	eventtype "github.com/golemwx/sdk/types/event"
	messagetype "github.com/golemwx/sdk/types/message"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

// Contacts 提供管理员身份、联系人选择及强制刷新
type Contacts interface {
	// GetOwner 读取当前已绑定管理员的联系人资料
	GetOwner(context.Context) (*contacttype.Contact, error)
	// Get 按 selector 读取唯一联系人
	Get(context.Context, string) (*contacttype.Contact, error)
	// Refresh 强制刷新联系人资料
	Refresh(context.Context, string) (host.RefreshResult, error)
}

// Chatrooms 提供群资料及成员的强制刷新
type Chatrooms interface {
	// Refresh 强制刷新群资料
	Refresh(context.Context, string) (host.RefreshResult, error)
	// RefreshMembers 强制刷新群完整成员名单
	RefreshMembers(context.Context, string) (host.RefreshResult, error)
}

// Replies 将回复发回来源会话，共用一次回复预算
type Replies interface {
	// Text 向来源会话发送普通文本
	Text(context.Context, *messagetype.Message, string) error
	// CommandNotice 向来源会话发送命令提示
	CommandNotice(context.Context, *messagetype.Message, string) error
	// Record 向来源会话发送聊天记录
	Record(context.Context, *messagetype.Message, *messagetype.Record) error
}

// Options 注入可选的结构化日志
type Options struct {
	Logger *slog.Logger // nil 使用默认日志
}

// Router 识别并分派入站文本命令
type Router struct {
	manager  *plugins.Manager // 唯一的插件路由与管理器
	contacts Contacts         // 共享管理员身份及联系人服务
	replies  Replies          // 来源会话回复入口
	logger   *slog.Logger     // 命令失败的安全诊断日志
}

// New 校验依赖并在同一管理器内登记两个内建命令
func New(manager *plugins.Manager, contacts Contacts, rooms Chatrooms, replies Replies, options Options) (*Router, error) {
	if manager == nil || nilDependency(contacts) || nilDependency(rooms) || nilDependency(replies) {
		return nil, status.Error(codes.InvalidArgument, "命令路由依赖不能为空")
	}
	logger := options.Logger
	if logger == nil {
		logger = slog.Default()
	}
	router := &Router{manager: manager, contacts: contacts, replies: replies, logger: logger}
	if err := manager.RegisterBuiltins(
		&pmPlugin{},
		&cmPlugin{contacts: contacts, rooms: rooms},
	); err != nil {
		return nil, err
	}
	return router, nil
}

// nilDependency 拒绝接口中的空指针及其他空动态值
func nilDependency(value any) bool {
	switch v := reflect.ValueOf(value); v.Kind() {
	case reflect.Invalid:
		return true
	case reflect.Chan, reflect.Func, reflect.Interface, reflect.Map, reflect.Pointer, reflect.Slice:
		return v.IsNil()
	default:
		return false
	}
}

// Handle 识别入站命令，并且至多分派给一个命令路由
func (router *Router) Handle(ctx context.Context, event *eventtype.Event) (bool, error) {
	if event == nil || router == nil || ctx == nil {
		return false, nil
	}
	message := event.GetMessage()
	text, isText := message.GetData().(*messagetype.Message_Text)
	if message == nil || !isText || text == nil || text.Text == nil || message.GetDirection() != messagetype.DirectionInbound {
		return false, nil
	}
	raw := text.Text.GetContent()
	if !strings.HasPrefix(raw, "/") {
		return false, nil
	}
	if err := ctx.Err(); err != nil {
		return true, err
	}
	root, _ := splitRoot(raw)
	var result plugins.CommandResult
	switch root {
	case "":
		result = textResult("可用入口：/pm --help、/cm --help")
	case "golem":
		result = textResult("/golem 为保留入口")
	default:
		route, ok := router.manager.LookupCommand(root)
		if !ok {
			result.Notice = "命令不存在：/" + root
			break
		}
		budget := commandTimeout
		if route.Kind == plugins.KindBuiltin {
			budget = adminTimeout
		}
		request, cancel := context.WithTimeout(ctx, budget)
		invocation := &commandtype.Invocation{Raw: raw, Message: message, Owner: router.isOwner(request, message)}
		result, err := route.Command(request, invocation)
		cancel()
		if err != nil {
			code := errorCode(err)
			router.logger.DebugContext(ctx, "命令调用失败", "plugin", route.ID, "code", code.String())
			result = commandError(route.Kind, code)
		}
		return true, router.reply(ctx, message, result)
	}
	return true, router.reply(ctx, message, result)
}

// splitRoot 提取第一个裸 token，保留后续参数原文
func splitRoot(raw string) (root, arguments string) {
	if index := strings.IndexFunc(raw, unicode.IsSpace); index >= 0 {
		return strings.TrimPrefix(raw[:index], "/"), raw[index:]
	}
	return strings.TrimPrefix(raw, "/"), ""
}
