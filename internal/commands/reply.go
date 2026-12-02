package commands

import (
	"context"
	"errors"

	"github.com/golemwx/frame/internal/plugins"
	messagetype "github.com/golemwx/sdk/types/message"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

// textResult 包装待回复的业务文本
func textResult(text string) plugins.CommandResult {
	return plugins.CommandResult{Message: &messagetype.Message{Data: &messagetype.Message_Text{
		Text: &messagetype.Text{Content: text},
	}}}
}

// errorCode 统一远端状态与 Go 上下文错误
func errorCode(err error) codes.Code {
	if errors.Is(err, context.Canceled) || errors.Is(err, context.DeadlineExceeded) {
		return status.FromContextError(err).Code()
	}
	return status.Code(err)
}

// commandError 映射安全提示，不根据远端状态码猜测解析错误来源
func commandError(kind plugins.Kind, code codes.Code) plugins.CommandResult {
	switch {
	case kind == plugins.KindBuiltin && code == codes.PermissionDenied:
		return textResult("仅管理员可以执行此命令")
	case code == codes.DeadlineExceeded:
		return textResult("命令执行超时")
	case code == codes.PermissionDenied:
		return textResult("没有权限执行此命令")
	default:
		return textResult("命令执行失败，请稍后重试")
	}
}

// reply 从事件上下文派生独立回复预算，只发送一种结果
func (router *Router) reply(ctx context.Context, source *messagetype.Message, result plugins.CommandResult) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	if result.Notice == "" && result.Message == nil {
		return nil
	}
	if (result.Notice != "" && result.Message != nil) || source.GetSender().GetUsername() == "" {
		return status.Error(codes.FailedPrecondition, "命令回复内容或来源无效")
	}
	request, cancel := context.WithTimeout(ctx, commandTimeout)
	defer cancel()
	if result.Notice != "" {
		return router.replies.CommandNotice(request, source, result.Notice)
	}
	switch data := result.Message.GetData().(type) {
	case *messagetype.Message_Record:
		if data == nil || data.Record == nil {
			return status.Error(codes.InvalidArgument, "命令聊天记录为空")
		}
		return router.replies.Record(request, source, data.Record)
	case *messagetype.Message_Text:
		if data == nil || data.Text == nil {
			return status.Error(codes.InvalidArgument, "命令文本回复为空")
		}
		if data.Text.GetContent() == "" {
			return nil
		}
		return router.replies.Text(request, source, data.Text.GetContent())
	default:
		return status.Error(codes.InvalidArgument, "命令回复不支持当前消息类型")
	}
}
