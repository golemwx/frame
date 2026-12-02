package cdn

import (
	"bytes"
	"context"
	"errors"
	"io"
	"log/slog"
	"strings"
	"testing"
	"time"

	"github.com/golemwx/frame/internal/coreport"
	"github.com/golemwx/frame/internal/host"
	cdntype "github.com/golemwx/sdk/types/cdn"
	contacttype "github.com/golemwx/sdk/types/contact"
	messagetype "github.com/golemwx/sdk/types/message"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

// TestNew 验证构造参数与 SDK 能力实现
func TestNew(t *testing.T) {
	if _, err := New(Dependencies{Core: &cdnCore{}, State: cdnState(true), Logger: slog.New(slog.NewTextHandler(io.Discard, nil))}); err != nil {
		t.Fatalf("New() error = %v", err)
	}
	if _, err := New(Dependencies{}); status.Code(err) != codes.InvalidArgument {
		t.Fatalf("New(empty) error = %v, want InvalidArgument", err)
	}
}

// TestUploadImage 验证图片用途、来源消费与媒体映射
func TestUploadImage(t *testing.T) {
	var read int
	core := &cdnCore{uploadImage: func(_ context.Context, source coreport.UploadSource, purpose coreport.UploadPurpose) (coreport.MediaResult, error) {
		if purpose != coreport.UploadRecord {
			t.Fatalf("purpose = %q, want record", purpose)
		}
		if source.Size != 4 {
			t.Fatalf("source size = %d, want 4", source.Size)
		}
		buffer := make([]byte, 2)
		for {
			n, err := source.Reader.Read(buffer)
			read += n
			if err == io.EOF {
				break
			}
			if err != nil {
				return coreport.MediaResult{}, err
			}
		}
		return coreport.MediaResult{
			Image: &coreport.CDNImageData{}, FileID: stringPointer("cdn-id"), AESKey: stringPointer("secret-key"),
			Size: uint64Pointer(4), MD5: stringPointer("md5"), NewMessageID: uint64Pointer(1 << 60),
			Thumb:  &coreport.MediaThumbnail{FileID: stringPointer("thumb-id"), AESKey: stringPointer("thumb-key")},
			HitMD5: boolPointer(true),
		}, nil
	}}
	service := newCDNService(t, core, true)
	result, err := service.UploadImage(t.Context(), &cdntype.ImageUploadMetadata{
		Purpose: cdntype.UploadPurposeRecord, Size: 4,
	}, strings.NewReader("data"))
	if err != nil {
		t.Fatalf("UploadImage() error = %v", err)
	}
	if read != 4 || result.GetMedia().GetFileID() != "cdn-id" || result.GetMedia().GetAesKey() != "secret-key" || result.GetMedia().GetMD5() != "md5" {
		t.Fatalf("UploadImage() result = %+v, source bytes read = %d", result, read)
	}
	if result.GetThumb().GetFileID() != "thumb-id" || result.GetNewMsgID() != 1<<60 || !result.GetHitMd5() {
		t.Fatalf("UploadImage() optional fields = %+v", result)
	}
}

// TestUploadChatImageUsesInlineThumbnailMetadata 验证聊天缩略图复用正文资源 ID 和密钥
func TestUploadChatImageUsesInlineThumbnailMetadata(t *testing.T) {
	core := &cdnCore{uploadImage: func(_ context.Context, source coreport.UploadSource, purpose coreport.UploadPurpose) (coreport.MediaResult, error) {
		if purpose != coreport.UploadChat {
			t.Fatalf("purpose = %q, want chat", purpose)
		}
		if _, err := io.Copy(io.Discard, source.Reader); err != nil {
			return coreport.MediaResult{}, err
		}
		return coreport.MediaResult{
			Image: &coreport.CDNImageData{
				ThumbSize: new(uint32(24)), ThumbMD5: stringPointer("thumb-md5"),
				ThumbWidth: new(uint32(8)), ThumbHeight: new(uint32(6)),
			},
			FileID: stringPointer("image-id"), AESKey: stringPointer("image-key"), Size: uint64Pointer(100),
		}, nil
	}}
	service := newCDNService(t, core, true)
	result, err := service.UploadImage(t.Context(), &cdntype.ImageUploadMetadata{Purpose: cdntype.UploadPurposeChat, Size: 4}, strings.NewReader("data"))
	if err != nil {
		t.Fatalf("UploadImage() error = %v", err)
	}
	thumb := result.GetThumb()
	if thumb == nil || thumb.GetFileID() != "image-id" || thumb.GetAesKey() != "image-key" || thumb.GetSize() != 24 || thumb.GetMD5() != "thumb-md5" || thumb.GetWidth() != 8 || thumb.GetHeight() != 6 {
		t.Fatalf("聊天图片缩略图没有复用正文引用或保留实际元数据：%+v", thumb)
	}
}

// TestUploadValidatesFullStream 验证 Core 提前返回时仍核对准确来源长度
func TestUploadValidatesFullStream(t *testing.T) {
	core := &cdnCore{uploadFile: func(context.Context, coreport.UploadSource) (coreport.MediaResult, error) {
		return coreport.MediaResult{File: &coreport.UploadFileData{}, FileID: stringPointer("id"), AESKey: stringPointer("key")}, nil
	}}
	service := newCDNService(t, core, true)
	_, err := service.UploadFile(t.Context(), &cdntype.FileUploadMetadata{Size: 2}, strings.NewReader("short"))
	if status.Code(err) != codes.InvalidArgument {
		t.Fatalf("UploadFile(size mismatch) error = %v, want InvalidArgument", err)
	}
}

// TestUploadVideoSources 验证视频与独立封面来源顺序
func TestUploadVideoSources(t *testing.T) {
	core := &cdnCore{uploadVideo: func(_ context.Context, source coreport.VideoSource, purpose coreport.UploadPurpose) (coreport.MediaResult, error) {
		if purpose != coreport.UploadChat || source.Thumb == nil {
			t.Fatalf("VideoSource = %+v, purpose = %q", source, purpose)
		}
		video, err := io.ReadAll(source.Video.Reader)
		if err != nil || string(video) != "video" {
			t.Fatalf("video source = %q, error = %v", video, err)
		}
		thumb, err := io.ReadAll(source.Thumb.Reader)
		if err != nil || string(thumb) != "thumb" {
			t.Fatalf("thumbnail source = %q, error = %v", thumb, err)
		}
		return coreport.MediaResult{
			Video: &coreport.CDNVideoData{}, FileID: stringPointer("video-id"), AESKey: stringPointer("video-key"), Size: uint64Pointer(5),
			Thumb:    &coreport.MediaThumbnail{FileID: stringPointer("thumb-id"), AESKey: stringPointer("thumb-key")},
			Duration: floatPointer(3.5),
		}, nil
	}}
	service := newCDNService(t, core, true)
	result, err := service.UploadVideo(t.Context(), &cdntype.VideoUploadMetadata{Size: 5, ThumbnailSize: 5}, strings.NewReader("video"), strings.NewReader("thumb"))
	if err != nil {
		t.Fatalf("UploadVideo() error = %v", err)
	}
	if result.GetMedia().GetFileID() != "video-id" || result.GetThumb().GetFileID() != "thumb-id" || result.GetDuration() != 3.5 {
		t.Fatalf("UploadVideo() result = %+v", result)
	}
}

// TestDownloadStreamsAndCloses 验证流式下载与显式关闭
func TestDownloadStreamsAndCloses(t *testing.T) {
	core := &cdnCore{download: func(_ context.Context, params coreport.DownloadParams, target io.Writer) error {
		if params.Type != coreport.MediaVideoCover || params.FileID != "thumb" || params.AESKey != "key" || params.Size != 5 {
			t.Errorf("download params = %+v", params)
		}
		_, err := io.WriteString(target, "cover")
		return err
	}}
	service := newCDNService(t, core, true)
	reader, err := service.DownloadVideoCover(t.Context(), &cdntype.DownloadMetadata{
		Media: &messagetype.Media{FileID: "thumb", AesKey: "key", Size: 5},
	})
	if err != nil {
		t.Fatalf("DownloadVideoCover() error = %v", err)
	}
	contents, err := io.ReadAll(reader)
	if err != nil || string(contents) != "cover" {
		t.Fatalf("download = %q, error = %v", contents, err)
	}
	if err := reader.Close(); err != nil {
		t.Fatalf("Close() error = %v", err)
	}
}

// TestDownloadImageIgnoresReportedSize 验证图片下载不使用可能不准确的消息大小
func TestDownloadImageIgnoresReportedSize(t *testing.T) {
	core := &cdnCore{download: func(_ context.Context, params coreport.DownloadParams, target io.Writer) error {
		if params.Type != coreport.MediaImage || params.FileID != "image-id" || params.AESKey != "image-key" || params.Size != 0 {
			t.Errorf("download params = %+v", params)
		}
		_, err := io.WriteString(target, "image")
		return err
	}}
	service := newCDNService(t, core, true)
	reader, err := service.DownloadImage(t.Context(), &cdntype.DownloadMetadata{
		Media: &messagetype.Media{FileID: "image-id", AesKey: "image-key", Size: 120},
	})
	if err != nil {
		t.Fatalf("DownloadImage() error = %v", err)
	}
	contents, err := io.ReadAll(reader)
	if err != nil || string(contents) != "image" {
		t.Fatalf("download = %q, error = %v", contents, err)
	}
	if err := reader.Close(); err != nil {
		t.Fatalf("Close() error = %v", err)
	}
}

// TestDownloadFileRequiresKnownSize 验证非图片下载仍要求提供大小
func TestDownloadFileRequiresKnownSize(t *testing.T) {
	service := newCDNService(t, &cdnCore{}, true)
	_, err := service.DownloadFile(t.Context(), &cdntype.DownloadMetadata{
		Media: &messagetype.Media{FileID: "file-id", AesKey: "file-key"},
	})
	if status.Code(err) != codes.InvalidArgument {
		t.Fatalf("DownloadFile(size unknown) error = %v, want InvalidArgument", err)
	}
}

// TestDownloadReportsUpstreamError 验证读取错误会传给插件且日志不输出原始响应
func TestDownloadReportsUpstreamError(t *testing.T) {
	var logs bytes.Buffer
	core := &cdnCore{download: func(context.Context, coreport.DownloadParams, io.Writer) error {
		return &coreport.Error{Kind: coreport.ErrorBusiness, HTTPStatus: 200, Code: -21, Message: "不可公开的响应"}
	}}
	service := newCDNService(t, core, true)
	service.logger = slog.New(slog.NewTextHandler(&logs, nil))
	reader, err := service.DownloadImage(t.Context(), &cdntype.DownloadMetadata{
		Media: &messagetype.Media{FileID: "image-id", AesKey: "image-key"},
	})
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = reader.Close() }()
	if data, err := io.ReadAll(reader); len(data) != 0 || status.Code(err) != codes.Unknown {
		t.Fatalf("应通过读取器报告业务失败: bytes=%d err=%v", len(data), err)
	}
	output := logs.String()
	if !strings.Contains(output, "media_type=image kind=business http_status=200 core_code=-21") ||
		strings.Contains(output, "不可公开的响应") || strings.Contains(output, "image-key") {
		t.Fatal("下载失败日志缺少诊断字段或泄露了敏感值")
	}
}

