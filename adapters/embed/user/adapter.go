package user

import (
	context "context"
	errors "errors"
	"github.com/golemwx/core/infra/util"
	service "github.com/golemwx/core/service/user"
	transport "github.com/golemwx/core/transport"
	coreport "github.com/golemwx/frame/internal/coreport"
)

// Adapter 接入 Core 的User能力
type Adapter struct{}

// New 创建User接入
func New() *Adapter { return &Adapter{} }

var _ coreport.User = (*Adapter)(nil)

// GetProfile 调用 Core 对应操作，不重试写请求
func (adapter *Adapter) GetProfile(ctx context.Context) (coreport.UserGetProfileResult, error) {
	response, err := service.GetProfile(ctx)
	if err != nil {
		return *new(coreport.UserGetProfileResult), callError("user.GetProfile", err)
	}
	if response == nil {
		return *new(coreport.UserGetProfileResult), &coreport.Error{Operation: "user.GetProfile", Kind: coreport.ErrorMalformedResponse, Message: "Core 返回空响应"}
	}
	return *convertUserGetProfileResult(response), nil
}

// UpdateProfile 调用 Core 对应操作，不重试写请求
func (adapter *Adapter) UpdateProfile(ctx context.Context, params coreport.UserUpdateProfileParam) (coreport.UserOperateResult, error) {
	response, err := service.UpdateProfile(ctx, *toCoreUpdateProfileParam(&params))
	if err != nil {
		return *new(coreport.UserOperateResult), callError("user.UpdateProfile", err)
	}
	if response == nil {
		return *new(coreport.UserOperateResult), &coreport.Error{Operation: "user.UpdateProfile", Kind: coreport.ErrorMalformedResponse, Message: "Core 返回空响应"}
	}
	return *convertUserOperateResult(response), nil
}

// UploadAvatar 调用 Core 对应操作，不重试写请求
func (adapter *Adapter) UploadAvatar(ctx context.Context, source coreport.UploadSource) (coreport.UserUploadAvatarResult, error) {
	if err := ctx.Err(); err != nil {
		return *new(coreport.UserUploadAvatarResult), callError("user.UploadAvatar", err)
	}
	reader := source.Reader
	if reader == nil {
		if source.URL == "" {
			return *new(coreport.UserUploadAvatarResult), &coreport.Error{Operation: "user.UploadAvatar", Kind: coreport.ErrorInvalidArgument, Message: "头像来源不能为空"}
		}
		opened, openErr := util.GetFileReader(ctx, source.URL, nil)
		if openErr != nil {
			return *new(coreport.UserUploadAvatarResult), callError("user.UploadAvatar", openErr)
		}
		defer func() { _ = opened.Close() }()
		reader = opened
	}
	response, err := service.UploadAvatar(ctx, reader)
	if err != nil {
		return *new(coreport.UserUploadAvatarResult), callError("user.UploadAvatar", err)
	}
	if response == nil {
		return *new(coreport.UserUploadAvatarResult), &coreport.Error{Operation: "user.UploadAvatar", Kind: coreport.ErrorMalformedResponse, Message: "Core 返回空响应"}
	}
	return *convertUserUploadAvatarResult(response), nil
}

// GetQRCode 调用 Core 对应操作，不重试写请求
func (adapter *Adapter) GetQRCode(ctx context.Context, style uint32) (coreport.UserGetQRCodeResult, error) {
	response, err := service.GetQRCode(ctx, style)
	if err != nil {
		return *new(coreport.UserGetQRCodeResult), callError("user.GetQRCode", err)
	}
	if response == nil {
		return *new(coreport.UserGetQRCodeResult), &coreport.Error{Operation: "user.GetQRCode", Kind: coreport.ErrorMalformedResponse, Message: "Core 返回空响应"}
	}
	return *convertUserGetQRCodeResult(response), nil
}

