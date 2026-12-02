package events

import (
	"context"
	"time"

	"github.com/golemwx/frame/internal/plugins"
	eventtype "github.com/golemwx/sdk/types/event"
)

// consume 按路由快照顺序执行消费者，仅为消息事件复核会话租约
func (dispatcher *Dispatcher) consume(
	ctx context.Context,
	event *eventtype.Event,
	routes []plugins.Route,
	sessions SessionLookup,
) {
	target := messageConversation(event)
	for _, route := range routes {
		if ctx.Err() != nil {
			return
		}
		if !acceptsMessageDirection(event, route.Direction) {
			continue
		}
		if target != "" {
			holder := sessions.SessionHolder(target)
			if holder != "" && holder != route.ID {
				continue
			}
		}

		started := time.Now()
		callCtx, cancel := context.WithTimeout(ctx, consumerTimeout)
		handled, err := route.Consume(callCtx, event)
		cancel()
		dispatcher.logCall(err, event, route.ID, "consume", time.Since(started))
		if ctx.Err() != nil {
			return
		}
		if err == nil && handled && !route.Next {
			return
		}
	}
}
