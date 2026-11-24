package coreport

import (
	"context"
)

// UserUpdateProfileParam 保存用户资料更新请求
type UserUpdateProfileParam struct {
	Nickname  *string // 可选昵称
	Gender    *int32  // 可选 Core 性别值
	Country   *string // 可选国家或地区
	Province  *string // 可选省份
	City      *string // 可选城市
	Signature *string // 可选个性签名
}

// User 提供当前账号资料、安全和隐私操作
type User interface {
	// GetProfile 查询当前账号资料
	GetProfile(ctx context.Context) (UserGetProfileResult, error)

	// UpdateProfile 更新当前账号资料
	UpdateProfile(ctx context.Context, params UserUpdateProfileParam) (UserOperateResult, error)

	// UploadAvatar 上传当前账号头像
	UploadAvatar(ctx context.Context, source UploadSource) (UserUploadAvatarResult, error)

	// GetQRCode 获取当前账号二维码
	GetQRCode(ctx context.Context, style uint32) (UserGetQRCodeResult, error)

	// SetPrivacy 设置当前账号隐私项
	SetPrivacy(ctx context.Context, function, value int32) (UserOperateResult, error)

	// SetAlias 设置当前账号微信号
	SetAlias(ctx context.Context, alias string) (UserGeneralSetResult, error)

	// GetSafetyInfo 查询安全设备信息
	GetSafetyInfo(ctx context.Context) (UserGetSafetyInfoResult, error)

	// DelSafeDevice 删除安全设备
	DelSafeDevice(ctx context.Context, uuid string) (UserDeleteSafeDeviceResult, error)

	// ReportMotion 上报运动步数
	ReportMotion(ctx context.Context, deviceID, deviceType string, stepCount int64) (UserUploadDeviceStepResult, error)
}
