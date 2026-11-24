package payment

import (
	context "context"
	errors "errors"
	service "github.com/golemwx/core/service/payment"
	transport "github.com/golemwx/core/transport"
	coreport "github.com/golemwx/frame/internal/coreport"
)

// Adapter 接入 Core 的Payment能力
type Adapter struct{}

// New 创建Payment接入
func New() *Adapter { return &Adapter{} }

var _ coreport.Payment = (*Adapter)(nil)

// GetBankCardList 调用 Core 对应操作，不重试写请求
func (adapter *Adapter) GetBankCardList(ctx context.Context) (coreport.PaymentTenPayResult, error) {
	response, err := service.GetBankCardList(ctx)
	if err != nil {
		return *new(coreport.PaymentTenPayResult), callError("payment.GetBankCardList", err)
	}
	if response == nil {
		return *new(coreport.PaymentTenPayResult), &coreport.Error{Operation: "payment.GetBankCardList", Kind: coreport.ErrorMalformedResponse, Message: "Core 返回空响应"}
	}
	return *convertPaymentTenPayResult(response), nil
}

// GeneratePayQCode 调用 Core 对应操作，不重试写请求
func (adapter *Adapter) GeneratePayQCode(ctx context.Context) (coreport.PaymentF2FQRCodeResult, error) {
	response, err := service.GeneratePayQCode(ctx)
	if err != nil {
		return *new(coreport.PaymentF2FQRCodeResult), callError("payment.GeneratePayQCode", err)
	}
	if response == nil {
		return *new(coreport.PaymentF2FQRCodeResult), &coreport.Error{Operation: "payment.GeneratePayQCode", Kind: coreport.ErrorMalformedResponse, Message: "Core 返回空响应"}
	}
	return *convertPaymentF2FQRCodeResult(response), nil
}

// CollectMoney 调用 Core 对应操作，不重试写请求
func (adapter *Adapter) CollectMoney(ctx context.Context, params coreport.PaymentCollectMoneyParams) (coreport.PaymentTenPayResult, error) {
	response, err := service.CollectMoney(ctx, *toCoreCollectMoneyParams(&params))
	if err != nil {
		return *new(coreport.PaymentTenPayResult), callError("payment.CollectMoney", err)
	}
	if response == nil {
		return *new(coreport.PaymentTenPayResult), &coreport.Error{Operation: "payment.CollectMoney", Kind: coreport.ErrorMalformedResponse, Message: "Core 返回空响应"}
	}
	return *convertPaymentTenPayResult(response), nil
}

// QueryHongBaoDetail 调用 Core 对应操作，不重试写请求
func (adapter *Adapter) QueryHongBaoDetail(ctx context.Context, params coreport.PaymentQueryHongBaoDetailParams) (coreport.PaymentHongBaoResult, error) {
	response, err := service.QueryHongBaoDetail(ctx, *toCoreQueryHongBaoDetailParams(&params))
	if err != nil {
		return *new(coreport.PaymentHongBaoResult), callError("payment.QueryHongBaoDetail", err)
	}
	if response == nil {
		return *new(coreport.PaymentHongBaoResult), &coreport.Error{Operation: "payment.QueryHongBaoDetail", Kind: coreport.ErrorMalformedResponse, Message: "Core 返回空响应"}
	}
	return *convertPaymentHongBaoResult(response), nil
}

// QueryHongBaoList 调用 Core 对应操作，不重试写请求
func (adapter *Adapter) QueryHongBaoList(ctx context.Context, params coreport.PaymentQueryHongBaoListParams) (coreport.PaymentHongBaoResult, error) {
	response, err := service.QueryHongBaoList(ctx, *toCoreQueryHongBaoListParams(&params))
	if err != nil {
		return *new(coreport.PaymentHongBaoResult), callError("payment.QueryHongBaoList", err)
	}
	if response == nil {
		return *new(coreport.PaymentHongBaoResult), &coreport.Error{Operation: "payment.QueryHongBaoList", Kind: coreport.ErrorMalformedResponse, Message: "Core 返回空响应"}
	}
	return *convertPaymentHongBaoResult(response), nil
}

// GrabHongBao 调用 Core 对应操作，不重试写请求
func (adapter *Adapter) GrabHongBao(ctx context.Context, params coreport.PaymentGrabHongBaoParams) (coreport.PaymentHongBaoResult, error) {
	response, err := service.GrabHongBao(ctx, *toCoreGrabHongBaoParams(&params))
	if err != nil {
		return *new(coreport.PaymentHongBaoResult), callError("payment.GrabHongBao", err)
	}
	if response == nil {
		return *new(coreport.PaymentHongBaoResult), &coreport.Error{Operation: "payment.GrabHongBao", Kind: coreport.ErrorMalformedResponse, Message: "Core 返回空响应"}
	}
	return *convertPaymentHongBaoResult(response), nil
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
