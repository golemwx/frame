package cache

import (
	"errors"
	"testing"

	"github.com/golemwx/frame/internal/coreport"
)

// TestResolveChecksOuterResponse 验证两种联系人投影均检查外层状态且失败不写缓存
func TestResolveChecksOuterResponse(t *testing.T) {
	for _, shape := range []string{"Items", "旧数组"} {
		t.Run(shape, func(t *testing.T) {
			for _, test := range []struct {
				name string                     // 用例名称
				base *coreport.BaseResponseData // Core 外层状态
				fail bool                       // 是否应拒绝回源资料
			}{
				{name: "无外层状态"},
				{name: "外层成功", base: &coreport.BaseResponseData{Code: new(int32(0))}},
				{name: "外层失败", base: &coreport.BaseResponseData{Code: new(int32(-1))}, fail: true},
				{name: "外层缺码", base: &coreport.BaseResponseData{}, fail: true},
			} {
				t.Run(test.name, func(t *testing.T) {
					result := coreport.ContactQueryResult{Raw: &coreport.ContactQueryData{BaseResponse: test.base}}
					data := coreport.ContactData{Username: "alice"}
					if shape == "Items" {
						result.Items = []coreport.ContactItem{{Contact: &data, Result: coreport.ItemResult{Username: "alice"}}}
					} else {
						result.Contacts = []coreport.ContactData{data}
						result.Codes = []int32{0}
					}
					contacts := NewContactCacheWithCore(&contactCacheCoreStub{result: result})
					got, err := contacts.Resolve(t.Context(), "alice")
					if test.fail {
						if !errors.Is(err, ErrLookupFailed) || got != nil {
							t.Fatalf("Resolve() = (%v, %v), want ErrLookupFailed", got, err)
						}
						if _, err := contacts.Get("alice"); !errors.Is(err, ErrNotFound) {
							t.Fatalf("failed lookup populated cache: %v", err)
						}
					} else if err != nil || got.GetUsername() != "alice" {
						t.Fatalf("Resolve() = (%v, %v), want alice", got, err)
					}
				})
			}
		})
	}
}