// TestDownloadCloseUnblocksWriter 验证关闭读取器解除上游写阻塞
func TestDownloadCloseUnblocksWriter(t *testing.T) {
	finished := make(chan struct{})
	core := &cdnCore{download: func(ctx context.Context, _ coreport.DownloadParams, target io.Writer) error {
		defer close(finished)
		block := bytes.Repeat([]byte("x"), 32*1024)
		for {
			if _, err := target.Write(block); err != nil {
				return err
			}
			if err := ctx.Err(); err != nil {
				return err
			}
		}
	}}
	service := newCDNService(t, core, true)
	reader, err := service.DownloadFile(t.Context(), &cdntype.DownloadMetadata{Media: &messagetype.Media{FileID: "id", AesKey: "key", Size: 1}})
	if err != nil {
		t.Fatalf("DownloadFile() error = %v", err)
	}
	if err := reader.Close(); err != nil {
		t.Fatalf("Close() error = %v", err)
	}
	select {
	case <-finished:
	case <-time.After(time.Second):
		t.Fatal("DownloadTo remained blocked after reader Close")
	}
}

// TestUploadPreservesReaderErrors 验证来源读取失败不返回成功
func TestUploadPreservesReaderErrors(t *testing.T) {
	want := errors.New("source failed")
	core := &cdnCore{uploadFile: func(_ context.Context, source coreport.UploadSource) (coreport.MediaResult, error) {
		_, err := io.Copy(io.Discard, source.Reader)
		if err != nil {
			return coreport.MediaResult{}, err
		}
		return coreport.MediaResult{}, nil
	}}
	service := newCDNService(t, core, true)
	_, err := service.UploadFile(t.Context(), &cdntype.FileUploadMetadata{Size: 1}, errorReader{err: want})
	if status.Code(err) != codes.Internal {
		t.Fatalf("UploadFile(reader error) = %v, want Internal", err)
	}
}

