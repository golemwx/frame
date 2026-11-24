package httpclient

import (
	"context"
	"errors"
	"io"

	"github.com/golemwx/frame/internal/coreport"
)

// StreamError 把流读取失败转换为 Core 调用错误，供登录流和同步流共用
func StreamError(ctx context.Context, operation string, err error) error {
	// 帧超限属于响应格式问题，重连也无法恢复这一帧
	if errors.Is(err, ErrFrameTooLarge) {
		return &coreport.Error{
			Operation: operation,
			Kind:      coreport.ErrorMalformedResponse,
			Message:   "Core 流式响应无效: " + err.Error(),
			Cause:     err,
		}
	}

	// 调用方取消优先于服务端正常断开
	if errors.Is(err, io.EOF) && ctx.Err() == nil {
		return &coreport.Error{
			Operation: operation,
			Kind:      coreport.ErrorTransport,
			Message:   "Core 流已结束",
			Cause:     io.ErrUnexpectedEOF,
		}
	}

	return transportError(ctx, operation, err)
}
