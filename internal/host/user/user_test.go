package user

import (
	"context"
	"io"
	"reflect"
	"testing"

	"github.com/golemwx/frame/internal/coreport"
	contacttype "github.com/golemwx/sdk/types/contact"
	usertype "github.com/golemwx/sdk/types/user"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

// userContextKey 是测试中用于核对上下文透传的私有键
type userContextKey struct{}

// userCall 保存一个待验证的 SDK 当前账号调用
type userCall struct {
	name string                      // 用例名称
	call func(context.Context) error // 执行调用并返回错误
}

// TestNewAndReadiness 验证依赖拒绝、全部方法就绪检查及上下文取消
func TestNewAndReadiness(t *testing.T) {
	core := &userCore{}
	service, err := New(Dependencies{Core: core, State: &userState{ready: true}})
	if err != nil {
		t.Fatalf("New() error = %v", err)
	}
	if service == nil {
		t.Fatal("New() 返回空服务")
	}

	var nilCore *userCore
	var nilState *userState
	for _, test := range []struct {
		name string       // 用例名称
		deps Dependencies // 待检查依赖
	}{
		{name: "空依赖"},
		{name: "空 Core", deps: Dependencies{State: &userState{ready: true}}},
		{name: "空 State", deps: Dependencies{Core: core}},
		{name: "typed nil Core", deps: Dependencies{Core: nilCore, State: &userState{ready: true}}},
		{name: "typed nil State", deps: Dependencies{Core: core, State: nilState}},
	} {
		t.Run(test.name, func(t *testing.T) {
			got, err := New(test.deps)
			if got != nil || status.Code(err) != codes.InvalidArgument {
				t.Fatalf("New() = (%v, %v)，期望 InvalidArgument", got, err)
			}
		})
	}

	unreadyCore := &userCore{}
	unready, err := New(Dependencies{Core: unreadyCore, State: &userState{ready: false}})
	if err != nil {
		t.Fatal(err)
	}
	for _, call := range userOperations(unready) {
		t.Run("未就绪 "+call.name, func(t *testing.T) {
			if err := call.call(t.Context()); status.Code(err) != codes.FailedPrecondition {
				t.Fatalf("%s 未就绪错误 = %v，期望 FailedPrecondition", call.name, err)
			}
		})
	}
	if unreadyCore.calls != 0 {
		t.Fatalf("未就绪时调用了 Core %d 次", unreadyCore.calls)
	}

	readyCore := &userCore{}
	ready, err := New(Dependencies{Core: readyCore, State: &userState{ready: true}})
	if err != nil {
		t.Fatal(err)
	}
	for _, call := range userOperations(ready) {
		t.Run("取消 "+call.name, func(t *testing.T) {
			ctx, cancel := context.WithCancel(t.Context())
			cancel()
			if err := call.call(ctx); status.Code(err) != codes.Canceled {
				t.Fatalf("%s 取消错误 = %v，期望 Canceled", call.name, err)
			}
		})
		t.Run("空上下文 "+call.name, func(t *testing.T) {
			if err := call.call(nil); status.Code(err) != codes.InvalidArgument {
				t.Fatalf("%s 空上下文错误 = %v，期望 InvalidArgument", call.name, err)
			}
		})
	}
	if readyCore.calls != 0 {
		t.Fatalf("上下文无效时调用了 Core %d 次", readyCore.calls)
	}

	if _, err := ready.UpdateProfile(t.Context(), nil); status.Code(err) != codes.InvalidArgument {
		t.Fatalf("UpdateProfile(nil) error = %v，期望 InvalidArgument", err)
	}
	if readyCore.calls != 0 {
		t.Fatal("空资料参数调用了 Core")
	}
}

// TestUserMappings 验证九个 SDK 方法的参数、上下文及结果字段映射
func TestUserMappings(t *testing.T) {
	ctx := context.WithValue(t.Context(), userContextKey{}, "trace")
	avatar := []byte{1, 2}
	qrData := []byte{4, 5}
	var updated coreport.UserUpdateProfileParam
	var uploaded []byte
	var uploadedSize int64
	var qrStyle uint32
	var privacyFunction, privacyValue int32
	var alias string
	var deviceUUID string
	var motionDeviceID, motionDeviceType string
	var motionStepCount int64
	core := &userCore{
		getProfile: func(gotCtx context.Context) (coreport.UserGetProfileResult, error) {
			checkContext(t, gotCtx, "GetProfile")
			return coreport.UserGetProfileResult{
				BaseResponse: userBase(0),
				UserInfo: &coreport.UserRecord{
					UserName:     &coreport.StringValue{Value: "wxid_self"},
					NickName:     &coreport.StringValue{Value: "阿祖"},
					Alias:        userPointer("wxid_alias"),
					Email:        &coreport.StringValue{Value: "a@example.com"},
					Mobile:       &coreport.StringValue{Value: "12345678901"},
					Gender:       userPointer(int32(1)),
					Country:      userPointer("CN"),
					Province:     userPointer("广东"),
					City:         userPointer("深圳"),
					Signature:    userPointer("签名"),
					AvatarBuffer: avatar,
				},
				UserInfoExt: &coreport.UserExtendRecord{
					BigAvatarURL:   userPointer("https://example.invalid/big"),
					SmallAvatarURL: userPointer("https://example.invalid/small"),
				},
			}, nil
		},
		updateProfile: func(gotCtx context.Context, params coreport.UserUpdateProfileParam) (coreport.UserOperateResult, error) {
			checkContext(t, gotCtx, "UpdateProfile")
			updated = params
			return userOperateSuccess(), nil
		},
		uploadAvatar: func(gotCtx context.Context, source coreport.UploadSource) (coreport.UserUploadAvatarResult, error) {
			checkContext(t, gotCtx, "UploadAvatar")
			data, err := io.ReadAll(source.Reader)
			if err != nil {
				return coreport.UserUploadAvatarResult{}, err
			}
			uploaded = data
			uploadedSize = source.Size
			return coreport.UserUploadAvatarResult{
				BaseResponse: userBase(0), Size: userPointer(uint32(5)), Offset: userPointer(uint32(5)),
				FinalMD5: userPointer("md5"), BigAvatarURL: userPointer("https://example.invalid/big"),
				SmallAvatarURL: userPointer("https://example.invalid/small"),
			}, nil
		},
		getQRCode: func(gotCtx context.Context, style uint32) (coreport.UserGetQRCodeResult, error) {
			checkContext(t, gotCtx, "GetQRCode")
			qrStyle = style
			return coreport.UserGetQRCodeResult{
				BaseResponse: userBase(0), QRCodeBuffer: &coreport.BufferData{Size: userPointer(uint32(2)), Data: qrData},
				Style: userPointer(uint32(3)), FooterWording: userPointer("底部文字"),
				RevokeQRCodeID: userPointer("revoke-id"), RevokeQRCodeWording: userPointer("已撤销"),
			}, nil
		},
		setPrivacy: func(gotCtx context.Context, function, value int32) (coreport.UserOperateResult, error) {
			checkContext(t, gotCtx, "SetPrivacy")
			privacyFunction, privacyValue = function, value
			return userOperateSuccess(), nil
		},
		setAlias: func(gotCtx context.Context, gotAlias string) (coreport.UserGeneralSetResult, error) {
			checkContext(t, gotCtx, "SetAlias")
			alias = gotAlias
			return coreport.UserGeneralSetResult{BaseResponse: userBase(0)}, nil
		},
		getSafetyInfo: func(gotCtx context.Context) (coreport.UserGetSafetyInfoResult, error) {
			checkContext(t, gotCtx, "GetSafetyInfo")
			return coreport.UserGetSafetyInfoResult{
				BaseResponse: userBase(0),
				Info: &coreport.UserSafetyInfo{
					DeviceList: []*coreport.UserSafetyDevice{{
						UUID: userPointer("device-uuid"), DeviceName: userPointer("电脑"),
						DeviceType: userPointer("Windows"), LastTime: userPointer(uint64(1700000000)),
					}},
					HasVoice: userPointer(true), SwitchVoice: userPointer(false),
					HasFace: userPointer(true), SwitchFace: userPointer(true), HasPassword: userPointer(true),
				},
			}, nil
		},
		delSafeDevice: func(gotCtx context.Context, uuid string) (coreport.UserDeleteSafeDeviceResult, error) {
			checkContext(t, gotCtx, "DelSafeDevice")
			deviceUUID = uuid
			return coreport.UserDeleteSafeDeviceResult{BaseResponse: userBase(0), RestCount: userPointer(uint64(2))}, nil
		},
		reportMotion: func(gotCtx context.Context, deviceID, deviceType string, stepCount int64) (coreport.UserUploadDeviceStepResult, error) {
			checkContext(t, gotCtx, "ReportMotion")
			motionDeviceID, motionDeviceType, motionStepCount = deviceID, deviceType, stepCount
			return coreport.UserUploadDeviceStepResult{
				BaseResponse: userBase(0),
				DeviceInfo: &coreport.UserSportDeviceInfo{
					BundleID: userPointer("com.tencent.xin"), AppName: userPointer("WeChat"),
					StepCount: userPointer(uint32(100)), IsAppleWatch: userPointer(true),
					IsWhiteList: userPointer(false), IsLocalIphone: userPointer(true),
				},
			}, nil
		},
	}
	service, err := New(Dependencies{Core: core, State: &userState{ready: true}})
	if err != nil {
		t.Fatal(err)
	}

	profileResult, err := service.GetProfile(ctx)
	if err != nil {
		t.Fatalf("GetProfile() error = %v", err)
	}
	profile := profileResult.GetProfile()
	if profile.GetUsername() != "wxid_self" || profile.GetNickname() != "阿祖" || profile.GetAlias() != "wxid_alias" ||
		profile.GetEmail() != "a@example.com" || profile.GetMobile() != "12345678901" || profile.GetGender() != 1 ||
		profile.GetCountry() != "CN" || profile.GetProvince() != "广东" || profile.GetCity() != "深圳" ||
		profile.GetSignature() != "签名" || profile.GetBigAvatarURL() != "https://example.invalid/big" ||
		profile.GetSmallAvatarURL() != "https://example.invalid/small" || !reflect.DeepEqual(profile.GetAvatarData(), []byte{1, 2}) {
		t.Fatalf("GetProfile() = %v", profile)
	}
	profile.AvatarData[0] = 9
	if avatar[0] != 1 {
		t.Fatal("GetProfile 返回头像与 Core 响应共享底层数据")
	}

	updateParams := &usertype.UpdateProfileParams{
		Nickname: userPointer("新昵称"), Gender: userPointer(int32(0)), Country: userPointer(""),
		Province: userPointer("广东"), City: userPointer("深圳"), Signature: userPointer(""),
	}
	updatedResult, err := service.UpdateProfile(ctx, updateParams)
	if err != nil || updatedResult.GetCode() != 0 || updatedResult.GetCount() != 1 || !reflect.DeepEqual(updatedResult.GetCodes(), []int32{0}) {
		t.Fatalf("UpdateProfile() = (%v, %v)", updatedResult, err)
	}
	if updated.Nickname == nil || *updated.Nickname != "新昵称" || updated.Gender == nil || *updated.Gender != 0 ||
		updated.Country == nil || *updated.Country != "" || updated.Province == nil || *updated.Province != "广东" ||
		updated.City == nil || *updated.City != "深圳" || updated.Signature == nil || *updated.Signature != "" {
		t.Fatalf("UpdateProfile 参数映射 = %+v", updated)
	}
	*updateParams.Nickname = "外部修改"
	if *updated.Nickname != "新昵称" {
		t.Fatal("UpdateProfile 参数与 SDK 请求共享字段指针")
	}

	avatarResult, err := service.UploadAvatar(ctx, []byte("image"))
	if err != nil || avatarResult.GetSize() != 5 || avatarResult.GetOffset() != 5 ||
		avatarResult.GetFinalMD5() != "md5" || avatarResult.GetBigAvatarURL() != "https://example.invalid/big" ||
		avatarResult.GetSmallAvatarURL() != "https://example.invalid/small" {
		t.Fatalf("UploadAvatar() = (%v, %v)", avatarResult, err)
	}
	if string(uploaded) != "image" || uploadedSize != 5 {
		t.Fatalf("UploadAvatar 参数 = %q size=%d", uploaded, uploadedSize)
	}

	qrcodeResult, err := service.GetQRCode(ctx, 7)
	if err != nil || qrStyle != 7 || qrcodeResult.GetStyle() != 3 || qrcodeResult.GetFooterWording() != "底部文字" ||
		qrcodeResult.GetRevokeQRCodeID() != "revoke-id" || qrcodeResult.GetRevokeQRCodeWording() != "已撤销" ||
		!reflect.DeepEqual(qrcodeResult.GetImage(), []byte{4, 5}) {
		t.Fatalf("GetQRCode() = (%v, %v)", qrcodeResult, err)
	}
	qrcodeResult.Image[0] = 9
	if qrData[0] != 4 {
		t.Fatal("GetQRCode 返回图片与 Core 响应共享底层数据")
	}

	privacyResult, err := service.SetPrivacy(ctx, 12, 0)
	if err != nil || privacyResult.GetCode() != 0 || privacyResult.GetCount() != 1 || privacyFunction != 12 || privacyValue != 0 {
		t.Fatalf("SetPrivacy() = (%v, %v)，参数=(%d,%d)", privacyResult, err, privacyFunction, privacyValue)
	}
	if result, err := service.SetAlias(ctx, "wxid_new"); err != nil || result == nil || alias != "wxid_new" {
		t.Fatalf("SetAlias() = (%v, %v)，参数=%q", result, err, alias)
	}

	safetyResult, err := service.GetSafetyInfo(ctx)
	if err != nil {
		t.Fatalf("GetSafetyInfo() error = %v", err)
	}
	safety := safetyResult.GetInfo()
	if safety == nil || len(safety.GetDevices()) != 1 || safety.GetDevices()[0].GetUUID() != "device-uuid" ||
		safety.GetDevices()[0].GetDeviceName() != "电脑" || safety.GetDevices()[0].GetDeviceType() != "Windows" ||
		safety.GetDevices()[0].GetLastTime() != 1700000000 || !safety.GetHasVoice() || safety.GetSwitchVoice() ||
		!safety.GetHasFace() || !safety.GetSwitchFace() || !safety.GetHasPassword() {
		t.Fatalf("GetSafetyInfo() = %v", safetyResult)
	}

	deleteResult, err := service.DelSafeDevice(ctx, "device-uuid")
	if err != nil || deleteResult.GetRestCount() != 2 || deviceUUID != "device-uuid" {
		t.Fatalf("DelSafeDevice() = (%v, %v)，参数=%q", deleteResult, err, deviceUUID)
	}

	motionResult, err := service.ReportMotion(ctx, "device", "phone", 0)
	if err != nil || motionDeviceID != "device" || motionDeviceType != "phone" || motionStepCount != 0 {
		t.Fatalf("ReportMotion() = (%v, %v)，参数=(%q,%q,%d)", motionResult, err, motionDeviceID, motionDeviceType, motionStepCount)
	}
	deviceInfo := motionResult.GetDeviceInfo()
	if deviceInfo == nil || deviceInfo.GetBundleID() != "com.tencent.xin" || deviceInfo.GetAppName() != "WeChat" ||
		deviceInfo.GetStepCount() != 100 || !deviceInfo.GetIsAppleWatch() || deviceInfo.GetIsWhiteList() || !deviceInfo.GetIsLocalIphone() {
		t.Fatalf("ReportMotion() = %v", motionResult)
	}
}

// TestUploadAvatarCancellation 验证上传上下文取消会传给 Core 并映射为 Canceled
func TestUploadAvatarCancellation(t *testing.T) {
	ctx, cancel := context.WithCancel(t.Context())
	defer cancel()
	core := &userCore{
		uploadAvatar: func(gotCtx context.Context, source coreport.UploadSource) (coreport.UserUploadAvatarResult, error) {
			if _, err := io.ReadAll(source.Reader); err != nil {
				return coreport.UserUploadAvatarResult{}, err
			}
			cancel()
			<-gotCtx.Done()
			return coreport.UserUploadAvatarResult{}, gotCtx.Err()
		},
	}
	service, err := New(Dependencies{Core: core, State: &userState{ready: true}})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := service.UploadAvatar(ctx, []byte("image")); status.Code(err) != codes.Canceled {
		t.Fatalf("UploadAvatar(canceled) error = %v，期望 Canceled", err)
	}
	if core.calls != 1 {
		t.Fatalf("UploadAvatar 调用 Core 次数 = %d", core.calls)
	}
}

// TestUserPropagatesCoreErrors 验证全部方法通过公共状态映射保留 Core 错误
func TestUserPropagatesCoreErrors(t *testing.T) {
	businessError := &coreport.Error{Kind: coreport.ErrorBusiness, Code: -1}
	core := &userCore{
		getProfile: func(context.Context) (coreport.UserGetProfileResult, error) {
			return coreport.UserGetProfileResult{}, businessError
		},
		updateProfile: func(context.Context, coreport.UserUpdateProfileParam) (coreport.UserOperateResult, error) {
			return coreport.UserOperateResult{}, businessError
		},
		uploadAvatar: func(context.Context, coreport.UploadSource) (coreport.UserUploadAvatarResult, error) {
			return coreport.UserUploadAvatarResult{}, businessError
		},
		getQRCode: func(context.Context, uint32) (coreport.UserGetQRCodeResult, error) {
			return coreport.UserGetQRCodeResult{}, businessError
		},
		setPrivacy: func(context.Context, int32, int32) (coreport.UserOperateResult, error) {
			return coreport.UserOperateResult{}, businessError
		},
		setAlias: func(context.Context, string) (coreport.UserGeneralSetResult, error) {
			return coreport.UserGeneralSetResult{}, businessError
		},
		getSafetyInfo: func(context.Context) (coreport.UserGetSafetyInfoResult, error) {
			return coreport.UserGetSafetyInfoResult{}, businessError
		},
		delSafeDevice: func(context.Context, string) (coreport.UserDeleteSafeDeviceResult, error) {
			return coreport.UserDeleteSafeDeviceResult{}, businessError
		},
		reportMotion: func(context.Context, string, string, int64) (coreport.UserUploadDeviceStepResult, error) {
			return coreport.UserUploadDeviceStepResult{}, businessError
		},
	}
	service, err := New(Dependencies{Core: core, State: &userState{ready: true}})
	if err != nil {
		t.Fatal(err)
	}
	for _, call := range userOperations(service) {
		t.Run(call.name, func(t *testing.T) {
			if err := call.call(t.Context()); status.Code(err) != codes.Unknown {
				t.Fatalf("%s Core 错误 = %v，期望 Unknown", call.name, err)
			}
		})
	}
	if core.calls != 9 {
		t.Fatalf("Core 调用次数 = %d，期望 9", core.calls)
	}
}

// TestUserRejectsMalformedResults 验证缺失或失败的 Core 结果不会伪装为成功
func TestUserRejectsMalformedResults(t *testing.T) {
	core := &userCore{}
	service, err := New(Dependencies{Core: core, State: &userState{ready: true}})
	if err != nil {
		t.Fatal(err)
	}

	core.getProfile = func(context.Context) (coreport.UserGetProfileResult, error) {
		return coreport.UserGetProfileResult{}, nil
	}
	if _, err := service.GetProfile(t.Context()); status.Code(err) != codes.Internal {
		t.Fatalf("GetProfile(missing status) error = %v，期望 Internal", err)
	}
	core.getProfile = func(context.Context) (coreport.UserGetProfileResult, error) {
		return coreport.UserGetProfileResult{BaseResponse: userBase(4)}, nil
	}
	if _, err := service.GetProfile(t.Context()); status.Code(err) != codes.Unknown {
		t.Fatalf("GetProfile(business failure) error = %v，期望 Unknown", err)
	}
	core.getProfile = func(context.Context) (coreport.UserGetProfileResult, error) {
		return coreport.UserGetProfileResult{BaseResponse: userBase(0)}, nil
	}
	if _, err := service.GetProfile(t.Context()); status.Code(err) != codes.Internal {
		t.Fatalf("GetProfile(missing user info) error = %v，期望 Internal", err)
	}

	core.updateProfile = func(context.Context, coreport.UserUpdateProfileParam) (coreport.UserOperateResult, error) {
		return coreport.UserOperateResult{}, nil
	}
	if _, err := service.UpdateProfile(t.Context(), &usertype.UpdateProfileParams{}); status.Code(err) != codes.Internal {
		t.Fatalf("UpdateProfile(missing status) error = %v，期望 Internal", err)
	}
	core.updateProfile = func(context.Context, coreport.UserUpdateProfileParam) (coreport.UserOperateResult, error) {
		return coreport.UserOperateResult{Code: userPointer(int32(-1))}, nil
	}
	if _, err := service.UpdateProfile(t.Context(), &usertype.UpdateProfileParams{}); status.Code(err) != codes.Unknown {
		t.Fatalf("UpdateProfile(business failure) error = %v，期望 Unknown", err)
	}
	core.updateProfile = func(context.Context, coreport.UserUpdateProfileParam) (coreport.UserOperateResult, error) {
		return coreport.UserOperateResult{Code: userPointer(int32(0))}, nil
	}
	if _, err := service.UpdateProfile(t.Context(), &usertype.UpdateProfileParams{}); status.Code(err) != codes.Internal {
		t.Fatalf("UpdateProfile(missing details) error = %v，期望 Internal", err)
	}
	core.updateProfile = func(context.Context, coreport.UserUpdateProfileParam) (coreport.UserOperateResult, error) {
		return coreport.UserOperateResult{Code: userPointer(int32(0)), Result: &coreport.OperateDetails{Count: userPointer(uint32(0)), Codes: []int32{0}}}, nil
	}
	if _, err := service.UpdateProfile(t.Context(), &usertype.UpdateProfileParams{}); status.Code(err) != codes.Internal {
		t.Fatalf("UpdateProfile(invalid count) error = %v，期望 Internal", err)
	}
	core.updateProfile = func(context.Context, coreport.UserUpdateProfileParam) (coreport.UserOperateResult, error) {
		return coreport.UserOperateResult{Code: userPointer(int32(0)), Result: &coreport.OperateDetails{Count: userPointer(uint32(1)), Codes: []int32{-2}}}, nil
	}
	if _, err := service.UpdateProfile(t.Context(), &usertype.UpdateProfileParams{}); status.Code(err) != codes.Unknown {
		t.Fatalf("UpdateProfile(item failure) error = %v，期望 Unknown", err)
	}
	core.updateProfile = func(context.Context, coreport.UserUpdateProfileParam) (coreport.UserOperateResult, error) {
		return coreport.UserOperateResult{
			Code: userPointer(int32(0)),
			Result: &coreport.OperateDetails{
				Count: userPointer(uint32(1)), Codes: []int32{0}, Messages: []*coreport.OperateErrorMessage{nil},
			},
		}, nil
	}
	if _, err := service.UpdateProfile(t.Context(), &usertype.UpdateProfileParams{}); status.Code(err) != codes.Internal {
		t.Fatalf("UpdateProfile(nil message) error = %v，期望 Internal", err)
	}

	core.uploadAvatar = func(context.Context, coreport.UploadSource) (coreport.UserUploadAvatarResult, error) {
		return coreport.UserUploadAvatarResult{BaseResponse: userBase(0)}, nil
	}
	if _, err := service.UploadAvatar(t.Context(), []byte("image")); status.Code(err) != codes.Internal {
		t.Fatalf("UploadAvatar(missing progress) error = %v，期望 Internal", err)
	}
	core.uploadAvatar = func(context.Context, coreport.UploadSource) (coreport.UserUploadAvatarResult, error) {
		return coreport.UserUploadAvatarResult{BaseResponse: userBase(0), Size: userPointer(uint32(5))}, nil
	}
	if _, err := service.UploadAvatar(t.Context(), []byte("image")); status.Code(err) != codes.Internal {
		t.Fatalf("UploadAvatar(missing offset) error = %v，期望 Internal", err)
	}
	core.uploadAvatar = func(context.Context, coreport.UploadSource) (coreport.UserUploadAvatarResult, error) {
		return coreport.UserUploadAvatarResult{BaseResponse: userBase(2), Size: userPointer(uint32(5)), Offset: userPointer(uint32(5))}, nil
	}
	if _, err := service.UploadAvatar(t.Context(), []byte("image")); status.Code(err) != codes.Unknown {
		t.Fatalf("UploadAvatar(business failure) error = %v，期望 Unknown", err)
	}

	core.getQRCode = func(context.Context, uint32) (coreport.UserGetQRCodeResult, error) {
		return coreport.UserGetQRCodeResult{BaseResponse: userBase(0)}, nil
	}
	if _, err := service.GetQRCode(t.Context(), 0); status.Code(err) != codes.Internal {
		t.Fatalf("GetQRCode(missing buffer) error = %v，期望 Internal", err)
	}
	for _, image := range [][]byte{nil, {}} {
		core.getQRCode = func(context.Context, uint32) (coreport.UserGetQRCodeResult, error) {
			return coreport.UserGetQRCodeResult{
				BaseResponse: userBase(0),
				QRCodeBuffer: &coreport.BufferData{Data: image},
			}, nil
		}
		if _, err := service.GetQRCode(t.Context(), 0); status.Code(err) != codes.Internal {
			t.Fatalf("GetQRCode(empty image) error = %v，期望 Internal", err)
		}
	}

	core.setAlias = func(context.Context, string) (coreport.UserGeneralSetResult, error) {
		return coreport.UserGeneralSetResult{BaseResponse: userBase(1)}, nil
	}
	if _, err := service.SetAlias(t.Context(), "alias"); status.Code(err) != codes.Unknown {
		t.Fatalf("SetAlias(business failure) error = %v，期望 Unknown", err)
	}

	core.getSafetyInfo = func(context.Context) (coreport.UserGetSafetyInfoResult, error) {
		return coreport.UserGetSafetyInfoResult{BaseResponse: userBase(0)}, nil
	}
	if _, err := service.GetSafetyInfo(t.Context()); status.Code(err) != codes.Internal {
		t.Fatalf("GetSafetyInfo(missing info) error = %v，期望 Internal", err)
	}
	core.getSafetyInfo = func(context.Context) (coreport.UserGetSafetyInfoResult, error) {
		return coreport.UserGetSafetyInfoResult{BaseResponse: userBase(0), Info: &coreport.UserSafetyInfo{DeviceList: []*coreport.UserSafetyDevice{nil}}}, nil
	}
	if _, err := service.GetSafetyInfo(t.Context()); status.Code(err) != codes.Internal {
		t.Fatalf("GetSafetyInfo(nil device) error = %v，期望 Internal", err)
	}

	core.delSafeDevice = func(context.Context, string) (coreport.UserDeleteSafeDeviceResult, error) {
		return coreport.UserDeleteSafeDeviceResult{BaseResponse: userBase(0)}, nil
	}
	if _, err := service.DelSafeDevice(t.Context(), "device"); status.Code(err) != codes.Internal {
		t.Fatalf("DelSafeDevice(missing rest count) error = %v，期望 Internal", err)
	}

	core.reportMotion = func(context.Context, string, string, int64) (coreport.UserUploadDeviceStepResult, error) {
		return coreport.UserUploadDeviceStepResult{BaseResponse: userBase(0)}, nil
	}
	motion, err := service.ReportMotion(t.Context(), "device", "phone", 0)
	if err != nil || motion.GetDeviceInfo() != nil {
		t.Fatalf("ReportMotion(optional device info) = (%v, %v)", motion, err)
	}
	core.reportMotion = func(context.Context, string, string, int64) (coreport.UserUploadDeviceStepResult, error) {
		return coreport.UserUploadDeviceStepResult{BaseResponse: userBase(3)}, nil
	}
	if _, err := service.ReportMotion(t.Context(), "device", "phone", 0); status.Code(err) != codes.Unknown {
		t.Fatalf("ReportMotion(business failure) error = %v，期望 Unknown", err)
	}
}

// TestUserForwardsBusinessParameters 验证普通业务参数原样交给 Core 校验并保留错误
func TestUserForwardsBusinessParameters(t *testing.T) {
	businessError := &coreport.Error{Kind: coreport.ErrorBusiness, Code: -3}
	var updateParams coreport.UserUpdateProfileParam
	var privacyFunction, privacyValue int32
	var alias, uuid, deviceID, deviceType string
	var stepCount int64
	var uploadSize int64
	core := &userCore{
		updateProfile: func(_ context.Context, params coreport.UserUpdateProfileParam) (coreport.UserOperateResult, error) {
			updateParams = params
			return coreport.UserOperateResult{}, businessError
		},
		uploadAvatar: func(_ context.Context, source coreport.UploadSource) (coreport.UserUploadAvatarResult, error) {
			uploadSize = source.Size
			return coreport.UserUploadAvatarResult{}, businessError
		},
		setPrivacy: func(_ context.Context, function, value int32) (coreport.UserOperateResult, error) {
			privacyFunction, privacyValue = function, value
			return coreport.UserOperateResult{}, businessError
		},
		setAlias: func(_ context.Context, gotAlias string) (coreport.UserGeneralSetResult, error) {
			alias = gotAlias
			return coreport.UserGeneralSetResult{}, businessError
		},
		delSafeDevice: func(_ context.Context, gotUUID string) (coreport.UserDeleteSafeDeviceResult, error) {
			uuid = gotUUID
			return coreport.UserDeleteSafeDeviceResult{}, businessError
		},
		reportMotion: func(_ context.Context, gotDeviceID, gotDeviceType string, gotStepCount int64) (coreport.UserUploadDeviceStepResult, error) {
			deviceID, deviceType, stepCount = gotDeviceID, gotDeviceType, gotStepCount
			return coreport.UserUploadDeviceStepResult{}, businessError
		},
	}
	service, err := New(Dependencies{Core: core, State: &userState{ready: true}})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := service.UpdateProfile(t.Context(), &usertype.UpdateProfileParams{}); status.Code(err) != codes.Unknown {
		t.Fatalf("UpdateProfile(empty) error = %v，期望 Core 业务错误", err)
	}
	if updateParams.Nickname != nil || updateParams.Gender != nil || updateParams.Country != nil ||
		updateParams.Province != nil || updateParams.City != nil || updateParams.Signature != nil {
		t.Fatalf("UpdateProfile 未保留缺失字段: %+v", updateParams)
	}
	if _, err := service.UploadAvatar(t.Context(), nil); status.Code(err) != codes.Unknown || uploadSize != 0 {
		t.Fatalf("UploadAvatar(nil) error = %v，size=%d", err, uploadSize)
	}
	if _, err := service.SetPrivacy(t.Context(), 0, -1); status.Code(err) != codes.Unknown || privacyFunction != 0 || privacyValue != -1 {
		t.Fatalf("SetPrivacy(0,-1) error = %v，参数=(%d,%d)", err, privacyFunction, privacyValue)
	}
	if _, err := service.SetAlias(t.Context(), " "); status.Code(err) != codes.Unknown || alias != " " {
		t.Fatalf("SetAlias(blank) error = %v，参数=%q", err, alias)
	}
	if _, err := service.DelSafeDevice(t.Context(), ""); status.Code(err) != codes.Unknown || uuid != "" {
		t.Fatalf("DelSafeDevice(empty) error = %v，参数=%q", err, uuid)
	}
	if _, err := service.ReportMotion(t.Context(), "", "", -1); status.Code(err) != codes.Unknown ||
		deviceID != "" || deviceType != "" || stepCount != -1 {
		t.Fatalf("ReportMotion(invalid) error = %v，参数=(%q,%q,%d)", err, deviceID, deviceType, stepCount)
	}
}

// TestConvertOperateResultMessages 验证操作消息字段和切片副本映射
func TestConvertOperateResultMessages(t *testing.T) {
	sourceCodes := []int32{0}
	result, err := convertOperateResult(coreport.UserOperateResult{
		Code: userPointer(int32(0)),
		Result: &coreport.OperateDetails{
			Count: userPointer(uint32(1)), Codes: sourceCodes,
			Messages: []*coreport.OperateErrorMessage{{
				Title: userPointer("标题"), Content: userPointer("正文"),
			}},
		},
	})
	if err != nil || result.GetCount() != 1 || len(result.GetMessages()) != 1 ||
		result.GetMessages()[0].GetTitle() != "标题" || result.GetMessages()[0].GetContent() != "正文" {
		t.Fatalf("convertOperateResult() = (%v, %v)", result, err)
	}
	result.Codes[0] = 9
	if sourceCodes[0] != 0 {
		t.Fatal("convertOperateResult 结果码与 Core 响应共享底层数组")
	}
}

// userOperations 返回覆盖全部九个 SDK 能力的方法表
func userOperations(service *Service) []userCall {
	return []userCall{
		{name: "GetProfile", call: func(ctx context.Context) error {
			_, err := service.GetProfile(ctx)
			return err
		}},
		{name: "UpdateProfile", call: func(ctx context.Context) error {
			_, err := service.UpdateProfile(ctx, &usertype.UpdateProfileParams{Nickname: userPointer("新昵称")})
			return err
		}},
		{name: "UploadAvatar", call: func(ctx context.Context) error {
			_, err := service.UploadAvatar(ctx, []byte("image"))
			return err
		}},
		{name: "GetQRCode", call: func(ctx context.Context) error {
			_, err := service.GetQRCode(ctx, 1)
			return err
		}},
		{name: "SetPrivacy", call: func(ctx context.Context) error {
			_, err := service.SetPrivacy(ctx, 1, 0)
			return err
		}},
		{name: "SetAlias", call: func(ctx context.Context) error {
			_, err := service.SetAlias(ctx, "alias")
			return err
		}},
		{name: "GetSafetyInfo", call: func(ctx context.Context) error {
			_, err := service.GetSafetyInfo(ctx)
			return err
		}},
		{name: "DelSafeDevice", call: func(ctx context.Context) error {
			_, err := service.DelSafeDevice(ctx, "device")
			return err
		}},
		{name: "ReportMotion", call: func(ctx context.Context) error {
			_, err := service.ReportMotion(ctx, "device", "phone", 0)
			return err
		}},
	}
}

// checkContext 验证 Core 收到原始上下文
func checkContext(t *testing.T, ctx context.Context, method string) {
	t.Helper()
	if ctx == nil || ctx.Value(userContextKey{}) != "trace" {
		t.Fatalf("%s 未收到原始上下文: %v", method, ctx)
	}
}

// userOperateSuccess 创建 Core 单条成功操作结果
func userOperateSuccess() coreport.UserOperateResult {
	return coreport.UserOperateResult{
		Code:   userPointer(int32(0)),
		Result: &coreport.OperateDetails{Count: userPointer(uint32(1)), Codes: []int32{0}},
	}
}

// userBase 创建基础账号响应
func userBase(code int32) *coreport.BaseResponseData {
	return &coreport.BaseResponseData{Code: userPointer(code)}
}

// userPointer 创建指定值的指针
func userPointer[T any](value T) *T {
	return &value
}

// userCore 是人工控制返回值的 coreport.User 实现
type userCore struct {
	coreport.User
	calls         int                                                                                        // Core 调用次数
	getProfile    func(context.Context) (coreport.UserGetProfileResult, error)                               // GetProfile 人工回调
	updateProfile func(context.Context, coreport.UserUpdateProfileParam) (coreport.UserOperateResult, error) // UpdateProfile 人工回调
	uploadAvatar  func(context.Context, coreport.UploadSource) (coreport.UserUploadAvatarResult, error)      // UploadAvatar 人工回调
	getQRCode     func(context.Context, uint32) (coreport.UserGetQRCodeResult, error)                        // GetQRCode 人工回调
	setPrivacy    func(context.Context, int32, int32) (coreport.UserOperateResult, error)                    // SetPrivacy 人工回调
	setAlias      func(context.Context, string) (coreport.UserGeneralSetResult, error)                       // SetAlias 人工回调
	getSafetyInfo func(context.Context) (coreport.UserGetSafetyInfoResult, error)                            // GetSafetyInfo 人工回调
	delSafeDevice func(context.Context, string) (coreport.UserDeleteSafeDeviceResult, error)                 // DelSafeDevice 人工回调
	reportMotion  func(context.Context, string, string, int64) (coreport.UserUploadDeviceStepResult, error)  // ReportMotion 人工回调
}

// GetProfile 返回配置的人工当前账号资料
func (core *userCore) GetProfile(ctx context.Context) (coreport.UserGetProfileResult, error) {
	core.calls++
	if core.getProfile != nil {
		return core.getProfile(ctx)
	}
	return coreport.UserGetProfileResult{}, nil
}

// UpdateProfile 返回配置的人工资料修改结果
func (core *userCore) UpdateProfile(ctx context.Context, params coreport.UserUpdateProfileParam) (coreport.UserOperateResult, error) {
	core.calls++
	if core.updateProfile != nil {
		return core.updateProfile(ctx, params)
	}
	return coreport.UserOperateResult{}, nil
}

// UploadAvatar 返回配置的人工头像上传结果
func (core *userCore) UploadAvatar(ctx context.Context, source coreport.UploadSource) (coreport.UserUploadAvatarResult, error) {
	core.calls++
	if core.uploadAvatar != nil {
		return core.uploadAvatar(ctx, source)
	}
	return coreport.UserUploadAvatarResult{}, nil
}

// GetQRCode 返回配置的人工二维码结果
func (core *userCore) GetQRCode(ctx context.Context, style uint32) (coreport.UserGetQRCodeResult, error) {
	core.calls++
	if core.getQRCode != nil {
		return core.getQRCode(ctx, style)
	}
	return coreport.UserGetQRCodeResult{}, nil
}

// SetPrivacy 返回配置的人工隐私设置结果
func (core *userCore) SetPrivacy(ctx context.Context, function, value int32) (coreport.UserOperateResult, error) {
	core.calls++
	if core.setPrivacy != nil {
		return core.setPrivacy(ctx, function, value)
	}
	return coreport.UserOperateResult{}, nil
}

// SetAlias 返回配置的人工微信号设置结果
func (core *userCore) SetAlias(ctx context.Context, alias string) (coreport.UserGeneralSetResult, error) {
	core.calls++
	if core.setAlias != nil {
		return core.setAlias(ctx, alias)
	}
	return coreport.UserGeneralSetResult{}, nil
}

// GetSafetyInfo 返回配置的人工安全信息
func (core *userCore) GetSafetyInfo(ctx context.Context) (coreport.UserGetSafetyInfoResult, error) {
	core.calls++
	if core.getSafetyInfo != nil {
		return core.getSafetyInfo(ctx)
	}
	return coreport.UserGetSafetyInfoResult{}, nil
}

// DelSafeDevice 返回配置的人工安全设备删除结果
func (core *userCore) DelSafeDevice(ctx context.Context, uuid string) (coreport.UserDeleteSafeDeviceResult, error) {
	core.calls++
	if core.delSafeDevice != nil {
		return core.delSafeDevice(ctx, uuid)
	}
	return coreport.UserDeleteSafeDeviceResult{}, nil
}

// ReportMotion 返回配置的人工运动步数结果
func (core *userCore) ReportMotion(ctx context.Context, deviceID, deviceType string, stepCount int64) (coreport.UserUploadDeviceStepResult, error) {
	core.calls++
	if core.reportMotion != nil {
		return core.reportMotion(ctx, deviceID, deviceType, stepCount)
	}
	return coreport.UserUploadDeviceStepResult{}, nil
}

// userState 是人工控制就绪状态的 host.State 实现
type userState struct {
	ready bool // 当前测试业务是否就绪
}

// Account 返回人工运行账号
func (*userState) Account() (*contacttype.Contact, error) {
	return &contacttype.Contact{Username: "self"}, nil
}

// Ready 返回当前测试指定的业务状态
func (state *userState) Ready() bool { return state.ready }