// errorReader 返回指定的来源读取错误
type errorReader struct {
	err error // 来源读取错误
}

// Read 返回测试注入的来源读取错误
func (reader errorReader) Read([]byte) (int, error) { return 0, reader.err }

// cdnState 提供测试就绪状态
type cdnState bool

// Account 返回测试账号资料
func (cdnState) Account() (*contacttype.Contact, error) { return nil, nil }

// Ready 返回测试指定的就绪状态
func (state cdnState) Ready() bool { return bool(state) }

// cdnCore 提供人工媒体响应
type cdnCore struct {
	coreport.CDN // 未在本用例调用的 Core 能力
	// 文件上传回调
	uploadFile func(context.Context, coreport.UploadSource) (coreport.MediaResult, error)
	// 图片上传回调
	uploadImage func(context.Context, coreport.UploadSource, coreport.UploadPurpose) (coreport.MediaResult, error)
	// 视频上传回调
	uploadVideo func(context.Context, coreport.VideoSource, coreport.UploadPurpose) (coreport.MediaResult, error)
	download    func(context.Context, coreport.DownloadParams, io.Writer) error // 下载回调
}

// UploadFile 执行测试文件上传回调
func (core *cdnCore) UploadFile(ctx context.Context, source coreport.UploadSource) (coreport.MediaResult, error) {
	return core.uploadFile(ctx, source)
}

