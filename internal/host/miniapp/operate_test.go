package miniapp

import (
	"context"
	"encoding/json"
	"testing"

	"github.com/golemwx/frame/internal/coreport"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

// TestOperateMappings 验证数据操作与云函数的原始 JSON、参数和结果映射
func TestOperateMappings(t *testing.T) {
	ctx := miniappTestContext(t.Context())
	rawData := []byte(`{"id":18446744073709551615}`)
	responseData := []byte{0xde, 0xad, 0xbe, 0xef}

	t.Run("OperateWxData", func(t *testing.T) {
		core := &miniappCore{operateWxData: func(ctx context.Context, appID string, data json.RawMessage, operate int32) (coreport.MiniappJSOperateResult, error) {
			requireMiniappContext(t, ctx)
			if appID != "app" || string(data) != string(rawData) || operate != 2 {
				t.Fatalf("OperateWxData 参数 = %q %s %d", appID, data, operate)
			}
			return coreport.MiniappJSOperateResult{
				BaseResponse: miniappBase(0),
				JSAPIResult:  &coreport.MiniappResult{Code: 0},
				Data:         responseData,
				ScopeInfo: &coreport.MiniappScopeInfo{
					Scope: miniappString("scope"), Description: miniappString("描述"), AuthState: miniappInt32(1),
					ExtendDesc: miniappString("扩展"), AuthDescription: miniappString("授权说明"),
				},
				AppName:       miniappString("应用"),
				AppIcon:       miniappString("https://example.invalid/icon.png"),
				CancelWording: miniappString("取消"),
				AllowWording:  miniappString("允许"),
				ApplyWording:  miniappString("申请"),
			}, nil
		}}
		result, err := newMiniappService(t, core, true).OperateWxData(ctx, "app", rawData, 2)
		if err != nil {
			t.Fatalf("OperateWxData() error = %v", err)
		}
		if string(result.GetData()) != string(responseData) || result.GetScopeInfo() == nil ||
			result.GetScopeInfo().GetScope() != "scope" || result.GetScopeInfo().GetAuthState() != 1 ||
			result.GetAppName() != "应用" || result.GetAppIcon() != "https://example.invalid/icon.png" ||
			result.GetCancelWording() != "取消" || result.GetAllowWording() != "允许" || result.GetApplyWording() != "申请" {
			t.Fatalf("OperateWxData() = %+v", result)
		}
		result.Data[0] = 0
		if responseData[0] != 0xde {
			t.Fatal("OperateWxData 返回数据与 Core 缓冲区共享底层数组")
		}
	})

	t.Run("CloudCallFunction", func(t *testing.T) {
		core := &miniappCore{cloudCall: func(ctx context.Context, appID string, data json.RawMessage) (coreport.MiniappJSOperateResult, error) {
			requireMiniappContext(t, ctx)
			if appID != "app" || string(data) != string(rawData) {
				t.Fatalf("CloudCallFunction 参数 = %q %s", appID, data)
			}
			return coreport.MiniappJSOperateResult{
				BaseResponse: miniappBase(0),
				Data:         []byte(`{"ok":true}`),
				AppName:      miniappString("云函数"),
			}, nil
		}}
		result, err := newMiniappService(t, core, true).CloudCallFunction(ctx, "app", rawData)
		if err != nil || string(result.GetData()) != `{"ok":true}` || result.GetAppName() != "云函数" {
			t.Fatalf("CloudCallFunction() = (%+v, %v)", result, err)
		}
	})
}

// TestOperateRejectsInvalidArguments 验证空数据、非法 JSON、空应用和负操作值
func TestOperateRejectsInvalidArguments(t *testing.T) {
	core := &miniappCore{}
	service := newMiniappService(t, core, true)
	ctx := t.Context()
	for _, test := range []struct {
		name string       // 用例名称
		call func() error // 业务调用
	}{
		{name: "OperateWxData 空应用", call: func() error {
			_, err := service.OperateWxData(ctx, " ", []byte(`{}`), 0)
			return err
		}},
		{name: "OperateWxData 空数据", call: func() error {
			_, err := service.OperateWxData(ctx, "app", nil, 0)
			return err
		}},
		{name: "OperateWxData null 数据", call: func() error {
			_, err := service.OperateWxData(ctx, "app", []byte(" null "), 0)
			return err
		}},
		{name: "OperateWxData 非法 JSON", call: func() error {
			_, err := service.OperateWxData(ctx, "app", []byte("{"), 0)
			return err
		}},
		{name: "OperateWxData 负操作值", call: func() error {
			_, err := service.OperateWxData(ctx, "app", []byte(`{}`), -1)
			return err
		}},
		{name: "CloudCallFunction 空应用", call: func() error {
			_, err := service.CloudCallFunction(ctx, "", []byte(`{}`))
			return err
		}},
		{name: "CloudCallFunction 空数据", call: func() error {
			_, err := service.CloudCallFunction(ctx, "app", []byte(" "))
			return err
		}},
		{name: "CloudCallFunction 非法 JSON", call: func() error {
			_, err := service.CloudCallFunction(ctx, "app", []byte("bad"))
			return err
		}},
	} {
		t.Run(test.name, func(t *testing.T) {
			if err := test.call(); status.Code(err) != codes.InvalidArgument {
				t.Fatalf("参数错误 = %v, want InvalidArgument", err)
			}
		})
	}
	if core.calls != 0 {
		t.Fatalf("无效参数调用了 Core %d 次", core.calls)
	}
}

// TestOperateRejectsMalformedResults 验证基础状态与 JSAPI 失败不会被忽略
func TestOperateRejectsMalformedResults(t *testing.T) {
	ctx := t.Context()
	for _, test := range []struct {
		name  string               // 用例名称
		call  func(*Service) error // 业务调用
		setup func(*miniappCore)   // 配置 Core 响应
		want  codes.Code           // 预期状态码
	}{
		{
			name: "基础状态缺失",
			setup: func(core *miniappCore) {
				core.operateWxData = func(context.Context, string, json.RawMessage, int32) (coreport.MiniappJSOperateResult, error) {
					return coreport.MiniappJSOperateResult{BaseResponse: &coreport.BaseResponseData{}}, nil
				}
			},
			call: func(service *Service) error { _, err := service.OperateWxData(ctx, "app", []byte(`{}`), 0); return err },
			want: codes.Internal,
		},
		{
			name: "基础业务失败",
			setup: func(core *miniappCore) {
				core.operateWxData = func(context.Context, string, json.RawMessage, int32) (coreport.MiniappJSOperateResult, error) {
					return coreport.MiniappJSOperateResult{BaseResponse: miniappBase(1)}, nil
				}
			},
			call: func(service *Service) error { _, err := service.OperateWxData(ctx, "app", []byte(`{}`), 0); return err },
			want: codes.Unknown,
		},
		{
			name: "云函数内层业务失败",
			setup: func(core *miniappCore) {
				core.cloudCall = func(context.Context, string, json.RawMessage) (coreport.MiniappJSOperateResult, error) {
					return coreport.MiniappJSOperateResult{
						BaseResponse: miniappBase(0), JSAPIResult: &coreport.MiniappResult{Code: 2, Error: "private"},
					}, nil
				}
			},
			call: func(service *Service) error {
				_, err := service.CloudCallFunction(ctx, "app", []byte(`{}`))
				return err
			},
			want: codes.Unknown,
		},
	} {
		t.Run(test.name, func(t *testing.T) {
			core := &miniappCore{}
			test.setup(core)
			service := newMiniappService(t, core, true)
			if err := test.call(service); status.Code(err) != test.want {
				t.Fatalf("错误 = %v, want %s", err, test.want)
			}
		})
	}
}
