package official

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"net/url"
	"reflect"
	"sync/atomic"
	"testing"

	"github.com/golemwx/frame/adapters/http/httpclient"
	"github.com/golemwx/frame/internal/coreport"
)

// testClient 创建只连接本地测试服务的公众号客户端
func testClient(t *testing.T, handler http.HandlerFunc) *Client {
	t.Helper()
	server := httptest.NewServer(handler)
	t.Cleanup(server.Close)
	transport, err := httpclient.New(httpclient.Options{BaseURL: server.URL, Token: "test-token", Client: server.Client()})
	if err != nil {
		t.Fatal(err)
	}
	return New(transport)
}

// sameJSON 比较请求 JSON 字段，保留整数原文
func sameJSON(t *testing.T, got []byte, want string) {
	t.Helper()
	var actual, expected map[string]any
	decoder := json.NewDecoder(bytes.NewReader(got))
	decoder.UseNumber()
	if err := decoder.Decode(&actual); err != nil {
		t.Errorf("请求 JSON 无效: %v", err)
		return
	}
	decoder = json.NewDecoder(bytes.NewBufferString(want))
	decoder.UseNumber()
	if err := decoder.Decode(&expected); err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(actual, expected) {
		t.Errorf("请求字段 = %s，期望 %s", got, want)
	}
}

// TestRoutes 验证七条公众号路由、请求字段和原始响应语义
func TestRoutes(t *testing.T) {
	const address = "https://example.invalid/a?x=1&y=%2F"
	username := "gh/a?b# c%中文"
	cases := []struct {
		name   string                    // 用例名称
		method string                    // 请求方法
		path   string                    // 转义路径
		body   string                    // 预期 JSON，无正文时为空
		data   string                    // 人工响应
		invoke func(*testing.T, *Client) // 调用与断言
	}{
		{"关注", http.MethodPost, "/api/official/" + url.PathEscape(username), "", `{"base_response":{"code":0,"message":{}},"username":""}`, func(t *testing.T, c *Client) {
			result, err := c.Follow(context.Background(), username)
			if err != nil || result.Username == nil || *result.Username != "" || result.BaseResponse.Message == nil {
				t.Fatalf("关注结果丢失可选空值: %+v, %v", result, err)
			}
		}},
		{"取关", http.MethodDelete, "/api/official/" + url.PathEscape(username), "", `{"code":0,"result":{"count":1,"codes":[0],"messages":[{}]}}`, func(t *testing.T, c *Client) {
			result, err := c.Quit(context.Background(), username)
			if err != nil || result.Result == nil || len(result.Result.Codes) != 1 || result.Result.Messages[0] == nil {
				t.Fatalf("取关结果丢失日志: %+v, %v", result, err)
			}
		}},
		{"A8Key", http.MethodPost, "/api/official/a8key", `{"url":"https://example.invalid/a?x=1&y=%2F"}`, `{"general_control":{},"deep_link":{"value":18446744073709551615},"cookie":{"size":2,"data":"AP8="},"scope_list":[{"api_list":[{}]}]}`, func(t *testing.T, c *Client) {
			result, err := c.MpGetA8Key(context.Background(), address)
			if err != nil || result.GeneralControl == nil || result.GeneralControl.Value != 0 || result.DeepLink == nil || result.DeepLink.Value != ^uint64(0) || !reflect.DeepEqual(result.Cookie.Data, []byte{0, 255}) || result.ScopeList[0].APIList[0] == nil || result.FullURL != nil {
				t.Fatalf("A8Key 字节、精度或字段存在性错误: %+v, %v", result, err)
			}
		}},
		{"JSAPI", http.MethodPost, "/api/official/jsapi", `{"url":"u","appid":"app","jsapi_list":["api"],"timestamp":"123","nonce_string":"nonce","signature":"sig","signature_method":"sha1","scene":4294967295,"source_app_id":"source","tag_name_list":["AP8=",""]}`, `{"jsapi_result":{"code":0,"error":"","json":"{}"},"verify_info_list":[],"app_nickname":""}`, func(t *testing.T, c *Client) {
			result, err := c.JSAPIPreVerify(context.Background(), coreport.OfficialJSAPIPreVerifyParams{URL: "u", AppID: "app", JSAPIList: []string{"api"}, Timestamp: "123", NonceString: "nonce", Signature: "sig", SignatureMethod: "sha1", Scene: ^uint32(0), SourceAppID: "source", TagNameList: [][]byte{{0, 255}, {}}})
			if err != nil || result.JSAPIResult == nil || result.JSAPIResult.Json == nil || *result.JSAPIResult.Json != "{}" || result.AppNickname == nil || result.VerifyInfoList == nil || result.DomainPathList != nil {
				t.Fatalf("JSAPI 原始结果错误: %+v, %v", result, err)
			}
		}},
		{"OAuth", http.MethodPost, "/api/official/oauth", `{"url":"u","appid":"app","scope":"scope","state":"","biz_username":"biz"}`, `{"scope_list":["AP8=",""],"is_silent_auth":false,"app_name":""}`, func(t *testing.T, c *Client) {
			result, err := c.OauthAuthorize(context.Background(), coreport.OfficialOAuthParams{URL: "u", AppID: "app", Scope: "scope", BizUsername: "biz"})
			if err != nil || result.IsSilentAuth == nil || *result.IsSilentAuth || result.IsRecentHasAuth != nil || !reflect.DeepEqual(result.ScopeList, [][]byte{{0, 255}, {}}) || result.AppName == nil {
				t.Fatalf("OAuth 可选值或字节错误: %+v, %v", result, err)
			}
		}},
		{"阅读", http.MethodPost, "/api/official/article/read", `{"url":"https://example.invalid/a?x=1&y=%2F"}`, `{"response_body":"{\"ret\":0}"}`, func(t *testing.T, c *Client) {
			result, err := c.ReadArticle(context.Background(), address)
			if err != nil || result.ResponseBody != `{"ret":0}` {
				t.Fatalf("阅读正文错误: %+v, %v", result, err)
			}
		}},
		{"点赞", http.MethodPost, "/api/official/article/like", `{"url":"https://example.invalid/a?x=1&y=%2F"}`, `{"response_body":""}`, func(t *testing.T, c *Client) {
			result, err := c.LikeArticle(context.Background(), address)
			if err != nil || result.ResponseBody != "" {
				t.Fatalf("空正文必须可用: %+v, %v", result, err)
			}
		}},
	}
	for _, test := range cases {
		t.Run(test.name, func(t *testing.T) {
			var calls atomic.Int32
			client := testClient(t, func(w http.ResponseWriter, r *http.Request) {
				calls.Add(1)
				if r.Method != test.method || r.URL.EscapedPath() != test.path || r.URL.RawQuery != "" || r.Header.Get("Authorization") != "Bearer test-token" {
					t.Errorf("请求路由或鉴权错误: %s %s", r.Method, r.URL.EscapedPath())
				}
				body, err := io.ReadAll(r.Body)
				if err != nil {
					t.Error(err)
				}
				if test.body == "" {
					if len(body) != 0 {
						t.Errorf("请求不应有正文: %s", body)
					}
				} else {
					if r.Header.Get("Content-Type") != "application/json" {
						t.Error("缺少 JSON 内容类型")
					}
					sameJSON(t, body, test.body)
				}
				_, _ = io.WriteString(w, `{"code":0,"data":`+test.data+`}`)
			})
			test.invoke(t, client)
			if calls.Load() != 1 {
				t.Errorf("请求次数 = %d", calls.Load())
			}
		})
	}
}

