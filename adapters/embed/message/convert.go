package message

import (
	basev3 "github.com/golemwx/core/proto/generate/base/v3"
	messagev3 "github.com/golemwx/core/proto/generate/message/v3"
	service "github.com/golemwx/core/service/message"
	coreport "github.com/golemwx/frame/internal/coreport"
	wrapperspb "google.golang.org/protobuf/types/known/wrapperspb"
)

// convertBaseResponseData 转换原始字段并保留指针存在性
func convertBaseResponseData(source *basev3.BaseResponse) *coreport.BaseResponseData {
	if source == nil {
		return nil
	}
	return &coreport.BaseResponseData{
		Code:    source.Code,
		Message: convertStringValue(source.Message),
	}
}

// convertMessageEmojiEntry 转换原始字段并保留指针存在性
func convertMessageEmojiEntry(source *messagev3.UploadEmojiResponseResult) *coreport.MessageEmojiEntry {
	if source == nil {
		return nil
	}
	return &coreport.MessageEmojiEntry{
		Code:   source.Code,
		Offset: source.Offset,
		Size:   source.Size,
		MD5:    source.MD5,
		ID:     source.ID,
		NewID:  source.NewID,
	}
}

// convertMessageSendEntry 转换原始字段并保留指针存在性
func convertMessageSendEntry(source *messagev3.SendMessageResponseResult) *coreport.MessageSendEntry {
	if source == nil {
		return nil
	}
	return &coreport.MessageSendEntry{
		Code:       source.Code,
		Receiver:   convertStringValue(source.Receiver),
		ID:         source.ID,
		ClientID:   source.ClientID,
		CreateTime: source.CreateTime,
		ServerTime: source.ServerTime,
		Type:       source.Type,
		NewID:      source.NewID,
	}
}

// convertRevokeMessageData 转换原始字段并保留指针存在性
func convertRevokeMessageData(source *messagev3.RevokeMessageResponse) *coreport.RevokeMessageData {
	if source == nil {
		return nil
	}
	return &coreport.RevokeMessageData{
		BaseResponse: convertBaseResponseData(source.BaseResponse),
		Introduction: source.Introduction,
		SysWording:   source.SysWording,
	}
}

// convertSendAppMessageData 转换原始字段并保留指针存在性
func convertSendAppMessageData(source *messagev3.SendAppMessageResponse) *coreport.SendAppMessageData {
	if source == nil {
		return nil
	}
	return &coreport.SendAppMessageData{
		BaseResponse: convertBaseResponseData(source.BaseResponse),
		AppID:        source.AppID,
		Sender:       source.Sender,
		Receiver:     source.Receiver,
		ID:           source.ID,
		ClientID:     source.ClientID,
		CreateTime:   source.CreateTime,
		Type:         source.Type,
		NewID:        source.NewID,
		AESKey:       source.AesKey,
		ExtendXML:    source.ExtendXML,
		ActionFlag:   source.ActionFlag,
	}
}

// convertSendMessageData 转换原始字段并保留指针存在性
func convertSendMessageData(source *messagev3.SendMessageResponse) *coreport.SendMessageData {
	if source == nil {
		return nil
	}
	return &coreport.SendMessageData{
		BaseResponse: convertBaseResponseData(source.BaseResponse),
		Count:        source.Count,
		List:         sliceListPtrmessage_v3_SendMessageResponseResultToListPtrMessageSendEntry(source.List),
		Unknown:      source.Unknown,
	}
}

// convertSendPatData 转换原始字段并保留指针存在性
func convertSendPatData(source *messagev3.SendPatResponse) *coreport.SendPatData {
	if source == nil {
		return nil
	}
	return &coreport.SendPatData{
		BaseResponse:  convertBaseResponseData(source.BaseResponse),
		SelfMessage:   source.SelfMessage,
		Suffix:        source.Suffix,
		ID:            source.ID,
		SuffixVersion: source.SuffixVersion,
	}
}

// convertStringValue 转换原始字段并保留指针存在性
func convertStringValue(source *wrapperspb.StringValue) *coreport.StringValue {
	if source == nil {
		return nil
	}
	return &coreport.StringValue{
		Value: source.Value,
	}
}

