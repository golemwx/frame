package plugins

import (
	"context"
	"time"

	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

// controlTimeout 是插件配置与生命周期调用的期限
const controlTimeout = 15 * time.Second

// acquire 取得可取消的管理入口，并在同一临界区登记管理状态
func (manager *Manager) acquire(ctx context.Context, id string) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	select {
	case manager.controlGate <- struct{}{}:
	case <-ctx.Done():
		return ctx.Err()
	}

	manager.mu.Lock()
	err := ctx.Err()
	if err == nil {
		switch {
		case manager.closing:
			err = status.Error(codes.FailedPrecondition, "插件管理器正在关闭")
		case id != "" && !manager.started:
			err = status.Error(codes.FailedPrecondition, "插件管理器尚未启动")
		case manager.plugins[id] != nil && manager.plugins[id].pending:
			err = status.Error(codes.FailedPrecondition, "插件配置正在等待应用")
		default:
			manager.managing = true
		}
	}
	manager.mu.Unlock()
	if err != nil {
		<-manager.controlGate
	}
	return err
}

// release 清除管理登记并释放本次取得的入口
func (manager *Manager) release() {
	manager.mu.Lock()
	manager.managing = false
	manager.mu.Unlock()
	<-manager.controlGate
}

// control 为一次 SDK 控制调用设置继承调用方期限的固定预算
func (manager *Manager) control(ctx context.Context, call func(context.Context) error) error {
	request, cancel := context.WithTimeout(ctx, controlTimeout)
	defer cancel()
	if err := request.Err(); err != nil {
		return err
	}
	return call(request)
}
