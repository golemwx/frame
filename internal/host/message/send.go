package message

import (
	"bytes"
	"context"
	"math"
	"strings"

	"github.com/golemwx/frame/internal/coreport"
	"github.com/golemwx/frame/internal/host"
	messagetype "github.com/golemwx/sdk/types/message"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

// Send 按消息中明确提供的内容调用对应 Core 操作
func (service *Service) Send(ctx context.Context, input *messagetype.Message) (*messagetype.Receipt, error) {
	if err := service.ready(ctx); err != nil {
		return nil, err
	}
	if input == nil {
		return nil, status.Error(codes.InvalidArgument, "消息不能为空")
	}
	pat, isPat := input.GetData().(*messagetype.Message_Pat)
	if isPat && pat == nil {
		return nil, invalidPayload()
	}
	if input.GetType() != nil && isPat {
		return nil, invalidPayload()
	}
	account, err := service.state.Account()
	if err != nil {
		return nil, host.StatusError(err)
	}
	if account == nil || account.GetUsername() == "" {
		return nil, status.Error(codes.FailedPrecondition, "当前账号尚未确认")
	}
	if input.GetDirection() == messagetype.DirectionInbound || input.GetType().GetDirection() == messagetype.DirectionInbound {
		return nil, status.Error(codes.Unimplemented, "当前 SDK 消息类型仅支持接收")
	}

	receiver := input.GetReceiver().GetUsername()
	result, err := service.send(ctx, receiver, input)
	if err != nil {
		return nil, host.StatusError(err)
	}
	messageReceipt, err := receipt(result, receiver)
	if err != nil {
		return nil, err
	}
	if err := service.publisher.Publish(ctx, sentEvent(input, account, messageReceipt)); err != nil {
		service.logger.ErrorContext(ctx, "消息已发送但出站事件发布失败", "error", err)
	}
	return messageReceipt, nil
}

// send 按明确的 SDK 载荷选择一次 Core 发送操作
func (service *Service) send(ctx context.Context, receiver string, input *messagetype.Message) (coreport.SendResult, error) {
	var code int32
	if messageType := input.GetType(); messageType != nil {
		code = messageType.GetCode()
	}
	explicitType := input.GetType() != nil
	quote := input.GetQuote()
	if quote != nil {
		switch input.GetData().(type) {
		case *messagetype.Message_Text, *messagetype.Message_Emoji:
		case *messagetype.Message_Image, *messagetype.Message_Video:
			return coreport.SendResult{}, status.Error(codes.Unimplemented, "当前图片和视频 CDN 发送接口不支持引用")
		case nil:
			return coreport.SendResult{}, invalidPayload()
		default:
			return coreport.SendResult{}, status.Error(codes.Unimplemented, "当前消息正文不支持引用")
		}
	}

	switch data := input.GetData().(type) {
	case *messagetype.Message_Text:
		validType := code == 1 || (code == 2 && quote == nil) || code == 4957
		if data == nil || data.Text == nil || (explicitType && !validType) {
			return coreport.SendResult{}, invalidPayload()
		}
		if quote != nil || code == 4957 {
			return service.core.SendQuote(ctx, receiver, data.Text.GetContent(), quoteReference(quote))
		}
		return service.core.SendText(ctx, receiver, data.Text.GetContent(), strings.Join(data.Text.GetReminds(), ","))
	case *messagetype.Message_Image:
		if data == nil || data.Image == nil || (explicitType && code != 3) {
			return coreport.SendResult{}, invalidPayload()
		}
		info, err := imageInfo(data.Image.GetMedia(), data.Image.GetThumb())
		if err != nil {
			return coreport.SendResult{}, err
		}
		return service.core.ForwardCDNImage(ctx, receiver, info)
	case *messagetype.Message_Video:
		if data == nil || data.Video == nil || (explicitType && code != 43) {
			return coreport.SendResult{}, invalidPayload()
		}
		info, err := videoInfo(data.Video.GetMedia(), data.Video.GetThumb(), data.Video.GetDuration())
		if err != nil {
			return coreport.SendResult{}, err
		}
		return service.core.ForwardCDNVideo(ctx, receiver, info)
	case *messagetype.Message_File:
		if data == nil || data.File == nil || (explicitType && code != 6 && code != 4906) {
			return coreport.SendResult{}, invalidPayload()
		}
		file := data.File
		if media := file.GetMedia(); media != nil && media.GetFileID() != "" {
			info, err := fileInfo(media, file.GetName())
			if err != nil {
				return coreport.SendResult{}, err
			}
			return service.core.ForwardCDNFile(ctx, receiver, info)
		}
		if file.GetURL() == "" || file.GetName() == "" {
			return coreport.SendResult{}, status.Error(codes.InvalidArgument, "文件缺少 CDN 媒体或 URL 与文件名")
		}
		return service.core.SendFile(ctx, receiver, coreport.UploadSource{URL: file.GetURL(), Name: file.GetName()})
	case *messagetype.Message_Emoji:
		if data == nil || data.Emoji == nil || (explicitType && code != 47) {
			return coreport.SendResult{}, invalidPayload()
		}
		if quote != nil && quote.GetID() == 0 {
			// Core 将 referID=0 解释为不引用，显式 Quote 不能静默退化为普通表情
			return coreport.SendResult{}, status.Error(codes.InvalidArgument, "表情引用目标缺少消息 ID")
		}
		md5 := data.Emoji.GetExternMD5()
		if data.Emoji.GetMedia() != nil && data.Emoji.GetMedia().GetMD5() != "" {
			md5 = data.Emoji.GetMedia().GetMD5()
		}
		source := coreport.UploadSource{}
		if md5 == "" && data.Emoji.GetExternURL() != "" {
			source.URL = data.Emoji.GetExternURL()
		}
		if md5 == "" && source.URL == "" {
			return coreport.SendResult{}, status.Error(codes.InvalidArgument, "表情缺少 MD5 或可用资源地址")
		}
		return service.core.SendEmoji(ctx, receiver, md5, source, quote.GetID())
	case *messagetype.Message_Voice:
		if data == nil || data.Voice == nil || (explicitType && code != 34) {
			return coreport.SendResult{}, invalidPayload()
		}
		voice := data.Voice
		media := voice.GetMedia()
		validSource := input.GetID() != 0 && media != nil && media.GetSize() > 0 && media.GetSize() <= math.MaxUint32
		if !validSource || voice.Format == nil || voice.GetDuration() < 0 {
			return coreport.SendResult{}, status.Error(codes.InvalidArgument, "语音缺少有效消息 ID、大小、格式或时长")
		}
		if voice.GetFormat() < 0 || voice.GetFormat() > 4 {
			return coreport.SendResult{}, status.Error(codes.InvalidArgument, "语音格式无效")
		}
		body, err := service.core.DownloadVoice(ctx, coreport.VoiceDownloadParams{NewID: input.GetID(), Size: uint32(media.GetSize())})
		if err != nil {
			return coreport.SendResult{}, err
		}
		if int64(len(body)) != media.GetSize() {
			return coreport.SendResult{}, status.Error(codes.Internal, "Core 下载的语音大小与消息资料不一致")
		}
		return service.core.SendVoice(
			ctx, receiver,
			coreport.UploadSource{Reader: bytes.NewReader(body), Size: int64(len(body))},
			voice.GetDuration(), voice.GetFormat(),
		)
	case *messagetype.Message_NameCard:
		if data == nil || data.NameCard == nil || (explicitType && code != 42) || data.NameCard.GetUsername() == "" {
			return coreport.SendResult{}, invalidPayload()
		}
		return service.core.SendNameCard(ctx, receiver, data.NameCard.GetUsername(), data.NameCard.GetNickname(), data.NameCard.GetAlias())
	case *messagetype.Message_Position:
		if data == nil || data.Position == nil || (explicitType && code != 48) {
			return coreport.SendResult{}, invalidPayload()
		}
		position := data.Position
		if math.IsNaN(float64(position.GetLat())) || math.IsNaN(float64(position.GetLon())) ||
			math.IsInf(float64(position.GetLat()), 0) || math.IsInf(float64(position.GetLon()), 0) ||
			position.GetLat() < -90 || position.GetLat() > 90 || position.GetLon() < -180 || position.GetLon() > 180 || position.GetScale() < 0 {
			return coreport.SendResult{}, status.Error(codes.InvalidArgument, "位置坐标或缩放级别无效")
		}
		return service.core.SendPosition(
			ctx, receiver, position.GetLabel(), position.GetName(),
			float64(position.GetLon()), float64(position.GetLat()), float64(position.GetScale()),
		)
	case *messagetype.Message_Link:
		if data == nil || data.Link == nil || (explicitType && code != 4905) {
			return coreport.SendResult{}, invalidPayload()
		}
		return service.core.SendLink(ctx, receiver, data.Link.GetTitle(), data.Link.GetDesc(), data.Link.GetURL(), data.Link.GetThumbURL())
	case *messagetype.Message_Music:
		if data == nil || data.Music == nil || (explicitType && code != 4976) {
			return coreport.SendResult{}, invalidPayload()
		}
		music := data.Music
		return service.core.SendMusic(ctx, receiver, coreport.Music{
			AppID: music.GetAppID(), Title: music.GetTitle(), Description: music.GetDescription(),
			URL: music.GetURL(), DataURL: music.GetAudioURL(), AlbumURL: music.GetCoverURL(),
			Lyric: music.GetLyric(), MID: music.GetMid(),
		})
	case *messagetype.Message_Note:
		if data == nil || data.Note == nil || (explicitType && code != 4924) {
			return coreport.SendResult{}, invalidPayload()
		}
		note, err := noteParams(data.Note)
		if err != nil {
			return coreport.SendResult{}, err
		}
		return service.core.SendNote(ctx, receiver, note)
	case *messagetype.Message_Record:
		if data == nil || data.Record == nil || (explicitType && code != 4919) {
			return coreport.SendResult{}, invalidPayload()
		}
		record, err := recordParams(data.Record)
		if err != nil {
			return coreport.SendResult{}, err
		}
		return service.core.SendRecord(ctx, receiver, record)
	case *messagetype.Message_AppCard:
		if data == nil || data.AppCard == nil || (explicitType && code != 49) || data.AppCard.GetXML() == "" {
			return coreport.SendResult{}, invalidPayload()
		}
		return service.core.SendApp(ctx, receiver, data.AppCard.GetXML(), data.AppCard.GetType())
	case *messagetype.Message_Pat:
		if data == nil || data.Pat == nil {
			return coreport.SendResult{}, invalidPayload()
		}
		return service.core.SendPat(ctx, receiver, data.Pat.GetTo())
	case nil:
		return coreport.SendResult{}, status.Error(codes.InvalidArgument, "消息缺少内容载荷")
	default:
		return coreport.SendResult{}, status.Error(codes.Unimplemented, "当前消息内容类型暂不支持发送")
	}
}

// invalidPayload 返回消息类型与载荷不匹配的错误
func invalidPayload() error {
	return status.Error(codes.InvalidArgument, "消息类型与内容载荷不匹配")
}

// quoteReference 按既定字段映射转换引用元数据，缺失字段保持零值交给 Core 校验
func quoteReference(quote *messagetype.Message) coreport.QuoteReference {
	if quote == nil {
		return coreport.QuoteReference{}
	}
	refer := coreport.QuoteReference{
		Type:     quote.GetType().GetCode(),
		NewID:    quote.GetID(),
		FromUser: quote.GetSender().GetUsername(),
		Content:  quote.GetContent(),
	}
	refer.ChatUser = quote.GetMember().GetUsername()
	if refer.ChatUser == "" {
		refer.ChatUser = quote.GetSender().GetUsername()
	}
	refer.DisplayName = quote.GetMember().GetDisplayName()
	if refer.DisplayName == "" {
		refer.DisplayName = quote.GetSender().GetNickname()
	}
	if timestamp := quote.GetTimestamp(); timestamp != nil && timestamp.GetSeconds() > 0 {
		refer.CreateTime = uint64(timestamp.GetSeconds())
	}
	return refer
}

// imageInfo 转换图片正文与独立缩略图引用
func imageInfo(media, thumb *messagetype.Media) (coreport.ImageInfo, error) {
	if media == nil || media.GetFileID() == "" || media.GetAesKey() == "" || media.GetSize() <= 0 || media.GetSize() > math.MaxInt32 {
		return coreport.ImageInfo{}, status.Error(codes.InvalidArgument, "图片 CDN 媒体缺少有效 ID、密钥或大小")
	}

	info := coreport.ImageInfo{
		AESKey: media.GetAesKey(), FileID: media.GetFileID(),
		FileSize: int32(media.GetSize()), EncryptVersion: media.GetEncryptVersion(),
	}
	if thumb != nil {
		if thumb.GetSize() < 0 || thumb.GetSize() > math.MaxInt32 || thumb.GetWidth() < 0 || thumb.GetHeight() < 0 {
			return coreport.ImageInfo{}, status.Error(codes.InvalidArgument, "图片缩略图字段超出 Core 范围")
		}
		info.ThumbID = thumb.GetFileID()
		info.ThumbAESKey = thumb.GetAesKey()
		info.ThumbSize = int32(thumb.GetSize())
		info.ThumbWidth = int32(thumb.GetWidth())
		info.ThumbHeight = int32(thumb.GetHeight())
	}
	return info, nil
}

// videoInfo 转换视频正文、独立封面与整秒时长
func videoInfo(media, thumb *messagetype.Media, duration float64) (coreport.VideoInfo, error) {
	if media == nil || media.GetFileID() == "" || media.GetAesKey() == "" || media.GetSize() <= 0 || media.GetSize() > math.MaxUint32 {
		return coreport.VideoInfo{}, status.Error(codes.InvalidArgument, "视频 CDN 媒体缺少有效 ID、密钥或大小")
	}
	if math.IsNaN(duration) || math.IsInf(duration, 0) || duration < 0 || duration > math.MaxUint32 || math.Trunc(duration) != duration {
		return coreport.VideoInfo{}, status.Error(codes.InvalidArgument, "视频时长必须是有效的整秒数")
	}
	if media.GetEncryptVersion() < 0 {
		return coreport.VideoInfo{}, status.Error(codes.InvalidArgument, "视频加密版本无效")
	}
	info := coreport.VideoInfo{
		AESKey: media.GetAesKey(), FileID: media.GetFileID(), MD5: media.GetMD5(), NewMD5: media.GetNewMD5(),
		FileSize: uint32(media.GetSize()), Duration: uint32(duration),
	}
	if media.GetEncryptVersion() != 0 {
		info.EncryptVersion = new(uint32(media.GetEncryptVersion()))
	}
	if thumb != nil {
		if thumb.GetSize() < 0 || thumb.GetSize() > math.MaxUint32 || thumb.GetWidth() < 0 || thumb.GetHeight() < 0 {
			return coreport.VideoInfo{}, status.Error(codes.InvalidArgument, "视频封面字段超出 Core 范围")
		}
		info.ThumbID = thumb.GetFileID()
		info.ThumbAESKey = thumb.GetAesKey()
		info.ThumbSize = uint32(thumb.GetSize())
		info.ThumbWidth = uint32(thumb.GetWidth())
		info.ThumbHeight = uint32(thumb.GetHeight())
	}
	return info, nil
}

// fileInfo 转换文件 CDN 引用并检查范围
func fileInfo(media *messagetype.Media, name string) (coreport.FileInfo, error) {
	if media == nil || media.GetFileID() == "" || media.GetAesKey() == "" || name == "" || media.GetSize() < 0 {
		return coreport.FileInfo{}, status.Error(codes.InvalidArgument, "文件媒体缺少有效 ID、密钥、名称或大小")
	}
	if media.GetEncryptVersion() < 0 {
		return coreport.FileInfo{}, status.Error(codes.InvalidArgument, "文件加密版本无效")
	}
	return coreport.FileInfo{
		FileName: name, FileID: media.GetFileID(), AESKey: media.GetAesKey(), FileSize: uint64(media.GetSize()),
		MD5: media.GetMD5(), EncryptVersion: media.GetEncryptVersion(),
	}, nil
}
