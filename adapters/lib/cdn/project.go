package cdn

import "github.com/golemwx/frame/internal/coreport"

// widen 保留零值和缺失的区别并扩展整数宽度
func widen(value *uint32) *uint64 {
	if value == nil {
		return nil
	}
	return new(uint64(*value))
}

// projectImage 保留正文和独立缩略图的实际元数据
func projectImage(raw *coreport.CDNImageData) coreport.MediaResult {
	result := coreport.MediaResult{Image: raw, FileID: raw.FileID, AESKey: raw.AESKey, Size: widen(raw.FileSize), MD5: raw.FileMD5, Head256MD5: raw.Head256MD5,
		Format: raw.Format, Width: raw.FileWidth, Height: raw.FileHeight, NewMessageID: raw.NewMsgID, HitMD5: raw.HitMD5, FileType: raw.FileType}
	if raw.CreateTime != nil {
		result.CreateTime = new(int64(*raw.CreateTime))
	}
	if raw.ThumbID != nil || raw.ThumbAESKey != nil || raw.ThumbSize != nil || raw.ThumbMD5 != nil || raw.ThumbWidth != nil || raw.ThumbHeight != nil || raw.ThumbHead256MD5 != nil || raw.ThumbFileType != nil {
		result.Thumb = &coreport.MediaThumbnail{FileID: raw.ThumbID, AESKey: raw.ThumbAESKey, Size: widen(raw.ThumbSize), MD5: raw.ThumbMD5, Head256MD5: raw.ThumbHead256MD5,
			Width: raw.ThumbWidth, Height: raw.ThumbHeight, FileType: raw.ThumbFileType}
	}
	return result
}

// projectVideo 保留秒时长、额外视频标识及独立封面
func projectVideo(raw *coreport.CDNVideoData) coreport.MediaResult {
	result := coreport.MediaResult{Video: raw, FileID: raw.FileID, AESKey: raw.AESKey, Size: widen(raw.FileSize), MD5: raw.FileMD5, NewMD5: raw.NewMD5,
		VideoFileID: raw.VideoFileID, Width: raw.VideoWidth, Height: raw.VideoHeight, Duration: raw.Duration, HitMD5: raw.HitMD5, FileType: raw.FileType}
	if raw.ThumbID != nil || raw.ThumbSize != nil || raw.ThumbAESKey != nil || raw.ThumbMD5 != nil || raw.ThumbWidth != nil || raw.ThumbHeight != nil || raw.ThumbHead256MD5 != nil || raw.ThumbFileType != nil {
		result.Thumb = &coreport.MediaThumbnail{FileID: raw.ThumbID, AESKey: raw.ThumbAESKey, Size: widen(raw.ThumbSize), MD5: raw.ThumbMD5, Head256MD5: raw.ThumbHead256MD5,
			Width: raw.ThumbWidth, Height: raw.ThumbHeight, FileType: raw.ThumbFileType}
	}
	return result
}
