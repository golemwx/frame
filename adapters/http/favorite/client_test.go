package favorite

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"reflect"
	"testing"

	"github.com/golemwx/frame/adapters/http/httpclient"
	"github.com/golemwx/frame/internal/coreport"
)

// TestRoutes 验证收藏路由、精确整数、裸数组和完整类型响应
func TestRoutes(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name   string                     // 子测试名称
		method string                     // HTTP 方法
		path   string                     // 相对路由
		query  string                     // 原始查询串
		body   string                     // 请求 JSON
		data   string                     // 原始结果
		call   func(*Client) (any, error) // 实际业务调用
	}{
		{"info", "GET", "/api/favorite/info", "", "", `{"used_size":18446744073709551615,"max_auto_download_size":-1}`, func(c *Client) (any, error) { return c.GetInfo(context.Background()) }},
		{"items", "GET", "/api/favorite/items", "ids=2147483647&ids=1", "", `{"count":2,"objects":[{"id":4294967295,"status":-1,"object":"<xml/>"},null]}`, func(c *Client) (any, error) { return c.BatchGetItems(context.Background(), []int32{2147483647, 1}) }},
		{"delete", "DELETE", "/api/favorite/items", "ids=2&ids=1", "", `{"count":2,"results":[{"id":2,"code":0},{"id":1,"code":-3}]}`, func(c *Client) (any, error) { return c.BatchDelete(context.Background(), []int32{2, 1}) }},
		{"share", "POST", "/api/favorite/share", "", `{"receiver":"u","ids":[4294967295],"scene":0}`, `{"url_count":1,"url_list":[{"value":"https://example.invalid/a"}]}`, func(c *Client) (any, error) { return c.Share(context.Background(), "u", []uint32{4294967295}, 0) }},
		{"cdn", "POST", "/api/favorite/check", "", `[{"id":"f","md5":"0123456789abcdef0123456789abcdef","head256_md5":"","size":4294967295,"source_type":0,"source_id":"","is_thumb":0}]`, `{"count":1,"result":[{"id":"f","status":-1,"data_status":0,"aes_key":"key","encrypt_version":-2}]}`, func(c *Client) (any, error) {
			return c.CheckCDN(context.Background(), []coreport.FavoriteCDNItem{{ID: "f", MD5: "0123456789abcdef0123456789abcdef", Size: 4294967295}})
		}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				if r.Method != tt.method || r.URL.Path != tt.path || r.URL.RawQuery != tt.query {
					t.Errorf("请求不匹配: %s %s", r.Method, r.URL)
				}
				body, err := io.ReadAll(r.Body)
				if err != nil {
					t.Error(err)
				}
				if string(body) != tt.body {
					t.Errorf("请求体 = %s, 期望 %s", body, tt.body)
				}
				_, _ = io.WriteString(w, `{"code":0,"data":`+tt.data+`}`)
			}))
			defer server.Close()
			transport, err := httpclient.New(httpclient.Options{BaseURL: server.URL})
			if err != nil {
				t.Fatal(err)
			}
			got, err := tt.call(New(transport))
			if err != nil {
				t.Fatal(err)
			}
			want := reflect.New(reflect.TypeOf(got))
			if err := json.Unmarshal([]byte(tt.data), want.Interface()); err != nil {
				t.Fatal(err)
			}
			if !reflect.DeepEqual(got, want.Elem().Interface()) {
				t.Fatalf("响应丢失字段: %#v", got)
			}
		})
	}
}

// TestSync 验证首轮无游标、标准 Base64 和同步字段转换
func TestSync(t *testing.T) {
	t.Parallel()
	for _, key := range [][]byte{nil, {251, 255}} {
		t.Run(string(key), func(t *testing.T) {
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				if r.Method != "GET" || r.URL.Path != "/api/favorite/sync" {
					t.Errorf("同步路由不匹配: %s %s", r.Method, r.URL)
				}
				if len(key) == 0 && r.URL.Query().Has("key") || len(key) > 0 && r.URL.Query().Get("key") != "+/8=" {
					t.Errorf("同步游标错误: %s", r.URL)
				}
				_, _ = io.WriteString(w, `{"code":0,"data":{"items":[{"id":-1,"type":0}],"key":"+/8=","has_more":true}}`)
			}))
			defer server.Close()
			transport, _ := httpclient.New(httpclient.Options{BaseURL: server.URL})
			got, err := New(transport).Sync(context.Background(), key)
			if err != nil || !got.HasMore || !reflect.DeepEqual(got.Key, []byte{251, 255}) || len(got.Items) != 1 || got.Items[0].ID == nil || *got.Items[0].ID != -1 {
				t.Fatalf("同步结果=%#v, 错误=%v", got, err)
			}
		})
	}
}

// TestErrors 验证本地拒绝参数和基础、外层、解码错误，不进行重试
func TestErrors(t *testing.T) {
	t.Parallel()
	client := New(nil)
	invalidCalls := []func() error{
		func() error { _, err := client.BatchGetItems(context.Background(), []int32{-1}); return err },
		func() error { _, err := client.BatchDelete(context.Background(), nil); return err },
		func() error { _, err := client.Share(context.Background(), "u", []uint32{0}, 0); return err },
		func() error {
			_, err := client.CheckCDN(context.Background(), []coreport.FavoriteCDNItem{{ID: "f", MD5: "bad", Size: 1}})
			return err
		},
	}
	for _, call := range invalidCalls {
		var domain *coreport.Error
		if err := call(); !errors.As(err, &domain) || domain.Kind != coreport.ErrorInvalidArgument {
			t.Fatalf("应返回参数错误: %v", err)
		}
	}
	for _, body := range []string{`{"code":7,"message":"拒绝"}`, `{"code":0,"data":{"base_response":{"code":-3,"message":{"value":"失败"}}}}`, `{"code":0,"data":{"used_size":-1}}`, `{"code":0,"data":null}`, `{`} {
		t.Run(body, func(t *testing.T) {
			calls := 0
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { calls++; _, _ = io.WriteString(w, body) }))
			defer server.Close()
			transport, _ := httpclient.New(httpclient.Options{BaseURL: server.URL})
			_, err := New(transport).GetInfo(context.Background())
			if err == nil || calls != 1 {
				t.Fatalf("错误=%v, 请求次数=%d", err, calls)
			}
		})
	}
}
