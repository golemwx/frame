package payment

import (
	"context"
	"net/http"

	"github.com/golemwx/frame/internal/coreport"
)

// QueryHongBaoDetail 提交红包地址和发送者，不重写来源信息
func (c *Client) QueryHongBaoDetail(ctx context.Context, params coreport.PaymentQueryHongBaoDetailParams) (coreport.PaymentHongBaoResult, error) {
	body := detailRequest{NativeURL: params.NativeURL, SendUsername: params.SendUsername}
	var result coreport.PaymentHongBaoResult
	if err := c.client.DoJSON(ctx, http.MethodPost, "/api/payment/hongbao/detail", nil, body, &result); err != nil {
		return result, err
	}
	return result, checkHongBao("payment.QueryHongBaoDetail", result, false)
}

// QueryHongBaoList 保留调用方提供的零值和有符号分页参数
func (c *Client) QueryHongBaoList(ctx context.Context, params coreport.PaymentQueryHongBaoListParams) (coreport.PaymentHongBaoResult, error) {
	body := listRequest{NativeURL: params.NativeURL, Offset: params.Offset, Limit: params.Limit}
	var result coreport.PaymentHongBaoResult
	if err := c.client.DoJSON(ctx, http.MethodPost, "/api/payment/hongbao/list", nil, body, &result); err != nil {
		return result, err
	}
	return result, checkHongBao("payment.QueryHongBaoList", result, false)
}

// GrabHongBao 只发送一次领取请求并检查服务端领取确认
func (c *Client) GrabHongBao(ctx context.Context, params coreport.PaymentGrabHongBaoParams) (coreport.PaymentHongBaoResult, error) {
	body := grabRequest{NativeURL: params.NativeURL, InWay: params.InWay, SessionUsername: params.SessionUsername}
	var result coreport.PaymentHongBaoResult
	if err := c.client.DoJSON(ctx, http.MethodPost, "/api/payment/hongbao/grab", nil, body, &result); err != nil {
		return result, err
	}
	return result, checkHongBao("payment.GrabHongBao", result, true)
}
