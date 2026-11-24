package payment

import (
	"bytes"
	"context"
	"encoding/base64"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"reflect"
	"sync/atomic"
	"testing"

	"github.com/golemwx/frame/adapters/http/httpclient"
	"github.com/golemwx/frame/internal/coreport"
)

// testClient 创建本地人工支付服务，不连接实际支付端点
func testClient(t *testing.T, handler http.HandlerFunc) *Client {
	t.Helper()
	server := httptest.NewServer(handler)
	t.Cleanup(server.Close)
	transport, err := httpclient.New(httpclient.Options{BaseURL: server.URL, Client: server.Client()})
	if err != nil {
		t.Fatal(err)
	}
	return New(transport)
}

// sameJSON 比较请求字段并避免整数经过 float64
func sameJSON(t *testing.T, got []byte, want string) {
	t.Helper()
	var actual, expected map[string]any
	decoder := json.NewDecoder(bytes.NewReader(got))
	decoder.UseNumber()
	if err := decoder.Decode(&actual); err != nil {
		t.Errorf("请求 JSON 无效: %v", err)
		return
	}
	decoder = json.NewDecoder(bytes.NewBufferString(want))
	decoder.UseNumber()
	if err := decoder.Decode(&expected); err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(actual, expected) {
		t.Errorf("请求 = %s，期望 %s", got, want)
	}
}

// hongbaoData 构造使用 Buffer Base64 编码的人工红包结果
func hongbaoData(text string) string {
	return `{"base_response":{"code":0,"message":{}},"text":{"size":0,"data":"` + base64.StdEncoding.EncodeToString([]byte(text)) + `"},"code":0,"error_type":0}`
}

