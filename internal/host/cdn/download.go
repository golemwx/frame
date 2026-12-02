package cdn

import (
	"context"
	"errors"
	"io"
	"sync"

	"github.com/golemwx/frame/internal/coreport"
	"github.com/golemwx/frame/internal/host"
	cdntype "github.com/golemwx/sdk/types/cdn"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

// DownloadImage 下载图片正文
func (service *Service) DownloadImage(ctx context.Context, metadata *cdntype.DownloadMetadata) (io.ReadCloser, error) {
	return service.download(ctx, metadata, coreport.MediaImage)
}

// DownloadVideo 下载视频正文
func (service *Service) DownloadVideo(ctx context.Context, metadata *cdntype.DownloadMetadata) (io.ReadCloser, error) {
	return service.download(ctx, metadata, coreport.MediaVideo)
}

// DownloadVideoCover 下载视频封面
func (service *Service) DownloadVideoCover(ctx context.Context, metadata *cdntype.DownloadMetadata) (io.ReadCloser, error) {
	return service.download(ctx, metadata, coreport.MediaVideoCover)
}

// DownloadFile 下载文件正文
func (service *Service) DownloadFile(ctx context.Context, metadata *cdntype.DownloadMetadata) (io.ReadCloser, error) {
	return service.download(ctx, metadata, coreport.MediaFile)
}

// download 为单次下载建立可取消的管道
func (service *Service) download(ctx context.Context, metadata *cdntype.DownloadMetadata, mediaType coreport.MediaType) (io.ReadCloser, error) {
	if err := service.ready(ctx); err != nil {
		return nil, err
	}
	if metadata == nil || metadata.GetMedia() == nil {
		return nil, status.Error(codes.InvalidArgument, "下载媒体参数不能为空")
	}
	media := metadata.GetMedia()
	if media.GetFileID() == "" || media.GetAesKey() == "" || media.GetSize() < 0 ||
		(media.GetSize() == 0 && mediaType != coreport.MediaImage) {
		return nil, status.Error(codes.InvalidArgument, "下载媒体引用缺少必要字段")
	}

	ctx, cancel := context.WithCancel(ctx)
	reader, writer := io.Pipe()
	stopCancel := context.AfterFunc(ctx, func() {
		_ = reader.CloseWithError(ctx.Err())
		_ = writer.CloseWithError(ctx.Err())
	})
	size := media.GetSize()
	if mediaType == coreport.MediaImage {
		size = 0
	}
	params := coreport.DownloadParams{
		Type: mediaType, FileID: media.GetFileID(), AESKey: media.GetAesKey(), Size: uint64(size),
	}
	go func() {
		err := service.core.DownloadTo(ctx, params, writer)
		if failure, ok := errors.AsType[*coreport.Error](err); ok && failure != nil && ctx.Err() == nil {
			// 只记录可诊断字段，不输出可能带有密钥或 URL 的原始错误
			service.logger.WarnContext(ctx, "CDN 下载失败", "media_type", mediaType,
				"kind", failure.Kind, "http_status", failure.HTTPStatus, "core_code", failure.Code)
		}
		_ = writer.CloseWithError(host.StatusError(err))
		stopCancel()
		cancel()
	}()

	return &downloadReader{PipeReader: reader, cancel: cancel, stopCancel: stopCancel}, nil
}

// downloadReader 将读取管道关闭与本次下载取消绑定
type downloadReader struct {
	*io.PipeReader                    // 本次下载管道
	cancel         context.CancelFunc // 取消本次下载
	stopCancel     func() bool        // 解除上下文关闭回调
	once           sync.Once          // 保证关闭只执行一次
	err            error              // 首次关闭结果
}

// Close 取消本次下载并关闭读取管道
func (reader *downloadReader) Close() error {
	reader.once.Do(func() {
		reader.cancel()
		reader.stopCancel()
		reader.err = reader.PipeReader.Close()
	})
	return reader.err
}
