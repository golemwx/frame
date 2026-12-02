package cdn

import (
	"context"
	"fmt"
	"io"
	"strings"
	"testing"

	"github.com/golemwx/frame/internal/coreport"
	cdntype "github.com/golemwx/sdk/types/cdn"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

// TestUploadMapsWrappedSizeMismatch 验证适配器消费来源时的包装长度错误仍归为参数错误
func TestUploadMapsWrappedSizeMismatch(t *testing.T) {
	core := &cdnCore{uploadFile: func(_ context.Context, source coreport.UploadSource) (coreport.MediaResult, error) {
		_, err := io.Copy(io.Discard, source.Reader)
		if err != nil {
			return coreport.MediaResult{}, fmt.Errorf("上传读取失败: %w", err)
		}
		return coreport.MediaResult{}, nil
	}}
	service := newCDNService(t, core, true)
	_, err := service.UploadFile(t.Context(), &cdntype.FileUploadMetadata{Size: 2}, strings.NewReader("data"))
	if status.Code(err) != codes.InvalidArgument {
		t.Fatalf("UploadFile() error = %v, want InvalidArgument", err)
	}
}

// TestUploadRejectsMissingResultSize 验证 Core 未返回媒体大小时不伪造成功结果
func TestUploadRejectsMissingResultSize(t *testing.T) {
	core := &cdnCore{uploadFile: func(_ context.Context, source coreport.UploadSource) (coreport.MediaResult, error) {
		if _, err := io.Copy(io.Discard, source.Reader); err != nil {
			return coreport.MediaResult{}, err
		}
		return coreport.MediaResult{
			File: &coreport.UploadFileData{}, FileID: stringPointer("file-id"), AESKey: stringPointer("aes-key"),
		}, nil
	}}
	service := newCDNService(t, core, true)
	_, err := service.UploadFile(t.Context(), &cdntype.FileUploadMetadata{Size: 4}, strings.NewReader("data"))
	if status.Code(err) != codes.Internal {
		t.Fatalf("UploadFile() error = %v, want Internal", err)
	}
}
