package message

import (
	context "context"

	service "github.com/golemwx/core/service/message"
	coreport "github.com/golemwx/frame/internal/coreport"
)

// SendText 直接调用对应 Core 服务并保留原始结果
func (adapter *Adapter) SendText(ctx context.Context, receiver string, content string, remind string) (coreport.SendResult, error) {
	response, err := service.SendText(ctx, receiver, content, remind)
	if err != nil {
		return *new(coreport.SendResult), callError("message.SendText", err)
	}
	if response == nil {
		return *new(coreport.SendResult), malformed("message.SendText")
	}
	return projectText(convertSendMessageData(response), receiver), nil
}

// SendPat 直接调用对应 Core 服务并保留原始结果
func (adapter *Adapter) SendPat(ctx context.Context, receiver string, pattedUsername string) (coreport.SendResult, error) {
	response, err := service.SendPat(ctx, receiver, pattedUsername)
	if err != nil {
		return *new(coreport.SendResult), callError("message.SendPat", err)
	}
	if response == nil {
		return *new(coreport.SendResult), malformed("message.SendPat")
	}
	return projectPat(convertSendPatData(response), receiver), nil
}

// SendQuote 直接调用对应 Core 服务并保留原始结果
func (adapter *Adapter) SendQuote(ctx context.Context, receiver string, content string, refer coreport.QuoteReference) (coreport.SendResult, error) {
	response, err := service.SendQuote(ctx, receiver, content, toCoreQuoteReference(refer))
	if err != nil {
		return *new(coreport.SendResult), callError("message.SendQuote", err)
	}
	if response == nil {
		return *new(coreport.SendResult), malformed("message.SendQuote")
	}
	return projectApp(convertSendAppMessageData(response), receiver), nil
}

// SendApp 直接调用对应 Core 服务并保留原始结果
func (adapter *Adapter) SendApp(ctx context.Context, receiver string, xml string, kind int32) (coreport.SendResult, error) {
	response, err := service.SendApp(ctx, receiver, xml, kind)
	if err != nil {
		return *new(coreport.SendResult), callError("message.SendApp", err)
	}
	if response == nil {
		return *new(coreport.SendResult), malformed("message.SendApp")
	}
	return projectApp(convertSendAppMessageData(response), receiver), nil
}

// SendRecord 直接调用对应 Core 服务并保留原始结果
func (adapter *Adapter) SendRecord(ctx context.Context, receiver string, params coreport.Record) (coreport.SendResult, error) {
	response, err := service.SendRecord(ctx, receiver, *toCoreRecord(&params))
	if err != nil {
		return *new(coreport.SendResult), callError("message.SendRecord", err)
	}
	if response == nil {
		return *new(coreport.SendResult), malformed("message.SendRecord")
	}
	return projectApp(convertSendAppMessageData(response), receiver), nil
}

// SendNote 直接调用对应 Core 服务并保留原始结果
func (adapter *Adapter) SendNote(ctx context.Context, receiver string, params coreport.Note) (coreport.SendResult, error) {
	response, err := service.SendNote(ctx, receiver, *toCoreNote(&params))
	if err != nil {
		return *new(coreport.SendResult), callError("message.SendNote", err)
	}
	if response == nil {
		return *new(coreport.SendResult), malformed("message.SendNote")
	}
	return projectApp(convertSendAppMessageData(response), receiver), nil
}

// SendLink 直接调用对应 Core 服务并保留原始结果
func (adapter *Adapter) SendLink(ctx context.Context, receiver string, title string, description string, url string, thumbURL string) (coreport.SendResult, error) {
	response, err := service.SendLink(ctx, receiver, title, description, url, thumbURL)
	if err != nil {
		return *new(coreport.SendResult), callError("message.SendLink", err)
	}
	if response == nil {
		return *new(coreport.SendResult), malformed("message.SendLink")
	}
	return projectApp(convertSendAppMessageData(response), receiver), nil
}

// SendMusic 直接调用对应 Core 服务并保留原始结果
func (adapter *Adapter) SendMusic(ctx context.Context, receiver string, params coreport.Music) (coreport.SendResult, error) {
	response, err := service.SendMusic(ctx, receiver, *toCoreMusic(&params))
	if err != nil {
		return *new(coreport.SendResult), callError("message.SendMusic", err)
	}
	if response == nil {
		return *new(coreport.SendResult), malformed("message.SendMusic")
	}
	return projectApp(convertSendAppMessageData(response), receiver), nil
}

// SendPosition 直接调用对应 Core 服务并保留原始结果
func (adapter *Adapter) SendPosition(ctx context.Context, receiver string, label string, name string, longitude float64, latitude float64, scale float64) (coreport.SendResult, error) {
	response, err := service.SendPosition(ctx, receiver, label, name, longitude, latitude, scale)
	if err != nil {
		return *new(coreport.SendResult), callError("message.SendPosition", err)
	}
	if response == nil {
		return *new(coreport.SendResult), malformed("message.SendPosition")
	}
	return projectText(convertSendMessageData(response), receiver), nil
}