// convertUploadEmojiData 转换原始字段并保留指针存在性
func convertUploadEmojiData(source *messagev3.UploadEmojiResponse) *coreport.UploadEmojiData {
	if source == nil {
		return nil
	}
	return &coreport.UploadEmojiData{
		BaseResponse: convertBaseResponseData(source.BaseResponse),
		Count:        source.Count,
		Result:       sliceListPtrmessage_v3_UploadEmojiResponseResultToListPtrMessageEmojiEntry(source.Result),
		ActionFlag:   source.ActionFlag,
	}
}

// convertUploadImageData 转换原始字段并保留指针存在性
func convertUploadImageData(source *messagev3.UploadImageResponse) *coreport.UploadImageData {
	if source == nil {
		return nil
	}
	return &coreport.UploadImageData{
		BaseResponse: convertBaseResponseData(source.BaseResponse),
		ID:           source.ID,
		ClientID:     convertStringValue(source.ClientID),
		Sender:       convertStringValue(source.Sender),
		Receiver:     convertStringValue(source.Receiver),
		Size:         source.Size,
		Offset:       source.Offset,
		ChunkSize:    source.ChunkSize,
		CreateTime:   source.CreateTime,
		NewID:        source.NewID,
		AESKey:       source.AesKey,
		FileID:       source.FileID,
		ExtendXML:    source.ExtendXML,
	}
}

// convertUploadVideoData 转换原始字段并保留指针存在性
func convertUploadVideoData(source *messagev3.UploadVideoResponse) *coreport.UploadVideoData {
	if source == nil {
		return nil
	}
	return &coreport.UploadVideoData{
		BaseResponse: convertBaseResponseData(source.BaseResponse),
		ClientID:     source.ClientID,
		ID:           source.ID,
		ThumbOffset:  source.ThumbOffset,
		VideoOffset:  source.VideoOffset,
		NewID:        source.NewID,
		AESKey:       source.AesKey,
		ExtendXML:    source.ExtendXML,
		ActionFlag:   source.ActionFlag,
	}
}

// convertUploadVoiceData 转换原始字段并保留指针存在性
func convertUploadVoiceData(source *messagev3.UploadVoiceResponse) *coreport.UploadVoiceData {
	if source == nil {
		return nil
	}
	return &coreport.UploadVoiceData{
		Sender:       source.Sender,
		Receiver:     source.Receiver,
		Offset:       source.Offset,
		Size:         source.Size,
		CreateTime:   source.CreateTime,
		ClientID:     source.ClientID,
		ID:           source.ID,
		Duration:     source.Duration,
		EndFlag:      source.EndFlag,
		BaseResponse: convertBaseResponseData(source.BaseResponse),
		CancelFlag:   source.CancelFlag,
		NewID:        source.NewID,
	}
}

// sliceListPtrmessage_v3_SendMessageResponseResultToListPtrMessageSendEntry 转换列表并保留缺失列表
func sliceListPtrmessage_v3_SendMessageResponseResultToListPtrMessageSendEntry(source []*messagev3.SendMessageResponseResult) []*coreport.MessageSendEntry {
	if source == nil {
		return nil
	}
	result := make([]*coreport.MessageSendEntry, len(source))
	for index, item := range source {
		result[index] = convertMessageSendEntry(item)
	}
	return result
}

// sliceListPtrmessage_v3_UploadEmojiResponseResultToListPtrMessageEmojiEntry 转换列表并保留缺失列表
func sliceListPtrmessage_v3_UploadEmojiResponseResultToListPtrMessageEmojiEntry(source []*messagev3.UploadEmojiResponseResult) []*coreport.MessageEmojiEntry {
	if source == nil {
		return nil
	}
	result := make([]*coreport.MessageEmojiEntry, len(source))
	for index, item := range source {
		result[index] = convertMessageEmojiEntry(item)
	}
	return result
}

// sliceListRecordItemToListmessage_RecordItem 转换列表并保留缺失列表
func sliceListRecordItemToListmessage_RecordItem(source []coreport.RecordItem) []service.RecordItem {
	if source == nil {
		return nil
	}
	result := make([]service.RecordItem, len(source))
	for index, item := range source {
		result[index] = *toCoreRecordItem(&item)
	}
	return result
}

