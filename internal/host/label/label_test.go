package label

import (
	"context"
	"errors"
	"reflect"
	"testing"

	"github.com/golemwx/frame/internal/coreport"
	contacttype "github.com/golemwx/sdk/types/contact"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

// TestNewAndReadiness 验证依赖、账号就绪状态及取消处理
func TestNewAndReadiness(t *testing.T) {
	core := &labelCore{}
	state := &labelState{ready: true}
	service, err := New(Dependencies{Core: core, State: state})
	if err != nil {
		t.Fatalf("New() error = %v", err)
	}
	if _, err := New(Dependencies{}); status.Code(err) != codes.InvalidArgument {
		t.Fatalf("New(empty) error = %v, want InvalidArgument", err)
	}

	called := false
	core.list = func(context.Context) (coreport.LabelGetContactListResult, error) {
		called = true
		return coreport.LabelGetContactListResult{}, nil
	}
	state.ready = false
	if _, err := service.List(t.Context()); status.Code(err) != codes.FailedPrecondition {
		t.Fatalf("List(unready) error = %v, want FailedPrecondition", err)
	}
	if called {
		t.Fatal("未就绪时调用了 Core")
	}

	state.ready = true
	ctx, cancel := context.WithCancel(t.Context())
	cancel()
	if err := service.Delete(ctx, []uint32{1}); status.Code(err) != codes.Canceled {
		t.Fatalf("Delete(canceled) error = %v, want Canceled", err)
	}
}

// TestLabelMappings 验证五项 SDK 标签能力的参数与结果映射
func TestLabelMappings(t *testing.T) {
	core := &labelCore{
		list: func(context.Context) (coreport.LabelGetContactListResult, error) {
			return coreport.LabelGetContactListResult{
				BaseResponse: labelBase(0), Count: labelUint32Pointer(2),
				List: []*coreport.LabelPair{
					{Name: labelStringPointer("同事"), ID: labelUint32Pointer(1)},
					{Name: labelStringPointer("朋友"), ID: labelUint32Pointer(2)},
				},
			}, nil
		},
		add: func(_ context.Context, name string) (coreport.LabelAddContactResult, error) {
			if name != "同事" {
				t.Fatalf("Add name = %q", name)
			}
			return coreport.LabelAddContactResult{
				BaseResponse: labelBase(0), Count: labelUint32Pointer(1),
				List: &coreport.LabelPair{Name: labelStringPointer("同事"), ID: labelUint32Pointer(3)},
			}, nil
		},
		delete: func(_ context.Context, ids []uint32) (coreport.LabelDeleteContactResult, error) {
			if !reflect.DeepEqual(ids, []uint32{1, 2}) {
				t.Fatalf("Delete ids = %v", ids)
			}
			return coreport.LabelDeleteContactResult{BaseResponse: labelBase(0)}, nil
		},
		update: func(_ context.Context, id uint32, name string) (coreport.LabelUpdateContactResult, error) {
			if id != 2 || name != "朋友改名" {
				t.Fatalf("Update args = %d %q", id, name)
			}
			return coreport.LabelUpdateContactResult{BaseResponse: labelBase(0)}, nil
		},
		modifyContactLabels: func(_ context.Context, usernames []string, ids []uint32) (coreport.LabelModifyContactListResult, error) {
			if !reflect.DeepEqual(usernames, []string{"alice", "bob"}) || ids == nil || len(ids) != 0 {
				t.Fatalf("ModifyContactLabels args = %v %v", usernames, ids)
			}
			return coreport.LabelModifyContactListResult{BaseResponse: labelBase(0)}, nil
		},
	}
	service, err := New(Dependencies{Core: core, State: &labelState{ready: true}})
	if err != nil {
		t.Fatal(err)
	}

	labels, err := service.List(t.Context())
	if err != nil || len(labels) != 2 || labels[0].GetID() != 1 || labels[1].GetName() != "朋友" {
		t.Fatalf("List() = (%v, %v)", labels, err)
	}
	created, err := service.Add(t.Context(), "同事")
	if err != nil || created.GetID() != 3 || created.GetName() != "同事" {
		t.Fatalf("Add() = (%v, %v)", created, err)
	}
	if err := service.Delete(t.Context(), []uint32{1, 2}); err != nil {
		t.Fatalf("Delete() error = %v", err)
	}
	if err := service.Update(t.Context(), 2, "朋友改名"); err != nil {
		t.Fatalf("Update() error = %v", err)
	}
	if err := service.ModifyContactLabels(t.Context(), []string{"alice", "bob"}, nil); err != nil {
		t.Fatalf("ModifyContactLabels(clear) error = %v", err)
	}
}

// TestLabelRejectsInvalidAndMalformedResults 验证标签参数与 Core 业务状态不会伪装为成功
func TestLabelRejectsInvalidAndMalformedResults(t *testing.T) {
	core := &labelCore{}
	service, err := New(Dependencies{Core: core, State: &labelState{ready: true}})
	if err != nil {
		t.Fatal(err)
	}
	for _, test := range []struct {
		name string
		call func() error
	}{
		{name: "空白标签名称", call: func() error { _, err := service.Add(t.Context(), " "); return err }},
		{name: "空删除列表", call: func() error { return service.Delete(t.Context(), nil) }},
		{name: "零标签 ID", call: func() error { return service.Update(t.Context(), 0, "标签") }},
		{name: "空联系人列表", call: func() error { return service.ModifyContactLabels(t.Context(), nil, []uint32{}) }},
	} {
		t.Run(test.name, func(t *testing.T) {
			if err := test.call(); status.Code(err) != codes.InvalidArgument {
				t.Fatalf("参数错误 = %v, want InvalidArgument", err)
			}
		})
	}

	core.list = func(context.Context) (coreport.LabelGetContactListResult, error) {
		return coreport.LabelGetContactListResult{BaseResponse: labelBase(0), Count: labelUint32Pointer(1)}, nil
	}
	if _, err := service.List(t.Context()); status.Code(err) != codes.Internal {
		t.Fatalf("List(count mismatch) error = %v, want Internal", err)
	}
	core.add = func(context.Context, string) (coreport.LabelAddContactResult, error) {
		return coreport.LabelAddContactResult{BaseResponse: labelBase(0)}, nil
	}
	if _, err := service.Add(t.Context(), "标签"); status.Code(err) != codes.Internal {
		t.Fatalf("Add(missing label) error = %v, want Internal", err)
	}
	core.delete = func(context.Context, []uint32) (coreport.LabelDeleteContactResult, error) {
		return coreport.LabelDeleteContactResult{BaseResponse: labelBase(5)}, nil
	}
	if err := service.Delete(t.Context(), []uint32{1}); status.Code(err) != codes.Unknown {
		t.Fatalf("Delete(business failure) error = %v, want Unknown", err)
	}
	core.update = func(context.Context, uint32, string) (coreport.LabelUpdateContactResult, error) {
		return coreport.LabelUpdateContactResult{}, errors.New("transport")
	}
	if err := service.Update(t.Context(), 1, "标签"); status.Code(err) != codes.Internal {
		t.Fatalf("Update(transport error) = %v, want Internal", err)
	}
}

type labelCore struct {
	coreport.Label
	list                func(context.Context) (coreport.LabelGetContactListResult, error)
	add                 func(context.Context, string) (coreport.LabelAddContactResult, error)
	delete              func(context.Context, []uint32) (coreport.LabelDeleteContactResult, error)
	update              func(context.Context, uint32, string) (coreport.LabelUpdateContactResult, error)
	modifyContactLabels func(context.Context, []string, []uint32) (coreport.LabelModifyContactListResult, error)
}

// List 返回配置的人工标签列表
func (core *labelCore) List(ctx context.Context) (coreport.LabelGetContactListResult, error) {
	if core.list != nil {
		return core.list(ctx)
	}
	return coreport.LabelGetContactListResult{}, nil
}

// Add 返回配置的人工新建标签结果
func (core *labelCore) Add(ctx context.Context, name string) (coreport.LabelAddContactResult, error) {
	if core.add != nil {
		return core.add(ctx, name)
	}
	return coreport.LabelAddContactResult{}, nil
}

// Delete 返回配置的人工标签删除结果
func (core *labelCore) Delete(ctx context.Context, ids []uint32) (coreport.LabelDeleteContactResult, error) {
	if core.delete != nil {
		return core.delete(ctx, ids)
	}
	return coreport.LabelDeleteContactResult{}, nil
}

// Update 返回配置的人工标签更新结果
func (core *labelCore) Update(ctx context.Context, id uint32, name string) (coreport.LabelUpdateContactResult, error) {
	if core.update != nil {
		return core.update(ctx, id, name)
	}
	return coreport.LabelUpdateContactResult{}, nil
}

// ModifyContactLabels 返回配置的人工联系人标签修改结果
func (core *labelCore) ModifyContactLabels(ctx context.Context, usernames []string, ids []uint32) (coreport.LabelModifyContactListResult, error) {
	if core.modifyContactLabels != nil {
		return core.modifyContactLabels(ctx, usernames, ids)
	}
	return coreport.LabelModifyContactListResult{}, nil
}

type labelState struct {
	ready bool
}

// Account 返回人工运行账号
func (*labelState) Account() (*contacttype.Contact, error) {
	return &contacttype.Contact{Username: "self"}, nil
}

// Ready 返回当前测试指定的业务状态
func (state *labelState) Ready() bool { return state.ready }

// labelBase 创建基础标签响应
func labelBase(code int32) *coreport.BaseResponseData {
	return &coreport.BaseResponseData{Code: labelInt32Pointer(code)}
}

// labelInt32Pointer 创建有符号数值指针
func labelInt32Pointer(value int32) *int32 { return &value }

// labelUint32Pointer 创建无符号数值指针
func labelUint32Pointer(value uint32) *uint32 { return &value }

// labelStringPointer 创建字符串指针
func labelStringPointer(value string) *string { return &value }
