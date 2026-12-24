package miniapp

import (
	"context"
	"testing"

	"github.com/golemwx/frame/internal/coreport"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

// TestMobileMappings 验证验证码、手机号列表及绑定解绑的字段映射
func TestMobileMappings(t *testing.T) {
	ctx := miniappTestContext(t.Context())

	t.Run("SendVerifyCode", func(t *testing.T) {
		core := &miniappCore{sendVerifyCode: func(ctx context.Context, appID, mobile string, operate int) (coreport.MiniappPostVerifyCodeResult, error) {
			requireMiniappContext(t, ctx)
			if appID != "app" || mobile != "12345678901" || operate != 1 {
				t.Fatalf("SendVerifyCode 参数 = %q %q %d", appID, mobile, operate)
			}
			return coreport.MiniappPostVerifyCodeResult{BaseResponse: miniappBase(0), Status: miniappUint32(0)}, nil
		}}
		result, err := newMiniappService(t, core, true).SendVerifyCode(ctx, "app", "12345678901", 1)
		if err != nil || result.GetStatus() != 0 {
			t.Fatalf("SendVerifyCode() = (%+v, %v)", result, err)
		}
	})

	t.Run("CheckVerifyCode", func(t *testing.T) {
		core := &miniappCore{checkVerifyCode: func(ctx context.Context, appID, mobile, code string, operate int) (coreport.MiniappCheckVerifyCodeResult, error) {
			requireMiniappContext(t, ctx)
			if appID != "app" || mobile != "12345678901" || code != "code" || operate != 0 {
				t.Fatalf("CheckVerifyCode 参数 = %q %q %q %d", appID, mobile, code, operate)
			}
			return coreport.MiniappCheckVerifyCodeResult{
				BaseResponse:  miniappBase(0),
				Status:        miniappInt32(0),
				EncryptedData: miniappString("cipher"),
				IV:            miniappString("iv"),
				ShowMobile:    miniappString("1**"),
				CloudID:       miniappString("cloud"),
			}, nil
		}}
		result, err := newMiniappService(t, core, true).CheckVerifyCode(ctx, "app", "12345678901", "code", 0)
		if err != nil || result.GetStatus() != 0 || result.GetEncryptedData() != "cipher" || result.GetIv() != "iv" ||
			result.GetShowMobile() != "1**" || result.GetCloudID() != "cloud" {
			t.Fatalf("CheckVerifyCode() = (%+v, %v)", result, err)
		}
	})

	t.Run("GetAllMobile", func(t *testing.T) {
		core := &miniappCore{getAllMobile: func(ctx context.Context, appID string) ([]coreport.MiniappPhoneItem, error) {
			requireMiniappContext(t, ctx)
			if appID != "app" {
				t.Fatalf("GetAllMobile appID = %q", appID)
			}
			return []coreport.MiniappPhoneItem{
				{
					Mobile: "123", ShowMobile: "1**", NeedAuth: true, AllowSendSMS: true,
					EncryptedData: "cipher", IV: "iv", IsWechat: true, IsCheck: true,
				},
				{Mobile: "456", ShowMobile: "4**", NeedAuth: false, AllowSendSMS: false},
			}, nil
		}}
		result, err := newMiniappService(t, core, true).GetAllMobile(ctx, "app")
		if err != nil || len(result) != 2 {
			t.Fatalf("GetAllMobile() = (%+v, %v)", result, err)
		}
		if result[0].GetMobile() != "123" || result[0].GetShowMobile() != "1**" || !result[0].GetNeedAuth() ||
			!result[0].GetAllowSendSms() || result[0].GetEncryptedData() != "cipher" || result[0].GetIv() != "iv" ||
			!result[0].GetIsWechat() || !result[0].GetIsCheck() || result[1].GetMobile() != "456" {
			t.Fatalf("GetAllMobile() 字段 = %+v", result)
		}
	})

	t.Run("GetAllMobile nil list", func(t *testing.T) {
		core := &miniappCore{getAllMobile: func(context.Context, string) ([]coreport.MiniappPhoneItem, error) {
			return nil, nil
		}}
		result, err := newMiniappService(t, core, true).GetAllMobile(ctx, "app")
		if err != nil || result != nil {
			t.Fatalf("GetAllMobile(nil) = (%+v, %v), want nil", result, err)
		}
	})

	t.Run("AddMobile", func(t *testing.T) {
		core := &miniappCore{addMobile: func(ctx context.Context, appID, mobile, code string) (coreport.MiniappCheckVerifyCodeResult, error) {
			requireMiniappContext(t, ctx)
			if appID != "app" || mobile != "12345678901" || code != "code" {
				t.Fatalf("AddMobile 参数 = %q %q %q", appID, mobile, code)
			}
			return coreport.MiniappCheckVerifyCodeResult{
				BaseResponse: miniappBase(0), Status: miniappInt32(0), ShowMobile: miniappString("1**"),
			}, nil
		}}
		result, err := newMiniappService(t, core, true).AddMobile(ctx, "app", "12345678901", "code")
		if err != nil || result.GetShowMobile() != "1**" {
			t.Fatalf("AddMobile() = (%+v, %v)", result, err)
		}
	})

	t.Run("DelMobile", func(t *testing.T) {
		core := &miniappCore{delMobile: func(ctx context.Context, appID, mobile string) error {
			requireMiniappContext(t, ctx)
			if appID != "app" || mobile != "12345678901" {
				t.Fatalf("DelMobile 参数 = %q %q", appID, mobile)
			}
			return nil
		}}
		if err := newMiniappService(t, core, true).DelMobile(ctx, "app", "12345678901"); err != nil {
			t.Fatalf("DelMobile() error = %v", err)
		}
	})
}

// TestMobileRejectsInvalidArguments 验证手机号与验证码参数在调用 Core 前检查
func TestMobileRejectsInvalidArguments(t *testing.T) {
	core := &miniappCore{}
	service := newMiniappService(t, core, true)
	ctx := t.Context()
	for _, test := range []struct {
		name string       // 用例名称
		call func() error // 业务调用
	}{
		{name: "SendVerifyCode 空应用", call: func() error { _, err := service.SendVerifyCode(ctx, "", "123", 0); return err }},
		{name: "SendVerifyCode 空手机", call: func() error { _, err := service.SendVerifyCode(ctx, "app", " ", 0); return err }},
		{name: "SendVerifyCode 负操作", call: func() error { _, err := service.SendVerifyCode(ctx, "app", "123", -1); return err }},
		{name: "SendVerifyCode 非零一操作", call: func() error { _, err := service.SendVerifyCode(ctx, "app", "123", 2); return err }},
		{name: "CheckVerifyCode 空验证码", call: func() error { _, err := service.CheckVerifyCode(ctx, "app", "123", "", 0); return err }},
		{name: "CheckVerifyCode 非零一操作", call: func() error { _, err := service.CheckVerifyCode(ctx, "app", "123", "code", 2); return err }},
		{name: "GetAllMobile 空应用", call: func() error { _, err := service.GetAllMobile(ctx, ""); return err }},
		{name: "AddMobile 空手机", call: func() error { _, err := service.AddMobile(ctx, "app", "", "code"); return err }},
		{name: "AddMobile 空验证码", call: func() error { _, err := service.AddMobile(ctx, "app", "123", " "); return err }},
		{name: "DelMobile 空应用", call: func() error { return service.DelMobile(ctx, "", "123") }},
		{name: "DelMobile 空手机", call: func() error { return service.DelMobile(ctx, "app", "") }},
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

// TestMobileRejectsMalformedResults 验证验证码状态与基础响应不会被误判为成功
func TestMobileRejectsMalformedResults(t *testing.T) {
	ctx := t.Context()
	for _, test := range []struct {
		name  string               // 用例名称
		setup func(*miniappCore)   // 配置 Core 响应
		call  func(*Service) error // 业务调用
		want  codes.Code           // 预期状态码
	}{
		{
			name: "基础状态缺失",
			setup: func(core *miniappCore) {
				core.sendVerifyCode = func(context.Context, string, string, int) (coreport.MiniappPostVerifyCodeResult, error) {
					return coreport.MiniappPostVerifyCodeResult{}, nil
				}
			},
			call: func(service *Service) error { _, err := service.SendVerifyCode(ctx, "app", "123", 0); return err },
			want: codes.Internal,
		},
		{
			name: "基础业务失败",
			setup: func(core *miniappCore) {
				core.sendVerifyCode = func(context.Context, string, string, int) (coreport.MiniappPostVerifyCodeResult, error) {
					return coreport.MiniappPostVerifyCodeResult{BaseResponse: miniappBase(7)}, nil
				}
			},
			call: func(service *Service) error { _, err := service.SendVerifyCode(ctx, "app", "123", 0); return err },
			want: codes.Unknown,
		},
		{
			name: "发送验证码状态失败",
			setup: func(core *miniappCore) {
				core.sendVerifyCode = func(context.Context, string, string, int) (coreport.MiniappPostVerifyCodeResult, error) {
					return coreport.MiniappPostVerifyCodeResult{BaseResponse: miniappBase(0), Status: miniappUint32(1)}, nil
				}
			},
			call: func(service *Service) error { _, err := service.SendVerifyCode(ctx, "app", "123", 0); return err },
			want: codes.Unknown,
		},
		{
			name: "校验验证码状态失败",
			setup: func(core *miniappCore) {
				core.checkVerifyCode = func(context.Context, string, string, string, int) (coreport.MiniappCheckVerifyCodeResult, error) {
					return coreport.MiniappCheckVerifyCodeResult{BaseResponse: miniappBase(0), Status: miniappInt32(-1)}, nil
				}
			},
			call: func(service *Service) error {
				_, err := service.CheckVerifyCode(ctx, "app", "123", "code", 0)
				return err
			},
			want: codes.Unknown,
		},
		{
			name: "绑定手机号状态失败",
			setup: func(core *miniappCore) {
				core.addMobile = func(context.Context, string, string, string) (coreport.MiniappCheckVerifyCodeResult, error) {
					return coreport.MiniappCheckVerifyCodeResult{BaseResponse: miniappBase(0), Status: miniappInt32(1)}, nil
				}
			},
			call: func(service *Service) error { _, err := service.AddMobile(ctx, "app", "123", "code"); return err },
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
