package miniapp

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"reflect"
	"strings"
	"testing"

	"github.com/golemwx/frame/adapters/http/httpclient"
	"github.com/golemwx/frame/internal/coreport"
)

// TestRoutes 验证十九项小程序调用的真实方法、请求和原始响应
func TestRoutes(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	tests := []struct {
		name   string                     // 子测试名称
		method string                     // HTTP 方法
		path   string                     // 业务路径
		query  string                     // 原始查询串
		body   string                     // 原始请求体
		data   string                     // 原始响应数据
		call   func(*Client) (any, error) // 业务调用
	}{
		{"login", "POST", "login/js", "", `{"app_id":"a"}`, `{"code":"c","lifespan":-1,"scope_info":{"auth_state":0},"session_ticket":"ticket"}`, func(c *Client) (any, error) { return c.JSLogin(ctx, "a") }},
		{"qrcode", "POST", "login/qrcode", "", `{"uuid":"uuid"}`, `"授权结果"`, func(c *Client) (any, error) { return c.QrcodeAuthLogin(ctx, "uuid") }},
		{"runtime", "POST", "session/runtime", "", `{"app_id":"a"}`, `{"session_id":"s","expire":4294967295}`, func(c *Client) (any, error) { return c.GetRuntimeSession(ctx, "a") }},
		{"payment", "POST", "session/qrcode", "", `{"app_id":"a","session_id":"s","timestamp":"000123","nonce":" n ","package":"prepay_id=x","pay_sign":"sig+/="}`, `"qr+/="`, func(c *Client) (any, error) {
			return c.GetSessionQRCode(ctx, coreport.MiniappSessionQRCodeParams{AppID: "a", SessionID: "s", Timestamp: "000123", NonceStr: " n ", Package: "prepay_id=x", PaySign: "sig+/="})
		}},
		{"operate", "POST", "operate", "", `{"app_id":"a","data":{"id":18446744073709551615},"operate":0}`, `{"data":"AP8=","scope_info":{"scope":"scope"},"cancel_wording":"取消"}`, func(c *Client) (any, error) {
			return c.OperateWxData(ctx, "a", json.RawMessage(`{"id":18446744073709551615}`), 0)
		}},
		{"cloud", "POST", "cloud/function", "", `{"app_id":"a","data":[true,null,0]}`, `{"data":"AP8=","apply_wording":"申请"}`, func(c *Client) (any, error) { return c.CloudCallFunction(ctx, "a", json.RawMessage(`[true,null,0]`)) }},
		{"send", "POST", "mobile/send-code", "", `{"app_id":"a","mobile":"123","operate":0}`, `{"status":0}`, func(c *Client) (any, error) { return c.SendVerifyCode(ctx, "a", "123", 0) }},
		{"check", "POST", "mobile/check-code", "", `{"app_id":"a","mobile":"123","code":"0001","operate":1}`, `{"status":0,"encrypted_data":"cipher","iv":"iv","cloud_id":"cloud"}`, func(c *Client) (any, error) { return c.CheckVerifyCode(ctx, "a", "123", "0001", 1) }},
		{"phones", "GET", "mobile", "app_id=a", "", `[{"mobile":"123","show_mobile":"1**","need_auth":true,"allow_send_sms":true,"encryptedData":"cipher","iv":"iv","is_wechat":true,"is_check":true}]`, func(c *Client) (any, error) { return c.GetAllMobile(ctx, "a") }},
		{"bind", "POST", "mobile", "", `{"app_id":"a","mobile":"123","code":"0001"}`, `{"status":0,"show_mobile":"1**"}`, func(c *Client) (any, error) { return c.AddMobile(ctx, "a", "123", "0001") }},
		{"unbind", "DELETE", "mobile", "", `{"app_id":"a","mobile":"123"}`, "", func(c *Client) (any, error) { return nil, c.DelMobile(ctx, "a", "123") }},
		{"random", "GET", "avatar/random", "app_id=a", "", `{"nickname":"昵称","avatar_url":"url","file_key":"key"}`, func(c *Client) (any, error) { return c.GetRandomAvatar(ctx, "a") }},
		{"avatar", "POST", "avatar", "", `{"app_id":"a","nickname":" 名称 ","file_key":"key"}`, "", func(c *Client) (any, error) { return nil, c.AddAvatar(ctx, "a", " 名称 ", "key") }},
		{"upload", "POST", "avatar/upload", "", `{"app_id":"a","image_url":"https://example.invalid/image"}`, `{"file_key":"key","cdn_url":"url"}`, func(c *Client) (any, error) {
			return c.UploadAvatarImg(ctx, "a", coreport.UploadSource{URL: "https://example.invalid/image"})
		}},
		{"record", "GET", "record", "", "", `{"star_list":[{"order":-9223372036854775808,"is_from_outer":false}],"history_list":[],"status":0}`, func(c *Client) (any, error) { return c.GetRecord(ctx) }},
		{"addRecord", "POST", "record", "", `{"username":"u"}`, "", func(c *Client) (any, error) { return nil, c.AddRecord(ctx, "u") }},
		{"openid", "POST", "openid", "", `{"app_id":"a","username":"u"}`, `{"open_id":"id","friend_relation":0,"signature":"sig"}`, func(c *Client) (any, error) { return c.GetUserOpenID(ctx, "a", "u") }},
		{"sdk", "POST", "oauth/sdk", "", `{"app_id":"a","avatar_id":0,"state":"","package_name":""}`, `{"redirect_url":"url","token":"t","user_confirm_wording":"确认"}`, func(c *Client) (any, error) { return c.OauthSdkApp(ctx, coreport.MiniappOauthSdkAppParams{AppID: "a"}) }},
		{"third", "POST", "oauth/third", "", `{"app_id":"a","url":"https://example.invalid/auth"}`, `"原始字符串"`, func(c *Client) (any, error) {
			return c.ThirdAppGrant(ctx, coreport.MiniappThirdAppGrantParams{AppID: "a", URL: "https://example.invalid/auth"})
		}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			calls := 0
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				calls++
				if r.Method != tt.method || r.URL.Path != "/api/miniapp/"+tt.path || r.URL.RawQuery != tt.query {
					t.Errorf("路由错误: %s %s", r.Method, r.URL)
				}
				body, err := io.ReadAll(r.Body)
				if err != nil {
					t.Error(err)
				}
				if string(body) != tt.body {
					t.Errorf("请求=%s, 期望 %s", body, tt.body)
				}
				if tt.data == "" {
					_, _ = io.WriteString(w, `{"code":0}`)
				} else {
					_, _ = io.WriteString(w, `{"code":0,"data":`+tt.data+`}`)
				}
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
			if calls != 1 {
				t.Fatalf("请求次数=%d", calls)
			}
			if tt.name == "phones" {
				want := []coreport.MiniappPhoneItem{{Mobile: "123", ShowMobile: "1**", NeedAuth: true, AllowSendSMS: true, EncryptedData: "cipher", IV: "iv", IsWechat: true, IsCheck: true}}
				if !reflect.DeepEqual(got, want) {
					t.Fatalf("手机号响应字段丢失: %#v", got)
				}
				return
			}
			if got == nil {
				return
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

// TestUploadAvatarFile 验证小程序头像文件上传使用 multipart 且不关闭借用来源
func TestUploadAvatarFile(t *testing.T) {
	t.Parallel()
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost || r.URL.Path != "/api/miniapp/avatar/upload" {
			t.Errorf("路由错误: %s %s", r.Method, r.URL)
		}
		reader, err := r.MultipartReader()
		if err != nil {
			t.Error(err)
			return
		}
		part, err := reader.NextPart()
		if err != nil {
			t.Error(err)
			return
		}
		appID, err := io.ReadAll(part)
		if err != nil || part.FormName() != "app_id" || string(appID) != "app" {
			t.Errorf("小程序标识字段错误: field=%q value=%q err=%v", part.FormName(), appID, err)
		}
		part, err = reader.NextPart()
		if err != nil {
			t.Error(err)
			return
		}
		defer func() { _ = part.Close() }()
		content, err := io.ReadAll(part)
		if err != nil || part.FormName() != "file" || string(content) != "avatar-bytes" {
			t.Errorf("头像文件错误: field=%q content=%q err=%v", part.FormName(), content, err)
		}
		if _, err := reader.NextPart(); err != io.EOF {
			t.Errorf("Reader 优先时不应提交 URL 或额外分片: %v", err)
		}
		_, _ = io.WriteString(w, `{"code":0,"data":{"file_key":"key","cdn_url":"url"}}`)
	}))
	defer server.Close()
	transport, err := httpclient.New(httpclient.Options{BaseURL: server.URL})
	if err != nil {
		t.Fatal(err)
	}
	source := &trackedAvatarReader{Reader: strings.NewReader("avatar-bytes")}
	if _, err := New(transport).UploadAvatarImg(context.Background(), "app", coreport.UploadSource{Reader: source, URL: "https://example.invalid/ignored"}); err != nil {
		t.Fatal(err)
	}
	if source.closed {
		t.Fatal("调用方 Reader 被关闭")
	}
}

// trackedAvatarReader 记录借用的小程序头像流是否被关闭
type trackedAvatarReader struct {
	io.Reader      // 头像内容
	closed    bool // 是否被错误关闭
}

// Close 标记头像流所有权被错误转移
func (reader *trackedAvatarReader) Close() error {
	reader.closed = true
	return nil
}

// TestFailures 验证基础、JSAPI、验证码业务错误及响应类型错误
func TestFailures(t *testing.T) {
	t.Parallel()
	tests := []struct {
		body string              // Core 原始响应
		call func(*Client) error // 失败调用
	}{
		{`{"code":0,"data":{"base_response":{"code":-4,"message":{"value":"拒绝"}}}}`, func(c *Client) error { _, err := c.JSLogin(context.Background(), "a"); return err }},
		{`{"code":0,"data":{"jsapi_result":{"code":9,"error":"权限不足"}}}`, func(c *Client) error {
			_, err := c.OperateWxData(context.Background(), "a", json.RawMessage(`{}`), 0)
			return err
		}},
		{`{"code":0,"data":{"result":{"code":8,"error":"记录失败"}}}`, func(c *Client) error { _, err := c.GetRecord(context.Background()); return err }},
		{`{"code":0,"data":{"status":7}}`, func(c *Client) error { _, err := c.SendVerifyCode(context.Background(), "a", "123", 0); return err }},
		{`{"code":0,"data":{"status":-1}}`, func(c *Client) error { _, err := c.AddMobile(context.Background(), "a", "123", "000"); return err }},
		{`{"code":6,"message":"失败"}`, func(c *Client) error { return c.AddRecord(context.Background(), "u") }},
		{`{"code":0,"data":{"expire":4294967296}}`, func(c *Client) error { _, err := c.GetRuntimeSession(context.Background(), "a"); return err }},
		{`{"code":0,"data":null}`, func(c *Client) error { _, err := c.QrcodeAuthLogin(context.Background(), "uuid"); return err }},
	}
	for _, tt := range tests {
		t.Run(tt.body, func(t *testing.T) {
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { _, _ = io.WriteString(w, tt.body) }))
			defer server.Close()
			transport, _ := httpclient.New(httpclient.Options{BaseURL: server.URL})
			if err := tt.call(New(transport)); err == nil {
				t.Fatal("错误被静默吞掉")
			}
		})
	}
}

