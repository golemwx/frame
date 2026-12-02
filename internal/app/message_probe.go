package app

import (
	"context"
	"errors"
	"fmt"
	"io/fs"
	"log/slog"
	"sync"
	"time"

	"github.com/golemwx/frame/internal/cache"
	"github.com/golemwx/frame/internal/config"
	"github.com/golemwx/frame/internal/coreport"
	"github.com/golemwx/frame/internal/parser"
	chatroomtype "github.com/golemwx/sdk/types/chatroom"
	contacttype "github.com/golemwx/sdk/types/contact"
	eventtype "github.com/golemwx/sdk/types/event"
	"google.golang.org/protobuf/proto"
)

// MessageProbeDependencies 保存消息解析联调所需的 Core 接入能力
// 该最小装配不启动事件队列、插件或微信业务服务
type MessageProbeDependencies struct {
	Login   coreport.Login      // 提供 Core 在线状态和当前账号
	Contact coreport.Contact    // 查询联系人详情并补全联系人缓存
	Message coreport.Message    // 提供收到语音消息的转写能力
	Sync    coreport.SyncSource // 提供 Core 同步事件
	Logger  *slog.Logger        // 记录解析成功的事件摘要
	Paths   config.Paths        // 指定联系人和成员缓存文件路径
}

// RunMessageProbe 将 Core 同步事件接入 Parser，并把形成的 SDK 事件摘要写入日志
// 调用方取消 ctx 后停止同步源并返回
func RunMessageProbe(ctx context.Context, dependencies MessageProbeDependencies) (runErr error) {
	if ctx == nil {
		return errors.New("消息联调上下文不能为空")
	}
	if dependencies.Login == nil {
		return errors.New("消息联调登录接口不能为空")
	}
	if dependencies.Contact == nil {
		return errors.New("消息联调联系人接口不能为空")
	}
	if dependencies.Message == nil {
		return errors.New("消息联调消息接口不能为空")
	}
	if dependencies.Sync == nil {
		return errors.New("消息联调同步源不能为空")
	}
	if dependencies.Paths.Contacts == "" || dependencies.Paths.Members == "" {
		return errors.New("消息联调缓存文件路径不能为空")
	}

	logger := dependencies.Logger
	if logger == nil {
		logger = slog.Default()
	}

	state, err := dependencies.Login.Status(ctx)
	if err != nil {
		return fmt.Errorf("查询 Core 登录状态: %w", err)
	}
	if state.Status != coreport.LoginOnline {
		return fmt.Errorf("Core 尚未在线，当前状态为 %q", state.Status)
	}
	if state.Account == nil || state.Account.Username == "" {
		return errors.New("Core 在线状态未提供当前账号 username")
	}

	account, err := parser.Contact(*state.Account)
	if err != nil {
		return fmt.Errorf("转换当前账号资料: %w", err)
	}
	account.Type = contacttype.TypeSelf

	contacts := cache.NewContactCacheWithCore(dependencies.Contact)
	if err := contacts.SetAccount(account.GetUsername()); err != nil {
		return fmt.Errorf("绑定联系人缓存账号: %w", err)
	}
	if err := contacts.Load(ctx, dependencies.Paths.Contacts); err != nil {
		if errors.Is(err, context.Canceled) || errors.Is(err, context.DeadlineExceeded) {
			return fmt.Errorf("加载联系人缓存: %w", err)
		}
		if !errors.Is(err, fs.ErrNotExist) {
			logger.WarnContext(ctx, "忽略不可用的联系人缓存", "error", err)
		}
	}
	if _, err := contacts.Apply(account); err != nil {
		return fmt.Errorf("安装当前账号资料: %w", err)
	}

	members := cache.NewMemberCache()
	if err := members.SetAccount(account.GetUsername()); err != nil {
		return fmt.Errorf("绑定群成员缓存账号: %w", err)
	}
	if err := members.Load(ctx, dependencies.Paths.Members); err != nil {
		if errors.Is(err, context.Canceled) || errors.Is(err, context.DeadlineExceeded) {
			return fmt.Errorf("加载群成员缓存: %w", err)
		}
		if !errors.Is(err, fs.ErrNotExist) {
			logger.WarnContext(ctx, "忽略不可用的群成员缓存", "error", err)
		}
	}

	saveCtx, stopSaving := context.WithCancel(ctx)
	var saveWait sync.WaitGroup
	startCacheSaveLoop(saveCtx, &saveWait, logger, "联系人", dependencies.Paths.Contacts, contacts.Save)
	startCacheSaveLoop(saveCtx, &saveWait, logger, "群成员", dependencies.Paths.Members, members.Save)
	defer func() {
		stopSaving()
		saveWait.Wait()

		shutdownCtx, cancel := context.WithTimeout(context.Background(), shutdownTimeout)
		defer cancel()
		if err := contacts.Save(shutdownCtx, dependencies.Paths.Contacts); err != nil {
			runErr = errors.Join(runErr, fmt.Errorf("保存联系人缓存: %w", err))
		}
		if err := members.Save(shutdownCtx, dependencies.Paths.Members); err != nil {
			runErr = errors.Join(runErr, fmt.Errorf("保存群成员缓存: %w", err))
		}
	}()

	accountSource := &probeAccount{account: account}
	messageParser, err := parser.New(contacts, members, logPublisher{logger: logger, contacts: contacts}, accountSource, dependencies.Message)
	if err != nil {
		return fmt.Errorf("构造消息解析器: %w", err)
	}

	stop, err := dependencies.Sync.Start(ctx, func(eventCtx context.Context, event coreport.Event) error {
		return messageParser.Handle(eventCtx, event)
	})
	if err != nil {
		return fmt.Errorf("启动 Core 同步源: %w", err)
	}
	if stop == nil {
		return errors.New("Core 同步源未返回停止函数")
	}

	logger.InfoContext(ctx, "Core 在线，开始接收并解析同步事件")
	<-ctx.Done()
	if err := stop(); err != nil {
		return fmt.Errorf("停止 Core 同步源: %w", err)
	}
	return nil
}

