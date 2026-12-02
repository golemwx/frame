package cdn

import (
	"math"
	"time"

	"github.com/golemwx/frame/internal/coreport"
	"github.com/golemwx/frame/internal/util"
	messagetype "github.com/golemwx/sdk/types/message"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
	"google.golang.org/protobuf/types/known/timestamppb"
)

// mediaFromResult 转换真实上传结果并检查 SDK 数值范围
func mediaFromResult(result coreport.MediaResult, moments bool) (*messagetype.Media, error) {
	fileID, aesKey := result.FileID, result.AESKey
	if moments {
		fileID, aesKey = result.URL, result.FileKey
	}
	if fileID == nil || *fileID == "" || aesKey == nil || *aesKey == "" || result.Size == nil {
		return nil, status.Error(codes.Internal, "Core 媒体结果缺少必要引用或大小")
	}

	media := &messagetype.Media{}
	media.FileID = util.DerefOr(fileID, "")
	media.AesKey = util.DerefOr(aesKey, "")
	media.MD5 = util.DerefOr(result.MD5, "")
	size := util.DerefOr(result.Size, uint64(0))
	if size > math.MaxInt64 {
		return nil, status.Error(codes.Internal, "Core 媒体大小超出 SDK 范围")
	}
	media.Size = int64(size)
	media.Format = util.DerefOr(result.Format, "")
	if err := setInt32(&media.FileType, result.FileType); err != nil {
		return nil, err
	}
	media.Head256MD5 = util.DerefOr(result.Head256MD5, "")
	media.EncryptVersion = util.DerefOr(result.EncryptVersion, int32(0))
	if err := setInt32(&media.Width, result.Width); err != nil {
		return nil, err
	}
	if err := setInt32(&media.Height, result.Height); err != nil {
		return nil, err
	}
	media.NewMD5 = util.DerefOr(result.NewMD5, "")
	media.VideoFileID = util.DerefOr(result.VideoFileID, "")
	return media, nil
}

// thumbnailFromResult 转换独立缩略图并检查 SDK 数值范围
func thumbnailFromResult(result *coreport.MediaThumbnail, moments bool) (*messagetype.Media, error) {
	if result == nil {
		return nil, nil
	}
	fileID, aesKey := result.FileID, result.AESKey
	if moments {
		fileID, aesKey = result.URL, nil
	}
	if fileID == nil || *fileID == "" {
		return nil, status.Error(codes.Internal, "Core 缩略图结果缺少资源标识")
	}
	media := &messagetype.Media{FileID: *fileID}
	media.AesKey = util.DerefOr(aesKey, "")
	media.MD5 = util.DerefOr(result.MD5, "")
	size := util.DerefOr(result.Size, uint64(0))
	if size > math.MaxInt64 {
		return nil, status.Error(codes.Internal, "Core 缩略图大小超出 SDK 范围")
	}
	media.Size = int64(size)
	media.Head256MD5 = util.DerefOr(result.Head256MD5, "")
	if err := setInt32(&media.FileType, result.FileType); err != nil {
		return nil, err
	}
	if err := setInt32(&media.Width, result.Width); err != nil {
		return nil, err
	}
	if err := setInt32(&media.Height, result.Height); err != nil {
		return nil, err
	}
	return media, nil
}

// inlineImageThumbnailFromResult 将聊天图片附带的缩略图映射为共享正文资源引用
func inlineImageThumbnailFromResult(result *coreport.CDNImageData, media *messagetype.Media) (*messagetype.Media, error) {
	if result == nil || media == nil || result.ThumbSize == nil && result.ThumbMD5 == nil && result.ThumbWidth == nil && result.ThumbHeight == nil {
		return nil, nil
	}
	thumb := &messagetype.Media{
		FileID: media.GetFileID(), AesKey: media.GetAesKey(), MD5: util.DerefOr(result.ThumbMD5, ""),
		Size: int64(util.DerefOr(result.ThumbSize, uint32(0))),
	}
	if err := setInt32(&thumb.Width, result.ThumbWidth); err != nil {
		return nil, err
	}
	if err := setInt32(&thumb.Height, result.ThumbHeight); err != nil {
		return nil, err
	}
	return thumb, nil
}

// setInt32 检查范围后复制媒体数值
func setInt32(target *int32, value *uint32) error {
	converted := util.DerefOr(value, uint32(0))
	if converted > math.MaxInt32 {
		return status.Error(codes.Internal, "Core 媒体字段超出 SDK 范围")
	}
	*target = int32(converted)
	return nil
}

// timestamp 仅将实际存在的秒值转换为时间戳
func timestamp(seconds *int64) (*timestamppb.Timestamp, error) {
	if seconds == nil {
		return nil, nil
	}
	result := timestamppb.New(time.Unix(*seconds, 0))
	if err := result.CheckValid(); err != nil {
		return nil, status.Error(codes.Internal, "Core 时间字段无效")
	}
	return result, nil
}

// validDuration 检查 Core 媒体时长是否有效
func validDuration(duration *float64) error {
	value := util.DerefOr(duration, float64(0))
	if value < 0 || math.IsNaN(value) || math.IsInf(value, 0) {
		return status.Error(codes.Internal, "Core 媒体时长无效")
	}
	return nil
}
