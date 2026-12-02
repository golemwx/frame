package cdn

import (
	"context"
	"io"

	"github.com/golemwx/frame/internal/coreport"
	"github.com/golemwx/frame/internal/util"
	cdntype "github.com/golemwx/sdk/types/cdn"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

// UploadFile 上传聊天文件或记录中的文件
func (service *Service) UploadFile(ctx context.Context, metadata *cdntype.FileUploadMetadata, source io.Reader) (*cdntype.FileUploadResult, error) {
	if err := service.ready(ctx); err != nil {
		return nil, err
	}
	if metadata == nil {
		return nil, status.Error(codes.InvalidArgument, "文件上传参数不能为空")
	}
	reader, err := validateSource(ctx, source, metadata.GetSize())
	if err != nil {
		return nil, err
	}

	result, err := service.core.UploadFile(ctx, coreport.UploadSource{Reader: reader, Name: metadata.GetName(), Size: metadata.GetSize()})
	if err != nil {
		return nil, uploadError(err)
	}
	if err := reader.finish(); err != nil {
		return nil, uploadError(err)
	}
	if result.File == nil {
		return nil, status.Error(codes.Internal, "Core 文件上传结果无效")
	}
	media, err := mediaFromResult(result, false)
	if err != nil {
		return nil, err
	}
	return &cdntype.FileUploadResult{Media: media, HitMd5: util.DerefOr(result.HitMD5, false)}, nil
}

// UploadImage 上传聊天图片或记录中的图片
func (service *Service) UploadImage(ctx context.Context, metadata *cdntype.ImageUploadMetadata, source io.Reader) (*cdntype.ImageUploadResult, error) {
	if err := service.ready(ctx); err != nil {
		return nil, err
	}
	if metadata == nil {
		return nil, status.Error(codes.InvalidArgument, "图片上传参数不能为空")
	}
	uploadPurpose, err := purpose(metadata.GetPurpose())
	if err != nil {
		return nil, err
	}
	reader, err := validateSource(ctx, source, metadata.GetSize())
	if err != nil {
		return nil, err
	}

	result, err := service.core.UploadImage(ctx, coreport.UploadSource{Reader: reader, Size: metadata.GetSize()}, uploadPurpose)
	if err != nil {
		return nil, uploadError(err)
	}
	if err := reader.finish(); err != nil {
		return nil, uploadError(err)
	}
	if result.Image == nil {
		return nil, status.Error(codes.Internal, "Core 图片上传结果无效")
	}
	media, err := mediaFromResult(result, false)
	if err != nil {
		return nil, err
	}
	thumb, err := thumbnailFromResult(result.Thumb, false)
	if err != nil {
		return nil, err
	}
	if uploadPurpose == coreport.UploadChat && thumb == nil {
		thumb, err = inlineImageThumbnailFromResult(result.Image, media)
		if err != nil {
			return nil, err
		}
	}
	createTime, err := timestamp(result.CreateTime)
	if err != nil {
		return nil, err
	}
	return &cdntype.ImageUploadResult{
		Media: media, Thumb: thumb, HitMd5: util.DerefOr(result.HitMD5, false),
		NewMsgID: util.DerefOr(result.NewMessageID, uint64(0)), CreateTime: createTime,
	}, nil
}

// UploadVideo 上传聊天视频或记录中的视频及可选封面
func (service *Service) UploadVideo(ctx context.Context, metadata *cdntype.VideoUploadMetadata, source, thumbnail io.Reader) (*cdntype.VideoUploadResult, error) {
	if err := service.ready(ctx); err != nil {
		return nil, err
	}
	if metadata == nil {
		return nil, status.Error(codes.InvalidArgument, "视频上传参数不能为空")
	}
	uploadPurpose, err := purpose(metadata.GetPurpose())
	if err != nil {
		return nil, err
	}
	video, err := validateSource(ctx, source, metadata.GetSize())
	if err != nil {
		return nil, err
	}
	var thumb *exactReader
	if !util.IsNil(thumbnail) {
		thumb, err = validateSource(ctx, thumbnail, metadata.GetThumbnailSize())
		if err != nil {
			return nil, err
		}
	} else if metadata.GetThumbnailSize() != 0 {
		return nil, status.Error(codes.InvalidArgument, "封面流为空但声明了非零大小")
	}

	var thumbSource *coreport.UploadSource
	if thumb != nil {
		thumbSource = &coreport.UploadSource{Reader: thumb, Size: metadata.GetThumbnailSize()}
	}
	result, err := service.core.UploadVideo(ctx, coreport.VideoSource{
		Video: coreport.UploadSource{Reader: video, Size: metadata.GetSize()}, Thumb: thumbSource,
	}, uploadPurpose)
	if err != nil {
		return nil, uploadError(err)
	}
	if err := finishReaders(video, thumb); err != nil {
		return nil, uploadError(err)
	}
	if result.Video == nil {
		return nil, status.Error(codes.Internal, "Core 视频上传结果无效")
	}
	media, err := mediaFromResult(result, false)
	if err != nil {
		return nil, err
	}
	outThumb, err := thumbnailFromResult(result.Thumb, false)
	if err != nil {
		return nil, err
	}
	if err := validDuration(result.Duration); err != nil {
		return nil, err
	}
	return &cdntype.VideoUploadResult{
		Media: media, Thumb: outThumb, Duration: util.DerefOr(result.Duration, float64(0)),
		HitMd5: util.DerefOr(result.HitMD5, false), NewMsgID: util.DerefOr(result.NewMessageID, uint64(0)),
	}, nil
}

// UploadMomentsImage 上传朋友圈图片并返回可用于发布的媒体地址
func (service *Service) UploadMomentsImage(ctx context.Context, metadata *cdntype.MomentsImageUploadMetadata, source io.Reader) (*cdntype.MomentsImageUploadResult, error) {
	if err := service.ready(ctx); err != nil {
		return nil, err
	}
	if metadata == nil {
		return nil, status.Error(codes.InvalidArgument, "朋友圈图片上传参数不能为空")
	}
	reader, err := validateSource(ctx, source, metadata.GetSize())
	if err != nil {
		return nil, err
	}
	result, err := service.core.UploadMomentsImage(ctx, coreport.UploadSource{Reader: reader, Size: metadata.GetSize()})
	if err != nil {
		return nil, uploadError(err)
	}
	if err := reader.finish(); err != nil {
		return nil, uploadError(err)
	}
	if result.MomentsImage == nil {
		return nil, status.Error(codes.Internal, "Core 朋友圈图片上传结果无效")
	}
	media, err := mediaFromResult(result, true)
	if err != nil {
		return nil, err
	}
	thumb, err := thumbnailFromResult(result.Thumb, true)
	if err != nil {
		return nil, err
	}
	return &cdntype.MomentsImageUploadResult{Media: media, Thumb: thumb}, nil
}

// UploadMomentsVideo 上传朋友圈视频及可选封面
func (service *Service) UploadMomentsVideo(ctx context.Context, metadata *cdntype.MomentsVideoUploadMetadata, source, thumbnail io.Reader) (*cdntype.MomentsVideoUploadResult, error) {
	if err := service.ready(ctx); err != nil {
		return nil, err
	}
	if metadata == nil {
		return nil, status.Error(codes.InvalidArgument, "朋友圈视频上传参数不能为空")
	}
	video, err := validateSource(ctx, source, metadata.GetSize())
	if err != nil {
		return nil, err
	}
	var thumb *exactReader
	if !util.IsNil(thumbnail) {
		thumb, err = validateSource(ctx, thumbnail, metadata.GetThumbnailSize())
		if err != nil {
			return nil, err
		}
	} else if metadata.GetThumbnailSize() != 0 {
		return nil, status.Error(codes.InvalidArgument, "封面流为空但声明了非零大小")
	}
	var thumbSource *coreport.UploadSource
	if thumb != nil {
		thumbSource = &coreport.UploadSource{Reader: thumb, Size: metadata.GetThumbnailSize()}
	}
	result, err := service.core.UploadMomentsVideo(ctx, coreport.VideoSource{
		Video: coreport.UploadSource{Reader: video, Size: metadata.GetSize()}, Thumb: thumbSource,
	})
	if err != nil {
		return nil, uploadError(err)
	}
	if err := finishReaders(video, thumb); err != nil {
		return nil, uploadError(err)
	}
	if result.MomentsVideo == nil {
		return nil, status.Error(codes.Internal, "Core 朋友圈视频上传结果无效")
	}
	media, err := mediaFromResult(result, true)
	if err != nil {
		return nil, err
	}
	outThumb, err := thumbnailFromResult(result.Thumb, true)
	if err != nil {
		return nil, err
	}
	if err := validDuration(result.Duration); err != nil {
		return nil, err
	}
	return &cdntype.MomentsVideoUploadResult{Media: media, Thumb: outThumb, Duration: util.DerefOr(result.Duration, float64(0))}, nil
}

// finishReaders 依次完整消费本次上传来源
func finishReaders(readers ...*exactReader) error {
	for _, reader := range readers {
		if reader == nil {
			continue
		}
		if err := reader.finish(); err != nil {
			return err
		}
	}
	return nil
}
