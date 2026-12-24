package user

import (
	"context"

	"github.com/golemwx/frame/internal/host"
	"github.com/golemwx/frame/internal/util"
	usertype "github.com/golemwx/sdk/types/user"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

// GetQRCode 查询当前账号二维码并复制图片字节
func (service *Service) GetQRCode(ctx context.Context, style uint32) (*usertype.QRCodeResult, error) {
	if err := service.ready(ctx); err != nil {
		return nil, err
	}

	result, err := service.core.GetQRCode(ctx, style)
	if err != nil {
		return nil, host.StatusError(err)
	}
	if err := checkBase(result.BaseResponse); err != nil {
		return nil, err
	}
	if result.QRCodeBuffer == nil || len(result.QRCodeBuffer.Data) == 0 {
		return nil, status.Error(codes.Internal, "Core 当前账号二维码响应缺少图片数据")
	}
	return &usertype.QRCodeResult{
		Image:               cloneBytes(result.QRCodeBuffer.Data),
		Style:               util.DerefOr(result.Style, uint32(0)),
		FooterWording:       util.DerefOr(result.FooterWording, ""),
		RevokeQRCodeID:      util.DerefOr(result.RevokeQRCodeID, ""),
		RevokeQRCodeWording: util.DerefOr(result.RevokeQRCodeWording, ""),
	}, nil
}
