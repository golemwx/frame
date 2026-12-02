package miniapp

import (
	context "context"
	json "encoding/json"
	errors "errors"
	service "github.com/golemwx/core/service/miniapp"
	transport "github.com/golemwx/core/transport"
	cdnadapter "github.com/golemwx/frame/adapters/embed/cdn"
	coreport "github.com/golemwx/frame/internal/coreport"
)

// Adapter 接入 Core 的Miniapp能力
type Adapter struct{}

// New 创建Miniapp接入
func New() *Adapter { return &Adapter{} }

var _ coreport.Miniapp = (*Adapter)(nil)

// JSLogin 调用 Core 对应操作，不重试写请求
func (adapter *Adapter) JSLogin(ctx context.Context, appID string) (coreport.MiniappJSLoginResult, error) {
	response, err := service.JSLogin(ctx, appID)
	if err != nil {
		return *new(coreport.MiniappJSLoginResult), callError("miniapp.JSLogin", err)
	}
	if response == nil {
		return *new(coreport.MiniappJSLoginResult), &coreport.Error{Operation: "miniapp.JSLogin", Kind: coreport.ErrorMalformedResponse, Message: "Core 返回空响应"}
	}
	return *convertMiniappJSLoginResult(response), nil
}

// QrcodeAuthLogin 调用 Core 对应操作，不重试写请求
func (adapter *Adapter) QrcodeAuthLogin(ctx context.Context, uuid string) (string, error) {
	response, err := service.QrcodeAuthLogin(ctx, uuid)
	if err != nil {
		return *new(string), callError("miniapp.QrcodeAuthLogin", err)
	}
	return response, nil
}

// GetRuntimeSession 调用 Core 对应操作，不重试写请求
func (adapter *Adapter) GetRuntimeSession(ctx context.Context, appID string) (coreport.MiniappGetRuntimeSessionResult, error) {
	response, err := service.GetRuntimeSession(ctx, appID)
	if err != nil {
		return *new(coreport.MiniappGetRuntimeSessionResult), callError("miniapp.GetRuntimeSession", err)
	}
	if response == nil {
		return *new(coreport.MiniappGetRuntimeSessionResult), &coreport.Error{Operation: "miniapp.GetRuntimeSession", Kind: coreport.ErrorMalformedResponse, Message: "Core 返回空响应"}
	}
	return *convertMiniappGetRuntimeSessionResult(response), nil
}

// GetSessionQRCode 调用 Core 对应操作，不重试写请求
func (adapter *Adapter) GetSessionQRCode(ctx context.Context, params coreport.MiniappSessionQRCodeParams) (string, error) {
	response, err := service.GetSessionQRCode(ctx, *toCoreSessionQRCodeParams(&params))
	if err != nil {
		return *new(string), callError("miniapp.GetSessionQRCode", err)
	}
	return response, nil
}

// OperateWxData 调用 Core 对应操作，不重试写请求
func (adapter *Adapter) OperateWxData(ctx context.Context, appID string, data json.RawMessage, operate int32) (coreport.MiniappJSOperateResult, error) {
	response, err := service.OperateWxData(ctx, appID, []byte(data), operate)
	if err != nil {
		return *new(coreport.MiniappJSOperateResult), callError("miniapp.OperateWxData", err)
	}
	if response == nil {
		return *new(coreport.MiniappJSOperateResult), &coreport.Error{Operation: "miniapp.OperateWxData", Kind: coreport.ErrorMalformedResponse, Message: "Core 返回空响应"}
	}
	return *convertMiniappJSOperateResult(response), nil
}

// CloudCallFunction 调用 Core 对应操作，不重试写请求
func (adapter *Adapter) CloudCallFunction(ctx context.Context, appID string, data json.RawMessage) (coreport.MiniappJSOperateResult, error) {
	response, err := service.CloudCallFunction(ctx, appID, []byte(data))
	if err != nil {
		return *new(coreport.MiniappJSOperateResult), callError("miniapp.CloudCallFunction", err)
	}
	if response == nil {
		return *new(coreport.MiniappJSOperateResult), &coreport.Error{Operation: "miniapp.CloudCallFunction", Kind: coreport.ErrorMalformedResponse, Message: "Core 返回空响应"}
	}
	return *convertMiniappJSOperateResult(response), nil
}

