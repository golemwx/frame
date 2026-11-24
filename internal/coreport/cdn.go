package coreport

import (
	"context"
	"io"
)

// CDN 提供媒体上传和流式下载
type CDN interface {
	// UploadImage 上传图片
	UploadImage(ctx context.Context, source UploadSource, purpose UploadPurpose) (MediaResult, error)

	// UploadVideo 上传视频及可选封面
	UploadVideo(ctx context.Context, source VideoSource, purpose UploadPurpose) (MediaResult, error)

	// UploadFile 上传普通文件
	UploadFile(ctx context.Context, source UploadSource) (MediaResult, error)

	// UploadMomentsImage 上传朋友圈图片
	UploadMomentsImage(ctx context.Context, source UploadSource) (MediaResult, error)

	// UploadMomentsVideo 上传朋友圈视频及可选封面
	UploadMomentsVideo(ctx context.Context, source VideoSource) (MediaResult, error)

	// DownloadTo 将资源流式写入调用方借用的目标
	DownloadTo(ctx context.Context, params DownloadParams, target io.Writer) error
}
