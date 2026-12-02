package app

import (
	"bytes"
	"context"
	"encoding/json"
	"image/png"
	"io"
	"time"

	"github.com/golemwx/frame/internal/commands"
	messagebusiness "github.com/golemwx/sdk/business/message"
	"github.com/golemwx/sdk/capability"
	capabilitytype "github.com/golemwx/sdk/types/capability"
	cdntype "github.com/golemwx/sdk/types/cdn"
	messagetype "github.com/golemwx/sdk/types/message"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

const (
	textImageCapability = "render.image.text" // 命令帮助转图片能力
	renderContentType   = "application/json"  // 图片渲染请求格式
	imageContentType    = "image/png"         // 图片渲染结果格式
	maxRenderTime       = 5 * time.Second     // 单次渲染最长耗时
	maxRenderHeight     = 8192                // 图片最大高度
	maxRenderPixels     = 16 << 20            // 图片最大像素数
)

type capabilityCaller interface {
	CallCapability(context.Context, *capabilitytype.Request) (*capabilitytype.Result, error)
}

type imageUploader interface {
	UploadImage(context.Context, *cdntype.ImageUploadMetadata, io.Reader) (*cdntype.ImageUploadResult, error)
}

type messageSender interface {
	Send(context.Context, *messagetype.Message) (*messagetype.Receipt, error)
}

// replyService 将命令回复发回入站消息的来源会话
type replyService struct {
	state        *runState        // 当前账号身份
	capabilities capabilityCaller // 共享插件能力索引
	cdn          imageUploader    // 共享 CDN 上传能力
	messages     messageSender    // 共享宿主消息服务
}

// Text 将长文本按 SDK 约定分段顺序发送
func (service *replyService) Text(ctx context.Context, source *messagetype.Message, text string) error {
	if err := validateReply(ctx, source); err != nil {
		return err
	}
	if text == "" {
		return nil
	}
	account, err := service.state.Account()
	if err != nil {
		return err
	}
	characters := []rune(text)
	for len(characters) > 0 {
		if err := ctx.Err(); err != nil {
			return err
		}
		end := min(len(characters), 2000)
		content := string(characters[:end])
		if _, err := service.messages.Send(ctx, &messagetype.Message{
			Sender: account, Receiver: source.GetSender(), Direction: messagetype.DirectionOutbound,
			Type: &messagebusiness.TypeText, Content: content,
			Data: &messagetype.Message_Text{Text: &messagetype.Text{Content: content}},
		}); err != nil {
			return err
		}
		characters = characters[end:]
	}
	return nil
}

// CommandNotice 优先渲染命令提示为图片，渲染不可用时发送原始文本
func (service *replyService) CommandNotice(ctx context.Context, source *messagetype.Message, notice string) error {
	if err := validateReply(ctx, source); err != nil {
		return err
	}
	if notice == "" {
		return nil
	}
	if service.capabilities == nil {
		return service.Text(ctx, source, notice)
	}
	if deadline, ok := ctx.Deadline(); ok && time.Until(deadline) < 2*time.Nanosecond {
		return service.Text(ctx, source, notice)
	}

	payload, err := json.Marshal(struct {
		Text      string `json:"text"`
		AutoWidth bool   `json:"auto_width"`
	}{Text: notice, AutoWidth: true})
	if err == nil {
		renderCtx, cancel := context.WithTimeout(ctx, renderBudget(ctx))
		result, callErr := service.capabilities.CallCapability(renderCtx, &capabilitytype.Request{
			Name: textImageCapability, Format: renderContentType, Payload: payload,
		})
		renderErr := renderCtx.Err()
		cancel()
		if ctx.Err() != nil {
			return ctx.Err()
		}
		if renderErr == nil && callErr == nil && validRenderedPNG(result) {
			return service.sendImage(ctx, source, result.GetPayload())
		}
	}
	return service.Text(ctx, source, notice)
}

// sendImage 上传渲染结果并向原会话发送一张图片
func (service *replyService) sendImage(ctx context.Context, source *messagetype.Message, data []byte) error {
	account, err := service.state.Account()
	if err != nil {
		return err
	}
	if account == nil || account.GetUsername() == "" {
		return status.Error(codes.FailedPrecondition, "当前账号尚未确认")
	}
	if service.cdn == nil || service.messages == nil {
		return status.Error(codes.FailedPrecondition, "命令图片发送服务不可用")
	}

	uploaded, err := service.cdn.UploadImage(ctx, &cdntype.ImageUploadMetadata{
		Purpose: cdntype.UploadPurposeChat, ContentType: imageContentType, Size: int64(len(data)),
	}, bytes.NewReader(data))
	if err != nil {
		return err
	}
	if uploaded == nil || uploaded.GetMedia() == nil {
		return status.Error(codes.Internal, "命令图片上传结果无效")
	}
	_, err = service.messages.Send(ctx, &messagetype.Message{
		Sender: account, Receiver: source.GetSender(), Direction: messagetype.DirectionOutbound,
		Type: &messagebusiness.TypeImage,
		Data: &messagetype.Message_Image{Image: &messagetype.Image{Media: uploaded.GetMedia(), Thumb: uploaded.GetThumb()}},
	})
	return err
}

// renderBudget 只使用回复 context 剩余预算的一半进行渲染
func renderBudget(ctx context.Context) time.Duration {
	if deadline, ok := ctx.Deadline(); ok {
		remaining := time.Until(deadline) / 2
		return min(remaining, maxRenderTime)
	}
	return maxRenderTime
}

// validRenderedPNG 检查能力结果格式、大小、尺寸及完整 PNG 数据
func validRenderedPNG(result *capabilitytype.Result) bool {
	if result == nil || result.GetFormat() != imageContentType || len(result.GetPayload()) == 0 || len(result.GetPayload()) > capability.MaxPayloadBytes {
		return false
	}
	config, err := png.DecodeConfig(bytes.NewReader(result.GetPayload()))
	if err != nil || config.Width <= 0 || config.Height <= 0 || config.Height > maxRenderHeight || int64(config.Width)*int64(config.Height) > maxRenderPixels {
		return false
	}
	_, err = png.Decode(bytes.NewReader(result.GetPayload()))
	return err == nil
}

// validateReply 检查回复上下文和来源会话
func validateReply(ctx context.Context, source *messagetype.Message) error {
	if ctx == nil || source == nil || source.GetSender() == nil || source.GetSender().GetUsername() == "" {
		return status.Error(codes.InvalidArgument, "命令回复上下文或来源会话无效")
	}
	if err := ctx.Err(); err != nil {
		return err
	}
	return nil
}

// Record 将聊天记录发送到入站消息的来源会话
func (service *replyService) Record(ctx context.Context, source *messagetype.Message, record *messagetype.Record) error {
	if ctx == nil || source == nil || source.GetSender() == nil || source.GetSender().GetUsername() == "" || record == nil {
		return status.Error(codes.InvalidArgument, "命令聊天记录或来源会话无效")
	}
	if err := ctx.Err(); err != nil {
		return err
	}
	account, err := service.state.Account()
	if err != nil {
		return err
	}
	_, err = service.messages.Send(ctx, &messagetype.Message{
		Sender: account, Receiver: source.GetSender(),
		Direction: messagetype.DirectionOutbound, Type: &messagebusiness.TypeChatRecord,
		Data: &messagetype.Message_Record{Record: record},
	})
	return err
}

var _ commands.Replies = (*replyService)(nil)
