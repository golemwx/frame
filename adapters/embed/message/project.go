package message

import (
	"math"

	"github.com/golemwx/frame/adapters/embed/contact"
	"github.com/golemwx/frame/internal/coreport"
)

// projectText 保留逐条状态和数字客户端 ID
func projectText(raw *coreport.SendMessageData, receiver string) coreport.SendResult {
	result := coreport.SendResult{Text: raw, Result: contact.BaseResult(raw.BaseResponse)}
	if raw.List != nil {
		result.Receipts = make([]coreport.SendReceipt, 0, len(raw.List))
	}
	for _, item := range raw.List {
		if item == nil {
			continue
		}
		receipt := coreport.SendReceipt{Receiver: receiver, ID: item.ID, NewID: item.NewID, ClientID: coreport.ClientID{Number: item.ClientID}, Code: result.Result.Code}
		if item.Receiver != nil {
			receipt.Receiver = item.Receiver.Value
		}
		if item.Code != nil {
			receipt.Code = *item.Code
		}
		if item.CreateTime != nil {
			receipt.CreateTime = new(int64(*item.CreateTime))
		}
		if item.Type != nil && *item.Type <= math.MaxInt32 {
			receipt.Type = new(int32(*item.Type))
		}
		result.Receipts = append(result.Receipts, receipt)
	}
	return result
}

// projectImage 保留字符串客户端 ID 和响应确认的资源
func projectImage(raw *coreport.UploadImageData, receiver string) coreport.SendResult {
	state := contact.BaseResult(raw.BaseResponse)
	receipt := coreport.SendReceipt{Receiver: receiver, ID: unsignedID(raw.ID), NewID: raw.NewID, ClientID: coreport.ClientID{Text: contact.String(raw.ClientID)},
		AESKey: raw.AESKey, ExtendXML: raw.ExtendXML, Code: state.Code, Message: state.Message}
	if raw.Receiver != nil {
		receipt.Receiver = raw.Receiver.Value
	}
	if raw.CreateTime != nil {
		receipt.CreateTime = new(int64(*raw.CreateTime))
	}
	if raw.FileID != nil || raw.AESKey != nil {
		receipt.Media = &coreport.MediaResult{FileID: raw.FileID, AESKey: raw.AESKey, Size: unsignedID(raw.Size)}
	}
	return coreport.SendResult{Image: raw, Result: state, Receipts: []coreport.SendReceipt{receipt}}
}

// projectVoice 保留服务器确认的语音消息字段
func projectVoice(raw *coreport.UploadVoiceData, receiver string) coreport.SendResult {
	state := contact.BaseResult(raw.BaseResponse)
	receipt := coreport.SendReceipt{Receiver: receiver, ID: unsignedID(raw.ID), NewID: raw.NewID, ClientID: coreport.ClientID{Text: raw.ClientID}, Code: state.Code, Message: state.Message}
	if raw.Receiver != nil {
		receipt.Receiver = *raw.Receiver
	}
	if raw.CreateTime != nil {
		receipt.CreateTime = new(int64(*raw.CreateTime))
	}
	return coreport.SendResult{Voice: raw, Result: state, Receipts: []coreport.SendReceipt{receipt}}
}

// projectVideo 不将负数 ID 或缺失的创建时间伪造成合法字段
func projectVideo(raw *coreport.UploadVideoData, receiver string) coreport.SendResult {
	state := contact.BaseResult(raw.BaseResponse)
	receipt := coreport.SendReceipt{Receiver: receiver, NewID: raw.NewID, ClientID: coreport.ClientID{Text: raw.ClientID}, Code: state.Code, Message: state.Message, AESKey: raw.AESKey, ExtendXML: raw.ExtendXML}
	if raw.ID != nil && *raw.ID >= 0 {
		receipt.ID = new(uint64(*raw.ID))
	}
	if raw.AESKey != nil {
		receipt.Media = &coreport.MediaResult{AESKey: raw.AESKey}
	}
	return coreport.SendResult{Video: raw, Result: state, Receipts: []coreport.SendReceipt{receipt}}
}

// projectEmoji 保留每个表情的真实业务码
func projectEmoji(raw *coreport.UploadEmojiData, receiver string) coreport.SendResult {
	result := coreport.SendResult{Emoji: raw, Result: contact.BaseResult(raw.BaseResponse)}
	if raw.Result != nil {
		result.Receipts = make([]coreport.SendReceipt, 0, len(raw.Result))
	}
	for _, item := range raw.Result {
		if item == nil {
			continue
		}
		receipt := coreport.SendReceipt{Receiver: receiver, ID: unsignedID(item.ID), NewID: item.NewID, Code: result.Result.Code}
		if item.Code != nil {
			receipt.Code = int64(*item.Code)
		}
		result.Receipts = append(result.Receipts, receipt)
	}
	return result
}

// projectApp 保留应用消息的字符串客户端 ID 与可选资源密钥
func projectApp(raw *coreport.SendAppMessageData, receiver string) coreport.SendResult {
	state := contact.BaseResult(raw.BaseResponse)
	receipt := coreport.SendReceipt{Receiver: receiver, ID: unsignedID(raw.ID), NewID: raw.NewID, ClientID: coreport.ClientID{Text: raw.ClientID}, Type: raw.Type,
		Code: state.Code, Message: state.Message, AESKey: raw.AESKey, ExtendXML: raw.ExtendXML}
	if raw.Receiver != nil {
		receipt.Receiver = *raw.Receiver
	}
	if raw.CreateTime != nil {
		receipt.CreateTime = new(int64(*raw.CreateTime))
	}
	if raw.AESKey != nil {
		receipt.Media = &coreport.MediaResult{AESKey: raw.AESKey}
	}
	return coreport.SendResult{App: raw, Result: state, Receipts: []coreport.SendReceipt{receipt}}
}

// projectPat 保留拍一拍专有文案，不补齐缺失的普通消息字段
func projectPat(raw *coreport.SendPatData, receiver string) coreport.SendResult {
	state := contact.BaseResult(raw.BaseResponse)
	return coreport.SendResult{Pat: raw, Result: state, Receipts: []coreport.SendReceipt{{Receiver: receiver, ID: raw.ID, Code: state.Code, Message: state.Message}}}
}

// projectRevoke 保留撤回服务器文案
func projectRevoke(raw *coreport.RevokeMessageData, receiver string) coreport.RevokeResult {
	return coreport.RevokeResult{Raw: raw, Introduction: raw.Introduction, SystemWording: raw.SysWording, Result: contact.BaseResult(raw.BaseResponse)}
}

// unsignedID 扩展整数宽度并保留缺失值
func unsignedID(value *uint32) *uint64 {
	if value == nil {
		return nil
	}
	return new(uint64(*value))
}