// TestRoutes 验证六条支付路由、参数保真和两种文本缓冲格式
func TestRoutes(t *testing.T) {
	const tenpay = `{"base_response":{"code":0,"message":{}},"text":{"size":0,"value":"{\"retcode\":0,\"id\":18446744073709551615}"},"code":0,"message":"","cgi_cmd":85,"error_type":0}`
	const hongbaoText = `{"retcode":0,"receiveStatus":2,"id":18446744073709551615}`
	cases := []struct {
		name   string                    // 用例名称
		method string                    // HTTP 方法
		path   string                    // 请求路径
		body   string                    // 预期请求正文
		data   string                    // 人工结果
		invoke func(*testing.T, *Client) // 调用和断言
	}{
		{"银行卡", http.MethodGet, "/api/payment/cards", "", tenpay, func(t *testing.T, c *Client) {
			result, err := c.GetBankCardList(context.Background())
			if err != nil || result.Text == nil || result.Text.Value == nil || *result.Text.Value != `{"retcode":0,"id":18446744073709551615}` || result.ErrorType == nil || result.ErrorMessage != nil || result.BaseResponse.Message == nil {
				t.Fatalf("银行卡原始结果错误: %+v, %v", result, err)
			}
		}},
		{"二维码", http.MethodGet, "/api/payment/qrcode", "", `{"base_response":{"code":0},"qrcode_url":"","qrcode_data":"raw","expire_time":4294967295}`, func(t *testing.T, c *Client) {
			result, err := c.GeneratePayQCode(context.Background())
			if err != nil || result.QRCodeURL == nil || *result.QRCodeURL != "" || result.ExpireTime == nil || *result.ExpireTime != ^uint32(0) {
				t.Fatalf("二维码结果错误: %+v, %v", result, err)
			}
		}},
		{"收款", http.MethodPost, "/api/payment/collect", `{"invalid_time":"00123","transfer_id":"t&x","transaction_id":"18446744073709551615","to_username":"wxid"}`, tenpay, func(t *testing.T, c *Client) {
			result, err := c.CollectMoney(context.Background(), coreport.PaymentCollectMoneyParams{InvalidTime: "00123", TransferID: "t&x", TransactionID: "18446744073709551615", ToUsername: "wxid"})
			if err != nil || result.CGICmd == nil || *result.CGICmd != 85 || result.Text == nil || result.Text.Size == nil || *result.Text.Size != 0 {
				t.Fatalf("收款结果错误: %+v, %v", result, err)
			}
		}},
		{"红包详情", http.MethodPost, "/api/payment/hongbao/detail", `{"native_url":"wxpay://hb?a=1&b=2","send_username":"sender"}`, hongbaoData(hongbaoText), func(t *testing.T, c *Client) {
			result, err := c.QueryHongBaoDetail(context.Background(), coreport.PaymentQueryHongBaoDetailParams{NativeURL: "wxpay://hb?a=1&b=2", SendUsername: "sender"})
			if err != nil || result.Text == nil || string(result.Text.Data) != hongbaoText || result.BaseResponse.Message == nil {
				t.Fatalf("红包字节错误: %+v, %v", result, err)
			}
		}},
		{"红包列表", http.MethodPost, "/api/payment/hongbao/list", `{"native_url":"wxpay://hb","offset":0,"limit":0}`, hongbaoData(hongbaoText), func(t *testing.T, c *Client) {
			result, err := c.QueryHongBaoList(context.Background(), coreport.PaymentQueryHongBaoListParams{NativeURL: "wxpay://hb"})
			if err != nil || result.Code == nil || result.CGICommand != nil || string(result.Text.Data) != hongbaoText {
				t.Fatalf("红包列表结果错误: %+v, %v", result, err)
			}
		}},
		{"领取红包", http.MethodPost, "/api/payment/hongbao/grab", `{"native_url":"wxpay://hb","in_way":0,"session_username":"room@chatroom"}`, hongbaoData(hongbaoText), func(t *testing.T, c *Client) {
			result, err := c.GrabHongBao(context.Background(), coreport.PaymentGrabHongBaoParams{NativeURL: "wxpay://hb", SessionUsername: "room@chatroom"})
			if err != nil || string(result.Text.Data) != hongbaoText {
				t.Fatalf("领取结果错误: %+v, %v", result, err)
			}
		}},
	}
	for _, test := range cases {
		t.Run(test.name, func(t *testing.T) {
			var calls atomic.Int32
			client := testClient(t, func(w http.ResponseWriter, r *http.Request) {
				calls.Add(1)
				if r.Method != test.method || r.URL.Path != test.path || r.URL.RawQuery != "" {
					t.Errorf("请求路由错误: %s %s", r.Method, r.URL)
				}
				body, err := io.ReadAll(r.Body)
				if err != nil {
					t.Error(err)
				}
				if test.body == "" {
					if len(body) != 0 {
						t.Errorf("不应携带正文: %s", body)
					}
				} else {
					if r.Header.Get("Content-Type") != "application/json" {
						t.Error("缺少 JSON 类型")
					}
					sameJSON(t, body, test.body)
				}
				_, _ = io.WriteString(w, `{"code":0,"data":`+test.data+`}`)
			})
			test.invoke(t, client)
			if calls.Load() != 1 {
				t.Errorf("请求次数 = %d", calls.Load())
			}
		})
	}
}

