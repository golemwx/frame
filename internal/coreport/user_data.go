package coreport

// UserOperateResult 当前账号资料或隐私修改的操作日志响应
type UserOperateResult struct {
	Code   *int32          `json:"code"`   // 返回码
	Result *OperateDetails `json:"result"` // 逐项操作结果
}

// UserGetQRCodeResult 个人二维码原始响应
type UserGetQRCodeResult struct {
	BaseResponse        *BaseResponseData `json:"base_response"`         // 基础响应
	QRCodeBuffer        *BufferData       `json:"qrcode_buffer"`         // 二维码 Buffer
	Style               *uint32           `json:"style"`                 // 服务端样式版本号
	FooterWording       *string           `json:"footer_wording"`        // 底部文字
	RevokeQRCodeID      *string           `json:"revoke_qrcode_id"`      // 撤销二维码的标识
	RevokeQRCodeWording *string           `json:"revoke_qrcode_wording"` // 撤销后的提示文字
}

// UserGetProfileResult 获取用户资料响应
type UserGetProfileResult struct {
	BaseResponse *BaseResponseData `json:"base_response"` // 基础响应
	UserInfo     *UserRecord       `json:"user_info"`     // 用户信息
	UserInfoExt  *UserExtendRecord `json:"user_info_ext"` // 用户信息扩展
}

// UserUploadAvatarResult 上传高清头像响应
type UserUploadAvatarResult struct {
	BaseResponse   *BaseResponseData `json:"base_response"`    // 基础响应
	Size           *uint32           `json:"size"`             // 总长度
	Offset         *uint32           `json:"offset"`           // 起始位置
	FinalMD5       *string           `json:"final_md5"`        // 最终图片MD5
	BigAvatarURL   *string           `json:"big_avatar_url"`   // 大头像URL
	SmallAvatarURL *string           `json:"small_avatar_url"` // 小头像URL
}

// UserGeneralSetResult 通用设置响应
type UserGeneralSetResult struct {
	BaseResponse *BaseResponseData `json:"base_response"` // 基础响应
}

// UserGetSafetyInfoResult 获取安全设备列表响应
type UserGetSafetyInfoResult struct {
	BaseResponse *BaseResponseData `json:"base_response"` // 基础响应
	Info         *UserSafetyInfo   `json:"info"`          // 安全信息
}

// UserSafetyInfo 安全信息
type UserSafetyInfo struct {
	DeviceList  []*UserSafetyDevice `json:"device_list"`  // 设备列表
	HasVoice    *bool               `json:"has_voice"`    // 是否有语音
	SwitchVoice *bool               `json:"switch_voice"` // 语音开关
	HasFace     *bool               `json:"has_face"`     // 是否有人脸
	SwitchFace  *bool               `json:"switch_face"`  // 人脸开关
	HasPassword *bool               `json:"has_password"` // 是否有微信密码
}

// UserSafetyDevice 安全设备
type UserSafetyDevice struct {
	UUID       *string `json:"uuid"`        // 设备UUID
	DeviceName *string `json:"device_name"` // 设备名称
	DeviceType *string `json:"device_type"` // 设备类型
	LastTime   *uint64 `json:"last_time"`   // 最后登录时间
}

// UserDeleteSafeDeviceResult 删除安全设备响应
type UserDeleteSafeDeviceResult struct {
	BaseResponse *BaseResponseData `json:"base_response"` // 基础响应
	RestCount    *uint64           `json:"rest_count"`    // 剩余安全设备数
}

// UserUploadDeviceStepResult 上报设备步数响应
type UserUploadDeviceStepResult struct {
	BaseResponse *BaseResponseData    `json:"base_response"` // 基础响应
	DeviceInfo   *UserSportDeviceInfo `json:"device_info"`   // 设备信息
}

// UserSportDeviceInfo 运动设备信息
type UserSportDeviceInfo struct {
	BundleID      *string `json:"bundle_id"`       // Bundle ID
	AppName       *string `json:"app_name"`        // 应用名称
	StepCount     *uint32 `json:"step_count"`      // 步数
	IsAppleWatch  *bool   `json:"is_apple_watch"`  // 是否为 Apple Watch
	IsWhiteList   *bool   `json:"is_white_list"`   // 是否白名单
	IsLocalIphone *bool   `json:"is_local_iphone"` // 是否本地 iPhone
}
