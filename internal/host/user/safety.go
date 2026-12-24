package user

import (
	"context"

	"github.com/golemwx/frame/internal/host"
	"github.com/golemwx/frame/internal/util"
	usertype "github.com/golemwx/sdk/types/user"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

// GetSafetyInfo 查询安全设备与验证方式并转换结果
func (service *Service) GetSafetyInfo(ctx context.Context) (*usertype.SafetyInfoResult, error) {
	if err := service.ready(ctx); err != nil {
		return nil, err
	}

	result, err := service.core.GetSafetyInfo(ctx)
	if err != nil {
		return nil, host.StatusError(err)
	}
	if err := checkBase(result.BaseResponse); err != nil {
		return nil, err
	}
	if result.Info == nil {
		return nil, status.Error(codes.Internal, "Core 当前账号安全信息响应缺少安全资料")
	}

	info := result.Info
	converted := &usertype.SafetyInfo{
		HasVoice:    util.DerefOr(info.HasVoice, false),
		SwitchVoice: util.DerefOr(info.SwitchVoice, false),
		HasFace:     util.DerefOr(info.HasFace, false),
		SwitchFace:  util.DerefOr(info.SwitchFace, false),
		HasPassword: util.DerefOr(info.HasPassword, false),
	}
	if info.DeviceList != nil {
		converted.Devices = make([]*usertype.SafetyDevice, len(info.DeviceList))
		for index, item := range info.DeviceList {
			if item == nil {
				return nil, status.Error(codes.Internal, "Core 当前账号安全设备列表包含空项")
			}
			converted.Devices[index] = &usertype.SafetyDevice{
				UUID:       util.DerefOr(item.UUID, ""),
				DeviceName: util.DerefOr(item.DeviceName, ""),
				DeviceType: util.DerefOr(item.DeviceType, ""),
				LastTime:   util.DerefOr(item.LastTime, uint64(0)),
			}
		}
	}
	return &usertype.SafetyInfoResult{Info: converted}, nil
}

// DelSafeDevice 删除指定安全设备并保留剩余设备数
func (service *Service) DelSafeDevice(ctx context.Context, uuid string) (*usertype.DeleteSafeDeviceResult, error) {
	if err := service.ready(ctx); err != nil {
		return nil, err
	}

	result, err := service.core.DelSafeDevice(ctx, uuid)
	if err != nil {
		return nil, host.StatusError(err)
	}
	if err := checkBase(result.BaseResponse); err != nil {
		return nil, err
	}
	if result.RestCount == nil {
		return nil, status.Error(codes.Internal, "Core 当前账号删除安全设备结果缺少剩余数量")
	}
	return &usertype.DeleteSafeDeviceResult{RestCount: *result.RestCount}, nil
}