// toCoreDownloadVoiceParams 转换原始字段并保留指针存在性
func toCoreDownloadVoiceParams(source *coreport.VoiceDownloadParams) *service.DownloadVoiceParams {
	if source == nil {
		return nil
	}
	return &service.DownloadVoiceParams{
		Id:    source.ID,
		NewId: source.NewID,
		Size:  source.Size,
	}
}

// toCoreFileInfo 转换原始字段并保留指针存在性
func toCoreFileInfo(source *coreport.FileInfo) *service.FileInfo {
	if source == nil {
		return nil
	}
	return &service.FileInfo{
		FileName:       source.FileName,
		FileID:         source.FileID,
		AesKey:         source.AESKey,
		Size:           source.FileSize,
		MD5:            source.MD5,
		AttachID:       source.AttachID,
		FileExt:        source.FileExt,
		EncryptVersion: source.EncryptVersion,
		Large:          source.IsLargeFile,
		AppID:          source.AppID,
		SDKVersion:     source.SDKVersion,
	}
}

// toCoreImageInfo 转换原始字段并保留指针存在性
func toCoreImageInfo(source *coreport.ImageInfo) *service.ImageInfo {
	if source == nil {
		return nil
	}
	return &service.ImageInfo{
		AesKey:         source.AESKey,
		MidImgURL:      source.FileID,
		BigImgURL:      source.BigFileID,
		ThumbAesKey:    source.ThumbAESKey,
		ThumbURL:       source.ThumbID,
		Size:           source.FileSize,
		HDSize:         source.BigFileSize,
		ThumbSize:      source.ThumbSize,
		ThumbHeight:    source.ThumbHeight,
		ThumbWidth:     source.ThumbWidth,
		EncryptVersion: source.EncryptVersion,
	}
}

// toCoreMusic 转换原始字段并保留指针存在性
func toCoreMusic(source *coreport.Music) *service.Music {
	if source == nil {
		return nil
	}
	return &service.Music{
		Song:   source.Title,
		Singer: source.Description,
		Link:   source.URL,
		Url:    source.DataURL,
		Cover:  source.AlbumURL,
		Lyric:  source.Lyric,
		MID:    source.MID,
		App: service.AppInfo{
			ID:      source.AppID,
			Name:    source.AppName,
			Version: int(source.AppVersion),
		},
	}
}

// toCoreNote 转换原始字段并保留指针存在性
func toCoreNote(source *coreport.Note) *service.Note {
	if source == nil {
		return nil
	}
	return &service.Note{
		Title:       source.Title,
		Description: source.Description,
		Author:      source.Author,
		Editor:      source.Editor,
		EditTime:    source.EditTime,
		Items:       sliceListRecordItemToListmessage_RecordItem(source.Items),
		HTML:        toCoreRecordMedia(source.HTML),
	}
}

// toCoreRecord 转换原始字段并保留指针存在性
func toCoreRecord(source *coreport.Record) *service.Record {
	if source == nil {
		return nil
	}
	return &service.Record{
		Title:       source.Title,
		Description: source.Description,
		FromScene:   source.FromScene,
		IsChatRoom:  source.IsChatRoom,
		Items:       sliceListRecordItemToListmessage_RecordItem(source.Items),
	}
}

// toCoreRecordEmoji 转换原始字段并保留指针存在性
func toCoreRecordEmoji(source *coreport.RecordEmoji) *service.RecordEmoji {
	if source == nil {
		return nil
	}
	return &service.RecordEmoji{
		MD5:            source.MD5,
		Type:           source.Type,
		GameType:       source.GameType,
		GameContent:    source.GameContent,
		URL:            source.URL,
		EncryptURL:     source.EncryptURL,
		AesKey:         source.AESKey,
		ExternURL:      source.ExternURL,
		ExternMD5:      source.ExternMD5,
		ShowRewardTips: source.ShowRewardTips,
		Width:          source.Width,
		Height:         source.Height,
	}
}

