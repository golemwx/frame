package miniapp

import (
	"context"
	"io"
	"testing"

	"github.com/golemwx/frame/internal/coreport"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

// TestAvatarMappings 验证随机头像、设置头像与上传头像的字段和来源映射
func TestAvatarMappings(t *testing.T) {
	ctx := miniappTestContext(t.Context())

	t.Run("GetRandomAvatar", func(t *testing.T) {
		core := &miniappCore{randomAvatar: func(ctx context.Context, appID string) (coreport.MiniappOAuthGetRandomAvatarResult, error) {
			requireMiniappContext(t, ctx)
			if appID != "app" {
				t.Fatalf("GetRandomAvatar appID = %q", appID)
			}
			return coreport.MiniappOAuthGetRandomAvatarResult{
				BaseResponse: miniappBase(0),
				Nickname:     miniappString("昵称"),
				AvatarURL:    miniappString("https://example.invalid/avatar.png"),
				FileKey:      miniappString("file-key"),
			}, nil
		}}
		result, err := newMiniappService(t, core, true).GetRandomAvatar(ctx, "app")
		if err != nil || result.GetNickname() != "昵称" || result.GetAvatarURL() != "https://example.invalid/avatar.png" ||
			result.GetFileKey() != "file-key" {
			t.Fatalf("GetRandomAvatar() = (%+v, %v)", result, err)
		}
	})

	t.Run("AddAvatar", func(t *testing.T) {
		core := &miniappCore{addAvatar: func(ctx context.Context, appID, nickname, fileKey string) error {
			requireMiniappContext(t, ctx)
			if appID != "app" || nickname != "昵称" || fileKey != "file-key" {
				t.Fatalf("AddAvatar 参数 = %q %q %q", appID, nickname, fileKey)
			}
			return nil
		}}
		if err := newMiniappService(t, core, true).AddAvatar(ctx, "app", "昵称", "file-key"); err != nil {
			t.Fatalf("AddAvatar() error = %v", err)
		}
	})

	t.Run("UploadAvatarImg", func(t *testing.T) {
		image := []byte("avatar-image")
		core := &miniappCore{uploadAvatar: func(ctx context.Context, appID string, source coreport.UploadSource) (coreport.MiniappOAuthAddAvatarImageResult, error) {
			requireMiniappContext(t, ctx)
			if appID != "app" || source.Name != "avatar" || source.Size != int64(len(image)) || source.URL != "" {
				t.Fatalf("UploadAvatarImg 来源 = appID=%q source=%+v", appID, source)
			}
			content, err := io.ReadAll(source.Reader)
			if err != nil || string(content) != string(image) {
				t.Fatalf("UploadAvatarImg 图片 = %q, err = %v", content, err)
			}
			return coreport.MiniappOAuthAddAvatarImageResult{
				BaseResponse: miniappBase(0),
				FileKey:      miniappString("avatar-key"),
				CDNURL:       miniappString("https://example.invalid/avatar.png"),
			}, nil
		}}
		result, err := newMiniappService(t, core, true).UploadAvatarImg(ctx, "app", image)
		if err != nil || result.GetFileKey() != "avatar-key" || result.GetCDNURL() != "https://example.invalid/avatar.png" {
			t.Fatalf("UploadAvatarImg() = (%+v, %v)", result, err)
		}
	})
}

// TestAvatarRejectsInvalidArguments 验证头像参数与空图片在调用 Core 前检查
func TestAvatarRejectsInvalidArguments(t *testing.T) {
	core := &miniappCore{}
	service := newMiniappService(t, core, true)
	ctx := t.Context()
	for _, test := range []struct {
		name string       // 用例名称
		call func() error // 业务调用
	}{
		{name: "GetRandomAvatar 空应用", call: func() error { _, err := service.GetRandomAvatar(ctx, ""); return err }},
		{name: "AddAvatar 空应用", call: func() error { return service.AddAvatar(ctx, "", "昵称", "key") }},
		{name: "AddAvatar 空昵称", call: func() error { return service.AddAvatar(ctx, "app", " ", "key") }},
		{name: "AddAvatar 空文件标识", call: func() error { return service.AddAvatar(ctx, "app", "昵称", "") }},
		{name: "UploadAvatarImg 空应用", call: func() error { _, err := service.UploadAvatarImg(ctx, "", []byte("image")); return err }},
		{name: "UploadAvatarImg 空图片", call: func() error { _, err := service.UploadAvatarImg(ctx, "app", nil); return err }},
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

// TestAvatarRejectsMalformedResults 验证基础状态缺失或失败不会伪装为头像成功
func TestAvatarRejectsMalformedResults(t *testing.T) {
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
				core.uploadAvatar = func(context.Context, string, coreport.UploadSource) (coreport.MiniappOAuthAddAvatarImageResult, error) {
					return coreport.MiniappOAuthAddAvatarImageResult{}, nil
				}
			},
			call: func(service *Service) error {
				_, err := service.UploadAvatarImg(ctx, "app", []byte("image"))
				return err
			},
			want: codes.Internal,
		},
		{
			name: "基础业务失败",
			setup: func(core *miniappCore) {
				core.randomAvatar = func(context.Context, string) (coreport.MiniappOAuthGetRandomAvatarResult, error) {
					return coreport.MiniappOAuthGetRandomAvatarResult{BaseResponse: miniappBase(3)}, nil
				}
			},
			call: func(service *Service) error { _, err := service.GetRandomAvatar(ctx, "app"); return err },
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

// TestUploadAvatarImgCancellation 验证头像上传的预取消和传输中取消路径
func TestUploadAvatarImgCancellation(t *testing.T) {
	core := &miniappCore{}
	service := newMiniappService(t, core, true)
	canceled, cancel := context.WithCancel(t.Context())
	cancel()
	if _, err := service.UploadAvatarImg(canceled, "app", []byte("image")); status.Code(err) != codes.Canceled {
		t.Fatalf("预取消错误 = %v, want Canceled", err)
	}
	if core.calls != 0 {
		t.Fatalf("预取消时调用了 Core %d 次", core.calls)
	}

	started := make(chan struct{})
	ctx, cancelUpload := context.WithCancel(miniappTestContext(t.Context()))
	defer cancelUpload()
	core.uploadAvatar = func(ctx context.Context, appID string, source coreport.UploadSource) (coreport.MiniappOAuthAddAvatarImageResult, error) {
		requireMiniappContext(t, ctx)
		if appID != "app" || source.Size != int64(len("image")) {
			t.Fatalf("上传参数 = appID=%q source=%+v", appID, source)
		}
		close(started)
		<-ctx.Done()
		return coreport.MiniappOAuthAddAvatarImageResult{}, ctx.Err()
	}
	go func() {
		<-started
		cancelUpload()
	}()
	if _, err := service.UploadAvatarImg(ctx, "app", []byte("image")); status.Code(err) != codes.Canceled {
		t.Fatalf("传输中取消错误 = %v, want Canceled", err)
	}
}
