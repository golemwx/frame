package message

import (
	"context"
	"math"
	"net/http"

	"github.com/golemwx/frame/internal/coreport"
)

// responseKind 选择接口实际返回的来源结构
type responseKind uint8

const (
	responseText  responseKind = iota // 普通消息列表响应
	responseImage                     // 图片发送响应
	responseVoice                     // 语音发送响应
	responseVideo                     // 视频发送响应
	responseEmoji                     // 表情发送响应
	responseApp                       // 应用消息响应
	responsePat                       // 拍一拍响应
)

// decodeSend 按接口约定解码完整的类型化来源响应
func decodeSend(path string, kind responseKind, request func(any) error) (coreport.SendResult, error) {
	var result coreport.SendResult
	var target any
	switch kind {
	case responseText:
		result.Text = new(coreport.SendMessageData)
		target = result.Text
	case responseImage:
		result.Image = new(coreport.UploadImageData)
		target = result.Image
	case responseVoice:
		result.Voice = new(coreport.UploadVoiceData)
		target = result.Voice
	case responseVideo:
		result.Video = new(coreport.UploadVideoData)
		target = result.Video
	case responseEmoji:
		result.Emoji = new(coreport.UploadEmojiData)
		target = result.Emoji
	case responseApp:
		result.App = new(coreport.SendAppMessageData)
		target = result.App
	case responsePat:
		result.Pat = new(coreport.SendPatData)
		target = result.Pat
	default:
		return result, &coreport.Error{Operation: http.MethodPost + " " + path, Kind: coreport.ErrorInvalidArgument, Message: "未知的发送响应类型"}
	}
	if err := request(target); err != nil {
		return coreport.SendResult{}, err
	}
	fillReceipts(&result)
	return result, nil
}

// fillReceipts 从真实响应投影回执，逐项状态和缺失字段分别保留
func fillReceipts(result *coreport.SendResult) {
	switch {
	case result.Text != nil:
		raw := result.Text
		result.Result = baseResult(raw.BaseResponse)
		if raw.List != nil {
			result.Receipts = make([]coreport.SendReceipt, 0, len(raw.List))
		}
		for _, entry := range raw.List {
			if entry == nil {
				continue
			}
			receipt := coreport.SendReceipt{Receiver: textValue(entry.Receiver), ID: entry.ID, NewID: entry.NewID, ClientID: coreport.ClientID{Number: entry.ClientID}, CreateTime: uintTime(entry.CreateTime)}
			if entry.Code != nil {
				receipt.Code = *entry.Code
			}
			// SDK 投影无法表达超过 int32 的类型，完整 uint32 仍保留在 Text 原始结果
			if entry.Type != nil && *entry.Type <= math.MaxInt32 {
				receipt.Type = new(int32(*entry.Type))
			}
			result.Receipts = append(result.Receipts, receipt)
		}
	case result.Image != nil:
		raw := result.Image
		result.Result = baseResult(raw.BaseResponse)
		receipt := coreport.SendReceipt{Receiver: textValue(raw.Receiver), ID: uintID(raw.ID), NewID: raw.NewID, ClientID: coreport.ClientID{Text: textPointer(raw.ClientID)}, CreateTime: uintTime(raw.CreateTime), AESKey: raw.AESKey, ExtendXML: raw.ExtendXML}
		if raw.FileID != nil || raw.AESKey != nil || raw.Size != nil {
			receipt.Media = &coreport.MediaResult{FileID: raw.FileID, AESKey: raw.AESKey, Size: uintID(raw.Size)}
		}
		appendReceipt(result, receipt)
	case result.Voice != nil:
		raw := result.Voice
		result.Result = baseResult(raw.BaseResponse)
		appendReceipt(result, coreport.SendReceipt{Receiver: stringValue(raw.Receiver), ID: uintID(raw.ID), NewID: raw.NewID, ClientID: coreport.ClientID{Text: raw.ClientID}, CreateTime: uintTime(raw.CreateTime)})
	case result.Video != nil:
		raw := result.Video
		result.Result = baseResult(raw.BaseResponse)
		receipt := coreport.SendReceipt{NewID: raw.NewID, ClientID: coreport.ClientID{Text: raw.ClientID}, AESKey: raw.AESKey, ExtendXML: raw.ExtendXML}
		// 视频原始 ID 为 int64，负值不强转为伪造的 uint64；Video 中仍完整保留
		if raw.ID != nil && *raw.ID >= 0 {
			receipt.ID = new(uint64(*raw.ID))
		}
		appendReceipt(result, receipt)
	case result.Emoji != nil:
		raw := result.Emoji
		result.Result = baseResult(raw.BaseResponse)
		if raw.Result != nil {
			result.Receipts = make([]coreport.SendReceipt, 0, len(raw.Result))
		}
		for _, entry := range raw.Result {
			if entry == nil {
				continue
			}
			receipt := coreport.SendReceipt{ID: uintID(entry.ID), NewID: entry.NewID}
			if entry.Code != nil {
				receipt.Code = int64(*entry.Code)
			}
			result.Receipts = append(result.Receipts, receipt)
		}
	case result.App != nil:
		raw := result.App
		result.Result = baseResult(raw.BaseResponse)
		appendReceipt(result, coreport.SendReceipt{Receiver: stringValue(raw.Receiver), ID: uintID(raw.ID), NewID: raw.NewID, ClientID: coreport.ClientID{Text: raw.ClientID}, CreateTime: intTime(raw.CreateTime), Type: raw.Type, AESKey: raw.AESKey, ExtendXML: raw.ExtendXML})
	case result.Pat != nil:
		raw := result.Pat
		result.Result = baseResult(raw.BaseResponse)
		appendReceipt(result, coreport.SendReceipt{ID: raw.ID})
	}
}

// appendReceipt 仅对来源确实携带回执字段的单条响应生成投影
func appendReceipt(result *coreport.SendResult, receipt coreport.SendReceipt) {
	if receipt.Receiver == "" && receipt.ID == nil && receipt.NewID == nil && receipt.ClientID.Number == nil && receipt.ClientID.Text == nil && receipt.CreateTime == nil && receipt.Type == nil && receipt.AESKey == nil && receipt.ExtendXML == nil && receipt.Media == nil {
		return
	}
	receipt.Code, receipt.Message = result.Result.Code, result.Result.Message
	result.Receipts = []coreport.SendReceipt{receipt}
}

// stringValue 读取可选字符串，来源存在性仍由完整响应保留
func stringValue(value *string) string {
	if value == nil {
		return ""
	}
	return *value
}

// Revoke 原样提交撤回需要的全部标识，不依赖本地发送历史
func (c *Client) Revoke(ctx context.Context, receiver string, newID, clientID, createTime uint64) (coreport.RevokeResult, error) {
	var raw coreport.RevokeMessageData
	body := revokeRequest{receiver, newID, clientID, createTime}
	if err := c.client.DoJSON(ctx, http.MethodPost, "/api/message/revoke", nil, body, &raw); err != nil {
		return coreport.RevokeResult{}, err
	}
	return coreport.RevokeResult{Raw: &raw, Introduction: raw.Introduction, SystemWording: raw.SysWording, Result: baseResult(raw.BaseResponse)}, nil
}
