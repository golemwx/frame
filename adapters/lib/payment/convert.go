package payment

import (
	basev3 "github.com/golemwx/core/proto/generate/base/v3"
	paymentv3 "github.com/golemwx/core/proto/generate/payment/v3"
	service "github.com/golemwx/core/service/payment"
	coreport "github.com/golemwx/frame/internal/coreport"
	wrapperspb "google.golang.org/protobuf/types/known/wrapperspb"
)

// convertBaseResponseData 转换原始字段并保留指针存在性
func convertBaseResponseData(source *basev3.BaseResponse) *coreport.BaseResponseData {
	if source == nil {
		return nil
	}
	return &coreport.BaseResponseData{
		Code:    source.Code,
		Message: convertStringValue(source.Message),
	}
}

// convertBufferData 转换原始字段并保留指针存在性
func convertBufferData(source *basev3.Buffer) *coreport.BufferData {
	if source == nil {
		return nil
	}
	return &coreport.BufferData{
		Size: source.Size,
		Data: source.Data,
	}
}

// convertCGICommand 转换枚举并保留缺失值
func convertCGICommand(source *paymentv3.CGICommand) *int32 {
	if source == nil {
		return nil
	}
	result := int32(*source)
	return &result
}

// convertPaymentF2FQRCodeResult 转换原始字段并保留指针存在性
func convertPaymentF2FQRCodeResult(source *paymentv3.F2FQrcodeResponse) *coreport.PaymentF2FQRCodeResult {
	if source == nil {
		return nil
	}
	return &coreport.PaymentF2FQRCodeResult{
		BaseResponse: convertBaseResponseData(source.BaseResponse),
		QRCodeURL:    source.QRCodeURL,
		QRCodeData:   source.QRCodeData,
		ExpireTime:   source.ExpireTime,
	}
}

// convertPaymentHongBaoResult 转换原始字段并保留指针存在性
func convertPaymentHongBaoResult(source *paymentv3.HongBaoResponse) *coreport.PaymentHongBaoResult {
	if source == nil {
		return nil
	}
	return &coreport.PaymentHongBaoResult{
		BaseResponse: convertBaseResponseData(source.BaseResponse),
		Text:         convertBufferData(source.Text),
		Code:         source.Code,
		Message:      source.Message,
		CGICommand:   source.CgiCommand,
		ErrorType:    source.ErrorType,
		ErrorMessage: source.ErrorMessage,
	}
}

// convertPaymentTenPayResult 转换原始字段并保留指针存在性
func convertPaymentTenPayResult(source *paymentv3.TenPayResponse) *coreport.PaymentTenPayResult {
	if source == nil {
		return nil
	}
	return &coreport.PaymentTenPayResult{
		BaseResponse: convertBaseResponseData(source.BaseResponse),
		Text:         convertTextBufferData(source.Text),
		Code:         source.Code,
		Message:      source.Message,
		CGICmd:       convertCGICommand(source.CgiCmd),
		ErrorType:    source.ErrorType,
		ErrorMessage: source.ErrorMessage,
	}
}

// convertStringValue 转换原始字段并保留指针存在性
func convertStringValue(source *wrapperspb.StringValue) *coreport.StringValue {
	if source == nil {
		return nil
	}
	return &coreport.StringValue{
		Value: source.Value,
	}
}

// convertTextBufferData 转换原始字段并保留指针存在性
func convertTextBufferData(source *basev3.TextBuffer) *coreport.TextBufferData {
	if source == nil {
		return nil
	}
	return &coreport.TextBufferData{
		Size:  source.Size,
		Value: source.Value,
	}
}

// toCoreCollectMoneyParams 转换原始字段并保留指针存在性
func toCoreCollectMoneyParams(source *coreport.PaymentCollectMoneyParams) *service.CollectMoneyParams {
	if source == nil {
		return nil
	}
	return &service.CollectMoneyParams{
		InvalidTime:   source.InvalidTime,
		TransferID:    source.TransferID,
		TransactionID: source.TransactionID,
		ToUserName:    source.ToUsername,
	}
}

// toCoreGrabHongBaoParams 转换原始字段并保留指针存在性
func toCoreGrabHongBaoParams(source *coreport.PaymentGrabHongBaoParams) *service.GrabHongBaoParams {
	if source == nil {
		return nil
	}
	return &service.GrabHongBaoParams{
		NativeURL:       source.NativeURL,
		InWay:           source.InWay,
		SessionUserName: source.SessionUsername,
	}
}

// toCoreQueryHongBaoDetailParams 转换原始字段并保留指针存在性
func toCoreQueryHongBaoDetailParams(source *coreport.PaymentQueryHongBaoDetailParams) *service.QueryHongBaoDetailParams {
	if source == nil {
		return nil
	}
	return &service.QueryHongBaoDetailParams{
		NativeURL:    source.NativeURL,
		SendUserName: source.SendUsername,
	}
}

// toCoreQueryHongBaoListParams 转换原始字段并保留指针存在性
func toCoreQueryHongBaoListParams(source *coreport.PaymentQueryHongBaoListParams) *service.QueryHongBaoListParams {
	if source == nil {
		return nil
	}
	return &service.QueryHongBaoListParams{
		NativeURL: source.NativeURL,
		Offset:    source.Offset,
		Limit:     source.Limit,
	}
}
