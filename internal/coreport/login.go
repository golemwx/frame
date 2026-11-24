package coreport

import (
	"context"
	"time"
)

// LoginStatus Core 认证与在线状态
type LoginStatus string

const (
	LoginUnknown    LoginStatus = "unknown"     // 表示尚未确认状态
	LoginUnLoggedIn LoginStatus = "unlogged_in" // 表示当前未认证
	LoginLoggedIn   LoginStatus = "logged_in"   // 表示已认证但尚未在线
	LoginOffline    LoginStatus = "offline"     // 表示已认证但当前离线
	LoginOnline     LoginStatus = "online"      // 表示已认证且在线
)

// LoginState 保存当前登录状态及 Core 已知的账号资料
type LoginState struct {
	Status    LoginStatus  // 当前认证或在线状态
	Account   *ContactData // Core 当前账号资料
	LoginAt   *time.Time   // Core 提供的登录时间
	UpdatedAt *time.Time   // 状态最近更新时间
}

// LoginNoticeKind 表示登录流程通知种类
type LoginNoticeKind string

const (
	LoginQRCode       LoginNoticeKind = "qrcode"       // 表示收到二维码
	LoginScanState    LoginNoticeKind = "scan_state"   // 表示扫码状态发生变化
	LoginVerification LoginNoticeKind = "verification" // 表示需要人工验证
	LoginCompleted    LoginNoticeKind = "completed"    // 表示扫码登录流程完成
)

// LoginScanStatus 表示二维码扫码进度
type LoginScanStatus string

const (
	ScanPending      LoginScanStatus = "pending"       // 表示等待扫码
	ScanScanned      LoginScanStatus = "scanned"       // 表示二维码已扫描
	ScanConfirmed    LoginScanStatus = "confirmed"     // 表示扫码已确认
	ScanTimeout      LoginScanStatus = "timeout"       // 表示二维码已超时
	ScanCanceled     LoginScanStatus = "canceled"      // 表示登录流程已取消
	ScanDeviceVerify LoginScanStatus = "device_verify" // 表示需要设备验证
	ScanPINVerify    LoginScanStatus = "pin_verify"    // 表示需要 PIN 验证
)

// LoginNotice 携带一次登录流程通知
type LoginNotice struct {
	Kind       LoginNoticeKind // 通知种类
	QRCode     []byte          // 二维码原始图片字节
	QRCodeURL  string          // 二维码图片地址
	ScanStatus LoginScanStatus // 扫码进度
	VerifyURL  string          // 独立的人工验证地址
	Message    string          // 可展示的提示
	Account    *ContactData    // 已确认的账号资料
}

// Login 提供登录状态查询、扫码登录和主动登出
type Login interface {
	// Status 查询当前 Core 登录状态
	Status(ctx context.Context) (LoginState, error)

	// Run 执行一轮扫码登录流程
	Run(ctx context.Context, sink LoginSink) error
	// Logout 主动结束当前登录会话
	Logout(ctx context.Context) error
}