// SendNameCard 直接调用对应 Core 服务并保留原始结果
func (adapter *Adapter) SendNameCard(ctx context.Context, receiver string, username string, nickname string, alias string) (coreport.SendResult, error) {
	response, err := service.SendPersonalCard(ctx, receiver, username, nickname, alias)
	if err != nil {
		return *new(coreport.SendResult), callError("message.SendNameCard", err)
	}
	if response == nil {
		return *new(coreport.SendResult), malformed("message.SendNameCard")
	}
	return projectText(convertSendMessageData(response), receiver), nil
}

// Revoke 直接调用对应 Core 服务并保留原始结果
func (adapter *Adapter) Revoke(ctx context.Context, receiver string, newID uint64, clientID uint64, createTime uint64) (coreport.RevokeResult, error) {
	response, err := service.Revoke(ctx, receiver, newID, clientID, createTime)
	if err != nil {
		return *new(coreport.RevokeResult), callError("message.Revoke", err)
	}
	if response == nil {
		return *new(coreport.RevokeResult), malformed("message.Revoke")
	}
	return projectRevoke(convertRevokeMessageData(response), receiver), nil
}

// DownloadVoice 直接调用对应 Core 服务并保留原始结果
func (adapter *Adapter) DownloadVoice(ctx context.Context, params coreport.VoiceDownloadParams) ([]byte, error) {
	response, err := service.DownloadVoice(ctx, *toCoreDownloadVoiceParams(&params))
	if err != nil {
		return *new([]byte), callError("message.DownloadVoice", err)
	}
	return response, nil
}

// TranscribeVoice 直接调用对应 Core 服务并保留原始结果
func (adapter *Adapter) TranscribeVoice(ctx context.Context, params coreport.VoiceTranscribeParams) (string, error) {
	response, err := service.TranscribeVoice(ctx, *toCoreTranscribeVoiceParams(&params))
	if err != nil {
		return *new(string), callError("message.TranscribeVoice", err)
	}
	return response, nil
}

// ForwardXMLImage 直接调用对应 Core 服务并保留原始结果
func (adapter *Adapter) ForwardXMLImage(ctx context.Context, receiver string, xml string) (coreport.SendResult, error) {
	response, err := service.ForwardXMLImage(ctx, receiver, xml)
	if err != nil {
		return *new(coreport.SendResult), callError("message.ForwardXMLImage", err)
	}
	if response == nil {
		return *new(coreport.SendResult), malformed("message.ForwardXMLImage")
	}
	return projectImage(convertUploadImageData(response), receiver), nil
}

// ForwardXMLVideo 直接调用对应 Core 服务并保留原始结果
func (adapter *Adapter) ForwardXMLVideo(ctx context.Context, receiver string, xml string) (coreport.SendResult, error) {
	response, err := service.ForwardXMLVideo(ctx, receiver, xml)
	if err != nil {
		return *new(coreport.SendResult), callError("message.ForwardXMLVideo", err)
	}
	if response == nil {
		return *new(coreport.SendResult), malformed("message.ForwardXMLVideo")
	}
	return projectVideo(convertUploadVideoData(response), receiver), nil
}

// ForwardXMLFile 直接调用对应 Core 服务并保留原始结果
func (adapter *Adapter) ForwardXMLFile(ctx context.Context, receiver string, xml string) (coreport.SendResult, error) {
	response, err := service.ForwardXMLFile(ctx, receiver, xml)
	if err != nil {
		return *new(coreport.SendResult), callError("message.ForwardXMLFile", err)
	}
	if response == nil {
		return *new(coreport.SendResult), malformed("message.ForwardXMLFile")
	}
	return projectApp(convertSendAppMessageData(response), receiver), nil
}

// ForwardCDNImage 直接调用对应 Core 服务并保留原始结果
func (adapter *Adapter) ForwardCDNImage(ctx context.Context, receiver string, params coreport.ImageInfo) (coreport.SendResult, error) {
	response, err := service.ForwardCDNImage(ctx, receiver, *toCoreImageInfo(&params))
	if err != nil {
		return *new(coreport.SendResult), callError("message.ForwardCDNImage", err)
	}
	if response == nil {
		return *new(coreport.SendResult), malformed("message.ForwardCDNImage")
	}
	return projectImage(convertUploadImageData(response), receiver), nil
}

// ForwardCDNVideo 直接调用对应 Core 服务并保留原始结果
func (adapter *Adapter) ForwardCDNVideo(ctx context.Context, receiver string, params coreport.VideoInfo) (coreport.SendResult, error) {
	response, err := service.ForwardCDNVideo(ctx, receiver, *toCoreVideoInfo(&params))
	if err != nil {
		return *new(coreport.SendResult), callError("message.ForwardCDNVideo", err)
	}
	if response == nil {
		return *new(coreport.SendResult), malformed("message.ForwardCDNVideo")
	}
	return projectVideo(convertUploadVideoData(response), receiver), nil
}

// ForwardCDNFile 直接调用对应 Core 服务并保留原始结果
func (adapter *Adapter) ForwardCDNFile(ctx context.Context, receiver string, params coreport.FileInfo) (coreport.SendResult, error) {
	response, err := service.ForwardCDNFile(ctx, receiver, *toCoreFileInfo(&params))
	if err != nil {
		return *new(coreport.SendResult), callError("message.ForwardCDNFile", err)
	}
	if response == nil {
		return *new(coreport.SendResult), malformed("message.ForwardCDNFile")
	}
	return projectApp(convertSendAppMessageData(response), receiver), nil
}
