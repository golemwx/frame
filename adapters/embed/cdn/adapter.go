package cdn

import (
	"context"
	"io"

	cdnv3 "github.com/golemwx/core/proto/generate/cdn/v3"
	service "github.com/golemwx/core/service/cdn"
	resources "github.com/golemwx/frame/adapters/embed/source"
	"github.com/golemwx/frame/internal/coreport"
)

// Adapter 接入 Core 的流式媒体服务
type Adapter struct{}

// New 创建 CDN 接入
func New() *Adapter { return &Adapter{} }

var _ coreport.CDN = (*Adapter)(nil)

// UploadImage 按明确用途选择图片上传入口
func (adapter *Adapter) UploadImage(ctx context.Context, source coreport.UploadSource, purpose coreport.UploadPurpose) (coreport.MediaResult, error) {
	if purpose != coreport.UploadChat && purpose != coreport.UploadRecord {
		return coreport.MediaResult{}, invalidPurpose()
	}
	reader, cleanup, err := resources.Open(ctx, "cdn.source", source)
	if err != nil {
		return coreport.MediaResult{}, err
	}
	defer func() { cleanup() }()
	var response *cdnv3.UploadImageResult
	if purpose == coreport.UploadRecord {
		response, err = service.UploadRecordImage(ctx, reader)
	} else {
		response, err = service.UploadImage(ctx, reader)
	}
	if err != nil {
		return coreport.MediaResult{}, callError("cdn.UploadImage", err)
	}
	if response == nil {
		return coreport.MediaResult{}, malformed("cdn.UploadImage")
	}
	return projectImage(convertCDNImageData(response), purpose), nil
}

// UploadVideo 传递视频正文和独立封面，不重新处理媒体
func (adapter *Adapter) UploadVideo(ctx context.Context, source coreport.VideoSource, purpose coreport.UploadPurpose) (coreport.MediaResult, error) {
	if purpose != coreport.UploadChat && purpose != coreport.UploadRecord {
		return coreport.MediaResult{}, invalidPurpose()
	}
	video, cleanup, err := resources.Open(ctx, "cdn.source", source.Video)
	if err != nil {
		return coreport.MediaResult{}, err
	}
	defer func() { cleanup() }()
	var thumb io.ReadCloser
	if source.Thumb != nil {
		var closeThumb func()
		thumb, closeThumb, err = resources.Open(ctx, "cdn.source", *source.Thumb)
		if err != nil {
			return coreport.MediaResult{}, err
		}
		defer func() { closeThumb() }()
	}
	var response *cdnv3.UploadVideoResult
	if purpose == coreport.UploadRecord {
		response, err = service.UploadRecordVideo(ctx, video, thumb)
	} else {
		response, err = service.UploadVideo(ctx, video, thumb)
	}
	if err != nil {
		return coreport.MediaResult{}, callError("cdn.UploadVideo", err)
	}
	if response == nil {
		return coreport.MediaResult{}, malformed("cdn.UploadVideo")
	}
	return projectVideo(convertCDNVideoData(response)), nil
}

// UploadFile 仅上传文件，不发送消息
func (adapter *Adapter) UploadFile(ctx context.Context, source coreport.UploadSource) (coreport.MediaResult, error) {
	reader, cleanup, err := resources.Open(ctx, "cdn.source", source)
	if err != nil {
		return coreport.MediaResult{}, err
	}
	defer func() { cleanup() }()
	response, err := service.UploadFile(ctx, resources.Name(source), reader)
	if err != nil {
		return coreport.MediaResult{}, callError("cdn.UploadFile", err)
	}
	if response == nil {
		return coreport.MediaResult{}, malformed("cdn.UploadFile")
	}
	raw := convertUploadFileData(response)
	return coreport.MediaResult{File: raw, FileID: raw.FileID, AESKey: raw.AESKey, Size: widen(raw.FileSize), MD5: raw.FileMD5, HitMD5: raw.HitMD5}, nil
}

