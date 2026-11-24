package coreport

import (
	"encoding/json"
	"testing"
)

// TestPaymentBufferTypes 验证支付文本与红包字节 Buffer 使用不同的来源结构
func TestPaymentBufferTypes(t *testing.T) {
	var payment PaymentTenPayResult
	if err := json.Unmarshal([]byte(`{"code":0,"text":{"size":13,"value":"{\"retcode\":0}"}}`), &payment); err != nil {
		t.Fatal(err)
	}
	if payment.Text == nil || payment.Text.Value == nil || *payment.Text.Value != `{"retcode":0}` ||
		payment.Text.Size == nil || *payment.Text.Size != 13 {
		t.Fatal("支付文本内容或 Buffer 长度丢失")
	}

	var hongbao PaymentHongBaoResult
	if err := json.Unmarshal([]byte(`{"code":0,"text":{"size":2,"data":"e30="}}`), &hongbao); err != nil {
		t.Fatal(err)
	}
	if hongbao.Text == nil || string(hongbao.Text.Data) != "{}" {
		t.Fatal("红包字节 Buffer 未按 Base64 字节保留")
	}
}
