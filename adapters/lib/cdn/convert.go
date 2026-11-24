package cdn

import (
	cdnv3 "github.com/golemwx/core/proto/generate/cdn/v3"
	coreport "github.com/golemwx/frame/internal/coreport"
)

// convertCDNImageData 转换原始字段并保留指针存在性
func convertCDNImageData(source *cdnv3.UploadImageResult) *coreport.CDNImageData {
	if source == nil {
		return nil
	}
	return &coreport.CDNImageData{
		AESKey:          source.AesKey,
		FileID:          source.FileID,
		NewMsgID:        source.NewMsgID,
		CreateTime:      source.CreateTime,
		FileSize:        source.FileSize,
		FileMD5:         source.FileMD5,
		FileWidth:       source.FileWidth,
		FileHeight:      source.FileHeight,
		ThumbSize:       source.ThumbSize,
		ThumbMD5:        source.ThumbMD5,
		ThumbWidth:      source.ThumbWidth,
		ThumbHeight:     source.ThumbHeight,
		HitMD5:          source.HitMD5,
		FileType:        source.FileType,
		ThumbID:         source.ThumbID,
		ThumbAESKey:     source.ThumbAesKey,
		ThumbFileType:   source.ThumbFileType,
		Format:          source.Format,
		Head256MD5:      source.Head256MD5,
		ThumbHead256MD5: source.ThumbHead256MD5,
	}
}

// convertCDNVideoData 转换原始字段并保留指针存在性
func convertCDNVideoData(source *cdnv3.UploadVideoResult) *coreport.CDNVideoData {
	if source == nil {
		return nil
	}
	return &coreport.CDNVideoData{
		AESKey:          source.AesKey,
		FileID:          source.FileID,
		FileSize:        source.FileSize,
		ThumbSize:       source.ThumbSize,
		FileMD5:         source.FileMD5,
		ThumbWidth:      source.ThumbWidth,
		ThumbHeight:     source.ThumbHeight,
		ThumbID:         source.ThumbID,
		NewMD5:          source.NewMD5,
		VideoFileID:     source.VideoFileID,
		VideoWidth:      source.VideoWidth,
		VideoHeight:     source.VideoHeight,
		Duration:        source.Duration,
		HitMD5:          source.HitMD5,
		FileType:        source.FileType,
		ThumbAESKey:     source.ThumbAesKey,
		ThumbFileType:   source.ThumbFileType,
		ThumbMD5:        source.ThumbMD5,
		ThumbHead256MD5: source.ThumbHead256MD5,
	}
}

// convertUploadFileData 转换原始字段并保留指针存在性
func convertUploadFileData(source *cdnv3.UploadFileResult) *coreport.UploadFileData {
	if source == nil {
		return nil
	}
	return &coreport.UploadFileData{
		AESKey:   source.AesKey,
		FileID:   source.FileID,
		FileSize: source.FileSize,
		FileMD5:  source.FileMD5,
		HitMD5:   source.HitMD5,
	}
}

// convertUploadMomentsImageData 转换原始字段并保留指针存在性
func convertUploadMomentsImageData(source *cdnv3.UploadMomentsImageResult) *coreport.UploadMomentsImageData {
	if source == nil {
		return nil
	}
	return &coreport.UploadMomentsImageData{
		FileURL:     source.FileURL,
		ThumbURL:    source.ThumbURL,
		FileKey:     source.FileKey,
		FileMD5:     source.FileMD5,
		ImageWidth:  source.ImageWidth,
		ImageHeight: source.ImageHeight,
		FileSize:    source.FileSize,
	}
}

// convertUploadMomentsVideoData 转换原始字段并保留指针存在性
func convertUploadMomentsVideoData(source *cdnv3.UploadMomentsVideoResult) *coreport.UploadMomentsVideoData {
	if source == nil {
		return nil
	}
	return &coreport.UploadMomentsVideoData{
		FileURL:     source.FileURL,
		ThumbURL:    source.ThumbURL,
		FileID:      source.FileID,
		FileKey:     source.FileKey,
		FileMD5:     source.FileMD5,
		FileSize:    source.FileSize,
		VideoWidth:  source.VideoWidth,
		VideoHeight: source.VideoHeight,
		Duration:    source.Duration,
	}
}
