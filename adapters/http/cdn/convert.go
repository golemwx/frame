package cdn

import "github.com/golemwx/frame/internal/coreport"

// widenSize 无损扩宽可选资源大小，保留缺失和明确零值
func widenSize(value *uint32) *uint64 {
	if value == nil {
		return nil
	}
	return new(uint64(*value))
}

// fromImage 保留图片原始结果并投影用途对应的独立缩略图资源
func fromImage(raw *coreport.CDNImageData, purpose coreport.UploadPurpose) coreport.MediaResult {
	result := coreport.MediaResult{
		Image: raw, FileID: raw.FileID, AESKey: raw.AESKey, Size: widenSize(raw.FileSize), MD5: raw.FileMD5,
		Head256MD5: raw.Head256MD5, Format: raw.Format, Width: raw.FileWidth, Height: raw.FileHeight,
		NewMessageID: raw.NewMsgID, HitMD5: raw.HitMD5, FileType: raw.FileType,
	}
	if raw.CreateTime != nil {
		result.CreateTime = new(int64(*raw.CreateTime))
	}
	// 聊天图片的缩略图数据随正文资源返回，没有独立 ID；记录图片才要求独立资源。
	if raw.ThumbID != nil || purpose == coreport.UploadRecord && (raw.ThumbAESKey != nil || raw.ThumbSize != nil || raw.ThumbMD5 != nil || raw.ThumbHead256MD5 != nil || raw.ThumbWidth != nil || raw.ThumbHeight != nil || raw.ThumbFileType != nil) {
		result.Thumb = &coreport.MediaThumbnail{FileID: raw.ThumbID, AESKey: raw.ThumbAESKey, Size: widenSize(raw.ThumbSize), MD5: raw.ThumbMD5, Head256MD5: raw.ThumbHead256MD5, Width: raw.ThumbWidth, Height: raw.ThumbHeight, FileType: raw.ThumbFileType}
	}
	return result
}

// fromVideo 保留视频原始结果和独立封面，不填造消息时间
func fromVideo(raw *coreport.CDNVideoData) coreport.MediaResult {
	result := coreport.MediaResult{
		Video: raw, FileID: raw.FileID, AESKey: raw.AESKey, Size: widenSize(raw.FileSize), MD5: raw.FileMD5,
		NewMD5: raw.NewMD5, VideoFileID: raw.VideoFileID, Width: raw.VideoWidth, Height: raw.VideoHeight,
		Duration: raw.Duration, HitMD5: raw.HitMD5, FileType: raw.FileType,
	}
	if raw.ThumbID != nil || raw.ThumbAESKey != nil || raw.ThumbSize != nil || raw.ThumbMD5 != nil || raw.ThumbHead256MD5 != nil || raw.ThumbWidth != nil || raw.ThumbHeight != nil || raw.ThumbFileType != nil {
		result.Thumb = &coreport.MediaThumbnail{FileID: raw.ThumbID, AESKey: raw.ThumbAESKey, Size: widenSize(raw.ThumbSize), MD5: raw.ThumbMD5, Head256MD5: raw.ThumbHead256MD5, Width: raw.ThumbWidth, Height: raw.ThumbHeight, FileType: raw.ThumbFileType}
	}
	return result
}

// fromFile 保留普通文件原始结果
func fromFile(raw *coreport.UploadFileData) coreport.MediaResult {
	return coreport.MediaResult{File: raw, FileID: raw.FileID, AESKey: raw.AESKey, Size: widenSize(raw.FileSize), MD5: raw.FileMD5, HitMD5: raw.HitMD5}
}

// fromMomentsImage 保留朋友圈图片地址、密钥和独立缩略图
func fromMomentsImage(raw *coreport.UploadMomentsImageData) coreport.MediaResult {
	result := coreport.MediaResult{MomentsImage: raw, URL: raw.FileURL, FileKey: raw.FileKey, MD5: raw.FileMD5, Size: widenSize(raw.FileSize), Width: raw.ImageWidth, Height: raw.ImageHeight}
	if raw.ThumbURL != nil {
		result.Thumb = &coreport.MediaThumbnail{URL: raw.ThumbURL}
	}
	return result
}

// fromMomentsVideo 保留朋友圈视频地址、密钥、时长和封面
func fromMomentsVideo(raw *coreport.UploadMomentsVideoData) coreport.MediaResult {
	result := coreport.MediaResult{MomentsVideo: raw, URL: raw.FileURL, FileID: raw.FileID, FileKey: raw.FileKey, MD5: raw.FileMD5, Size: widenSize(raw.FileSize), Width: raw.VideoWidth, Height: raw.VideoHeight, Duration: raw.Duration}
	if raw.ThumbURL != nil {
		result.Thumb = &coreport.MediaThumbnail{URL: raw.ThumbURL}
	}
	return result
}
