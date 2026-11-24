package contact

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"reflect"
	"testing"

	"github.com/golemwx/frame/internal/coreport"
)

// TestManageRequests 检查各写操作的路由、JSON、业务状态和恰好一次调用
func TestManageRequests(t *testing.T) {
	cases := []struct {
		name   string                                          // 场景名
		method string                                          // 请求方法
		path   string                                          // 转义路径
		body   string                                          // 期望 JSON
		call   func(*Client) (coreport.OperationResult, error) // 被测操作
	}{
		{name: "申请", method: "POST", path: "/api/contact/friend-requests", body: `{"v1":"one","v2":"two","content":"","scene":255}`, call: func(c *Client) (coreport.OperationResult, error) {
			r, err := c.SendRequest(context.Background(), coreport.FriendRequest{V1: "one", V2: "two", Scene: 255})
			return r.Result, err
		}},
		{name: "通过", method: "POST", path: "/api/contact/friend-verify", body: `{"v1":"one","v2":"two","scene":3}`, call: func(c *Client) (coreport.OperationResult, error) {
			r, err := c.PassVerify(context.Background(), coreport.FriendVerification{V1: "one", V2: "two", Scene: 3})
			return r.Result, err
		}},
		{name: "空备注", method: "PUT", path: "/api/contact/remark", body: `{"username":"u","remark":""}`, call: func(c *Client) (coreport.OperationResult, error) { return c.SetRemark(context.Background(), "u", "") }},
		{name: "加入黑名单", method: "POST", path: "/api/contact/blacklist/a%2Fb%20c", call: func(c *Client) (coreport.OperationResult, error) {
			return c.Blacklist(context.Background(), "a/b c", true)
		}},
		{name: "移除黑名单", method: "DELETE", path: "/api/contact/blacklist/a%2Fb%20c", call: func(c *Client) (coreport.OperationResult, error) {
			return c.Blacklist(context.Background(), "a/b c", false)
		}},
		{name: "删除", method: "DELETE", path: "/api/contact/a%2Fb%20c", call: func(c *Client) (coreport.OperationResult, error) { return c.Delete(context.Background(), "a/b c") }},
	}
	for _, tt := range cases {
		t.Run(tt.name, func(t *testing.T) {
			calls := 0
			client := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
				calls++
				if r.Method != tt.method || r.URL.EscapedPath() != tt.path {
					t.Errorf("%s %s", r.Method, r.URL.EscapedPath())
				}
				body, _ := io.ReadAll(r.Body)
				if tt.body == "" {
					if len(body) != 0 {
						t.Errorf("意外 body: %s", body)
					}
				} else {
					var got, want map[string]json.RawMessage
					if err := json.Unmarshal(body, &got); err != nil {
						t.Error(err)
					}
					if err := json.Unmarshal([]byte(tt.body), &want); err != nil {
						t.Fatal(err)
					}
					if !reflect.DeepEqual(got, want) {
						t.Errorf("body: %s", body)
					}
				}
				_, _ = io.WriteString(w, `{"code":0,"data":{"code":-8,"result":{"count":1,"codes":[-9],"messages":[{"content":"部分失败"}]},"base_response":{"code":-8,"message":{"value":"拒绝"}},"username":"u"}}`)
			})
			got, err := tt.call(client)
			if err != nil || got.Code != -8 || calls != 1 {
				t.Fatalf("%+v %v calls=%d", got, err, calls)
			}
			if got.Raw != nil && got.Raw.Result.Codes[0] != -9 {
				t.Fatal("逐项失败丢失")
			}
		})
	}
}

// TestManageNoRetry 检查业务错误不会自动重发
func TestManageNoRetry(t *testing.T) {
	calls := 0
	client := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		calls++
		_, _ = io.WriteString(w, `{"code":-1,"message":"拒绝"}`)
	})
	_, err := client.SetRemark(context.Background(), "u", "")
	got, ok := errors.AsType[*coreport.Error](err)
	if !ok || got.Kind != coreport.ErrorBusiness || calls != 1 {
		t.Fatalf("%v calls=%d", err, calls)
	}
}
