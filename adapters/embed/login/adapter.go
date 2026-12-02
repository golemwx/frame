package login

import (
	"context"
	"errors"
	"time"

	"github.com/golemwx/core/infra/license"
	service "github.com/golemwx/core/service/login"
	"github.com/golemwx/core/service/verify/local"
	"github.com/golemwx/core/session"
	"github.com/golemwx/frame/internal/coreport"
)

const (
	pollInterval      = 5 * time.Second // 与 Core 登录 handler 一致的状态轮询间隔
	defaultQRLifetime = 4 * time.Minute // Core 未提供有效期时的单轮上限
)

// localTask 保留同网络验证的生命周期
type localTask interface {
	Done() <-chan struct{}
	Wait() error
	Stop() error
}

// backend 固定登录流程依赖，隔离测试中的真实账号与网络
type backend struct {
	state     func() session.LoginState                                   // 只读登录状态快照
	getQR     func(context.Context) (*service.QRCodeResult, error)        // 取得二维码
	checkQR   func(context.Context, string) (*service.CheckResult, error) // 轮询扫码状态
	login     func(context.Context, string) error                         // 完成认证及重定向
	logout    func(context.Context) error                                 // 主动退出账号
	authorize func(context.Context, string) error                         // 认证前的许可检查
	local     func(context.Context, string) (localTask, error)            // 同网络验证监听
	verify    func(context.Context, string) (func() error, string, error) // 自动及人工设备验证
}

// Adapter 串行管理单账号扫码流程
type Adapter struct {
	gate     chan struct{} // 可取消的流程独占名额
	backend  backend       // 本轮固定服务入口
	interval time.Duration // 状态轮询间隔
}

// New 创建登录接入，不主动获取二维码或访问配置
func New() *Adapter {
	return &Adapter{gate: make(chan struct{}, 1), interval: pollInterval, backend: backend{
		state: session.GetLoginState, getQR: service.GetQR, checkQR: service.CheckQR, login: authenticate, logout: service.Logout,
		authorize: authorize,
		local:     func(ctx context.Context, uuid string) (localTask, error) { return local.Start(ctx, uuid) },
		verify:    startVerification,
	}}
}

var _ coreport.Login = (*Adapter)(nil)

// authorize 使用 Core 自有许可入口，不重建许可状态
func authorize(ctx context.Context, username string) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	if err := license.Pull(username); err != nil {
		return err
	}
	if err := ctx.Err(); err != nil {
		return err
	}
	return license.CheckUser(username)
}

// Status 保留认证中间态、离线态和实际账号快照
func (adapter *Adapter) Status(ctx context.Context) (coreport.LoginState, error) {
	if err := ctx.Err(); err != nil {
		return coreport.LoginState{}, callError("login.Status", err)
	}
	return projectState(adapter.backend.state()), nil
}

// Logout 在扫码流程之外串行执行主动登出
func (adapter *Adapter) Logout(ctx context.Context) error {
	if err := adapter.acquire(ctx); err != nil {
		return callError("login.Logout", err)
	}
	defer func() { <-adapter.gate }()
	return callError("login.Logout", adapter.backend.logout(ctx))
}

// acquire 可取消地取得单账号流程所有权
func (adapter *Adapter) acquire(ctx context.Context) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	select {
	case adapter.gate <- struct{}{}:
		if err := ctx.Err(); err != nil {
			<-adapter.gate
			return err
		}
		return nil
	case <-ctx.Done():
		return ctx.Err()
	}
}