// toCoreRecordItem 转换原始字段并保留指针存在性
func toCoreRecordItem(source *coreport.RecordItem) *service.RecordItem {
	if source == nil {
		return nil
	}
	return &service.RecordItem{
		DataType:     source.DataType,
		DataID:       source.DataID,
		HTMLID:       source.HTMLID,
		DataSourceID: source.DataSourceID,
		Title:        source.Title,
		Description:  source.Description,
		Sender:       source.Sender,
		SourceName:   source.SourceName,
		SourceHead:   source.SourceHeadURL,
		SourceTime:   source.SourceTime,
		CreateTime:   source.CreateTime,
		LocalID:      source.LocalID,
		NewMsgID:     source.NewMessageID,
		MessageUUID:  source.MessageUUID,
		Source:       toCoreRecordSource(source.Source),
		Media:        toCoreRecordMedia(source.Media),
		Emoji:        toCoreRecordEmoji(source.Emoji),
		Location:     toCoreRecordPosition(source.Location),
	}
}

// toCoreRecordMedia 转换原始字段并保留指针存在性
func toCoreRecordMedia(source *coreport.RecordMedia) *service.RecordMedia {
	if source == nil {
		return nil
	}
	return &service.RecordMedia{
		FileID:          source.FileID,
		AesKey:          source.AESKey,
		Size:            source.Size,
		MD5:             source.MD5,
		Head256MD5:      source.Head256MD5,
		Format:          source.Format,
		FileType:        source.FileType,
		EncryptVersion:  source.EncryptVersion,
		Duration:        source.Duration,
		ThumbID:         source.ThumbID,
		ThumbAesKey:     source.ThumbAESKey,
		ThumbSize:       source.ThumbSize,
		ThumbMD5:        source.ThumbMD5,
		ThumbHead256MD5: source.ThumbHead256MD5,
		ThumbWidth:      source.ThumbWidth,
		ThumbHeight:     source.ThumbHeight,
		ThumbFileType:   source.ThumbFileType,
	}
}

// toCoreRecordPosition 转换原始字段并保留指针存在性
func toCoreRecordPosition(source *coreport.RecordPosition) *service.RecordPosition {
	if source == nil {
		return nil
	}
	return &service.RecordPosition{
		Label:       source.Label,
		Latitude:    source.Latitude,
		Longitude:   source.Longitude,
		Scale:       source.Scale,
		Name:        source.Name,
		POIID:       source.POIID,
		FromPOIList: source.FromPOIList,
	}
}

// toCoreRecordSource 转换原始字段并保留指针存在性
func toCoreRecordSource(source *coreport.RecordSource) *service.RecordSource {
	if source == nil {
		return nil
	}
	return &service.RecordSource{
		FromUser:     source.FromUser,
		RealChatName: source.RealChatName,
		HashUsername: source.HashUsername,
	}
}

// toCoreTranscribeVoiceParams 转换原始字段并保留指针存在性
func toCoreTranscribeVoiceParams(source *coreport.VoiceTranscribeParams) *service.TranscribeVoiceParams {
	if source == nil {
		return nil
	}
	return &service.TranscribeVoiceParams{
		ID:     source.ID,
		NewID:  source.NewID,
		Size:   source.Size,
		Format: source.Format,
	}
}

// toCoreQuoteReference 转换引用原消息元数据
func toCoreQuoteReference(source coreport.QuoteReference) service.QuoteReference {
	return service.QuoteReference{
		Type:        source.Type,
		NewID:       source.NewID,
		FromUser:    source.FromUser,
		ChatUser:    source.ChatUser,
		DisplayName: source.DisplayName,
		Content:     source.Content,
		Source:      source.Source,
		CreateTime:  source.CreateTime,
	}
}

// toCoreVideoInfo 转换原始字段并保留指针存在性
func toCoreVideoInfo(source *coreport.VideoInfo) *service.VideoInfo {
	if source == nil {
		return nil
	}
	return &service.VideoInfo{
		AesKey:         source.AESKey,
		VideoURL:       source.FileID,
		MD5:            source.MD5,
		NewMD5:         source.NewMD5,
		ThumbURL:       source.ThumbID,
		ThumbAesKey:    source.ThumbAESKey,
		VideoSize:      source.FileSize,
		Duration:       source.Duration,
		ThumbSize:      source.ThumbSize,
		ThumbWidth:     source.ThumbWidth,
		ThumbHeight:    source.ThumbHeight,
		EncryptVersion: source.EncryptVersion,
	}
}
