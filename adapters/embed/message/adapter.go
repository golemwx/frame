package message

import (
	"context"
	"io"

	service "github.com/golemwx/core/service/message"
	resources "github.com/golemwx/frame/adapters/embed/source"
	"github.com/golemwx/frame/internal/coreport"
)

// Adapter 接入 Core 消息服务，不保存发送索引
type Adapter struct{}

// New 创建消息接入
func New() *Adapter { return &Adapter{} }

var _ coreport.Message = (*Adapter)(nil)

// SendImage 上传并发送图片，引用标识原样传递
func (adapter *Adapter) SendImage(ctx context.Context, receiver string, source coreport.UploadSource, referID uint64) (coreport.SendResult, error) {
	reader, cleanup, err := resources.Open(ctx, "message.source", source)
	if err != nil {
		return coreport.SendResult{}, err
	}
	defer func() { cleanup() }()
	response, err := service.SendImage(ctx, receiver, reader, referID)
	if err != nil {
		return coreport.SendResult{}, callError("message.SendImage", err)
	}
	if response == nil {
		return coreport.SendResult{}, malformed("message.SendImage")
	}
	return projectImage(convertUploadImageData(response), receiver), nil
}

// SendEmoji 支持仅 MD5 的已有表情及独立上传来源
func (adapter *Adapter) SendEmoji(ctx context.Context, receiver, md5 string, source coreport.UploadSource, referID uint64) (coreport.SendResult, error) {
	var reader io.ReadCloser
	if md5 == "" {
		var cleanup func()
		var err error
		reader, cleanup, err = resources.Open(ctx, "message.source", source)
		if err != nil {
			return coreport.SendResult{}, err
		}
		defer func() { cleanup() }()
	}
	response, err := service.SendEmoji(ctx, receiver, md5, reader, referID)
	if err != nil {
		return coreport.SendResult{}, callError("message.SendEmoji", err)
	}
	if response == nil {
		return coreport.SendResult{}, malformed("message.SendEmoji")
	}
	return projectEmoji(convertUploadEmojiData(response), receiver), nil
}

// SendVoice 保留毫秒时长及原始编码值
func (adapter *Adapter) SendVoice(ctx context.Context, receiver string, source coreport.UploadSource, duration, format int32) (coreport.SendResult, error) {
	reader, cleanup, err := resources.Open(ctx, "message.source", source)
	if err != nil {
		return coreport.SendResult{}, err
	}
	defer func() { cleanup() }()
	response, err := service.SendVoice(ctx, receiver, reader, duration, format)
	if err != nil {
		return coreport.SendResult{}, callError("message.SendVoice", err)
	}
	if response == nil {
		return coreport.SendResult{}, malformed("message.SendVoice")
	}
	return projectVoice(convertUploadVoiceData(response), receiver), nil
}

// SendVideo 按 Core 要求以封面在前、正文在后的顺序传递来源
func (adapter *Adapter) SendVideo(ctx context.Context, receiver string, source coreport.VideoSource, duration uint32, referID uint64) (coreport.SendResult, error) {
	video, cleanup, err := resources.Open(ctx, "message.source", source.Video)
	if err != nil {
		return coreport.SendResult{}, err
	}
	defer func() { cleanup() }()
	var thumb io.ReadCloser
	if source.Thumb != nil {
		var closeThumb func()
		thumb, closeThumb, err = resources.Open(ctx, "message.source", *source.Thumb)
		if err != nil {
			return coreport.SendResult{}, err
		}
		defer func() { closeThumb() }()
	}
	response, err := service.SendVideo(ctx, receiver, thumb, video, duration, referID)
	if err != nil {
		return coreport.SendResult{}, callError("message.SendVideo", err)
	}
	if response == nil {
		return coreport.SendResult{}, malformed("message.SendVideo")
	}
	return projectVideo(convertUploadVideoData(response), receiver), nil
}

// SendFile 发送借用来源或 URL 文件
func (adapter *Adapter) SendFile(ctx context.Context, receiver string, source coreport.UploadSource) (coreport.SendResult, error) {
	reader, cleanup, err := resources.Open(ctx, "message.source", source)
	if err != nil {
		return coreport.SendResult{}, err
	}
	defer func() { cleanup() }()
	response, err := service.SendFile(ctx, receiver, reader, resources.Name(source))
	if err != nil {
		return coreport.SendResult{}, callError("message.SendFile", err)
	}
	if response == nil {
		return coreport.SendResult{}, malformed("message.SendFile")
	}
	return projectApp(convertSendAppMessageData(response), receiver), nil
}

// malformed 拒绝空响应
func malformed(operation string) error {
	return &coreport.Error{Operation: operation, Kind: coreport.ErrorMalformedResponse, Message: "Core 返回空响应"}
}
