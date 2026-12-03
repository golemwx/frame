package payment

import (
	"context"
	"net/http"

	"github.com/golemwx/frame/internal/coreport"
)

// GetBankCardList 查询银行卡并校验支付业务状态
func (c *Client) GetBankCardList(ctx context.Context) (coreport.PaymentTenPayResult, error) {
	var result coreport.PaymentTenPayResult
	if err := c.client.DoJSON(ctx, http.MethodGet, "/api/payment/cards", nil, nil, &result); err != nil {
		return result, err
	}
	return result, checkTenPay("payment.GetBankCardList", result)
}

// GeneratePayQCode 获取收款二维码，不推断到账状态
func (c *Client) GeneratePayQCode(ctx context.Context) (coreport.PaymentF2FQRCodeResult, error) {
	var result coreport.PaymentF2FQRCodeResult
	if err := c.client.DoJSON(ctx, http.MethodGet, "/api/payment/qrcode", nil, nil, &result); err != nil {
		return result, err
	}
	return result, checkPlatform("payment.GeneratePayQCode", result.BaseResponse, nil, nil, nil, nil)
}

// CollectMoney 仅提交一次原始收款参数
func (c *Client) CollectMoney(ctx context.Context, params coreport.PaymentCollectMoneyParams) (coreport.PaymentTenPayResult, error) {
	body := collectRequest{InvalidTime: params.InvalidTime, TransferID: params.TransferID, TransactionID: params.TransactionID, ToUsername: params.ToUsername}
	var result coreport.PaymentTenPayResult
	if err := c.client.DoJSON(ctx, http.MethodPost, "/api/payment/collect", nil, body, &result); err != nil {
		return result, err
	}
	return result, checkTenPay("payment.CollectMoney", result)
}
