package payment

import (
	"bytes"
	"context"
	"strings"

	"github.com/golemwx/frame/internal/coreport"
	"github.com/golemwx/frame/internal/host"
	"github.com/golemwx/sdk/business/payment"
	paymenttype "github.com/golemwx/sdk/types/payment"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

var _ payment.Ability = (*Service)(nil)

// GetBankCardList 查询当前账号绑定的银行卡及余额信息
func (service *Service) GetBankCardList(ctx context.Context) (*paymenttype.TenPayResult, error) {
	if err := service.ready(ctx); err != nil {
		return nil, err
	}

	result, err := service.core.GetBankCardList(ctx)
	if err != nil {
		return nil, host.StatusError(err)
	}
	return convertTenPayResult(result)
}

// GeneratePayQCode 生成面对面收款二维码
func (service *Service) GeneratePayQCode(ctx context.Context) (*paymenttype.QRCodeResult, error) {
	if err := service.ready(ctx); err != nil {
		return nil, err
	}

	result, err := service.core.GeneratePayQCode(ctx)
	if err != nil {
		return nil, host.StatusError(err)
	}
	return convertQRCodeResult(result)
}

// CollectMoney 确认接收指定转账，参数原样交由 Core 校验
func (service *Service) CollectMoney(ctx context.Context, params *paymenttype.CollectMoneyParams) (*paymenttype.TenPayResult, error) {
	if err := service.ready(ctx); err != nil {
		return nil, err
	}
	if params == nil {
		return nil, status.Error(codes.InvalidArgument, "收款参数不能为空")
	}

	result, err := service.core.CollectMoney(ctx, coreport.PaymentCollectMoneyParams{
		InvalidTime:   params.GetInvalidTime(),
		TransferID:    params.GetTransferID(),
		TransactionID: params.GetTransactionID(),
		ToUsername:    params.GetToUsername(),
	})
	if err != nil {
		return nil, host.StatusError(err)
	}
	return convertTenPayResult(result)
}

// QueryHongBaoDetail 查询指定红包的领取详情
func (service *Service) QueryHongBaoDetail(ctx context.Context, params *paymenttype.QueryHongBaoDetailParams) (*paymenttype.HongBaoResult, error) {
	if err := service.ready(ctx); err != nil {
		return nil, err
	}
	if params == nil {
		return nil, status.Error(codes.InvalidArgument, "红包详情参数不能为空")
	}

	result, err := service.core.QueryHongBaoDetail(ctx, coreport.PaymentQueryHongBaoDetailParams{
		NativeURL:    params.GetNativeURL(),
		SendUsername: params.GetSendUsername(),
	})
	if err != nil {
		return nil, host.StatusError(err)
	}
	return convertHongBaoResult(result)
}

// QueryHongBaoList 分页查询指定红包的领取记录
func (service *Service) QueryHongBaoList(ctx context.Context, params *paymenttype.QueryHongBaoListParams) (*paymenttype.HongBaoResult, error) {
	if err := service.ready(ctx); err != nil {
		return nil, err
	}
	if params == nil {
		return nil, status.Error(codes.InvalidArgument, "红包列表参数不能为空")
	}

	result, err := service.core.QueryHongBaoList(ctx, coreport.PaymentQueryHongBaoListParams{
		NativeURL: params.GetNativeURL(),
		Offset:    params.GetOffset(),
		Limit:     params.GetLimit(),
	})
	if err != nil {
		return nil, host.StatusError(err)
	}
	return convertHongBaoResult(result)
}

// GrabHongBao 使用指定入口自动接收并拆开红包
func (service *Service) GrabHongBao(ctx context.Context, params *paymenttype.GrabHongBaoParams) (*paymenttype.HongBaoResult, error) {
	if err := service.ready(ctx); err != nil {
		return nil, err
	}
	if params == nil {
		return nil, status.Error(codes.InvalidArgument, "领取红包参数不能为空")
	}

	result, err := service.core.GrabHongBao(ctx, coreport.PaymentGrabHongBaoParams{
		NativeURL:       params.GetNativeURL(),
		InWay:           int(params.GetInWay()),
		SessionUsername: params.GetSessionUsername(),
	})
	if err != nil {
		return nil, host.StatusError(err)
	}
	return convertHongBaoResult(result)
}

// convertTenPayResult 校验并转换 Core 腾讯支付结果
func convertTenPayResult(result coreport.PaymentTenPayResult) (*paymenttype.TenPayResult, error) {
	if err := checkBase(result.BaseResponse); err != nil {
		return nil, err
	}
	if result.Text == nil || result.Text.Value == nil || strings.TrimSpace(*result.Text.Value) == "" {
		return nil, status.Error(codes.Internal, "Core 支付响应缺少文本内容")
	}

	return &paymenttype.TenPayResult{
		Text:         *result.Text.Value,
		Code:         valueOrZero(result.Code),
		Message:      valueOrZero(result.Message),
		CgiCmd:       valueOrZero(result.CGICmd),
		ErrorType:    valueOrZero(result.ErrorType),
		ErrorMessage: valueOrZero(result.ErrorMessage),
	}, nil
}

// convertQRCodeResult 校验并转换 Core 面对面收款二维码结果
func convertQRCodeResult(result coreport.PaymentF2FQRCodeResult) (*paymenttype.QRCodeResult, error) {
	if err := checkBase(result.BaseResponse); err != nil {
		return nil, err
	}
	qrCodeURL := valueOrZero(result.QRCodeURL)
	qrCodeData := valueOrZero(result.QRCodeData)
	if strings.TrimSpace(qrCodeURL) == "" && strings.TrimSpace(qrCodeData) == "" {
		return nil, status.Error(codes.Internal, "Core 收款二维码响应缺少二维码内容")
	}

	return &paymenttype.QRCodeResult{
		QRCodeURL:  qrCodeURL,
		QRCodeData: qrCodeData,
		ExpireTime: valueOrZero(result.ExpireTime),
	}, nil
}

// convertHongBaoResult 校验并转换 Core 红包结果
func convertHongBaoResult(result coreport.PaymentHongBaoResult) (*paymenttype.HongBaoResult, error) {
	if err := checkBase(result.BaseResponse); err != nil {
		return nil, err
	}
	if result.Text == nil || len(bytes.TrimSpace(result.Text.Data)) == 0 {
		return nil, status.Error(codes.Internal, "Core 红包响应缺少文本内容")
	}

	return &paymenttype.HongBaoResult{
		Text:         append([]byte(nil), result.Text.Data...),
		Code:         valueOrZero(result.Code),
		Message:      valueOrZero(result.Message),
		CgiCommand:   valueOrZero(result.CGICommand),
		ErrorType:    valueOrZero(result.ErrorType),
		ErrorMessage: valueOrZero(result.ErrorMessage),
	}, nil
}

// valueOrZero 将 Core 可选字段转换为 SDK 的零值字段
func valueOrZero[T any](value *T) T {
	if value == nil {
		var zero T
		return zero
	}
	return *value
}