// SetPrivacy 调用 Core 对应操作，不重试写请求
func (adapter *Adapter) SetPrivacy(ctx context.Context, function int32, value int32) (coreport.UserOperateResult, error) {
	response, err := service.SetPrivacy(ctx, function, value)
	if err != nil {
		return *new(coreport.UserOperateResult), callError("user.SetPrivacy", err)
	}
	if response == nil {
		return *new(coreport.UserOperateResult), &coreport.Error{Operation: "user.SetPrivacy", Kind: coreport.ErrorMalformedResponse, Message: "Core 返回空响应"}
	}
	return *convertUserOperateResult(response), nil
}

// SetAlias 调用 Core 对应操作，不重试写请求
func (adapter *Adapter) SetAlias(ctx context.Context, alias string) (coreport.UserGeneralSetResult, error) {
	response, err := service.SetAlias(ctx, alias)
	if err != nil {
		return *new(coreport.UserGeneralSetResult), callError("user.SetAlias", err)
	}
	if response == nil {
		return *new(coreport.UserGeneralSetResult), &coreport.Error{Operation: "user.SetAlias", Kind: coreport.ErrorMalformedResponse, Message: "Core 返回空响应"}
	}
	return *convertUserGeneralSetResult(response), nil
}

// GetSafetyInfo 调用 Core 对应操作，不重试写请求
func (adapter *Adapter) GetSafetyInfo(ctx context.Context) (coreport.UserGetSafetyInfoResult, error) {
	response, err := service.GetSafetyInfo(ctx)
	if err != nil {
		return *new(coreport.UserGetSafetyInfoResult), callError("user.GetSafetyInfo", err)
	}
	if response == nil {
		return *new(coreport.UserGetSafetyInfoResult), &coreport.Error{Operation: "user.GetSafetyInfo", Kind: coreport.ErrorMalformedResponse, Message: "Core 返回空响应"}
	}
	return *convertUserGetSafetyInfoResult(response), nil
}

// DelSafeDevice 调用 Core 对应操作，不重试写请求
func (adapter *Adapter) DelSafeDevice(ctx context.Context, uuid string) (coreport.UserDeleteSafeDeviceResult, error) {
	response, err := service.DelSafeDevice(ctx, uuid)
	if err != nil {
		return *new(coreport.UserDeleteSafeDeviceResult), callError("user.DelSafeDevice", err)
	}
	if response == nil {
		return *new(coreport.UserDeleteSafeDeviceResult), &coreport.Error{Operation: "user.DelSafeDevice", Kind: coreport.ErrorMalformedResponse, Message: "Core 返回空响应"}
	}
	return *convertUserDeleteSafeDeviceResult(response), nil
}

// ReportMotion 调用 Core 对应操作，不重试写请求
func (adapter *Adapter) ReportMotion(ctx context.Context, deviceID string, deviceType string, stepCount int64) (coreport.UserUploadDeviceStepResult, error) {
	response, err := service.ReportMotion(ctx, deviceID, deviceType, stepCount)
	if err != nil {
		return *new(coreport.UserUploadDeviceStepResult), callError("user.ReportMotion", err)
	}
	if response == nil {
		return *new(coreport.UserUploadDeviceStepResult), &coreport.Error{Operation: "user.ReportMotion", Kind: coreport.ErrorMalformedResponse, Message: "Core 返回空响应"}
	}
	return *convertUserUploadDeviceStepResult(response), nil
}

// callError 保留取消、期限及 Core 业务错误的原始原因
func callError(operation string, err error) error {
	if err == nil {
		return nil
	}
	if _, ok := errors.AsType[*coreport.Error](err); ok {
		return err
	}
	result := &coreport.Error{Operation: operation, Kind: coreport.ErrorTransport, Cause: err}
	switch {
	case errors.Is(err, context.Canceled):
		result.Kind = coreport.ErrorCanceled
	case errors.Is(err, context.DeadlineExceeded):
		result.Kind = coreport.ErrorDeadline
	default:
		if response, ok := errors.AsType[transport.ResponseError](err); ok {
			result.Kind = coreport.ErrorBusiness
			result.Code = int64(response.Code)
			result.Message = response.Message
		} else if response, ok := errors.AsType[*transport.ResponseError](err); ok && response != nil {
			result.Kind = coreport.ErrorBusiness
			result.Code = int64(response.Code)
			result.Message = response.Message
		}
	}
	return result
}
