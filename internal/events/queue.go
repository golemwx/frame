package events

import (
	"context"

	eventtype "github.com/golemwx/sdk/types/event"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

// Publish 将不可变事件放入唯一队列，队列满时等待容量或取消
func (dispatcher *Dispatcher) Publish(ctx context.Context, event *eventtype.Event) error {
	if dispatcher == nil || ctx == nil {
		return status.Error(codes.InvalidArgument, "事件分发器和发布上下文不能为空")
	}
	if event == nil || event.GetID() == "" || event.GetTopic() == "" {
		return status.Error(codes.InvalidArgument, "事件、事件 ID 和主题不能为空")
	}
	if err := ctx.Err(); err != nil {
		return err
	}

	dispatcher.mu.Lock()
	if dispatcher.inputClosing {
		dispatcher.mu.Unlock()
		return status.Error(codes.FailedPrecondition, "事件输入已关闭")
	}
	dispatcher.publishers.Add(1)
	dispatcher.mu.Unlock()
	defer dispatcher.publishers.Done()

	if len(dispatcher.queue) == cap(dispatcher.queue) {
		dispatcher.logger.Debug("事件队列已满，等待可用容量", "event_id", event.GetID(), "topic", event.GetTopic())
	}
	select {
	case dispatcher.queue <- event:
		return nil
	case <-ctx.Done():
		return ctx.Err()
	case <-dispatcher.inputClosed:
		return status.Error(codes.FailedPrecondition, "事件输入已关闭")
	}
}

// CloseInput 停止接纳新事件并等待已进入的发布者退出后关闭队列
func (dispatcher *Dispatcher) CloseInput(ctx context.Context) error {
	if dispatcher == nil || ctx == nil {
		return status.Error(codes.InvalidArgument, "事件分发器和关闭上下文不能为空")
	}

	dispatcher.mu.Lock()
	if !dispatcher.inputClosing {
		dispatcher.inputClosing = true
		close(dispatcher.inputClosed)
		go func() {
			// 关闭信号唤醒所有等待发布者；等它们退出后再关闭发送端。
			dispatcher.publishers.Wait()
			close(dispatcher.queue)
			close(dispatcher.inputDone)
		}()
	}
	done := dispatcher.inputDone
	dispatcher.mu.Unlock()

	select {
	case <-done:
		return nil
	case <-ctx.Done():
		return ctx.Err()
	}
}

// Drain 等待关闭输入后的队列与全部在途事件处理完成
func (dispatcher *Dispatcher) Drain(ctx context.Context) error {
	if dispatcher == nil || ctx == nil {
		return status.Error(codes.InvalidArgument, "事件分发器和排空上下文不能为空")
	}
	dispatcher.mu.Lock()
	closing := dispatcher.inputClosing
	done := dispatcher.runDone
	dispatcher.mu.Unlock()
	if !closing {
		return status.Error(codes.FailedPrecondition, "排空前必须先关闭事件输入")
	}

	select {
	case <-done:
		dispatcher.mu.Lock()
		err := dispatcher.runErr
		dispatcher.mu.Unlock()
		return err
	case <-ctx.Done():
		return ctx.Err()
	}
}
