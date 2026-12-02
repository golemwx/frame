package cdn

import (
	"context"
	"io"
	"math"
	"net/http"
	"testing"

	"github.com/golemwx/frame/internal/coreport"
)

// TestImageFields 验证图片原始字段、独立缩略图和明确零值完整投影
func TestImageFields(t *testing.T) {
	client := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		_, _ = io.Copy(io.Discard, r.Body)
		_, _ = io.WriteString(w, `{"code":0,"data":{"aes_key":"key","file_id":"file","new_msg_id":18446744073709551615,"create_time":0,"file_size":4294967295,"file_md5":"md5","file_width":3,"file_height":4,"thumb_size":0,"thumb_md5":"tm","thumb_width":5,"thumb_height":6,"hit_md5":false,"file_type":1,"thumb_id":"thumb","thumb_aes_key":"tk","thumb_file_type":1,"format":"jpg","head256_md5":"head","thumb_head256_md5":"th"}}`)
	})
	result, err := client.UploadImage(context.Background(), coreport.UploadSource{URL: "url"}, coreport.UploadRecord)
	if err != nil {
		t.Fatal(err)
	}
	if result.Image == nil || *result.FileID != "file" || *result.AESKey != "key" || *result.NewMessageID != math.MaxUint64 || result.CreateTime == nil || *result.CreateTime != 0 || *result.Size != math.MaxUint32 || *result.MD5 != "md5" || *result.Width != 3 || *result.Height != 4 || *result.FileType != 1 || *result.Format != "jpg" || *result.Head256MD5 != "head" || result.HitMD5 == nil || *result.HitMD5 {
		t.Fatalf("图片结果=%+v", result)
	}
	thumb := result.Thumb
	if thumb == nil || *thumb.FileID != "thumb" || *thumb.AESKey != "tk" || *thumb.Size != 0 || *thumb.MD5 != "tm" || *thumb.Head256MD5 != "th" || *thumb.Width != 5 || *thumb.Height != 6 || *thumb.FileType != 1 {
		t.Fatalf("缩略图=%+v", thumb)
	}
	if result.Image.ThumbSize == nil || *result.Image.ThumbSize != 0 {
		t.Fatal("原始零值丢失")
	}
}

// TestVideoFields 验证视频额外标识、精确小数时长和封面字段完整投影
func TestVideoFields(t *testing.T) {
	client := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		_, _ = io.Copy(io.Discard, r.Body)
		_, _ = io.WriteString(w, `{"code":0,"data":{"aes_key":"key","file_id":"file","file_size":4294967295,"thumb_size":0,"file_md5":"md5","thumb_width":5,"thumb_height":6,"thumb_id":"thumb","new_md5":"new","video_file_id":"vf","video_width":3,"video_height":4,"duration":1.25,"hit_md5":false,"file_type":4,"thumb_aes_key":"tk","thumb_file_type":1,"thumb_md5":"tm","thumb_head256_md5":"th"}}`)
	})
	result, err := client.UploadVideo(context.Background(), coreport.VideoSource{Video: coreport.UploadSource{URL: "url"}}, coreport.UploadRecord)
	if err != nil {
		t.Fatal(err)
	}
	if result.Video == nil || *result.FileID != "file" || *result.AESKey != "key" || *result.Size != math.MaxUint32 || *result.MD5 != "md5" || *result.NewMD5 != "new" || *result.VideoFileID != "vf" || *result.Width != 3 || *result.Height != 4 || *result.Duration != 1.25 || *result.FileType != 4 || result.CreateTime != nil || result.HitMD5 == nil || *result.HitMD5 {
		t.Fatalf("视频结果=%+v", result)
	}
	thumb := result.Thumb
	if thumb == nil || *thumb.FileID != "thumb" || *thumb.AESKey != "tk" || *thumb.Size != 0 || *thumb.MD5 != "tm" || *thumb.Head256MD5 != "th" || *thumb.Width != 5 || *thumb.Height != 6 || *thumb.FileType != 1 {
		t.Fatalf("封面=%+v", thumb)
	}
}

// TestOptionalFields 验证缺失字段不会被填成零资源或伪造缩略图
func TestOptionalFields(t *testing.T) {
	image := fromImage(&coreport.CDNImageData{}, coreport.UploadChat)
	video := fromVideo(&coreport.CDNVideoData{})
	file := fromFile(&coreport.UploadFileData{})
	momentsImage := fromMomentsImage(&coreport.UploadMomentsImageData{})
	momentsVideo := fromMomentsVideo(&coreport.UploadMomentsVideoData{})
	for _, result := range []coreport.MediaResult{image, video, file, momentsImage, momentsVideo} {
		if result.FileID != nil || result.URL != nil || result.Size != nil || result.Thumb != nil || result.CreateTime != nil || result.Duration != nil {
			t.Fatalf("缺失字段被填造=%+v", result)
		}
	}
}

// TestImageThumbnailProjectionByPurpose 验证聊天缩略图元数据与记录独立缩略图的区别
func TestImageThumbnailProjectionByPurpose(t *testing.T) {
	data := &coreport.CDNImageData{
		FileID: stringPointer("image"), AESKey: stringPointer("image-key"), FileSize: uint32Pointer(12),
		ThumbSize: uint32Pointer(3), ThumbMD5: stringPointer("thumb-md5"), ThumbWidth: uint32Pointer(2), ThumbHeight: uint32Pointer(1),
	}
	chat := fromImage(data, coreport.UploadChat)
	if chat.Thumb != nil {
		t.Fatalf("聊天图片缩略图不应被投影为独立资源：%+v", chat.Thumb)
	}
	if chat.Image == nil || chat.Image.ThumbSize == nil || *chat.Image.ThumbSize != 3 {
		t.Fatalf("原始 Core 响应丢失：%+v", chat.Image)
	}

	record := fromImage(data, coreport.UploadRecord)
	if record.Thumb == nil || record.Thumb.FileID != nil {
		t.Fatalf("记录图片的残缺独立缩略图未保留：%+v", record.Thumb)
	}
}

// stringPointer 创建测试字符串指针
func stringPointer(value string) *string { return &value }

// uint32Pointer 创建测试无符号整数指针
func uint32Pointer(value uint32) *uint32 { return &value }
