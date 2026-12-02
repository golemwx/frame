package official

import (
	context "context"
	errors "errors"
	service "github.com/golemwx/core/service/official"
	transport "github.com/golemwx/core/transport"
	coreport "github.com/golemwx/frame/internal/coreport"
)

// Adapter 接入 Core 的Official能力
type Adapter struct{}

// New 创建Official接入
func New() *Adapter { return &Adapter{} }

var _ coreport.Official = (*Adapter)(nil)

// Follow 调用 Core 对应操作，不重试写请求
func (adapter *Adapter) Follow(ctx context.Context, username string) (coreport.OfficialVerifyUserResult, error) {
	response, err := service.Follow(ctx, username)
	if err != nil {
		return *new(coreport.OfficialVerifyUserResult), callError("official.Follow", err)
	}
	if response == nil {
		return *new(coreport.OfficialVerifyUserResult), &coreport.Error{Operation: "official.Follow", Kind: coreport.ErrorMalformedResponse, Message: "Core 返回空响应"}
	}
	return *convertOfficialVerifyUserResult(response), nil
}

// Quit 调用 Core 对应操作，不重试写请求
func (adapter *Adapter) Quit(ctx context.Context, username string) (coreport.OfficialOperateResult, error) {
	response, err := service.Quit(ctx, username)
	if err != nil {
		return *new(coreport.OfficialOperateResult), callError("official.Quit", err)
	}
	if response == nil {
		return *new(coreport.OfficialOperateResult), &coreport.Error{Operation: "official.Quit", Kind: coreport.ErrorMalformedResponse, Message: "Core 返回空响应"}
	}
	return *convertOfficialOperateResult(response), nil
}

// MpGetA8Key 调用 Core 对应操作，不重试写请求
func (adapter *Adapter) MpGetA8Key(ctx context.Context, url string) (coreport.OfficialGetA8KeyResult, error) {
	response, err := service.MpGetA8Key(ctx, url)
	if err != nil {
		return *new(coreport.OfficialGetA8KeyResult), callError("official.MpGetA8Key", err)
	}
	if response == nil {
		return *new(coreport.OfficialGetA8KeyResult), &coreport.Error{Operation: "official.MpGetA8Key", Kind: coreport.ErrorMalformedResponse, Message: "Core 返回空响应"}
	}
	return *convertOfficialGetA8KeyResult(response), nil
}

// JSAPIPreVerify 调用 Core 对应操作，不重试写请求
func (adapter *Adapter) JSAPIPreVerify(ctx context.Context, params coreport.OfficialJSAPIPreVerifyParams) (coreport.OfficialJSAPIPreVerifyResult, error) {
	response, err := service.JSAPIPreVerify(ctx, *toCoreJSAPIPreVerifyParams(&params))
	if err != nil {
		return *new(coreport.OfficialJSAPIPreVerifyResult), callError("official.JSAPIPreVerify", err)
	}
	if response == nil {
		return *new(coreport.OfficialJSAPIPreVerifyResult), &coreport.Error{Operation: "official.JSAPIPreVerify", Kind: coreport.ErrorMalformedResponse, Message: "Core 返回空响应"}
	}
	return *convertOfficialJSAPIPreVerifyResult(response), nil
}

// OauthAuthorize 调用 Core 对应操作，不重试写请求
func (adapter *Adapter) OauthAuthorize(ctx context.Context, params coreport.OfficialOAuthParams) (coreport.OfficialOauthAuthorizeResult, error) {
	response, err := service.OauthAuthorize(ctx, *toCoreOAuthParams(&params))
	if err != nil {
		return *new(coreport.OfficialOauthAuthorizeResult), callError("official.OauthAuthorize", err)
	}
	if response == nil {
		return *new(coreport.OfficialOauthAuthorizeResult), &coreport.Error{Operation: "official.OauthAuthorize", Kind: coreport.ErrorMalformedResponse, Message: "Core 返回空响应"}
	}
	return *convertOfficialOauthAuthorizeResult(response), nil
}

// ReadArticle 调用 Core 对应操作，不重试写请求
func (adapter *Adapter) ReadArticle(ctx context.Context, url string) (coreport.OfficialArticleResult, error) {
	response, err := service.ReadArticle(ctx, url)
	if err != nil {
		return *new(coreport.OfficialArticleResult), callError("official.ReadArticle", err)
	}
	if response == nil {
		return *new(coreport.OfficialArticleResult), &coreport.Error{Operation: "official.ReadArticle", Kind: coreport.ErrorMalformedResponse, Message: "Core 返回空响应"}
	}
	return *convertOfficialArticleResult(response), nil
}

// LikeArticle 调用 Core 对应操作，不重试写请求
func (adapter *Adapter) LikeArticle(ctx context.Context, url string) (coreport.OfficialArticleResult, error) {
	response, err := service.LikeArticle(ctx, url)
	if err != nil {
		return *new(coreport.OfficialArticleResult), callError("official.LikeArticle", err)
	}
	if response == nil {
		return *new(coreport.OfficialArticleResult), &coreport.Error{Operation: "official.LikeArticle", Kind: coreport.ErrorMalformedResponse, Message: "Core 返回空响应"}
	}
	return *convertOfficialArticleResult(response), nil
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
