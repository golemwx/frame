package cdn

import (
	"math"
	"testing"

	cdnv3 "github.com/golemwx/core/proto/generate/cdn/v3"
)

// TestResourceFields 验证原文和独立封面、零尺寸与缺失值
func TestResourceFields(t *testing.T) {
	image := projectImage(convertCDNImageData(&cdnv3.UploadImageResult{FileID: new("image"), FileSize: new(uint32(0)), NewMsgID: new(uint64(math.MaxUint64)), ThumbID: new("thumb"), ThumbAesKey: new("thumb-key"), Format: new("png"), Head256MD5: new("head")}))
	if image.Size == nil || *image.Size != 0 || image.EncryptVersion != nil || *image.NewMessageID != math.MaxUint64 || image.Thumb == nil || *image.Thumb.FileID != "thumb" || *image.Format != "png" {
		t.Fatal("图片存在性或封面来源错误")
	}
	video := projectVideo(convertCDNVideoData(&cdnv3.UploadVideoResult{FileID: new("body"), NewMD5: new("new"), VideoFileID: new("video"), Duration: new(1.25), ThumbSize: new(uint32(0))}))
	if *video.NewMD5 != "new" || *video.VideoFileID != "video" || *video.Duration != 1.25 || video.Thumb == nil || video.Thumb.FileID != nil || video.CreateTime != nil {
		t.Fatal("视频字段丢失或伪造")
	}
}
