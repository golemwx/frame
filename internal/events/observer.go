package events

import (
	"context"
	"log/slog"
	"sync"
	"time"

	"github.com/golemwx/frame/internal/plugins"
	"github.com/golemwx/sdk/topic"
	eventtype "github.com/golemwx/sdk/types/event"
	messagetype "github.com/golemwx/sdk/types/message"
)

// process 为同一事件并行安排观察分支和主处理分支
func (dispatcher *Dispatcher) process(
	ctx context.Context,
	event *eventtype.Event,
	routes Routes,
	sessions SessionLookup,
	commands CommandHandler,
) {
	if ctx.Err() != nil {
		return
	}
	eventCtx, cancel := context.WithCancel(ctx)
	defer cancel()

	observers := routes.Observers(event.GetTopic())
	consumers := routes.Consumers(event.GetTopic())
	var observerCalls sync.WaitGroup
	for _, route := range observers {
		if !acceptsMessageDirection(event, route.Direction) {
			continue
		}
		route := route
		observerCalls.Add(1)
		go func() {
			defer observerCalls.Done()
			started := time.Now()
			callCtx, callCancel := context.WithTimeout(eventCtx, observerTimeout)
			err := route.Observe(callCtx, event)
			callCancel()
			dispatcher.logCall(err, event, route.ID, "observe", time.Since(started))
		}()
	}

	dispatcher.processPrimary(eventCtx, event, consumers, sessions, commands)
	observerCalls.Wait()
}

// processPrimary 只将已识别命令交给命令路由，其余事件进入消费者链
func (dispatcher *Dispatcher) processPrimary(
	ctx context.Context,
	event *eventtype.Event,
	consumers []plugins.Route,
	sessions SessionLookup,
	commands CommandHandler,
) {
	if isCommandEvent(event) {
		started := time.Now()
		handled, err := commands.Handle(ctx, event)
		dispatcher.logCall(err, event, "", "command", time.Since(started))
		if handled || ctx.Err() != nil {
			return
		}
	}
	dispatcher.consume(ctx, event, consumers, sessions)
}

// isCommandEvent 判断事件是否为以斜杠开头的入站文本
func isCommandEvent(event *eventtype.Event) bool {
	if event == nil || event.GetTopic() != topic.MessageText {
		return false
	}
	message := event.GetMessage()
	if message == nil || message.GetDirection() != messagetype.DirectionInbound || message.GetText() == nil {
		return false
	}
	content := message.GetText().GetContent()
	return len(content) > 0 && content[0] == '/'
}

// logCall 记录单次观察、命令或消费失败，不记录消息正文
func (dispatcher *Dispatcher) logCall(err error, event *eventtype.Event, pluginID, operation string, duration time.Duration) {
	if err == nil {
		return
	}
	attrs := []any{
		slog.String("event_id", event.GetID()),
		slog.String("topic", event.GetTopic()),
		slog.String("operation", operation),
		slog.Duration("duration", duration),
		slog.Any("error", err),
	}
	if pluginID != "" {
		attrs = append(attrs, slog.String("plugin_id", pluginID))
	}
	dispatcher.logger.Warn("事件处理调用失败", attrs...)
}
