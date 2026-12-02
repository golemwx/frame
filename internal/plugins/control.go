package plugins

import (
	"context"
	"errors"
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

// Enable 持久保存启用策略并开放已加载外部插件的命令路由
func (manager *Manager) Enable(ctx context.Context, id string) error {
	if err := checkExternalID(id); err != nil {
		return err
	}
	if err := manager.acquire(ctx, id); err != nil {
		return err
	}
	defer manager.release()

	manager.mu.RLock()
	record := manager.plugins[id]
	if record == nil {
		manager.mu.RUnlock()
		return status.Error(codes.NotFound, "插件未登记")
	}
	state, client := record.state, record.client
	manager.mu.RUnlock()
	if client == nil || state != StateLoaded && state != StateEnabled {
		return status.Error(codes.FailedPrecondition, "插件未处于可启用状态")
	}
	if state == StateEnabled {
		return manager.saveEnabled(id, true)
	}
	if err := manager.claimCommands(id, record); err != nil {
		return err
	}
	if err := manager.saveEnabled(id, true); err != nil {
		manager.releaseCommands(record)
		return err
	}
	manager.mu.Lock()
	if manager.plugins[id] == record {
		record.lastOperation = "enable"
	}
	manager.mu.Unlock()
	if err := manager.control(ctx, client.Enable); err != nil {
		manager.failControl(ctx, id, record, "enable", err)
		return status.Error(status.Code(err), "插件启用失败，策略已保存")
	}
	manager.mu.Lock()
	if manager.plugins[id] == record {
		record.state = StateEnabled
		record.lastOperation = "enable"
		record.lastError = ""
	}
	manager.mu.Unlock()
	return nil
}

// Disable 持久保存停用策略、撤下路由并停用已加载外部插件
func (manager *Manager) Disable(ctx context.Context, id string) error {
	if err := checkExternalID(id); err != nil {
		return err
	}
	if err := manager.acquire(ctx, id); err != nil {
		return err
	}
	defer manager.release()

	manager.mu.RLock()
	record := manager.plugins[id]
	if record == nil {
		manager.mu.RUnlock()
		return status.Error(codes.NotFound, "插件未登记")
	}
	state, client := record.state, record.client
	manager.mu.RUnlock()
	if client == nil || state != StateLoaded && state != StateEnabled {
		return status.Error(codes.FailedPrecondition, "插件未处于可停用状态")
	}
	if err := manager.saveEnabled(id, false); err != nil {
		return err
	}
	manager.mu.Lock()
	if manager.plugins[id] == record {
		record.lastOperation = "disable"
		if state == StateEnabled {
			record.state = StateApplying
		}
	}
	manager.mu.Unlock()
	if state == StateLoaded {
		return nil
	}
	if err := manager.control(ctx, client.Disable); err != nil {
		manager.failControl(ctx, id, record, "disable", err)
		return status.Error(status.Code(err), "插件停用失败，策略已保存")
	}
	manager.mu.Lock()
	if manager.plugins[id] == record {
		record.state = StateLoaded
		record.lastError = ""
	}
	manager.mu.Unlock()
	manager.releaseCommands(record)
	return nil
}

// failControl 记录失败、撤销命令并关闭控制失败的连接
func (manager *Manager) failControl(ctx context.Context, id string, record *plugin, operation string, cause error) {
	lastError := operation + ": " + status.Code(cause).String()
	manager.mu.Lock()
	if manager.plugins[id] == record {
		record.state = StateFailed
		record.lastOperation = operation
		record.lastError = lastError
	}
	manager.mu.Unlock()
	manager.releaseCommands(record)
	_ = manager.closePlugin(ctx, record)
	manager.mu.Lock()
	if manager.plugins[id] == record {
		record.state = StateFailed
		record.lastOperation = operation
		record.lastError = lastError
	}
	manager.mu.Unlock()
}

// Close 停止接纳路由并等待所有外部连接关闭
func (manager *Manager) Close(ctx context.Context) error {
	if ctx == nil {
		return status.Error(codes.InvalidArgument, "关闭上下文不能为空")
	}
	manager.mu.Lock()
	if !manager.closing {
		manager.closing = true
		if manager.watchCancel != nil {
			manager.watchCancel()
		}
		go manager.closeAll()
	}
	done := manager.closeDone
	manager.mu.Unlock()
	select {
	case <-done:
		manager.mu.RLock()
		err := manager.closeErr
		manager.mu.RUnlock()
		return err
	case <-ctx.Done():
		return ctx.Err()
	}
}

// closeAll 关闭外部连接、清除内建登记并等待回调清理任务
func (manager *Manager) closeAll() {
	if manager.watchDone != nil {
		<-manager.watchDone
	}
	manager.controlGate <- struct{}{}

	// 停止准入并取得管理入口后，运行表不再增删，直接关闭这组有限连接
	var failures []error
	for id, record := range manager.plugins {
		if record.client != nil {
			if err := record.client.Close(); err != nil {
				failures = append(failures, errors.New("关闭插件 "+id+" 失败"))
			}
		}
	}
	manager.mu.Lock()
	clear(manager.plugins)
	clear(manager.commands)
	manager.mu.Unlock()
	<-manager.controlGate
	manager.cleanupTasks.Wait()
	manager.mu.Lock()
	manager.closeErr = errors.Join(failures...)
	manager.mu.Unlock()
	close(manager.closeDone)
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
