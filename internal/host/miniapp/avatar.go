package miniapp

import (
	"bytes"
	"context"

	"github.com/golemwx/frame/internal/coreport"
	"github.com/golemwx/frame/internal/host"
	"github.com/golemwx/frame/internal/util"
	miniapptype "github.com/golemwx/sdk/types/miniapp"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

// GetRandomAvatar 获取随机头像建议
func (service *Service) GetRandomAvatar(ctx context.Context, appID string) (*miniapptype.RandomAvatar, error) {
	if err := service.ready(ctx); err != nil {
		return nil, err
	}
	if err := requireText(appID, "小程序标识"); err != nil {
		return nil, err
	}

	result, err := service.core.GetRandomAvatar(ctx, appID)
	if err != nil {
		return nil, host.StatusError(err)
	}
	if err := checkBase(result.BaseResponse); err != nil {
		return nil, err
	}
	return &miniapptype.RandomAvatar{
		Nickname:  util.DerefOr(result.Nickname, ""),
		AvatarURL: util.DerefOr(result.AvatarURL, ""),
		FileKey:   util.DerefOr(result.FileKey, ""),
	}, nil
}

// AddAvatar 添加小程序头像
func (service *Service) AddAvatar(ctx context.Context, appID, nickname, fileKey string) error {
	if err := service.ready(ctx); err != nil {
		return err
	}
	if err := requireText(appID, "小程序标识"); err != nil {
		return err
	}
	if err := requireText(nickname, "昵称"); err != nil {
		return err
	}
	if err := requireText(fileKey, "头像文件标识"); err != nil {
		return err
	}

	if err := service.core.AddAvatar(ctx, appID, nickname, fileKey); err != nil {
		return host.StatusError(err)
	}
	return nil
}

// UploadAvatarImg 上传小程序头像图片
func (service *Service) UploadAvatarImg(ctx context.Context, appID string, image []byte) (*miniapptype.AvatarImageResult, error) {
	if err := service.ready(ctx); err != nil {
		return nil, err
	}
	if err := requireText(appID, "小程序标识"); err != nil {
		return nil, err
	}
	if len(image) == 0 {
		return nil, status.Error(codes.InvalidArgument, "头像图片不能为空")
	}

	result, err := service.core.UploadAvatarImg(ctx, appID, coreport.UploadSource{
		Reader: bytes.NewReader(image),
		Name:   "avatar",
		Size:   int64(len(image)),
	})
	if err != nil {
		return nil, host.StatusError(err)
	}
	if err := checkBase(result.BaseResponse); err != nil {
		return nil, err
	}
	return &miniapptype.AvatarImageResult{
		FileKey: util.DerefOr(result.FileKey, ""),
		CDNURL:  util.DerefOr(result.CDNURL, ""),
	}, nil
}
