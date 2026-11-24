package moments

import (
	"context"
	"io"
	"net/http"
	"net/http/httptest"
	"reflect"
	"testing"

	"github.com/golemwx/frame/adapters/http/httpclient"
)

// TestSync 验证独立分页游标、未知命令及原始对象互动不丢失
func TestSync(t *testing.T) {
	t.Parallel()
	for _, key := range [][]byte{nil, {251, 255}} {
		t.Run(string(key), func(t *testing.T) {
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				if r.Method != "GET" || r.URL.Path != "/api/moments/sync" {
					t.Errorf("同步路由错误: %s %s", r.Method, r.URL)
				}
				if len(key) == 0 && r.URL.Query().Has("key") || len(key) > 0 && r.URL.Query().Get("key") != "+/8=" {
					t.Errorf("游标错误: %s", r.URL)
				}
				_, _ = io.WriteString(w, `{"code":0,"data":{"objects":[{"id":18446744073709551615}],"operations":[{"id":1,"operate":0,"extend":{"size":2,"data":"+/8="}}],"unknown":[{"id":77,"buffer":{"size":2,"data":"+/8="}}],"key":"+/8=","has_more":true}}`)
			}))
			defer server.Close()
			transport, _ := httpclient.New(httpclient.Options{BaseURL: server.URL})
			got, err := New(transport).Sync(context.Background(), key)
			if err != nil || !got.HasMore || !reflect.DeepEqual(got.Key, []byte{251, 255}) || len(got.Objects) != 1 || got.Objects[0].ID == nil || *got.Objects[0].ID != 18446744073709551615 || len(got.Operations) != 1 || len(got.Unknown) != 1 {
				t.Fatalf("同步=%#v, 错误=%v", got, err)
			}
			if got.Operations[0].Extend == nil || !reflect.DeepEqual(got.Operations[0].Extend.Data, []byte{251, 255}) || got.Unknown[0].ID == nil || *got.Unknown[0].ID != 77 || got.Unknown[0].Buffer == nil || !reflect.DeepEqual(got.Unknown[0].Buffer.Data, []byte{251, 255}) {
				t.Fatalf("原始扩展或诊断命令丢失: %#v", got)
			}
		})
	}
}