// UploadMomentsImage 使用朋友圈图片入口
func (adapter *Adapter) UploadMomentsImage(ctx context.Context, source coreport.UploadSource) (coreport.MediaResult, error) {
	reader, cleanup, err := resources.Open(ctx, "cdn.source", source)
	if err != nil {
		return coreport.MediaResult{}, err
	}
	defer func() { cleanup() }()
	response, err := service.UploadMomentsImage(ctx, reader)
	if err != nil {
		return coreport.MediaResult{}, callError("cdn.UploadMomentsImage", err)
	}
	if response == nil {
		return coreport.MediaResult{}, malformed("cdn.UploadMomentsImage")
	}
	raw := convertUploadMomentsImageData(response)
	return coreport.MediaResult{MomentsImage: raw, URL: raw.FileURL, FileKey: raw.FileKey, MD5: raw.FileMD5, Size: widen(raw.FileSize), Width: raw.ImageWidth, Height: raw.ImageHeight,
		Thumb: &coreport.MediaThumbnail{URL: raw.ThumbURL}}, nil
}

// UploadMomentsVideo 使用朋友圈视频入口
func (adapter *Adapter) UploadMomentsVideo(ctx context.Context, source coreport.VideoSource) (coreport.MediaResult, error) {
	video, cleanup, err := resources.Open(ctx, "cdn.source", source.Video)
	if err != nil {
		return coreport.MediaResult{}, err
	}
	defer func() { cleanup() }()
	var thumb io.ReadCloser
	if source.Thumb != nil {
		var closeThumb func()
		thumb, closeThumb, err = resources.Open(ctx, "cdn.source", *source.Thumb)
		if err != nil {
			return coreport.MediaResult{}, err
		}
		defer func() { closeThumb() }()
	}
	response, err := service.UploadMomentsVideo(ctx, video, thumb)
	if err != nil {
		return coreport.MediaResult{}, callError("cdn.UploadMomentsVideo", err)
	}
	if response == nil {
		return coreport.MediaResult{}, malformed("cdn.UploadMomentsVideo")
	}
	raw := convertUploadMomentsVideoData(response)
	return coreport.MediaResult{MomentsVideo: raw, URL: raw.FileURL, FileID: raw.FileID, FileKey: raw.FileKey, MD5: raw.FileMD5, Size: widen(raw.FileSize), Width: raw.VideoWidth, Height: raw.VideoHeight,
		Duration: raw.Duration, Thumb: &coreport.MediaThumbnail{URL: raw.ThumbURL}}, nil
}

// DownloadTo 保持 writer 借用关系并透传流中断
func (adapter *Adapter) DownloadTo(ctx context.Context, params coreport.DownloadParams, target io.Writer) error {
	if target == nil {
		return &coreport.Error{Operation: "cdn.DownloadTo", Kind: coreport.ErrorInvalidArgument, Message: "下载目标不能为空"}
	}
	var kind service.DownloadMediaType
	switch params.Type {
	case coreport.MediaImage:
		kind = service.DownloadImageType
	case coreport.MediaVideo:
		kind = service.DownloadVideoType
	case coreport.MediaVideoCover:
		kind = service.DownloadVideoCoverType
	case coreport.MediaFile:
		kind = service.DownloadFileType
	default:
		return &coreport.Error{Operation: "cdn.DownloadTo", Kind: coreport.ErrorInvalidArgument, Message: "未知下载类型"}
	}
	return callError("cdn.DownloadTo", service.DownloadTo(ctx, service.DownloadParams{FileType: kind, FileID: params.FileID, AESKey: params.AESKey, Size: params.Size}, target))
}

// invalidPurpose 拒绝未知媒体用途
func invalidPurpose() error {
	return &coreport.Error{Operation: "cdn.upload", Kind: coreport.ErrorInvalidArgument, Message: "未知上传用途"}
}

// malformed 拒绝空响应
func malformed(operation string) error {
	return &coreport.Error{Operation: operation, Kind: coreport.ErrorMalformedResponse, Message: "Core 返回空响应"}
}