// SendVerifyCode 调用 Core 对应操作，不重试写请求
func (adapter *Adapter) SendVerifyCode(ctx context.Context, appID string, mobile string, operate int) (coreport.MiniappPostVerifyCodeResult, error) {
	response, err := service.SendVerifyCode(ctx, appID, mobile, operate)
	if err != nil {
		return *new(coreport.MiniappPostVerifyCodeResult), callError("miniapp.SendVerifyCode", err)
	}
	if response == nil {
		return *new(coreport.MiniappPostVerifyCodeResult), &coreport.Error{Operation: "miniapp.SendVerifyCode", Kind: coreport.ErrorMalformedResponse, Message: "Core 返回空响应"}
	}
	return *convertMiniappPostVerifyCodeResult(response), nil
}

// CheckVerifyCode 调用 Core 对应操作，不重试写请求
func (adapter *Adapter) CheckVerifyCode(ctx context.Context, appID string, mobile string, code string, operate int) (coreport.MiniappCheckVerifyCodeResult, error) {
	response, err := service.CheckVerifyCode(ctx, appID, mobile, code, operate)
	if err != nil {
		return *new(coreport.MiniappCheckVerifyCodeResult), callError("miniapp.CheckVerifyCode", err)
	}
	if response == nil {
		return *new(coreport.MiniappCheckVerifyCodeResult), &coreport.Error{Operation: "miniapp.CheckVerifyCode", Kind: coreport.ErrorMalformedResponse, Message: "Core 返回空响应"}
	}
	return *convertMiniappCheckVerifyCodeResult(response), nil
}

// GetAllMobile 调用 Core 对应操作，不重试写请求
func (adapter *Adapter) GetAllMobile(ctx context.Context, appID string) ([]coreport.MiniappPhoneItem, error) {
	response, err := service.GetAllMobile(ctx, appID)
	if err != nil {
		return *new([]coreport.MiniappPhoneItem), callError("miniapp.GetAllMobile", err)
	}
	return sliceListminiapp_PhoneItemToListMiniappPhoneItem(response), nil
}

// AddMobile 调用 Core 对应操作，不重试写请求
func (adapter *Adapter) AddMobile(ctx context.Context, appID string, mobile string, code string) (coreport.MiniappCheckVerifyCodeResult, error) {
	response, err := service.AddMobile(ctx, appID, mobile, code)
	if err != nil {
		return *new(coreport.MiniappCheckVerifyCodeResult), callError("miniapp.AddMobile", err)
	}
	if response == nil {
		return *new(coreport.MiniappCheckVerifyCodeResult), &coreport.Error{Operation: "miniapp.AddMobile", Kind: coreport.ErrorMalformedResponse, Message: "Core 返回空响应"}
	}
	return *convertMiniappCheckVerifyCodeResult(response), nil
}

// DelMobile 调用 Core 对应操作，不重试写请求
func (adapter *Adapter) DelMobile(ctx context.Context, appID string, mobile string) error {
	return callError("miniapp.DelMobile", service.DelMobile(ctx, appID, mobile))
}

// GetRandomAvatar 调用 Core 对应操作，不重试写请求
func (adapter *Adapter) GetRandomAvatar(ctx context.Context, appID string) (coreport.MiniappOAuthGetRandomAvatarResult, error) {
	response, err := service.GetRandomAvatar(ctx, appID)
	if err != nil {
		return *new(coreport.MiniappOAuthGetRandomAvatarResult), callError("miniapp.GetRandomAvatar", err)
	}
	if response == nil {
		return *new(coreport.MiniappOAuthGetRandomAvatarResult), &coreport.Error{Operation: "miniapp.GetRandomAvatar", Kind: coreport.ErrorMalformedResponse, Message: "Core 返回空响应"}
	}
	return *convertMiniappOAuthGetRandomAvatarResult(response), nil
}

// AddAvatar 调用 Core 对应操作，不重试写请求
func (adapter *Adapter) AddAvatar(ctx context.Context, appID string, nickname string, fileKey string) error {
	return callError("miniapp.AddAvatar", service.AddAvatar(ctx, appID, nickname, fileKey))
}

