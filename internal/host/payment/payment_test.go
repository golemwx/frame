package payment

import (
	"context"
	"fmt"
	"testing"
	"time"

	"github.com/golemwx/frame/internal/coreport"
	contacttype "github.com/golemwx/sdk/types/contact"
	paymenttype "github.com/golemwx/sdk/types/payment"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

type paymentContextKey struct{}

// TestPaymentMappings 验证六项 SDK 能力的参数、上下文与字段映射
func TestPaymentMappings(t *testing.T) {
	ctx := context.WithValue(t.Context(), paymentContextKey{}, "ctx")
	sourceText := []byte(`{"retcode":0,"receiveStatus":2}`)
	core := &paymentCore{
		getBankCardList: func(gotContext context.Context) (coreport.PaymentTenPayResult, error) {
			requirePaymentContext(t, gotContext)
			return coreport.PaymentTenPayResult{
				BaseResponse: paymentBase(0),
				Text:         &coreport.TextBufferData{Size: paymentUint32Pointer(13), Value: paymentStringPointer(`{"retcode":0}`)},
				Code:         paymentInt32Pointer(0),
				Message:      paymentStringPointer("成功"),
				CGICmd:       paymentInt32Pointer(72),
				ErrorType:    paymentInt32Pointer(0),
				ErrorMessage: paymentStringPointer("无错误"),
			}, nil
		},
		generatePayQCode: func(gotContext context.Context) (coreport.PaymentF2FQRCodeResult, error) {
			requirePaymentContext(t, gotContext)
			return coreport.PaymentF2FQRCodeResult{
				BaseResponse: paymentBase(0),
				QRCodeURL:    paymentStringPointer("https://example.invalid/pay"),
				QRCodeData:   paymentStringPointer("weixin://wxpay/example"),
				ExpireTime:   paymentUint32Pointer(300),
			}, nil
		},
		collectMoney: func(gotContext context.Context, params coreport.PaymentCollectMoneyParams) (coreport.PaymentTenPayResult, error) {
			requirePaymentContext(t, gotContext)
			if params.InvalidTime != "00123" || params.TransferID != "transfer&id" ||
				params.TransactionID != "18446744073709551615" || params.ToUsername != "wxid" {
				t.Fatalf("CollectMoney 参数映射错误: %+v", params)
			}
			return coreport.PaymentTenPayResult{
				BaseResponse: &coreport.BaseResponseData{},
				Text:         &coreport.TextBufferData{Value: paymentStringPointer(`{"retcode":0}`)},
			}, nil
		},
		queryHongBaoDetail: func(gotContext context.Context, params coreport.PaymentQueryHongBaoDetailParams) (coreport.PaymentHongBaoResult, error) {
			requirePaymentContext(t, gotContext)
			if params.NativeURL != "wxpay://hb?sendid=1" || params.SendUsername != "sender" {
				t.Fatalf("QueryHongBaoDetail 参数映射错误: %+v", params)
			}
			return coreport.PaymentHongBaoResult{
				BaseResponse: paymentBase(0),
				Text:         &coreport.BufferData{Size: paymentUint32Pointer(uint32(len(sourceText))), Data: sourceText},
				Code:         paymentInt32Pointer(0),
				Message:      paymentStringPointer("领取成功"),
				CGICommand:   paymentInt32Pointer(5),
				ErrorType:    paymentInt32Pointer(0),
				ErrorMessage: paymentStringPointer(""),
			}, nil
		},
		queryHongBaoList: func(gotContext context.Context, params coreport.PaymentQueryHongBaoListParams) (coreport.PaymentHongBaoResult, error) {
			requirePaymentContext(t, gotContext)
			if params.NativeURL != "wxpay://hb?sendid=1" || params.Offset != 4 || params.Limit != 20 {
				t.Fatalf("QueryHongBaoList 参数映射错误: %+v", params)
			}
			return coreport.PaymentHongBaoResult{
				Text: &coreport.BufferData{Data: []byte(`{"retcode":0}`)},
			}, nil
		},
		grabHongBao: func(gotContext context.Context, params coreport.PaymentGrabHongBaoParams) (coreport.PaymentHongBaoResult, error) {
			requirePaymentContext(t, gotContext)
			if params.NativeURL != "wxpay://hb?sendid=1" || params.InWay != 1 || params.SessionUsername != "sender" {
				t.Fatalf("GrabHongBao 参数映射错误: %+v", params)
			}
			return coreport.PaymentHongBaoResult{
				BaseResponse: paymentBase(0),
				Text:         &coreport.BufferData{Data: []byte(`{"retcode":0,"receiveStatus":2}`)},
				Code:         paymentInt32Pointer(0),
				Message:      paymentStringPointer("已领取"),
				CGICommand:   paymentInt32Pointer(4),
				ErrorType:    paymentInt32Pointer(0),
				ErrorMessage: paymentStringPointer(""),
			}, nil
		},
	}
	service, err := New(Dependencies{Core: core, State: &paymentState{ready: true}})
	if err != nil {
		t.Fatal(err)
	}

	cards, err := service.GetBankCardList(ctx)
	if err != nil || cards.GetText() != `{"retcode":0}` || cards.GetCode() != 0 || cards.GetMessage() != "成功" ||
		cards.GetCgiCmd() != 72 || cards.GetErrorType() != 0 || cards.GetErrorMessage() != "无错误" {
		t.Fatalf("GetBankCardList() = (%v, %v)", cards, err)
	}

	qrCode, err := service.GeneratePayQCode(ctx)
	if err != nil || qrCode.GetQRCodeURL() != "https://example.invalid/pay" ||
		qrCode.GetQRCodeData() != "weixin://wxpay/example" || qrCode.GetExpireTime() != 300 {
		t.Fatalf("GeneratePayQCode() = (%v, %v)", qrCode, err)
	}

	collected, err := service.CollectMoney(ctx, &paymenttype.CollectMoneyParams{
		InvalidTime: "00123", TransferID: "transfer&id", TransactionID: "18446744073709551615", ToUsername: "wxid",
	})
	if err != nil || collected.GetText() != `{"retcode":0}` || collected.GetCode() != 0 || collected.GetMessage() != "" ||
		collected.GetCgiCmd() != 0 || collected.GetErrorType() != 0 || collected.GetErrorMessage() != "" {
		t.Fatalf("CollectMoney() = (%v, %v)", collected, err)
	}

	detail, err := service.QueryHongBaoDetail(ctx, &paymenttype.QueryHongBaoDetailParams{
		NativeURL: "wxpay://hb?sendid=1", SendUsername: "sender",
	})
	if err != nil || string(detail.GetText()) != string(sourceText) || detail.GetCode() != 0 ||
		detail.GetMessage() != "领取成功" || detail.GetCgiCommand() != 5 ||
		detail.GetErrorType() != 0 || detail.GetErrorMessage() != "" {
		t.Fatalf("QueryHongBaoDetail() = (%v, %v)", detail, err)
	}
	detail.Text[0] = 'X'
	if string(sourceText) != `{"retcode":0,"receiveStatus":2}` {
		t.Fatal("QueryHongBaoDetail 返回文本与 Core 缓冲区共享底层数据")
	}

	list, err := service.QueryHongBaoList(ctx, &paymenttype.QueryHongBaoListParams{
		NativeURL: "wxpay://hb?sendid=1", Offset: 4, Limit: 20,
	})
	if err != nil || string(list.GetText()) != `{"retcode":0}` || list.GetCode() != 0 || list.GetMessage() != "" ||
		list.GetCgiCommand() != 0 || list.GetErrorType() != 0 || list.GetErrorMessage() != "" {
		t.Fatalf("QueryHongBaoList() = (%v, %v)", list, err)
	}

	grabbed, err := service.GrabHongBao(ctx, &paymenttype.GrabHongBaoParams{
		NativeURL: "wxpay://hb?sendid=1", InWay: 1, SessionUsername: "sender",
	})
	if err != nil || string(grabbed.GetText()) != `{"retcode":0,"receiveStatus":2}` ||
		grabbed.GetMessage() != "已领取" || grabbed.GetCgiCommand() != 4 {
		t.Fatalf("GrabHongBao() = (%v, %v)", grabbed, err)
	}
}

// TestPaymentReadinessParametersAndCancellation 验证依赖、就绪、取消与空参数边界
func TestPaymentReadinessParametersAndCancellation(t *testing.T) {
	var typedNilCore *paymentCore
	var typedNilState *paymentState
	for _, test := range []struct {
		name string       // 用例名称
		deps Dependencies // 人工依赖
	}{
		{name: "nil Core", deps: Dependencies{State: &paymentState{ready: true}}},
		{name: "typed nil Core", deps: Dependencies{Core: typedNilCore, State: &paymentState{ready: true}}},
		{name: "nil State", deps: Dependencies{Core: &paymentCore{}}},
		{name: "typed nil State", deps: Dependencies{Core: &paymentCore{}, State: typedNilState}},
	} {
		t.Run(test.name, func(t *testing.T) {
			service, err := New(test.deps)
			if service != nil || status.Code(err) != codes.InvalidArgument {
				t.Fatalf("New() = (%v, %v), want InvalidArgument", service, err)
			}
		})
	}

	core := &paymentCore{}
	state := &paymentState{}
	service, err := New(Dependencies{Core: core, State: state})
	if err != nil {
		t.Fatal(err)
	}

	state.ready = false
	for _, call := range paymentCalls(service) {
		t.Run("未就绪-"+call.name, func(t *testing.T) {
			if err := call.invoke(t.Context()); status.Code(err) != codes.FailedPrecondition {
				t.Fatalf("%s(unready) error = %v, want FailedPrecondition", call.name, err)
			}
		})
	}
	if core.calls != 0 {
		t.Fatalf("未就绪时调用了 Core %d 次", core.calls)
	}

	state.ready = true
	canceledContext, cancel := context.WithCancel(t.Context())
	cancel()
	for _, call := range paymentCalls(service) {
		t.Run("已取消-"+call.name, func(t *testing.T) {
			if err := call.invoke(canceledContext); status.Code(err) != codes.Canceled {
				t.Fatalf("%s(canceled) error = %v, want Canceled", call.name, err)
			}
		})
	}
	if core.calls != 0 {
		t.Fatalf("已取消时调用了 Core %d 次", core.calls)
	}

	deadlineContext, cancelDeadline := context.WithDeadline(t.Context(), time.Now().Add(-time.Second))
	defer cancelDeadline()
	if _, err := service.GetBankCardList(deadlineContext); status.Code(err) != codes.DeadlineExceeded {
		t.Fatalf("GetBankCardList(expired) error = %v, want DeadlineExceeded", err)
	}

	for _, test := range []struct {
		name string       // 用例名称
		call func() error // 支付调用
	}{
		{name: "收款参数", call: func() error { _, err := service.CollectMoney(t.Context(), nil); return err }},
		{name: "红包详情参数", call: func() error { _, err := service.QueryHongBaoDetail(t.Context(), nil); return err }},
		{name: "红包列表参数", call: func() error { _, err := service.QueryHongBaoList(t.Context(), nil); return err }},
		{name: "领取红包参数", call: func() error { _, err := service.GrabHongBao(t.Context(), nil); return err }},
	} {
		t.Run(test.name, func(t *testing.T) {
			if err := test.call(); status.Code(err) != codes.InvalidArgument {
				t.Fatalf("nil 参数错误 = %v, want InvalidArgument", err)
			}
		})
	}
	if core.calls != 0 {
		t.Fatalf("nil 参数仍调用了 Core %d 次", core.calls)
	}
}

// TestPaymentRejectsMalformedResults 验证缺失或空白支付响应不会被伪装为成功
func TestPaymentRejectsMalformedResults(t *testing.T) {
	core := &paymentCore{}
	service, err := New(Dependencies{Core: core, State: &paymentState{ready: true}})
	if err != nil {
		t.Fatal(err)
	}

	for _, test := range []struct {
		name  string       // 用例名称
		setup func()       // 人工 Core 返回配置
		call  func() error // 支付调用
	}{
		{
			name: "支付文本缺失",
			setup: func() {
				core.getBankCardList = func(context.Context) (coreport.PaymentTenPayResult, error) {
					return coreport.PaymentTenPayResult{BaseResponse: paymentBase(0)}, nil
				}
			},
			call: func() error { _, err := service.GetBankCardList(t.Context()); return err },
		},
		{
			name: "支付文本内容为空白",
			setup: func() {
				core.getBankCardList = func(context.Context) (coreport.PaymentTenPayResult, error) {
					return coreport.PaymentTenPayResult{
						BaseResponse: paymentBase(0),
						Text:         &coreport.TextBufferData{Value: paymentStringPointer("  ")},
					}, nil
				}
			},
			call: func() error { _, err := service.GetBankCardList(t.Context()); return err },
		},
		{
			name: "二维码内容缺失",
			setup: func() {
				core.generatePayQCode = func(context.Context) (coreport.PaymentF2FQRCodeResult, error) {
					return coreport.PaymentF2FQRCodeResult{BaseResponse: paymentBase(0)}, nil
				}
			},
			call: func() error { _, err := service.GeneratePayQCode(t.Context()); return err },
		},
		{
			name: "二维码内容全为空白",
			setup: func() {
				core.generatePayQCode = func(context.Context) (coreport.PaymentF2FQRCodeResult, error) {
					return coreport.PaymentF2FQRCodeResult{
						BaseResponse: paymentBase(0),
						QRCodeURL:    paymentStringPointer(" "),
						QRCodeData:   paymentStringPointer("\t"),
					}, nil
				}
			},
			call: func() error { _, err := service.GeneratePayQCode(t.Context()); return err },
		},
		{
			name: "红包文本缺失",
			setup: func() {
				core.queryHongBaoDetail = func(context.Context, coreport.PaymentQueryHongBaoDetailParams) (coreport.PaymentHongBaoResult, error) {
					return coreport.PaymentHongBaoResult{BaseResponse: paymentBase(0)}, nil
				}
			},
			call: func() error {
				_, err := service.QueryHongBaoDetail(t.Context(), &paymenttype.QueryHongBaoDetailParams{NativeURL: "wxpay://hb"})
				return err
			},
		},
		{
			name: "红包文本为空",
			setup: func() {
				core.queryHongBaoList = func(context.Context, coreport.PaymentQueryHongBaoListParams) (coreport.PaymentHongBaoResult, error) {
					return coreport.PaymentHongBaoResult{
						BaseResponse: paymentBase(0),
						Text:         &coreport.BufferData{Data: []byte(" \n")},
					}, nil
				}
			},
			call: func() error {
				_, err := service.QueryHongBaoList(t.Context(), &paymenttype.QueryHongBaoListParams{NativeURL: "wxpay://hb"})
				return err
			},
		},
	} {
		t.Run(test.name, func(t *testing.T) {
			test.setup()
			if err := test.call(); status.Code(err) != codes.Internal {
				t.Fatalf("畸形响应错误 = %v, want Internal", err)
			}
		})
	}
}

// TestPaymentRejectsBaseFailure 验证三类结果的显式基础失败状态均被拒绝
func TestPaymentRejectsBaseFailure(t *testing.T) {
	core := &paymentCore{}
	service, err := New(Dependencies{Core: core, State: &paymentState{ready: true}})
	if err != nil {
		t.Fatal(err)
	}

	core.getBankCardList = func(context.Context) (coreport.PaymentTenPayResult, error) {
		return coreport.PaymentTenPayResult{
			BaseResponse: paymentBase(5),
			Text:         &coreport.TextBufferData{Value: paymentStringPointer(`{"retcode":0}`)},
		}, nil
	}
	if _, err := service.GetBankCardList(t.Context()); status.Code(err) != codes.Unknown {
		t.Fatalf("GetBankCardList(base failure) error = %v, want Unknown", err)
	}

	core.generatePayQCode = func(context.Context) (coreport.PaymentF2FQRCodeResult, error) {
		return coreport.PaymentF2FQRCodeResult{
			BaseResponse: paymentBase(5), QRCodeData: paymentStringPointer("weixin://wxpay/example"),
		}, nil
	}
	if _, err := service.GeneratePayQCode(t.Context()); status.Code(err) != codes.Unknown {
		t.Fatalf("GeneratePayQCode(base failure) error = %v, want Unknown", err)
	}

	core.grabHongBao = func(context.Context, coreport.PaymentGrabHongBaoParams) (coreport.PaymentHongBaoResult, error) {
		return coreport.PaymentHongBaoResult{
			BaseResponse: paymentBase(5),
			Text:         &coreport.BufferData{Data: []byte(`{"retcode":0}`)},
		}, nil
	}
	if _, err := service.GrabHongBao(t.Context(), &paymenttype.GrabHongBaoParams{NativeURL: "wxpay://hb"}); status.Code(err) != codes.Unknown {
		t.Fatalf("GrabHongBao(base failure) error = %v, want Unknown", err)
	}
}

// TestPaymentMapsCoreErrors 验证底层错误与取消原因经 host.StatusError 转换
func TestPaymentMapsCoreErrors(t *testing.T) {
	core := &paymentCore{}
	service, err := New(Dependencies{Core: core, State: &paymentState{ready: true}})
	if err != nil {
		t.Fatal(err)
	}

	core.getBankCardList = func(context.Context) (coreport.PaymentTenPayResult, error) {
		return coreport.PaymentTenPayResult{}, fmt.Errorf("cards: %w", &coreport.Error{Kind: coreport.ErrorTransport})
	}
	if _, err := service.GetBankCardList(t.Context()); status.Code(err) != codes.Unavailable {
		t.Fatalf("GetBankCardList(transport) error = %v, want Unavailable", err)
	}

	core.generatePayQCode = func(context.Context) (coreport.PaymentF2FQRCodeResult, error) {
		return coreport.PaymentF2FQRCodeResult{}, &coreport.Error{Kind: coreport.ErrorUnauthorized}
	}
	if _, err := service.GeneratePayQCode(t.Context()); status.Code(err) != codes.Unauthenticated {
		t.Fatalf("GeneratePayQCode(unauthorized) error = %v, want Unauthenticated", err)
	}

	core.collectMoney = func(context.Context, coreport.PaymentCollectMoneyParams) (coreport.PaymentTenPayResult, error) {
		return coreport.PaymentTenPayResult{}, &coreport.Error{Kind: coreport.ErrorBusiness, Code: 7}
	}
	if _, err := service.CollectMoney(t.Context(), &paymenttype.CollectMoneyParams{}); status.Code(err) != codes.Unknown {
		t.Fatalf("CollectMoney(business) error = %v, want Unknown", err)
	}

	core.queryHongBaoDetail = func(context.Context, coreport.PaymentQueryHongBaoDetailParams) (coreport.PaymentHongBaoResult, error) {
		return coreport.PaymentHongBaoResult{}, context.DeadlineExceeded
	}
	if _, err := service.QueryHongBaoDetail(t.Context(), &paymenttype.QueryHongBaoDetailParams{}); status.Code(err) != codes.DeadlineExceeded {
		t.Fatalf("QueryHongBaoDetail(deadline) error = %v, want DeadlineExceeded", err)
	}

	core.queryHongBaoList = func(context.Context, coreport.PaymentQueryHongBaoListParams) (coreport.PaymentHongBaoResult, error) {
		return coreport.PaymentHongBaoResult{}, status.Error(codes.PermissionDenied, "forbidden")
	}
	if _, err := service.QueryHongBaoList(t.Context(), &paymenttype.QueryHongBaoListParams{}); status.Code(err) != codes.PermissionDenied ||
		status.Convert(err).Message() != "forbidden" {
		t.Fatalf("QueryHongBaoList(grpc status) error = %v, want PermissionDenied", err)
	}

	core.grabHongBao = func(context.Context, coreport.PaymentGrabHongBaoParams) (coreport.PaymentHongBaoResult, error) {
		return coreport.PaymentHongBaoResult{}, context.Canceled
	}
	if _, err := service.GrabHongBao(t.Context(), &paymenttype.GrabHongBaoParams{}); status.Code(err) != codes.Canceled {
		t.Fatalf("GrabHongBao(canceled) error = %v, want Canceled", err)
	}
}

// TestPaymentCancellationPropagatesToCore 验证调用上下文取消会传递到 Core 并返回 Canceled
func TestPaymentCancellationPropagatesToCore(t *testing.T) {
	started := make(chan struct{})
	core := &paymentCore{
		queryHongBaoDetail: func(ctx context.Context, _ coreport.PaymentQueryHongBaoDetailParams) (coreport.PaymentHongBaoResult, error) {
			close(started)
			<-ctx.Done()
			return coreport.PaymentHongBaoResult{}, ctx.Err()
		},
	}
	service, err := New(Dependencies{Core: core, State: &paymentState{ready: true}})
	if err != nil {
		t.Fatal(err)
	}

	ctx, cancel := context.WithCancel(t.Context())
	defer cancel()
	done := make(chan error, 1)
	go func() {
		_, err := service.QueryHongBaoDetail(ctx, &paymenttype.QueryHongBaoDetailParams{NativeURL: "wxpay://hb"})
		done <- err
	}()

	select {
	case <-started:
	case <-time.After(2 * time.Second):
		t.Fatal("Core 未收到红包详情调用")
	}
	cancel()
	select {
	case err := <-done:
		if status.Code(err) != codes.Canceled {
			t.Fatalf("QueryHongBaoDetail(propagated cancel) error = %v, want Canceled", err)
		}
	case <-time.After(2 * time.Second):
		t.Fatal("取消后支付调用未返回")
	}
}

type paymentCall struct {
	name   string                      // 用例名称
	invoke func(context.Context) error // 支付调用
}

// paymentCalls 返回覆盖六项 SDK 能力的调用集合
func paymentCalls(service *Service) []paymentCall {
	return []paymentCall{
		{name: "GetBankCardList", invoke: func(ctx context.Context) error {
			_, err := service.GetBankCardList(ctx)
			return err
		}},
		{name: "GeneratePayQCode", invoke: func(ctx context.Context) error {
			_, err := service.GeneratePayQCode(ctx)
			return err
		}},
		{name: "CollectMoney", invoke: func(ctx context.Context) error {
			_, err := service.CollectMoney(ctx, &paymenttype.CollectMoneyParams{})
			return err
		}},
		{name: "QueryHongBaoDetail", invoke: func(ctx context.Context) error {
			_, err := service.QueryHongBaoDetail(ctx, &paymenttype.QueryHongBaoDetailParams{})
			return err
		}},
		{name: "QueryHongBaoList", invoke: func(ctx context.Context) error {
			_, err := service.QueryHongBaoList(ctx, &paymenttype.QueryHongBaoListParams{})
			return err
		}},
		{name: "GrabHongBao", invoke: func(ctx context.Context) error {
			_, err := service.GrabHongBao(ctx, &paymenttype.GrabHongBaoParams{})
			return err
		}},
	}
}

// requirePaymentContext 验证 Core 收到的就是调用方上下文
func requirePaymentContext(t *testing.T, ctx context.Context) {
	t.Helper()
	if ctx.Value(paymentContextKey{}) != "ctx" {
		t.Fatal("Core 未收到原始调用上下文")
	}
}

type paymentCore struct {
	coreport.Payment
	calls              int
	getBankCardList    func(context.Context) (coreport.PaymentTenPayResult, error)
	generatePayQCode   func(context.Context) (coreport.PaymentF2FQRCodeResult, error)
	collectMoney       func(context.Context, coreport.PaymentCollectMoneyParams) (coreport.PaymentTenPayResult, error)
	queryHongBaoDetail func(context.Context, coreport.PaymentQueryHongBaoDetailParams) (coreport.PaymentHongBaoResult, error)
	queryHongBaoList   func(context.Context, coreport.PaymentQueryHongBaoListParams) (coreport.PaymentHongBaoResult, error)
	grabHongBao        func(context.Context, coreport.PaymentGrabHongBaoParams) (coreport.PaymentHongBaoResult, error)
}

// GetBankCardList 返回配置的人工银行卡结果
func (core *paymentCore) GetBankCardList(ctx context.Context) (coreport.PaymentTenPayResult, error) {
	core.calls++
	if core.getBankCardList != nil {
		return core.getBankCardList(ctx)
	}
	return coreport.PaymentTenPayResult{}, nil
}

// GeneratePayQCode 返回配置的人工收款二维码结果
func (core *paymentCore) GeneratePayQCode(ctx context.Context) (coreport.PaymentF2FQRCodeResult, error) {
	core.calls++
	if core.generatePayQCode != nil {
		return core.generatePayQCode(ctx)
	}
	return coreport.PaymentF2FQRCodeResult{}, nil
}

// CollectMoney 返回配置的人工收款结果
func (core *paymentCore) CollectMoney(ctx context.Context, params coreport.PaymentCollectMoneyParams) (coreport.PaymentTenPayResult, error) {
	core.calls++
	if core.collectMoney != nil {
		return core.collectMoney(ctx, params)
	}
	return coreport.PaymentTenPayResult{}, nil
}

// QueryHongBaoDetail 返回配置的人工红包详情结果
func (core *paymentCore) QueryHongBaoDetail(ctx context.Context, params coreport.PaymentQueryHongBaoDetailParams) (coreport.PaymentHongBaoResult, error) {
	core.calls++
	if core.queryHongBaoDetail != nil {
		return core.queryHongBaoDetail(ctx, params)
	}
	return coreport.PaymentHongBaoResult{}, nil
}

// QueryHongBaoList 返回配置的人工红包列表结果
func (core *paymentCore) QueryHongBaoList(ctx context.Context, params coreport.PaymentQueryHongBaoListParams) (coreport.PaymentHongBaoResult, error) {
	core.calls++
	if core.queryHongBaoList != nil {
		return core.queryHongBaoList(ctx, params)
	}
	return coreport.PaymentHongBaoResult{}, nil
}

// GrabHongBao 返回配置的人工领取红包结果
func (core *paymentCore) GrabHongBao(ctx context.Context, params coreport.PaymentGrabHongBaoParams) (coreport.PaymentHongBaoResult, error) {
	core.calls++
	if core.grabHongBao != nil {
		return core.grabHongBao(ctx, params)
	}
	return coreport.PaymentHongBaoResult{}, nil
}

type paymentState struct {
	ready bool
}

// Account 返回人工运行账号
func (*paymentState) Account() (*contacttype.Contact, error) {
	return &contacttype.Contact{Username: "self"}, nil
}

// Ready 返回当前测试指定的业务状态
func (state *paymentState) Ready() bool { return state.ready }

// paymentBase 创建带返回码的基础支付响应
func paymentBase(code int32) *coreport.BaseResponseData {
	return &coreport.BaseResponseData{Code: paymentInt32Pointer(code)}
}

// paymentStringPointer 创建字符串指针
func paymentStringPointer(value string) *string { return &value }

// paymentInt32Pointer 创建有符号数值指针
func paymentInt32Pointer(value int32) *int32 { return &value }

// paymentUint32Pointer 创建无符号数值指针
func paymentUint32Pointer(value uint32) *uint32 { return &value }