// TestInvalidArguments 验证非法 JSON、负操作值及缺失必填字段不会发出请求
func TestInvalidArguments(t *testing.T) {
	t.Parallel()
	c := New(nil)
	ctx := context.Background()
	calls := []func() error{
		func() error { _, err := c.JSLogin(ctx, ""); return err },
		func() error {
			_, err := c.GetSessionQRCode(ctx, coreport.MiniappSessionQRCodeParams{AppID: "a"})
			return err
		},
		func() error { _, err := c.OperateWxData(ctx, "a", json.RawMessage(`bad`), 0); return err },
		func() error { _, err := c.CloudCallFunction(ctx, "a", nil); return err },
		func() error { _, err := c.OperateWxData(ctx, "a", json.RawMessage(`{}`), -1); return err },
		func() error { _, err := c.SendVerifyCode(ctx, "a", "123", 2); return err },
		func() error { _, err := c.CheckVerifyCode(ctx, "a", "123", "000", -1); return err },
		func() error { _, err := c.GetAllMobile(ctx, ""); return err },
		func() error {
			_, err := c.OauthSdkApp(ctx, coreport.MiniappOauthSdkAppParams{AppID: "a", AvatarID: -1})
			return err
		},
		func() error { return c.DelMobile(ctx, "a", "") },
		func() error { _, err := c.UploadAvatarImg(ctx, "a", coreport.UploadSource{}); return err },
		func() error {
			_, err := c.UploadAvatarImg(ctx, "", coreport.UploadSource{URL: "https://example.invalid/avatar"})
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
