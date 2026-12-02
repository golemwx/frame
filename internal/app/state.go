package app

import (
	"sync"

	contacttype "github.com/golemwx/sdk/types/contact"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
	"google.golang.org/protobuf/proto"
)

// runState 是插件与同步解析器共享的账号状态，不持有缓存锁
type runState struct {
	mu      sync.RWMutex         // 保护身份和业务准入
	account *contacttype.Contact // 本次运行绑定的不可变账号
	owner   string               // 首次成功解析的管理员身份
	ready   bool                 // 已确认在线且已完成缓存准备和管理员解析
}

// Account 返回账号资料副本；未确认账号时不能提供微信业务身份
func (state *runState) Account() (*contacttype.Contact, error) {
	state.mu.RLock()
	defer state.mu.RUnlock()
	if state.account == nil {
		return nil, status.Error(codes.FailedPrecondition, "当前账号尚未确认")
	}
	return proto.CloneOf(state.account), nil
}

// confirmAccount 检查在线身份，检测到切换时立即关闭业务入口
func (state *runState) confirmAccount(account *contacttype.Contact) error {
	if account == nil || account.GetUsername() == "" {
		return status.Error(codes.FailedPrecondition, "Core 在线状态缺少账号 username")
	}
	state.mu.Lock()
	defer state.mu.Unlock()
	if state.account != nil && state.account.GetUsername() != account.GetUsername() {
		state.ready = false
		state.owner = ""
		return status.Error(codes.FailedPrecondition, "Core 在线账号已切换，请重新启动 Frame")
	}
	state.account = account
	return nil
}

// Ready 只在当前账号在线且完成准备后开放微信业务
func (state *runState) Ready() bool {
	state.mu.RLock()
	defer state.mu.RUnlock()
	return state.ready
}

// setReady 在网络、登录或缓存状态改变时更新业务准入
func (state *runState) setReady(ready bool) {
	state.mu.Lock()
	defer state.mu.Unlock()
	state.ready = ready
}

// Username 读取已经固定的管理员身份，不重新解析选择器
func (state *runState) Username() string {
	state.mu.RLock()
	defer state.mu.RUnlock()
	return state.owner
}

// bindOwner 固定首次成功解析的管理员身份
func (state *runState) bindOwner(username string) {
	state.mu.Lock()
	defer state.mu.Unlock()
	if state.owner == "" {
		state.owner = username
	}
}
