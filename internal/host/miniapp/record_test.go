package miniapp

import (
	"context"
	"testing"

	"github.com/golemwx/frame/internal/coreport"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

// TestRecordMappings 验证使用记录、添加记录与 OpenID 查询的字段映射
func TestRecordMappings(t *testing.T) {
	ctx := miniappTestContext(t.Context())

	t.Run("GetRecord", func(t *testing.T) {
		core := &miniappCore{getRecord: func(ctx context.Context) (coreport.MiniappGetUsageRecordResult, error) {
			requireMiniappContext(t, ctx)
			return coreport.MiniappGetUsageRecordResult{
				BaseResponse: miniappBase(0),
				Result:       &coreport.MiniappResult{Code: 0},
				StarList: []*coreport.MiniappUsageItem{{
					Username:    miniappString("gh_star"),
					UpdateTime:  miniappUint32(1700000000),
					VersionType: miniappUint32(1),
					Order:       miniappInt64(4294967297),
					IsFromOuter: miniappBool(true),
					AppDesc:     miniappString("收藏小程序"),
				}},
				HistoryList: []*coreport.MiniappUsageItem{{
					Username:    miniappString("gh_history"),
					UpdateTime:  miniappUint32(1700000001),
					VersionType: miniappUint32(2),
					Order:       miniappInt64(-1),
					IsFromOuter: miniappBool(false),
					AppDesc:     miniappString("历史小程序"),
				}},
				Status: miniappUint32(5),
			}, nil
		}}
		result, err := newMiniappService(t, core, true).GetRecord(ctx)
		if err != nil {
			t.Fatalf("GetRecord() error = %v", err)
		}
		if result.GetResult() == nil || result.GetStatus() != 5 || len(result.GetStarList()) != 1 || len(result.GetHistoryList()) != 1 {
			t.Fatalf("GetRecord() = %+v", result)
		}
		star := result.GetStarList()[0]
		if star.GetUsername() != "gh_star" || star.GetUpdateTime() != 1700000000 || star.GetVersionType() != 1 ||
			star.GetOrder() != 4294967297 || !star.GetIsFromOuter() || star.GetAppDesc() != "收藏小程序" {
			t.Fatalf("GetRecord() 收藏项 = %+v", star)
		}
		history := result.GetHistoryList()[0]
		if history.GetUsername() != "gh_history" || history.GetOrder() != -1 || history.GetAppDesc() != "历史小程序" {
			t.Fatalf("GetRecord() 历史项 = %+v", history)
		}
	})

	t.Run("AddRecord", func(t *testing.T) {
		core := &miniappCore{addRecord: func(ctx context.Context, username string) error {
			requireMiniappContext(t, ctx)
			if username != "gh_user" {
				t.Fatalf("AddRecord username = %q", username)
			}
			return nil
		}}
		if err := newMiniappService(t, core, true).AddRecord(ctx, "gh_user"); err != nil {
			t.Fatalf("AddRecord() error = %v", err)
		}
	})

	t.Run("GetUserOpenID", func(t *testing.T) {
		core := &miniappCore{getUserOpenID: func(ctx context.Context, appID, username string) (coreport.MiniappBizJSAPIGetUserOpenIDResult, error) {
			requireMiniappContext(t, ctx)
			if appID != "app" || username != "gh_user" {
				t.Fatalf("GetUserOpenID 参数 = %q %q", appID, username)
			}
			return coreport.MiniappBizJSAPIGetUserOpenIDResult{
				BaseResponse:   miniappBase(0),
				OpenID:         miniappString("openid"),
				Nickname:       miniappString("昵称"),
				AvatarURL:      miniappString("https://example.invalid/avatar.png"),
				Signature:      miniappString("签名"),
				FriendRelation: miniappUint32(3),
			}, nil
		}}
		result, err := newMiniappService(t, core, true).GetUserOpenID(ctx, "app", "gh_user")
		if err != nil || result.GetOpenID() != "openid" || result.GetNickname() != "昵称" ||
			result.GetAvatarURL() != "https://example.invalid/avatar.png" || result.GetSignature() != "签名" ||
			result.GetFriendRelation() != 3 {
			t.Fatalf("GetUserOpenID() = (%+v, %v)", result, err)
		}
	})
}

// TestRecordRejectsInvalidArguments 验证使用记录与 OpenID 输入在调用 Core 前检查
func TestRecordRejectsInvalidArguments(t *testing.T) {
	core := &miniappCore{}
	service := newMiniappService(t, core, true)
	ctx := t.Context()
	for _, test := range []struct {
		name string       // 用例名称
		call func() error // 业务调用
	}{
		{name: "AddRecord 空用户名", call: func() error { return service.AddRecord(ctx, " ") }},
		{name: "GetUserOpenID 空应用", call: func() error { _, err := service.GetUserOpenID(ctx, "", "gh_user"); return err }},
		{name: "GetUserOpenID 空用户名", call: func() error { _, err := service.GetUserOpenID(ctx, "app", ""); return err }},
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

// TestRecordRejectsMalformedResults 验证使用记录失败与空条目不会被静默忽略
func TestRecordRejectsMalformedResults(t *testing.T) {
	ctx := t.Context()
	for _, test := range []struct {
		name  string             // 用例名称
		setup func(*miniappCore) // 配置 Core 响应
		want  codes.Code         // 预期状态码
	}{
		{
			name: "基础状态缺失",
			setup: func(core *miniappCore) {
				core.getRecord = func(context.Context) (coreport.MiniappGetUsageRecordResult, error) {
					return coreport.MiniappGetUsageRecordResult{}, nil
				}
			},
			want: codes.Internal,
		},
		{
			name: "基础业务失败",
			setup: func(core *miniappCore) {
				core.getRecord = func(context.Context) (coreport.MiniappGetUsageRecordResult, error) {
					return coreport.MiniappGetUsageRecordResult{BaseResponse: miniappBase(4)}, nil
				}
			},
			want: codes.Unknown,
		},
		{
			name: "使用记录业务失败",
			setup: func(core *miniappCore) {
				core.getRecord = func(context.Context) (coreport.MiniappGetUsageRecordResult, error) {
					return coreport.MiniappGetUsageRecordResult{
						BaseResponse: miniappBase(0), Result: &coreport.MiniappResult{Code: 4, Error: "private"},
					}, nil
				}
			},
			want: codes.Unknown,
		},
		{
			name: "收藏列表空条目",
			setup: func(core *miniappCore) {
				core.getRecord = func(context.Context) (coreport.MiniappGetUsageRecordResult, error) {
					return coreport.MiniappGetUsageRecordResult{
						BaseResponse: miniappBase(0), StarList: []*coreport.MiniappUsageItem{nil},
					}, nil
				}
			},
			want: codes.Internal,
		},
		{
			name: "历史列表空条目",
			setup: func(core *miniappCore) {
				core.getRecord = func(context.Context) (coreport.MiniappGetUsageRecordResult, error) {
					return coreport.MiniappGetUsageRecordResult{
						BaseResponse: miniappBase(0), HistoryList: []*coreport.MiniappUsageItem{nil},
					}, nil
				}
			},
			want: codes.Internal,
		},
	} {
		t.Run(test.name, func(t *testing.T) {
			core := &miniappCore{}
			test.setup(core)
			service := newMiniappService(t, core, true)
			if _, err := service.GetRecord(ctx); status.Code(err) != test.want {
				t.Fatalf("错误 = %v, want %s", err, test.want)
			}
		})
	}
}
