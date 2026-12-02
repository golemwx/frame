package favorite

import (
	"context"
	"reflect"
	"strings"
	"testing"

	"github.com/golemwx/frame/internal/coreport"
	contacttype "github.com/golemwx/sdk/types/contact"
	favoritetype "github.com/golemwx/sdk/types/favorite"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

// TestNewAndReadiness 验证依赖、账号就绪状态及取消处理
func TestNewAndReadiness(t *testing.T) {
	core := &favoriteCore{}
	state := &favoriteState{ready: true}
	service, err := New(Dependencies{Core: core, State: state})
	if err != nil {
		t.Fatalf("New() error = %v", err)
	}
	if _, err := New(Dependencies{}); status.Code(err) != codes.InvalidArgument {
		t.Fatalf("New(empty) error = %v, want InvalidArgument", err)
	}

	called := false
	core.getInfo = func(context.Context) (coreport.FavoriteGetInfoResult, error) {
		called = true
		return coreport.FavoriteGetInfoResult{}, nil
	}
	state.ready = false
	if _, err := service.GetInfo(t.Context()); status.Code(err) != codes.FailedPrecondition {
		t.Fatalf("GetInfo(unready) error = %v, want FailedPrecondition", err)
	}
	if called {
		t.Fatal("未就绪时调用了 Core")
	}

	state.ready = true
	ctx, cancel := context.WithCancel(t.Context())
	cancel()
	if _, err := service.Sync(ctx, nil); status.Code(err) != codes.Canceled {
		t.Fatalf("Sync(canceled) error = %v, want Canceled", err)
	}
}

// TestFavoriteMappings 验证收藏六项 SDK 能力的参数与结果映射
func TestFavoriteMappings(t *testing.T) {
	returnedKey := []byte{3, 4}
	core := &favoriteCore{
		getInfo: func(context.Context) (coreport.FavoriteGetInfoResult, error) {
			return coreport.FavoriteGetInfoResult{
				BaseResponse: favoriteBase(0), UsedSize: favoriteUint64Pointer(10), TotalSize: favoriteUint64Pointer(100),
				MaxFileSize: favoriteUint64Pointer(50), MaxAutoUploadSize: favoriteInt32Pointer(8),
				MaxAutoDownloadSize: favoriteInt32Pointer(9),
			}, nil
		},
		batchGetItems: func(_ context.Context, ids []int32) (coreport.FavoriteBatchGetItemResult, error) {
			if !reflect.DeepEqual(ids, []int32{7, 8}) {
				t.Fatalf("BatchGetItems ids = %v", ids)
			}
			return coreport.FavoriteBatchGetItemResult{
				BaseResponse: favoriteBase(0), Count: favoriteUint32Pointer(2),
				Objects: []*coreport.FavoriteObject{
					{
						ID: favoriteUint32Pointer(7), Status: favoriteInt32Pointer(2), Object: favoriteStringPointer("body"),
						Flag: favoriteUint32Pointer(5), UpdateTime: favoriteUint32Pointer(11), UpdateSequence: favoriteUint32Pointer(12),
					},
					{ID: favoriteUint32Pointer(8), Status: favoriteInt32Pointer(-3)},
				},
			}, nil
		},
		batchDelete: func(_ context.Context, ids []int32) (coreport.FavoriteBatchDeleteItemResult, error) {
			if !reflect.DeepEqual(ids, []int32{7, 8}) {
				t.Fatalf("BatchDelete ids = %v", ids)
			}
			return coreport.FavoriteBatchDeleteItemResult{
				BaseResponse: favoriteBase(0), Count: favoriteUint32Pointer(2), Results: []*coreport.FavoriteDeleteEntry{
					{Code: favoriteInt32Pointer(0), ID: favoriteUint32Pointer(7)},
					{Code: favoriteInt32Pointer(-3), ID: favoriteUint32Pointer(8)},
				},
			}, nil
		},
		sync: func(_ context.Context, key []byte) (coreport.FavoriteSyncResult, error) {
			if !reflect.DeepEqual(key, []byte{1, 2}) {
				t.Fatalf("Sync key = %v", key)
			}
			return coreport.FavoriteSyncResult{
				Items: []*coreport.FavoriteSyncItem{{
					ID: favoriteInt32Pointer(7), Type: favoriteInt32Pointer(3), Flag: favoriteUint32Pointer(4),
					UpdateTime: favoriteUint32Pointer(13), UpdateSequence: favoriteUint32Pointer(14),
				}}, Key: returnedKey, HasMore: true,
			}, nil
		},
		share: func(_ context.Context, receiver string, ids []uint32, scene uint32) (coreport.FavoriteShareResult, error) {
			if receiver != "alice" || !reflect.DeepEqual(ids, []uint32{7}) || scene != 2 {
				t.Fatalf("Share args = %q %v %d", receiver, ids, scene)
			}
			return coreport.FavoriteShareResult{
				BaseResponse: favoriteBase(0), URLCount: 1,
				URLList: []*coreport.StringValue{{Value: "https://example.invalid/favorite"}},
			}, nil
		},
		checkCDN: func(_ context.Context, items []coreport.FavoriteCDNItem) (coreport.FavoriteCheckCDNResult, error) {
			if len(items) != 1 || items[0].ID != "media" || items[0].IsThumb != 1 {
				t.Fatalf("CheckCDN items = %+v", items)
			}
			return coreport.FavoriteCheckCDNResult{
				BaseResponse: favoriteBase(0), Count: favoriteUint32Pointer(1), Result: []*coreport.FavoriteCDNEntry{{
					ID:         favoriteStringPointer("media"),
					Head256MD5: favoriteStringPointer("abcdef0123456789abcdef0123456789"), Size: favoriteUint32Pointer(32),
					URL: favoriteStringPointer("https://example.invalid/media"), AESKey: favoriteStringPointer("key"),
					EncryptVersion: favoriteInt32Pointer(1), MediaID: favoriteStringPointer("media-id"),
					Status: favoriteInt32Pointer(2), DataStatus: favoriteInt32Pointer(3),
				}},
			}, nil
		},
	}
	service, err := New(Dependencies{Core: core, State: &favoriteState{ready: true}})
	if err != nil {
		t.Fatal(err)
	}

	info, err := service.GetInfo(t.Context())
	if err != nil || info.GetUsedSize() != 10 || info.GetTotalSize() != 100 || info.GetMaxFileSize() != 50 || info.GetMaxAutoUploadSize() != 8 || info.GetMaxAutoDownloadSize() != 9 {
		t.Fatalf("GetInfo() = (%v, %v)", info, err)
	}
	items, err := service.BatchGetItems(t.Context(), []int32{7, 8})
	if err != nil || len(items.GetItems()) != 2 || items.GetItems()[0].GetID() != 7 || items.GetItems()[0].GetObject() != "body" || items.GetItems()[0].GetUpdateSequence() != 12 || items.GetItems()[1].GetID() != 8 || items.GetItems()[1].GetStatus() != -3 {
		t.Fatalf("BatchGetItems() = (%v, %v)", items, err)
	}
	deleted, err := service.BatchDelete(t.Context(), []int32{7, 8})
	if err != nil || len(deleted.GetResults()) != 2 || deleted.GetResults()[1].GetCode() != -3 || deleted.GetResults()[1].GetID() != 8 {
		t.Fatalf("BatchDelete() = (%v, %v)", deleted, err)
	}
	key := []byte{1, 2}
	synced, err := service.Sync(t.Context(), key)
	if err != nil || len(synced.GetItems()) != 1 || synced.GetItems()[0].GetUpdateTime() != 13 || !synced.GetHasMore() {
		t.Fatalf("Sync() = (%v, %v)", synced, err)
	}
	synced.Key[0] = 9
	if key[0] != 1 || returnedKey[0] != 3 {
		t.Fatal("Sync 返回游标与 Core 或输入游标共享底层数据")
	}
	shared, err := service.Share(t.Context(), "alice", []uint32{7}, 2)
	if err != nil || len(shared.GetUrls()) != 1 || shared.GetUrls()[0] != "https://example.invalid/favorite" {
		t.Fatalf("Share() = (%v, %v)", shared, err)
	}
	checked, err := service.CheckCDN(t.Context(), []*favoritetype.CDNItem{{
		ID: "media", Md5: strings.Repeat("a", 32), Size: 32, IsThumbnail: true,
	}})
	if err != nil || len(checked.GetEntries()) != 1 || checked.GetEntries()[0].GetStatus() != 2 || checked.GetEntries()[0].GetAesKey() != "key" {
		t.Fatalf("CheckCDN() = (%v, %v)", checked, err)
	}
}

// TestFavoriteRejectsMalformedResults 验证 Core 响应缺失不会伪装为成功
func TestFavoriteRejectsMalformedResults(t *testing.T) {
	core := &favoriteCore{}
	service, err := New(Dependencies{Core: core, State: &favoriteState{ready: true}})
	if err != nil {
		t.Fatal(err)
	}

	core.getInfo = func(context.Context) (coreport.FavoriteGetInfoResult, error) {
		return coreport.FavoriteGetInfoResult{BaseResponse: favoriteBase(0)}, nil
	}
	if _, err := service.GetInfo(t.Context()); status.Code(err) != codes.Internal {
		t.Fatalf("GetInfo(missing fields) error = %v, want Internal", err)
	}
	core.batchGetItems = func(context.Context, []int32) (coreport.FavoriteBatchGetItemResult, error) {
		return coreport.FavoriteBatchGetItemResult{BaseResponse: favoriteBase(4)}, nil
	}
	if _, err := service.BatchGetItems(t.Context(), []int32{1}); status.Code(err) != codes.Unknown {
		t.Fatalf("BatchGetItems(business failure) error = %v, want Unknown", err)
	}
	core.batchDelete = func(context.Context, []int32) (coreport.FavoriteBatchDeleteItemResult, error) {
		return coreport.FavoriteBatchDeleteItemResult{BaseResponse: favoriteBase(0), Count: favoriteUint32Pointer(0)}, nil
	}
	if _, err := service.BatchDelete(t.Context(), []int32{1}); status.Code(err) != codes.Internal {
		t.Fatalf("BatchDelete(missing item result) error = %v, want Internal", err)
	}
	core.sync = func(context.Context, []byte) (coreport.FavoriteSyncResult, error) {
		return coreport.FavoriteSyncResult{HasMore: true}, nil
	}
	if _, err := service.Sync(t.Context(), nil); status.Code(err) != codes.Internal {
		t.Fatalf("Sync(missing continuation key) error = %v, want Internal", err)
	}
	core.share = func(context.Context, string, []uint32, uint32) (coreport.FavoriteShareResult, error) {
		return coreport.FavoriteShareResult{BaseResponse: favoriteBase(0), URLCount: 1}, nil
	}
	if _, err := service.Share(t.Context(), "alice", []uint32{1}, 0); status.Code(err) != codes.Internal {
		t.Fatalf("Share(missing URL) error = %v, want Internal", err)
	}
	core.checkCDN = func(context.Context, []coreport.FavoriteCDNItem) (coreport.FavoriteCheckCDNResult, error) {
		return coreport.FavoriteCheckCDNResult{BaseResponse: favoriteBase(0), Count: favoriteUint32Pointer(0)}, nil
	}
	if _, err := service.CheckCDN(t.Context(), []*favoritetype.CDNItem{{
		ID: "media", Md5: strings.Repeat("a", 32), Size: 1,
	}}); status.Code(err) != codes.Internal {
		t.Fatalf("CheckCDN(missing item result) error = %v, want Internal", err)
	}
}

// TestFavoriteDelegatesBusinessParameterValidation 验证收藏业务参数由 Core 判定并透传错误
func TestFavoriteDelegatesBusinessParameterValidation(t *testing.T) {
	businessError := &coreport.Error{Kind: coreport.ErrorBusiness, Code: -1}
	core := &favoriteCore{
		batchGetItems: func(_ context.Context, ids []int32) (coreport.FavoriteBatchGetItemResult, error) {
			if len(ids) != 1 || ids[0] != -1 {
				t.Fatalf("BatchGetItems 未透传 ID: %v", ids)
			}
			return coreport.FavoriteBatchGetItemResult{}, businessError
		},
		batchDelete: func(_ context.Context, ids []int32) (coreport.FavoriteBatchDeleteItemResult, error) {
			if len(ids) != 1 || ids[0] != 0 {
				t.Fatalf("BatchDelete 未透传 ID: %v", ids)
			}
			return coreport.FavoriteBatchDeleteItemResult{}, businessError
		},
		share: func(_ context.Context, receiver string, ids []uint32, _ uint32) (coreport.FavoriteShareResult, error) {
			if receiver != " " || len(ids) != 1 || ids[0] != 0 {
				t.Fatalf("Share 未透传参数: receiver=%q ids=%v", receiver, ids)
			}
			return coreport.FavoriteShareResult{}, businessError
		},
		checkCDN: func(_ context.Context, items []coreport.FavoriteCDNItem) (coreport.FavoriteCheckCDNResult, error) {
			if len(items) != 1 || items[0].MD5 != "bad" || items[0].Size != 0 {
				t.Fatalf("CheckCDN 未透传参数: %+v", items)
			}
			return coreport.FavoriteCheckCDNResult{}, businessError
		},
	}
	service, err := New(Dependencies{Core: core, State: &favoriteState{ready: true}})
	if err != nil {
		t.Fatal(err)
	}
	calls := []struct {
		name string       // 用例名称
		call func() error // 收藏业务调用
	}{
		{name: "批量查询", call: func() error { _, err := service.BatchGetItems(t.Context(), []int32{-1}); return err }},
		{name: "批量删除", call: func() error { _, err := service.BatchDelete(t.Context(), []int32{0}); return err }},
		{name: "分享", call: func() error { _, err := service.Share(t.Context(), " ", []uint32{0}, 0); return err }},
		{name: "CDN 检查", call: func() error {
			_, err := service.CheckCDN(t.Context(), []*favoritetype.CDNItem{{ID: "media", Md5: "bad"}})
			return err
		}},
	}
	for _, test := range calls {
		t.Run(test.name, func(t *testing.T) {
			if err := test.call(); status.Code(err) != codes.Unknown {
				t.Fatalf("Core 业务错误未透传: %v", err)
			}
		})
	}
}

type favoriteCore struct {
	coreport.Favorite
	getInfo       func(context.Context) (coreport.FavoriteGetInfoResult, error)
	batchGetItems func(context.Context, []int32) (coreport.FavoriteBatchGetItemResult, error)
	batchDelete   func(context.Context, []int32) (coreport.FavoriteBatchDeleteItemResult, error)
	sync          func(context.Context, []byte) (coreport.FavoriteSyncResult, error)
	share         func(context.Context, string, []uint32, uint32) (coreport.FavoriteShareResult, error)
	checkCDN      func(context.Context, []coreport.FavoriteCDNItem) (coreport.FavoriteCheckCDNResult, error)
}

// GetInfo 返回配置的人工收藏信息
func (core *favoriteCore) GetInfo(ctx context.Context) (coreport.FavoriteGetInfoResult, error) {
	if core.getInfo != nil {
		return core.getInfo(ctx)
	}
	return coreport.FavoriteGetInfoResult{}, nil
}

// BatchGetItems 返回配置的人工收藏条目
func (core *favoriteCore) BatchGetItems(ctx context.Context, ids []int32) (coreport.FavoriteBatchGetItemResult, error) {
	if core.batchGetItems != nil {
		return core.batchGetItems(ctx, ids)
	}
	return coreport.FavoriteBatchGetItemResult{}, nil
}

// BatchDelete 返回配置的人工批量删除结果
func (core *favoriteCore) BatchDelete(ctx context.Context, ids []int32) (coreport.FavoriteBatchDeleteItemResult, error) {
	if core.batchDelete != nil {
		return core.batchDelete(ctx, ids)
	}
	return coreport.FavoriteBatchDeleteItemResult{}, nil
}

// Sync 返回配置的人工收藏同步页
func (core *favoriteCore) Sync(ctx context.Context, key []byte) (coreport.FavoriteSyncResult, error) {
	if core.sync != nil {
		return core.sync(ctx, key)
	}
	return coreport.FavoriteSyncResult{}, nil
}

// Share 返回配置的人工分享结果
func (core *favoriteCore) Share(ctx context.Context, receiver string, ids []uint32, scene uint32) (coreport.FavoriteShareResult, error) {
	if core.share != nil {
		return core.share(ctx, receiver, ids, scene)
	}
	return coreport.FavoriteShareResult{}, nil
}

// CheckCDN 返回配置的人工 CDN 检查结果
func (core *favoriteCore) CheckCDN(ctx context.Context, items []coreport.FavoriteCDNItem) (coreport.FavoriteCheckCDNResult, error) {
	if core.checkCDN != nil {
		return core.checkCDN(ctx, items)
	}
	return coreport.FavoriteCheckCDNResult{}, nil
}

type favoriteState struct {
	ready bool
}

// Account 返回人工运行账号
func (*favoriteState) Account() (*contacttype.Contact, error) {
	return &contacttype.Contact{Username: "self"}, nil
}

// Ready 返回当前测试指定的业务状态
func (state *favoriteState) Ready() bool { return state.ready }

// favoriteBase 创建基础收藏响应
func favoriteBase(code int32) *coreport.BaseResponseData {
	return &coreport.BaseResponseData{Code: favoriteInt32Pointer(code)}
}

// favoriteInt32Pointer 创建有符号数值指针
func favoriteInt32Pointer(value int32) *int32 { return &value }

// favoriteUint32Pointer 创建无符号数值指针
func favoriteUint32Pointer(value uint32) *uint32 { return &value }

// favoriteUint64Pointer 创建 64 位无符号数值指针
func favoriteUint64Pointer(value uint64) *uint64 { return &value }

// favoriteStringPointer 创建字符串指针
func favoriteStringPointer(value string) *string { return &value }