// TestFailures 验证外壳、嵌套状态和无效正文均不会触发重试
func TestFailures(t *testing.T) {
	cases := []struct {
		name     string              // 用例名称
		response string              // 人工响应
		kind     coreport.ErrorKind  // 错误类别
		code     int64               // 预期原始业务码
		invoke   func(*Client) error // 待验证操作
	}{
		{"外壳业务失败", `{"code":91,"message":"拒绝"}`, coreport.ErrorBusiness, 91, func(c *Client) error { _, err := c.ReadArticle(context.Background(), "u"); return err }},
		{"基础响应失败", `{"code":0,"data":{"base_response":{"code":-2,"message":{"value":"未授权"}}}}`, coreport.ErrorBusiness, -2, func(c *Client) error { _, err := c.Follow(context.Background(), "gh"); return err }},
		{"逐项失败", `{"code":0,"data":{"code":0,"result":{"codes":[0,-3],"messages":[{}, {"content":"取关失败"}]}}}`, coreport.ErrorBusiness, -3, func(c *Client) error { _, err := c.Quit(context.Background(), "gh"); return err }},
		{"JSAPI业务失败", `{"code":0,"data":{"jsapi_result":{"code":-4,"error":"签名错误"}}}`, coreport.ErrorBusiness, -4, func(c *Client) error {
			_, err := c.JSAPIPreVerify(context.Background(), coreport.OfficialJSAPIPreVerifyParams{})
			return err
		}},
		{"缺少文章正文", `{"code":0,"data":{}}`, coreport.ErrorMalformedResponse, 0, func(c *Client) error { _, err := c.LikeArticle(context.Background(), "u"); return err }},
		{"错误文章结构", `{"code":0,"data":"body"}`, coreport.ErrorMalformedResponse, 0, func(c *Client) error { _, err := c.ReadArticle(context.Background(), "u"); return err }},
		{"响应中断", `{"code":0,"data":`, coreport.ErrorMalformedResponse, 0, func(c *Client) error { _, err := c.LikeArticle(context.Background(), "u"); return err }},
	}
	for _, test := range cases {
		t.Run(test.name, func(t *testing.T) {
			var calls atomic.Int32
			client := testClient(t, func(w http.ResponseWriter, r *http.Request) {
				calls.Add(1)
				_, _ = io.Copy(io.Discard, r.Body)
				_, _ = io.WriteString(w, test.response)
			})
			err := test.invoke(client)
			failure, ok := errors.AsType[*coreport.Error](err)
			if !ok || failure.Kind != test.kind || failure.Code != test.code {
				t.Fatalf("错误分类不符: %v", err)
			}
			if calls.Load() != 1 {
				t.Errorf("失败后重复请求: %d", calls.Load())
			}
		})
	}
}
