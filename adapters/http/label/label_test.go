package label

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

// TestRoutes 验证五项标签路由与清空标签时的显式空数组
func TestRoutes(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name   string                     // 子测试名称
		method string                     // HTTP 方法
		path   string                     // 请求路径
		body   string                     // 原始请求体
		data   string                     // 原始响应数据
		call   func(*Client) (any, error) // 业务调用
	}{
		{"list", "GET", "/api/label", "", `{"count":2,"list":[{"name":"朋友","id":4294967295},{"id":0}]}`, func(c *Client) (any, error) { return c.List(context.Background()) }},
		{"add", "POST", "/api/label", `{"name":"新标签"}`, `{"count":1,"list":{"id":4294967295,"name":"新标签"}}`, func(c *Client) (any, error) { return c.Add(context.Background(), "新标签") }},
		{"delete", "DELETE", "/api/label", `[4294967295,1]`, `{}`, func(c *Client) (any, error) { return c.Delete(context.Background(), []uint32{4294967295, 1}) }},
		{"update", "PUT", "/api/label", `{"id":4294967295,"name":"名称"}`, `{}`, func(c *Client) (any, error) { return c.Update(context.Background(), 4294967295, "名称") }},
		{"clear", "PUT", "/api/label/contacts", `{"usernames":["u","v"],"ids":[]}`, `{}`, func(c *Client) (any, error) {
			return c.ModifyContactLabels(context.Background(), []string{"u", "v"}, []uint32{})
		}},
		{"replace", "PUT", "/api/label/contacts", `{"usernames":["u"],"ids":[4294967295,1]}`, `{}`, func(c *Client) (any, error) {
			return c.ModifyContactLabels(context.Background(), []string{"u"}, []uint32{4294967295, 1})
		}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			calls := 0
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				calls++
				if r.Method != tt.method || r.URL.Path != tt.path || r.URL.RawQuery != "" {
					t.Errorf("路由不匹配: %s %s", r.Method, r.URL)
				}
				body, err := io.ReadAll(r.Body)
				if err != nil {
					t.Error(err)
				}
				if string(body) != tt.body {
					t.Errorf("请求体=%s, 期望 %s", body, tt.body)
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
			if calls != 1 || !reflect.DeepEqual(got, want.Elem().Interface()) {
				t.Fatalf("响应=%#v, 次数=%d", got, calls)
			}
		})
	}
}

// TestInvalidArguments 验证未提供标签集合与显式清空的差异
func TestInvalidArguments(t *testing.T) {
	t.Parallel()
	c := New(nil)
	calls := []func() error{
		func() error { _, err := c.Add(context.Background(), " "); return err },
		func() error { _, err := c.Delete(context.Background(), nil); return err },
		func() error { _, err := c.Delete(context.Background(), []uint32{0}); return err },
		func() error { _, err := c.Update(context.Background(), 0, "n"); return err },
		func() error { _, err := c.ModifyContactLabels(context.Background(), []string{"u"}, nil); return err },
		func() error {
			_, err := c.ModifyContactLabels(context.Background(), []string{""}, []uint32{})
			return err
		},
	}
	for _, call := range calls {
		var domain *coreport.Error
		if err := call(); !errors.As(err, &domain) || domain.Kind != coreport.ErrorInvalidArgument {
			t.Fatalf("应返回参数错误: %v", err)
		}
	}
}

// TestFailures 验证基础错误、外层错误与无效数据不变成成功
func TestFailures(t *testing.T) {
	t.Parallel()
	for _, body := range []string{`{"code":5,"message":"失败"}`, `{"code":0,"data":{"base_response":{"code":-5,"message":{"value":"拒绝"}}}}`, `{"code":0,"data":{"list":[{"id":4294967296}]}}`, `{"code":0}`, `not-json`} {
		t.Run(body, func(t *testing.T) {
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { _, _ = io.WriteString(w, body) }))
			defer server.Close()
			transport, _ := httpclient.New(httpclient.Options{BaseURL: server.URL})
			if _, err := New(transport).List(context.Background()); err == nil {
				t.Fatal("错误被静默吞掉")
			}
		})
	}
}
