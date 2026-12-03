package payment

import (
	"context"
	"errors"
	"io"
	"net/http"
	"sync/atomic"
	"testing"

	"github.com/golemwx/frame/internal/coreport"
)

// TestPaymentReadFailure 验证收款和领取在响应读取中断后都不会重新提交
func TestPaymentReadFailure(t *testing.T) {
	cases := []struct {
		name   string              // 操作名称
		invoke func(*Client) error // 支付写操作
	}{
		{"收款", func(c *Client) error {
			_, err := c.CollectMoney(context.Background(), coreport.PaymentCollectMoneyParams{})
			return err
		}},
		{"领取", func(c *Client) error {
			_, err := c.GrabHongBao(context.Background(), coreport.PaymentGrabHongBaoParams{})
			return err
		}},
	}
	for _, test := range cases {
		t.Run(test.name, func(t *testing.T) {
			var calls atomic.Int32
			client := testClient(t, func(w http.ResponseWriter, r *http.Request) {
				calls.Add(1)
				_, _ = io.Copy(io.Discard, r.Body)
				w.Header().Set("Content-Length", "1000")
				_, _ = io.WriteString(w, `{"code":0,"data":{}}`)
			})
			err := test.invoke(client)
			failure, ok := errors.AsType[*coreport.Error](err)
			if !ok || failure.Kind != coreport.ErrorTransport {
				t.Fatalf("应报告读取失败: %v", err)
			}
			if calls.Load() != 1 {
				t.Errorf("支付操作被重放: %d", calls.Load())
			}
		})
	}
}

// TestCanceledPayment 验证取消信号穿透支付操作且不提交请求
func TestCanceledPayment(t *testing.T) {
	var calls atomic.Int32
	client := testClient(t, func(w http.ResponseWriter, r *http.Request) { calls.Add(1) })
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	_, err := client.CollectMoney(ctx, coreport.PaymentCollectMoneyParams{})
	failure, ok := errors.AsType[*coreport.Error](err)
	if !ok || failure.Kind != coreport.ErrorCanceled || !errors.Is(err, context.Canceled) {
		t.Fatalf("取消信号丢失: %v", err)
	}
	if calls.Load() != 0 {
		t.Errorf("已取消操作仍发出请求: %d", calls.Load())
	}
}
