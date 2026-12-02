package main

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"os"
	"os/signal"
	"syscall"

	"github.com/golemwx/frame/adapters/http/cdn"
	"github.com/golemwx/frame/adapters/http/chatroom"
	"github.com/golemwx/frame/adapters/http/contact"
	"github.com/golemwx/frame/adapters/http/favorite"
	"github.com/golemwx/frame/adapters/http/httpclient"
	"github.com/golemwx/frame/adapters/http/label"
	"github.com/golemwx/frame/adapters/http/login"
	"github.com/golemwx/frame/adapters/http/message"
	"github.com/golemwx/frame/adapters/http/miniapp"
	"github.com/golemwx/frame/adapters/http/moments"
	"github.com/golemwx/frame/adapters/http/official"
	"github.com/golemwx/frame/adapters/http/payment"
	"github.com/golemwx/frame/adapters/http/syncstream"
	"github.com/golemwx/frame/adapters/http/user"
	"github.com/golemwx/frame/internal/app"
	"github.com/golemwx/frame/internal/config"
	"github.com/golemwx/frame/internal/logging"
	sdkframe "github.com/golemwx/sdk/frame"
)

// main 启动 HTTP 接入模式并处理进程停止信号
func main() {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	err := run(ctx, os.Args[1:])
	stop()
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

// run 读取 Frame 配置并将 HTTP 接入能力注入共享应用
func run(ctx context.Context, args []string) (runErr error) {
	flags := flag.NewFlagSet("frame-web", flag.ContinueOnError)
	coreURL := flags.String("core-url", "", "覆盖配置中的 Core HTTP 地址")
	configPath := flags.String("config", "", "Frame TOML 配置路径，默认为工作目录下 data/frame.toml")
	messageProbe := flags.Bool("message-probe", false, "仅解析并记录收到的消息，不启动插件或命令")
	if err := flags.Parse(args); err != nil {
		if errors.Is(err, flag.ErrHelp) {
			return nil
		}
		return err
	}
	if flags.NArg() != 0 {
		return errors.New("frame-web 不接受位置参数")
	}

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
	if *configPath == "" {
		*configPath = paths.FrameConfig
	}
	cfg, err := config.Load(*configPath)
	if err != nil {
		return err
	}
	if *coreURL != "" {
		cfg.Core.HTTP.BaseURL = *coreURL
		if err := cfg.Validate(); err != nil {
			return err
		}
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

	client, err := httpclient.New(httpclient.Options{
		BaseURL: cfg.Core.HTTP.BaseURL,
		Token:   cfg.Core.HTTP.Token,
	})
	if err != nil {
		return err
	}

	loginClient := login.New(client)
	contactClient := contact.New(client)
	messageClient := message.New(client)
	source := syncstream.New(client, loginClient, syncstream.Options{Logger: logger.Logger})
	if *messageProbe {
		err := app.RunMessageProbe(ctx, app.MessageProbeDependencies{
			Login:   loginClient,
			Contact: contactClient,
			Message: messageClient,
			Sync:    source,
			Logger:  logger.Logger,
			Paths:   paths,
		})
		if ctx.Err() != nil && errors.Is(err, ctx.Err()) {
			return nil
		}
		return err
	}

	return app.Run(ctx, cfg, paths, app.Dependencies{
		Login:       loginClient,
		Sync:        source,
		Contact:     contactClient,
		Chatroom:    chatroom.New(client),
		Message:     messageClient,
		CDN:         cdn.New(client),
		Favorite:    favorite.New(client),
		Label:       label.New(client),
		Miniapp:     miniapp.New(client),
		Moments:     moments.New(client),
		Official:    official.New(client),
		Payment:     payment.New(client),
		User:        user.New(client),
		Logger:      logger.Logger,
		LoginPrompt: os.Stderr,
	})
}
