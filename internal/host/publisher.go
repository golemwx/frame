package host

import (
	"context"

	eventtype "github.com/golemwx/sdk/types/event"
)

// Publisher 接收已形成的 SDK 事件，接纳后调用方不再修改事件
type Publisher interface {
	Publish(context.Context, *eventtype.Event) error
}