// Run 执行一轮扫码，只有实际在线且账号存在才通知完成
func (adapter *Adapter) Run(ctx context.Context, sink coreport.LoginSink) (result error) {
	if sink == nil {
		return &coreport.Error{Operation: "login.Run", Kind: coreport.ErrorInvalidArgument, Message: "登录接收函数不能为空"}
	}
	if err := adapter.acquire(ctx); err != nil {
		return callError("login.Run", err)
	}
	defer func() { <-adapter.gate }()
	state := projectState(adapter.backend.state())
	if state.Status != coreport.LoginUnLoggedIn {
		return &coreport.Error{Operation: "login.Run", Kind: coreport.ErrorNotReady, Message: "仅未认证状态允许扫码"}
	}
	qr, err := adapter.backend.getQR(ctx)
	if err != nil {
		return callError("login.GetQR", err)
	}
	if qr == nil || qr.UUID == "" {
		return malformed("login.GetQR")
	}
	notice, err := qrNotice(qr)
	if err != nil {
		return err
	}
	lifetime := time.Duration(qr.ExpiredTime) * time.Second
	if lifetime <= 0 {
		lifetime = defaultQRLifetime
	}
	runCtx, cancel := context.WithTimeout(ctx, lifetime)
	defer cancel()
	if err := sink(runCtx, notice); err != nil {
		return err
	}
	var localVerification localTask
	var localDone <-chan struct{}
	var stopVerification func() error
	defer func() {
		if stopVerification != nil {
			result = errors.Join(result, callError("login.verify.stop", stopVerification()))
		}
		if localVerification != nil {
			result = errors.Join(result, callError("login.local.stop", localVerification.Stop()))
		}
	}()
	interval := adapter.interval
	if qr.CheckTime > 0 && time.Duration(qr.CheckTime)*time.Second < interval {
		interval = time.Duration(qr.CheckTime) * time.Second
	}
	ticker := time.NewTicker(interval)
	defer ticker.Stop()
	lastStatus := service.CheckStatus(-1)
	lastVerifyURL := ""
	for {
		select {
		case <-runCtx.Done():
			return callError("login.Run", runCtx.Err())
		case <-localDone:
			localDone = nil
			if err := localVerification.Wait(); err != nil {
				return callError("login.local", err)
			}
			if err := sink(runCtx, coreport.LoginNotice{Kind: coreport.LoginVerification, Message: "同网络验证已完成，请重新获取二维码"}); err != nil {
				return err
			}
			return &coreport.Error{Operation: "login.local", Kind: coreport.ErrorNotReady, Message: "Core 已清除当前二维码凭据，须重新获取二维码"}
		case <-ticker.C:
			check, err := adapter.backend.checkQR(runCtx, qr.UUID)
			if err != nil {
				return callError("login.CheckQR", err)
			}
			if check == nil || check.UUID != qr.UUID {
				return malformed("login.CheckQR")
			}
			if check.NeedLocalVerify && localVerification == nil {
				localVerification, err = adapter.backend.local(runCtx, qr.UUID)
				if err != nil {
					return callError("login.local", err)
				}
				if localVerification == nil {
					return malformed("login.local")
				}
				localDone = localVerification.Done()
				if err := sink(runCtx, coreport.LoginNotice{Kind: coreport.LoginVerification, Message: "请按微信提示完成同网络验证"}); err != nil {
					return err
				}
			}
			if check.Status != lastStatus {
				lastStatus = check.Status
				if err := sink(runCtx, coreport.LoginNotice{Kind: coreport.LoginScanState, ScanStatus: coreport.LoginScanStatus(check.Status.String())}); err != nil {
					return err
				}
			}
			switch check.Status {
			case service.StatusPending, service.StatusScanned:
			case service.StatusConfirmed:
				if stopVerification != nil {
					if err := stopVerification(); err != nil {
						return callError("login.verify.stop", err)
					}
					stopVerification = nil
				}
				if localVerification != nil {
					if err := localVerification.Stop(); err != nil {
						return callError("login.local.stop", err)
					}
					localVerification = nil
					localDone = nil
				}
				if err := adapter.backend.authorize(runCtx, check.Username); err != nil {
					return callError("login.authorize", err)
				}
				if err := adapter.backend.login(runCtx, qr.UUID); err != nil {
					return callError("login.Login", err)
				}
				state := projectState(adapter.backend.state())
				if state.Status != coreport.LoginOnline || state.Account == nil || state.Account.Username == "" {
					return &coreport.Error{Operation: "login.Login", Kind: coreport.ErrorNotReady, Message: "认证后账号尚未在线"}
				}
				return sink(runCtx, coreport.LoginNotice{Kind: coreport.LoginCompleted, Account: state.Account})
			case service.StatusTimeout:
				return callError("login.CheckQR", context.DeadlineExceeded)
			case service.StatusCanceled:
				return callError("login.CheckQR", context.Canceled)
			case service.StatusDeviceVerify, service.StatusPINVerify:
				if check.VerifyURL == "" {
					if localVerification != nil {
						continue
					}
					return malformed("login.verify")
				}
				if check.VerifyURL == lastVerifyURL {
					continue
				}
				lastVerifyURL = check.VerifyURL
				if stopVerification != nil {
					if err := stopVerification(); err != nil {
						return callError("login.verify.stop", err)
					}
					stopVerification = nil
				}
				var link string
				stopVerification, link, err = adapter.backend.verify(runCtx, check.VerifyURL)
				if err != nil {
					return callError("login.verify", err)
				}
				if link != "" {
					if err := sink(runCtx, coreport.LoginNotice{Kind: coreport.LoginVerification, VerifyURL: link}); err != nil {
						return err
					}
				}
			default:
				return malformed("login.CheckQR")
			}
		}
	}
}

// malformed 拒绝登录关键字段缺失
func malformed(operation string) error {
	return &coreport.Error{Operation: operation, Kind: coreport.ErrorMalformedResponse, Message: "Core 登录响应缺少必要字段"}
}
