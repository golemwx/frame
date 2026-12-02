package main

import (
	"context"
	"errors"
	"fmt"
	"os"
	"os/signal"
	"syscall"

	core "github.com/golemwx/core"
	"github.com/golemwx/frame/adapters/embed/cdn"
	"github.com/golemwx/frame/adapters/embed/chatroom"
	"github.com/golemwx/frame/adapters/embed/contact"
	"github.com/golemwx/frame/adapters/embed/favorite"
	"github.com/golemwx/frame/adapters/embed/label"
	"github.com/golemwx/frame/adapters/embed/lifecycle"
	"github.com/golemwx/frame/adapters/embed/login"
	"github.com/golemwx/frame/adapters/embed/message"
	"github.com/golemwx/frame/adapters/embed/miniapp"
	"github.com/golemwx/frame/adapters/embed/moments"
	"github.com/golemwx/frame/adapters/embed/official"
	"github.com/golemwx/frame/adapters/embed/payment"
	"github.com/golemwx/frame/adapters/embed/syncstream"
	"github.com/golemwx/frame/adapters/embed/user"
	"github.com/golemwx/frame/internal/app"
	"github.com/golemwx/frame/internal/config"
	"github.com/golemwx/frame/internal/logging"
	sdkframe "github.com/golemwx/sdk/frame"
)

// main 启动 Embed 接入模式并处理进程停止信号
func main() {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	err := run(ctx)
	stop()
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

// run 读取 Frame 配置并注入 Embed 接入能力，由共享应用控制 Core 启停
func run(ctx context.Context) (runErr error) {
	instanceLock, err := sdkframe.AcquireInstanceLock()
	if err != nil {
		return fmt.Errorf("获取 Frame 单例锁: %w", err)
	}
	defer func() {
		if err := instanceLock.Close(); err != nil {
			runErr = errors.Join(runErr, fmt.Errorf("释放 Frame 单例锁: %w", err))
		}
	}()

	paths, err := config.ResolvePaths(".")
	if err != nil {
		return err
	}
	cfg, err := config.Load(paths.FrameConfig)
	if err != nil {
		return err
	}

	logger, err := logging.New(cfg.Logging, paths.Logs, os.Stderr)
	if err != nil {
		return err
	}
	defer func() {
		if err := logger.Close(); err != nil {
			runErr = errors.Join(runErr, fmt.Errorf("关闭 Frame 日志: %w", err))
		}
	}()

	return app.Run(ctx, cfg, paths, app.Dependencies{
		Login:       login.New(),
		Sync:        syncstream.New(logger.Logger),
		Lifecycle:   lifecycle.New(core.Option{Logger: logger.Logger}),
		Contact:     contact.New(),
		Chatroom:    chatroom.New(),
		Message:     message.New(),
		CDN:         cdn.New(),
		Favorite:    favorite.New(),
		Label:       label.New(),
		Miniapp:     miniapp.New(),
		Moments:     moments.New(),
		Official:    official.New(),
		Payment:     payment.New(),
		User:        user.New(),
		Logger:      logger.Logger,
		LoginPrompt: os.Stderr,
	})
}
