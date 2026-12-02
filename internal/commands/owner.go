package commands

import (
	"context"

	"github.com/golemwx/frame/internal/plugins"
	messagetype "github.com/golemwx/sdk/types/message"
)

// isOwner 用共享 GetOwner 确认真实发言者，查不到时不授予权限
func (router *Router) isOwner(ctx context.Context, message *messagetype.Message) bool {
	sender := plugins.SenderUsername(message)
	if sender == "" || router == nil || ctx == nil {
		return false
	}
	owner, err := router.contacts.GetOwner(ctx)
	return err == nil && owner.GetUsername() == sender
}