// probeAccount 提供本轮联调已确认的账号资料副本
type probeAccount struct {
	account *contacttype.Contact // 本轮运行绑定的账号资料
}

// Account 返回当前账号资料副本
func (source *probeAccount) Account() (*contacttype.Contact, error) {
	if source == nil || source.account == nil {
		return nil, errors.New("联调账号资料不可用")
	}
	return proto.Clone(source.account).(*contacttype.Contact), nil
}

// logPublisher 将 SDK 事件摘要写入日志
type logPublisher struct {
	logger   *slog.Logger        // 摘要日志器
	contacts *cache.ContactCache // 摘要联系人资料
}

// Publish 记录已解析消息的会话、类型和正文
func (publisher logPublisher) Publish(ctx context.Context, event *eventtype.Event) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	if event == nil {
		return errors.New("不能记录空 SDK 事件")
	}

	message := event.GetMessage()
	if message == nil {
		publisher.logger.InfoContext(ctx, "同步事件已解析并记录",
			"topic", event.GetTopic(),
			"event_id", event.GetID(),
		)
		return nil
	}

	publisher.logger.InfoContext(ctx, formatMessageSummary(message, publisher.contacts))
	return nil
}

// startCacheSaveLoop 按固定间隔保存一份缓存
func startCacheSaveLoop(
	ctx context.Context,
	wait *sync.WaitGroup,
	logger *slog.Logger,
	name string,
	path string,
	save func(context.Context, string) error,
) {
	wait.Add(1)
	go func() {
		defer wait.Done()
		ticker := time.NewTicker(cache.SaveInterval)
		defer ticker.Stop()
		for {
			select {
			case <-ctx.Done():
				return
			case <-ticker.C:
				if err := save(ctx, path); err != nil && ctx.Err() == nil {
					logger.WarnContext(ctx, "定期保存缓存失败", "cache", name, "error", err)
				}
			}
		}
	}()
}

// memberNickname 优先返回成员昵称，再回退到群内显示名或 username
func memberNickname(member *chatroomtype.Member) string {
	if member == nil {
		return ""
	}
	if member.GetNickname() != "" {
		return member.GetNickname()
	}
	if member.GetDisplayName() != "" {
		return member.GetDisplayName()
	}
	return member.GetUsername()
}

// contactNickname 优先返回消息昵称，再查联系人缓存，最后回退到 username
func contactNickname(contact *contacttype.Contact, contacts *cache.ContactCache) string {
	if contact == nil {
		return ""
	}
	if contact.GetNickname() != "" {
		return contact.GetNickname()
	}
	if username := contact.GetUsername(); username != "" && contacts != nil {
		cached, err := contacts.Get(username)
		if err == nil && cached.GetNickname() != "" {
			return cached.GetNickname()
		}
	}
	return contact.GetUsername()
}