// TestTenPayFailures 验证平台、基础响应和内层 JSON 失败不会被当成收款成功
func TestTenPayFailures(t *testing.T) {
	cases := []struct {
		name     string             // 用例名称
		response string             // 人工响应
		kind     coreport.ErrorKind // 预期分类
		code     int64              // 原始业务码
	}{
		{"外壳失败", `{"code":12,"message":"收款失败"}`, coreport.ErrorBusiness, 12},
		{"基础失败", `{"code":0,"data":{"base_response":{"code":-1,"message":{"value":"会话失效"}}}}`, coreport.ErrorBusiness, -1},
		{"平台失败", `{"code":0,"data":{"code":7,"message":"拒绝"}}`, coreport.ErrorBusiness, 7},
		{"平台错误类型", `{"code":0,"data":{"code":0,"error_type":8,"error_message":"错误"}}`, coreport.ErrorBusiness, 8},
		{"JSON业务失败", `{"code":0,"data":{"text":{"value":"{\"retcode\":9,\"retmsg\":\"失败\"}"}}}`, coreport.ErrorBusiness, 9},
		{"字符串状态码", `{"code":0,"data":{"text":{"value":"{\"retcode\":\"10\",\"retmsg\":\"失败\"}"}}}`, coreport.ErrorBusiness, 10},
		{"缺少文本", `{"code":0,"data":{}}`, coreport.ErrorMalformedResponse, 0},
		{"无效JSON", `{"code":0,"data":{"text":{"value":"not json"}}}`, coreport.ErrorMalformedResponse, 0},
		{"缺少retcode", `{"code":0,"data":{"text":{"value":"{}"}}}`, coreport.ErrorMalformedResponse, 0},
		{"状态码超宽", `{"code":0,"data":{"text":{"value":"{\"retcode\":2147483648}"}}}`, coreport.ErrorMalformedResponse, 0},
		{"正文中断", `{"code":0,`, coreport.ErrorMalformedResponse, 0},
	}
	for _, test := range cases {
		t.Run(test.name, func(t *testing.T) {
			var calls atomic.Int32
			client := testClient(t, func(w http.ResponseWriter, r *http.Request) {
				calls.Add(1)
				_, _ = io.Copy(io.Discard, r.Body)
				_, _ = io.WriteString(w, test.response)
			})
			_, err := client.CollectMoney(context.Background(), coreport.PaymentCollectMoneyParams{})
			failure, ok := errors.AsType[*coreport.Error](err)
			if !ok || failure.Kind != test.kind || failure.Code != test.code {
				t.Fatalf("错误分类不符: %v", err)
			}
			if calls.Load() != 1 {
				t.Errorf("失败后重试: %d", calls.Load())
			}
		})
	}
}

// TestHongBaoFailures 验证领取必须明确成功，所有失败均保留原始响应且不重试
func TestHongBaoFailures(t *testing.T) {
	cases := []struct {
		name string             // 用例名称
		data string             // 人工响应内容
		kind coreport.ErrorKind // 错误分类
		code int64              // 原始业务码
	}{
		{"平台错误", `{"code":11,"message":"平台失败"}`, coreport.ErrorBusiness, 11},
		{"平台错误类型", `{"error_type":12,"error_message":"平台失败"}`, coreport.ErrorBusiness, 12},
		{"JSON业务失败", hongbaoData(`{"retcode":13,"retmsg":"已过期"}`), coreport.ErrorBusiness, 13},
		{"没有领取成功", hongbaoData(`{"retcode":0,"receiveStatus":1,"statusMess":"不能领取"}`), coreport.ErrorBusiness, 0},
		{"缺少领取状态", hongbaoData(`{"retcode":0}`), coreport.ErrorMalformedResponse, 0},
		{"缺少业务码", hongbaoData(`{"receiveStatus":2}`), coreport.ErrorMalformedResponse, 0},
		{"空正文", hongbaoData(""), coreport.ErrorMalformedResponse, 0},
		{"无效Base64", `{"text":{"data":"%%%"}}`, coreport.ErrorMalformedResponse, 0},
	}
	for _, test := range cases {
		t.Run(test.name, func(t *testing.T) {
			var calls atomic.Int32
			client := testClient(t, func(w http.ResponseWriter, r *http.Request) {
				calls.Add(1)
				_, _ = io.Copy(io.Discard, r.Body)
				_, _ = io.WriteString(w, `{"code":0,"data":`+test.data+`}`)
			})
			_, err := client.GrabHongBao(context.Background(), coreport.PaymentGrabHongBaoParams{})
			failure, ok := errors.AsType[*coreport.Error](err)
			if !ok || failure.Kind != test.kind || failure.Code != test.code {
				t.Fatalf("错误分类不符: %v", err)
			}
			if calls.Load() != 1 {
				t.Errorf("领取失败后重复请求: %d", calls.Load())
			}
		})
	}
}
