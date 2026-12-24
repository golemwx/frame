package user

import (
	"bytes"
	"context"

	"github.com/golemwx/frame/internal/coreport"
	"github.com/golemwx/frame/internal/host"
	"github.com/golemwx/frame/internal/util"
	usertype "github.com/golemwx/sdk/types/user"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

// UploadAvatar 将头像字节作为借用流交给 Core 并转换上传结果
func (service *Service) UploadAvatar(ctx context.Context, image []byte) (*usertype.UploadAvatarResult, error) {
	if err := service.ready(ctx); err != nil {
		return nil, err
	}

	result, err := service.core.UploadAvatar(ctx, coreport.UploadSource{
		Reader: bytes.NewReader(image),
		Size:   int64(len(image)),
	})
	if err != nil {
		return nil, host.StatusError(err)
	}
	if err := checkBase(result.BaseResponse); err != nil {
		return nil, err
	}
	if result.Size == nil || result.Offset == nil {
		return nil, status.Error(codes.Internal, "Core 当前账号头像上传结果不完整")
	}
	return &usertype.UploadAvatarResult{
		Size:           *result.Size,
		Offset:         *result.Offset,
		FinalMD5:       util.DerefOr(result.FinalMD5, ""),
		BigAvatarURL:   util.DerefOr(result.BigAvatarURL, ""),
		SmallAvatarURL: util.DerefOr(result.SmallAvatarURL, ""),
	}, nil
}
