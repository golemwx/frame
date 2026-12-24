package user

import (
	"context"

	"github.com/golemwx/frame/internal/coreport"
	"github.com/golemwx/frame/internal/host"
	"github.com/golemwx/frame/internal/util"
	usertype "github.com/golemwx/sdk/types/user"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

// GetProfile 查询并转换当前账号资料
func (service *Service) GetProfile(ctx context.Context) (*usertype.ProfileResult, error) {
	if err := service.ready(ctx); err != nil {
		return nil, err
	}

	result, err := service.core.GetProfile(ctx)
	if err != nil {
		return nil, host.StatusError(err)
	}
	if err := checkBase(result.BaseResponse); err != nil {
		return nil, err
	}
	if result.UserInfo == nil {
		return nil, status.Error(codes.Internal, "Core 当前账号资料缺少用户信息")
	}

	info := result.UserInfo
	profile := &usertype.Profile{
		Username:   stringValue(info.UserName),
		Nickname:   stringValue(info.NickName),
		Alias:      util.DerefOr(info.Alias, ""),
		Email:      stringValue(info.Email),
		Mobile:     stringValue(info.Mobile),
		Gender:     util.DerefOr(info.Gender, int32(0)),
		Country:    util.DerefOr(info.Country, ""),
		Province:   util.DerefOr(info.Province, ""),
		City:       util.DerefOr(info.City, ""),
		Signature:  util.DerefOr(info.Signature, ""),
		AvatarData: cloneBytes(info.AvatarBuffer),
	}
	if ext := result.UserInfoExt; ext != nil {
		profile.BigAvatarURL = util.DerefOr(ext.BigAvatarURL, "")
		profile.SmallAvatarURL = util.DerefOr(ext.SmallAvatarURL, "")
	}
	return &usertype.ProfileResult{Profile: profile}, nil
}

// UpdateProfile 将可选修改字段交给 Core 并转换操作结果
func (service *Service) UpdateProfile(ctx context.Context, params *usertype.UpdateProfileParams) (*usertype.OperateResult, error) {
	if err := service.ready(ctx); err != nil {
		return nil, err
	}
	if params == nil {
		return nil, status.Error(codes.InvalidArgument, "当前账号资料修改参数不能为空")
	}

	result, err := service.core.UpdateProfile(ctx, coreport.UserUpdateProfileParam{
		Nickname:  clonePointer(params.Nickname),
		Gender:    clonePointer(params.Gender),
		Country:   clonePointer(params.Country),
		Province:  clonePointer(params.Province),
		City:      clonePointer(params.City),
		Signature: clonePointer(params.Signature),
	})
	if err != nil {
		return nil, host.StatusError(err)
	}
	return convertOperateResult(result)
}
