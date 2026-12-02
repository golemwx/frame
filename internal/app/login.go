package app

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/golemwx/frame/internal/cache"
	"github.com/golemwx/frame/internal/coreport"
	"github.com/golemwx/sdk/topic"
	contacttype "github.com/golemwx/sdk/types/contact"
	eventtype "github.com/golemwx/sdk/types/event"
	systemtype "github.com/golemwx/sdk/types/system"
)

// monitor 串行检查登录状态；扫码单独运行以免阻塞状态查询
func (app *application) monitor(ctx context.Context) error {
	ticker := time.NewTicker(loginPollInterval)
	defer ticker.Stop()
	for ctx.Err() == nil {
		select {
		case err := <-app.loginDone:
			app.loginCancel()
			app.loginDone, app.loginCancel = nil, nil
			if err != nil && !errors.Is(err, context.Canceled) {
				app.logger.WarnContext(ctx, "本轮扫码未完成，将根据登录状态重试")
			}
		default:
		}
		input, err := app.dependencies.Login.Status(ctx)
		if err != nil {
			app.state.setReady(false)
			app.logger.WarnContext(ctx, "无法确认 Core 登录状态")
		} else if err := app.handleStatus(ctx, input); err != nil {
			return err
		}
		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-ticker.C:
		}
	}
	return ctx.Err()
}

// handleStatus 只按实际所见的在线或未登录状态开启和结束一轮认证
func (app *application) handleStatus(ctx context.Context, input coreport.LoginState) error {
	if input.Status == coreport.LoginOnline {
		if app.loginCancel != nil {
			app.loginCancel()
		}
		return app.handleOnline(ctx, input.Account)
	}
	app.state.setReady(false)
	if input.Status != coreport.LoginUnLoggedIn {
		return nil
	}
	if app.loggedIn {
		if err := app.publish(ctx, &eventtype.Event{
			Topic: topic.SystemLogout, Data: &eventtype.Event_SystemLogout{SystemLogout: &systemtype.Logout{
				Reason: systemtype.LogoutReasonSessionInvalid,
			}},
		}); err != nil {
			return fmt.Errorf("发布会话失效事件: %w", err)
		}
		app.loggedIn, app.readyAnnounced = false, false
	}
	if app.loginDone == nil && ctx.Err() == nil {
		round, cancel := context.WithCancel(ctx)
		done := make(chan error, 1)
		app.loginDone, app.loginCancel = done, cancel
		app.logger.InfoContext(ctx, "Core 未登录，开始扫码登录")
		go func() { done <- app.dependencies.Login.Run(round, app.loginNotice) }()
	}
	return ctx.Err()
}

// loginNotice 向插件发布二维码，并通过专用提示流展示扫码和人工验证地址
func (app *application) loginNotice(ctx context.Context, notice coreport.LoginNotice) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	switch notice.Kind {
	case coreport.LoginQRCode:
		if len(notice.QRCode) == 0 && notice.QRCodeURL == "" {
			return errors.New("登录通知缺少二维码")
		}
		if err := app.publish(ctx, &eventtype.Event{
			Topic: topic.SystemLogin, Data: &eventtype.Event_SystemLogin{SystemLogin: &systemtype.Login{
				QRCode: bytes.Clone(notice.QRCode), QRCodeURL: notice.QRCodeURL,
			}},
		}); err != nil {
			return err
		}

		// 终端不可用时仍允许已收到事件的推送插件协助登录
		if notice.QRCodeURL != "" {
			if _, err := fmt.Fprintln(app.prompt, "请使用微信扫描登录二维码：", notice.QRCodeURL); err != nil {
				app.logger.WarnContext(ctx, "无法输出扫码提示")
			}
		} else {
			app.logger.InfoContext(ctx, "已收到登录二维码图片，请通过推送插件查看")
		}
		return nil
	case coreport.LoginVerification:
		_, err := fmt.Fprintln(app.prompt, "微信登录需要人工验证：", notice.Message, notice.VerifyURL)
		return err
	case coreport.LoginScanState, coreport.LoginCompleted:
		return nil
	default:
		return errors.New("无法识别的 Core 登录通知")
	}
}

// handleOnline 先确认账号，然后准备必要缓存，不因轮询而重复发布系统事件
func (app *application) handleOnline(ctx context.Context, input *coreport.ContactData) error {
	if input == nil || input.Username == "" {
		app.state.setReady(false)
		app.logger.WarnContext(ctx, "Core 在线状态缺少账号资料")
		return nil
	}
	account, err := cache.ContactFromCore(*input)
	if err != nil {
		return err
	}
	account.Type = contacttype.TypeSelf
	if err := app.state.confirmAccount(account); err != nil {
		return err
	}
	if !app.loggedIn {
		if err := app.publish(ctx, &eventtype.Event{
			Topic: topic.SystemLoggedIn, Data: &eventtype.Event_SystemLoggedIn{SystemLoggedIn: &systemtype.LoggedIn{Account: account}},
		}); err != nil {
			return fmt.Errorf("发布账号登录事件: %w", err)
		}
		app.loggedIn = true
		app.logger.InfoContext(ctx, "Core 已在线，开始准备缓存")
	}
	if !app.readyAnnounced {
		if err := app.prepareCaches(ctx, account); err != nil {
			app.state.setReady(false)
			app.logger.WarnContext(ctx, "账号缓存尚未准备完成", "error", err)
			return ctx.Err()
		}
		app.bindOwner(ctx)
		if err := ctx.Err(); err != nil {
			return err
		}
		app.state.setReady(true)
		if err := app.publish(ctx, &eventtype.Event{
			Topic: topic.SystemReady, Data: &eventtype.Event_SystemReady{SystemReady: &systemtype.Ready{}},
		}); err != nil {
			return fmt.Errorf("发布业务就绪事件: %w", err)
		}
		app.readyAnnounced = true
		app.logger.InfoContext(ctx, "Frame 业务已就绪")
		return nil
	}
	app.state.setReady(true)
	return nil
}