// UploadImage 执行测试图片上传回调
func (core *cdnCore) UploadImage(ctx context.Context, source coreport.UploadSource, purpose coreport.UploadPurpose) (coreport.MediaResult, error) {
	return core.uploadImage(ctx, source, purpose)
}

// UploadVideo 执行测试视频上传回调
func (core *cdnCore) UploadVideo(ctx context.Context, source coreport.VideoSource, purpose coreport.UploadPurpose) (coreport.MediaResult, error) {
	return core.uploadVideo(ctx, source, purpose)
}

// UploadMomentsImage 返回测试朋友圈图片上传结果
func (core *cdnCore) UploadMomentsImage(context.Context, coreport.UploadSource) (coreport.MediaResult, error) {
	return coreport.MediaResult{}, nil
}

// UploadMomentsVideo 返回测试朋友圈视频上传结果
func (core *cdnCore) UploadMomentsVideo(context.Context, coreport.VideoSource) (coreport.MediaResult, error) {
	return coreport.MediaResult{}, nil
}

// DownloadTo 执行测试下载回调
func (core *cdnCore) DownloadTo(ctx context.Context, params coreport.DownloadParams, target io.Writer) error {
	return core.download(ctx, params, target)
}

// newCDNService 创建带人工依赖的 CDN 测试服务
func newCDNService(t *testing.T, core *cdnCore, ready bool) *Service {
	t.Helper()
	service, err := New(Dependencies{
		Core: core, State: cdnState(ready), Logger: slog.New(slog.NewTextHandler(io.Discard, nil)),
	})
	if err != nil {
		t.Fatal(err)
	}
	return service
}

// stringPointer 创建字符串指针
func stringPointer(value string) *string { return &value }

// uint64Pointer 创建无符号长整型指针
func uint64Pointer(value uint64) *uint64 { return &value }

// boolPointer 创建布尔值指针
func boolPointer(value bool) *bool { return &value }

// floatPointer 创建浮点数指针
func floatPointer(value float64) *float64 { return &value }

var _ host.State = cdnState(false)
