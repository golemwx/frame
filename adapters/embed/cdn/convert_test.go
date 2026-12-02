package cdn

import (
	"math"
	"testing"

	cdnv3 "github.com/golemwx/core/proto/generate/cdn/v3"
	"github.com/golemwx/frame/internal/coreport"
)

// TestResourceFields 验证原文和独立封面、零尺寸与缺失值
func TestResourceFields(t *testing.T) {
	image := projectImage(convertCDNImageData(&cdnv3.UploadImageResult{FileID: new("image"), FileSize: new(uint32(0)), NewMsgID: new(uint64(math.MaxUint64)), ThumbID: new("thumb"), ThumbAesKey: new("thumb-key"), Format: new("png"), Head256MD5: new("head")}), coreport.UploadRecord)
	if image.Size == nil || *image.Size != 0 || image.EncryptVersion != nil || *image.NewMessageID != math.MaxUint64 || image.Thumb == nil || *image.Thumb.FileID != "thumb" || *image.Format != "png" {
		t.Fatal("图片存在性或封面来源错误")
	}
	video := projectVideo(convertCDNVideoData(&cdnv3.UploadVideoResult{FileID: new("body"), NewMD5: new("new"), VideoFileID: new("video"), Duration: new(1.25), ThumbSize: new(uint32(0))}))
	if *video.NewMD5 != "new" || *video.VideoFileID != "video" || *video.Duration != 1.25 || video.Thumb == nil || video.Thumb.FileID != nil || video.CreateTime != nil {
		t.Fatal("视频字段丢失或伪造")
	}
}

// TestChatImageIgnoresInlineThumbnailMetadata 验证聊天缩略图元数据不会伪装成独立资源
func TestChatImageIgnoresInlineThumbnailMetadata(t *testing.T) {
	image := projectImage(convertCDNImageData(&cdnv3.UploadImageResult{
		FileID: new("image"), AesKey: new("image-key"), FileSize: new(uint32(12)),
		ThumbSize: new(uint32(3)), ThumbMD5: new("thumb-md5"), ThumbWidth: new(uint32(2)), ThumbHeight: new(uint32(1)),
	}), coreport.UploadChat)
	if image.Thumb != nil {
		t.Fatalf("聊天图片缩略图不应被投影为独立资源：%+v", image.Thumb)
	}
	if image.Image == nil || image.Image.ThumbSize == nil || *image.Image.ThumbSize != 3 {
		t.Fatalf("原始 Core 响应丢失：%+v", image.Image)
	}
}

// TestRecordImageRetainsIncompleteThumbnail 验证记录图片保留残缺的独立缩略图以便宿主拒绝
func TestRecordImageRetainsIncompleteThumbnail(t *testing.T) {
	image := projectImage(convertCDNImageData(&cdnv3.UploadImageResult{
		FileID: new("image"), AesKey: new("image-key"), FileSize: new(uint32(12)), ThumbSize: new(uint32(3)),
	}), coreport.UploadRecord)
	if image.Thumb == nil || image.Thumb.FileID != nil {
		t.Fatalf("记录图片的残缺独立缩略图未保留：%+v", image.Thumb)
	}
}
