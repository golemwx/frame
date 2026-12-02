package host

import contacttype "github.com/golemwx/sdk/types/contact"

// State 查询当前运行账号及宿主业务就绪状态
type State interface {
	// Account 返回已确认的运行账号资料；账号尚未确认时返回错误
	Account() (*contacttype.Contact, error)
	// Ready 表示账号在线且必要缓存已准备完成
	Ready() bool
}
