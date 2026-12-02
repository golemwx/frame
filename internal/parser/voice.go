package parser

import (
	"context"
	"errors"
	"fmt"
	"math"

	"github.com/golemwx/frame/internal/coreport"
	messagetype "github.com/golemwx/sdk/types/message"
)

// transcribeVoice 在语音事件发布前取得文本，复用 Core 的等待预算并传递输入取消
func (parser *Parser) transcribeVoice(ctx context.Context, message *messagetype.Message, input coreport.IncomingMessage) error {
	voice := message.GetVoice()
	if message.GetType().GetCode() != 34 {
		return nil
	}
	if voice == nil || voice.GetMedia() == nil {
		return errors.New("parser: 无法解析语音消息正文")
	}
	if input.NewID == 0 && input.ID <= 0 {
		return errors.New("parser: 语音消息缺少有效 ID")
	}
	// Core 接口使用 uint32，但实际只接收正 int32 范围的正文字节数
	size := voice.GetMedia().GetSize()
	if size <= 0 || size > math.MaxInt32 {
		return fmt.Errorf("parser: 语音正文字节数 %d 超出 Core 转写范围", size)
	}
	if voice.Format == nil {
		return errors.New("parser: 语音消息缺少 Core 转写格式")
	}

	params := coreport.VoiceTranscribeParams{
		NewID: input.NewID, Size: uint32(size), Format: voice.GetFormat(),
	}
	if input.ID > 0 {
		params.ID = uint32(input.ID)
	}
	text, err := parser.voice.TranscribeVoice(ctx, params)
	if err != nil {
		return fmt.Errorf("parser: 转写语音消息 %d: %w", message.GetID(), err)
	}
	if text != "" || voice.Content == nil {
		voice.Content = &text
	}
	return nil
}
