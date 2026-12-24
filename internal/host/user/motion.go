package user

import (
	"context"

	"github.com/golemwx/frame/internal/coreport"
	"github.com/golemwx/frame/internal/host"
	"github.com/golemwx/frame/internal/util"
	usertype "github.com/golemwx/sdk/types/user"
)

// ReportMotion 上报设备步数并转换运动设备信息
func (service *Service) ReportMotion(ctx context.Context, deviceID, deviceType string, stepCount int64) (*usertype.MotionResult, error) {
	if err := service.ready(ctx); err != nil {
		return nil, err
	}

	result, err := service.core.ReportMotion(ctx, deviceID, deviceType, stepCount)
	if err != nil {
		return nil, host.StatusError(err)
	}
	if err := checkBase(result.BaseResponse); err != nil {
		return nil, err
	}
	return &usertype.MotionResult{DeviceInfo: convertSportDeviceInfo(result.DeviceInfo)}, nil
}

// convertSportDeviceInfo 转换可选运动设备信息并保留缺失
func convertSportDeviceInfo(source *coreport.UserSportDeviceInfo) *usertype.SportDeviceInfo {
	if source == nil {
		return nil
	}
	return &usertype.SportDeviceInfo{
		BundleID:      util.DerefOr(source.BundleID, ""),
		AppName:       util.DerefOr(source.AppName, ""),
		StepCount:     util.DerefOr(source.StepCount, uint32(0)),
		IsAppleWatch:  util.DerefOr(source.IsAppleWatch, false),
		IsWhiteList:   util.DerefOr(source.IsWhiteList, false),
		IsLocalIphone: util.DerefOr(source.IsLocalIphone, false),
	}
}