// UploadAvatarImg 上传文件到 CDN 后提交头像，URL 来源保留原有调用
func (adapter *Adapter) UploadAvatarImg(ctx context.Context, appID string, source coreport.UploadSource) (coreport.MiniappOAuthAddAvatarImageResult, error) {
	imageURL := source.URL
	if source.Reader != nil {
		media, err := cdnadapter.New().UploadMomentsImage(ctx, source)
		if err != nil {
			return *new(coreport.MiniappOAuthAddAvatarImageResult), callError("miniapp.UploadAvatarImg", err)
		}
		if media.URL == nil || *media.URL == "" {
			return *new(coreport.MiniappOAuthAddAvatarImageResult), &coreport.Error{Operation: "miniapp.UploadAvatarImg", Kind: coreport.ErrorMalformedResponse, Message: "CDN 未返回头像图片地址"}
		}
		imageURL = *media.URL
	}
	if imageURL == "" {
		return *new(coreport.MiniappOAuthAddAvatarImageResult), &coreport.Error{Operation: "miniapp.UploadAvatarImg", Kind: coreport.ErrorInvalidArgument, Message: "头像来源不能为空"}
	}
	response, err := service.UploadAvatarImg(ctx, appID, imageURL)
	if err != nil {
		return *new(coreport.MiniappOAuthAddAvatarImageResult), callError("miniapp.UploadAvatarImg", err)
	}
	if response == nil {
		return *new(coreport.MiniappOAuthAddAvatarImageResult), &coreport.Error{Operation: "miniapp.UploadAvatarImg", Kind: coreport.ErrorMalformedResponse, Message: "Core 返回空响应"}
	}
	return *convertMiniappOAuthAddAvatarImageResult(response), nil
}

// GetRecord 调用 Core 对应操作，不重试写请求
func (adapter *Adapter) GetRecord(ctx context.Context) (coreport.MiniappGetUsageRecordResult, error) {
	response, err := service.GetRecord(ctx)
	if err != nil {
		return *new(coreport.MiniappGetUsageRecordResult), callError("miniapp.GetRecord", err)
	}
	if response == nil {
		return *new(coreport.MiniappGetUsageRecordResult), &coreport.Error{Operation: "miniapp.GetRecord", Kind: coreport.ErrorMalformedResponse, Message: "Core 返回空响应"}
	}
	return *convertMiniappGetUsageRecordResult(response), nil
}

// AddRecord 调用 Core 对应操作，不重试写请求
func (adapter *Adapter) AddRecord(ctx context.Context, username string) error {
	return callError("miniapp.AddRecord", service.AddRecord(ctx, username))
}

// GetUserOpenID 调用 Core 对应操作，不重试写请求
func (adapter *Adapter) GetUserOpenID(ctx context.Context, appID string, username string) (coreport.MiniappBizJSAPIGetUserOpenIDResult, error) {
	response, err := service.GetUserOpenID(ctx, appID, username)
	if err != nil {
		return *new(coreport.MiniappBizJSAPIGetUserOpenIDResult), callError("miniapp.GetUserOpenID", err)
	}
	if response == nil {
		return *new(coreport.MiniappBizJSAPIGetUserOpenIDResult), &coreport.Error{Operation: "miniapp.GetUserOpenID", Kind: coreport.ErrorMalformedResponse, Message: "Core 返回空响应"}
	}
	return *convertMiniappBizJSAPIGetUserOpenIDResult(response), nil
}

// OauthSdkApp 调用 Core 对应操作，不重试写请求
func (adapter *Adapter) OauthSdkApp(ctx context.Context, params coreport.MiniappOauthSdkAppParams) (coreport.MiniappSDKOAuthAuthorizeConfirmResult, error) {
	response, err := service.OauthSdkApp(ctx, *toCoreOauthSdkAppParams(&params))
	if err != nil {
		return *new(coreport.MiniappSDKOAuthAuthorizeConfirmResult), callError("miniapp.OauthSdkApp", err)
	}
	if response == nil {
		return *new(coreport.MiniappSDKOAuthAuthorizeConfirmResult), &coreport.Error{Operation: "miniapp.OauthSdkApp", Kind: coreport.ErrorMalformedResponse, Message: "Core 返回空响应"}
	}
	return *convertMiniappSDKOAuthAuthorizeConfirmResult(response), nil
}

// ThirdAppGrant 调用 Core 对应操作，不重试写请求
func (adapter *Adapter) ThirdAppGrant(ctx context.Context, params coreport.MiniappThirdAppGrantParams) (string, error) {
	response, err := service.ThirdAppGrant(ctx, *toCoreThirdAppGrantParams(&params))
	if err != nil {
		return *new(string), callError("miniapp.ThirdAppGrant", err)
	}
	return response, nil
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
