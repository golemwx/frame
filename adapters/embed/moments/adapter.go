package moments

import (
	context "context"
	errors "errors"
	service "github.com/golemwx/core/service/moments"
	transport "github.com/golemwx/core/transport"
	coreport "github.com/golemwx/frame/internal/coreport"
)

// Adapter 接入 Core 的Moments能力
type Adapter struct{}

// New 创建Moments接入
func New() *Adapter { return &Adapter{} }

var _ coreport.Moments = (*Adapter)(nil)

// Timeline 调用 Core 对应操作，不重试写请求
func (adapter *Adapter) Timeline(ctx context.Context, params coreport.MomentsTimelineParams) (coreport.MomentsTimelineResult, error) {
	response, err := service.Timeline(ctx, *toCoreTimelineParams(&params))
	if err != nil {
		return *new(coreport.MomentsTimelineResult), callError("moments.Timeline", err)
	}
	if response == nil {
		return *new(coreport.MomentsTimelineResult), &coreport.Error{Operation: "moments.Timeline", Kind: coreport.ErrorMalformedResponse, Message: "Core 返回空响应"}
	}
	return *convertMomentsTimelineResult(response), nil
}

// UserPage 调用 Core 对应操作，不重试写请求
func (adapter *Adapter) UserPage(ctx context.Context, params coreport.MomentsUserPageParams) (coreport.MomentsUserPageResult, error) {
	response, err := service.UserPage(ctx, *toCoreUserPageParams(&params))
	if err != nil {
		return *new(coreport.MomentsUserPageResult), callError("moments.UserPage", err)
	}
	if response == nil {
		return *new(coreport.MomentsUserPageResult), &coreport.Error{Operation: "moments.UserPage", Kind: coreport.ErrorMalformedResponse, Message: "Core 返回空响应"}
	}
	return *convertMomentsUserPageResult(response), nil
}

// Detail 调用 Core 对应操作，不重试写请求
func (adapter *Adapter) Detail(ctx context.Context, id uint64) (coreport.MomentsDetailResult, error) {
	response, err := service.Detail(ctx, id)
	if err != nil {
		return *new(coreport.MomentsDetailResult), callError("moments.Detail", err)
	}
	if response == nil {
		return *new(coreport.MomentsDetailResult), &coreport.Error{Operation: "moments.Detail", Kind: coreport.ErrorMalformedResponse, Message: "Core 返回空响应"}
	}
	return *convertMomentsDetailResult(response), nil
}

// Post 调用 Core 对应操作，不重试写请求
func (adapter *Adapter) Post(ctx context.Context, params coreport.MomentsPostParams) (coreport.MomentsPostResult, error) {
	response, err := service.Post(ctx, *toCorePostParams(&params))
	if err != nil {
		return *new(coreport.MomentsPostResult), callError("moments.Post", err)
	}
	if response == nil {
		return *new(coreport.MomentsPostResult), &coreport.Error{Operation: "moments.Post", Kind: coreport.ErrorMalformedResponse, Message: "Core 返回空响应"}
	}
	return *convertMomentsPostResult(response), nil
}

// Comment 调用 Core 对应操作，不重试写请求
func (adapter *Adapter) Comment(ctx context.Context, params coreport.MomentsCommentParams) (coreport.MomentsCommentResult, error) {
	response, err := service.Comment(ctx, *toCoreCommentParams(&params))
	if err != nil {
		return *new(coreport.MomentsCommentResult), callError("moments.Comment", err)
	}
	if response == nil {
		return *new(coreport.MomentsCommentResult), &coreport.Error{Operation: "moments.Comment", Kind: coreport.ErrorMalformedResponse, Message: "Core 返回空响应"}
	}
	return *convertMomentsCommentResult(response), nil
}

// Operate 调用 Core 对应操作，不重试写请求
func (adapter *Adapter) Operate(ctx context.Context, operations []coreport.MomentsOperation) (coreport.MomentsOperateResult, error) {
	response, err := service.Operate(ctx, sliceListMomentsOperationToListmoments_Operation(operations))
	if err != nil {
		return *new(coreport.MomentsOperateResult), callError("moments.Operate", err)
	}
	if response == nil {
		return *new(coreport.MomentsOperateResult), &coreport.Error{Operation: "moments.Operate", Kind: coreport.ErrorMalformedResponse, Message: "Core 返回空响应"}
	}
	return *convertMomentsOperateResult(response), nil
}

// Sync 调用 Core 对应操作，不重试写请求
func (adapter *Adapter) Sync(ctx context.Context, key []byte) (coreport.MomentsSyncResult, error) {
	response, err := service.Sync(ctx, key)
	if err != nil {
		return *new(coreport.MomentsSyncResult), callError("moments.Sync", err)
	}
	if response == nil {
		return *new(coreport.MomentsSyncResult), &coreport.Error{Operation: "moments.Sync", Kind: coreport.ErrorMalformedResponse, Message: "Core 返回空响应"}
	}
	return *convertMomentsSyncResult(response), nil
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
