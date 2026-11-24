package user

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
	"strings"
	"sync/atomic"
	"testing"

	"github.com/golemwx/frame/adapters/http/httpclient"
	"github.com/golemwx/frame/internal/coreport"
)

// testClient 创建连接人工本地服务的账号客户端
func testClient(t *testing.T, handler http.HandlerFunc) *Client {
	t.Helper()
	server := httptest.NewServer(handler)
	t.Cleanup(server.Close)
	transport, err := httpclient.New(httpclient.Options{BaseURL: server.URL, Client: server.Client()})
	if err != nil {
		t.Fatal(err)
	}
	return New(transport)
}

// sameJSON 精确比较 JSON 字段和数字，区分缺失与显式空值
func sameJSON(t *testing.T, got []byte, want string) {
	t.Helper()
	var actual, expected map[string]any
	decoder := json.NewDecoder(bytes.NewReader(got))
	decoder.UseNumber()
	if err := decoder.Decode(&actual); err != nil {
		t.Errorf("请求 JSON 无效: %v", err)
		return
	}
	decoder = json.NewDecoder(strings.NewReader(want))
	decoder.UseNumber()
	if err := decoder.Decode(&expected); err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(actual, expected) {
		t.Errorf("请求 = %s，期望 %s", got, want)
	}
}

// TestRoutes 验证非上传的账号路由、参数位置以及字段存在性和整数精度
func TestRoutes(t *testing.T) {
	cases := []struct {
		name   string                    // 用例名称
		method string                    // 请求方法
		path   string                    // 请求路径
		query  url.Values                // 查询字段
		body   string                    // 预期 JSON，无正文时为空
		data   string                    // 人工响应
		invoke func(*testing.T, *Client) // 调用与断言
	}{
		{"资料", http.MethodGet, "/api/user/profile", nil, "", `{"base_response":{"code":0,"message":{}},"user_info":{"user_name":{},"gender":0,"facebook_userid":18446744073709551615,"avatar_buffer":"AP8="},"user_info_ext":{"extend_xml":{},"extend_status":18446744073709551615}}`, func(t *testing.T, c *Client) {
			result, err := c.GetProfile(context.Background())
			if err != nil || result.UserInfo == nil || result.UserInfo.UserName == nil || result.UserInfo.Gender == nil || *result.UserInfo.Gender != 0 || result.UserInfo.FacebookUserID == nil || *result.UserInfo.FacebookUserID != ^uint64(0) || !reflect.DeepEqual(result.UserInfo.AvatarBuffer, []byte{0, 255}) || result.UserInfo.NickName != nil || result.UserInfoExt.ExtendXML == nil || *result.UserInfoExt.ExtendStatus != ^uint64(0) {
				t.Fatalf("资料可选字段错误: %+v, %v", result, err)
			}
		}},
		{"清空资料", http.MethodPut, "/api/user/profile", nil, `{"nickname":"","gender":0,"country":"","province":"","city":"","signature":""}`, `{"code":0,"result":{"count":0,"codes":[],"messages":[]}}`, func(t *testing.T, c *Client) {
			empty := ""
			gender := int32(0)
			result, err := c.UpdateProfile(context.Background(), coreport.UserUpdateProfileParam{Nickname: &empty, Gender: &gender, Country: &empty, Province: &empty, City: &empty, Signature: &empty})
			if err != nil || result.Result == nil || result.Result.Count == nil || result.Result.Codes == nil {
				t.Fatalf("资料修改结果错误: %+v, %v", result, err)
			}
		}},
		{"不提供更新", http.MethodPut, "/api/user/profile", nil, `{}`, `{"code":0}`, func(t *testing.T, c *Client) {
			result, err := c.UpdateProfile(context.Background(), coreport.UserUpdateProfileParam{})
			if err != nil || result.Result != nil {
				t.Fatalf("缺失字段被补值: %+v, %v", result, err)
			}
		}},
		{"二维码零样式", http.MethodGet, "/api/user/qrcode", url.Values{"style": {"0"}}, "", `{"qrcode_buffer":{"size":2,"data":"AP8="},"style":0,"footer_wording":""}`, func(t *testing.T, c *Client) {
			result, err := c.GetQRCode(context.Background(), 0)
			if err != nil || result.Style == nil || *result.Style != 0 || result.FooterWording == nil || !reflect.DeepEqual(result.QRCodeBuffer.Data, []byte{0, 255}) || result.RevokeQRCodeID != nil {
				t.Fatalf("二维码结果错误: %+v, %v", result, err)
			}
		}},
		{"二维码最大样式", http.MethodGet, "/api/user/qrcode", url.Values{"style": {"4294967295"}}, "", `{"style":4294967295}`, func(t *testing.T, c *Client) {
			result, err := c.GetQRCode(context.Background(), ^uint32(0))
			if err != nil || result.Style == nil || *result.Style != ^uint32(0) {
				t.Fatalf("样式数值丢失: %+v, %v", result, err)
			}
		}},
		{"隐私零值", http.MethodPut, "/api/user/privacy", nil, `{"function":1,"value":0}`, `{"code":0,"result":{"codes":[0]}}`, func(t *testing.T, c *Client) {
			_, err := c.SetPrivacy(context.Background(), 1, 0)
			if err != nil {
				t.Fatal(err)
			}
		}},
		{"微信号", http.MethodPut, "/api/user/alias", nil, `{"alias":"wx&alias"}`, `{"base_response":{"code":0,"message":{}}}`, func(t *testing.T, c *Client) {
			result, err := c.SetAlias(context.Background(), "wx&alias")
			if err != nil || result.BaseResponse == nil || result.BaseResponse.Message == nil {
				t.Fatalf("微信号结果错误: %+v, %v", result, err)
			}
		}},
		{"安全设备", http.MethodGet, "/api/user/safety/devices", nil, "", `{"info":{"device_list":[{"uuid":"","last_time":18446744073709551615}],"has_voice":false,"has_face":false}}`, func(t *testing.T, c *Client) {
			result, err := c.GetSafetyInfo(context.Background())
			if err != nil || result.Info == nil || result.Info.HasVoice == nil || *result.Info.HasVoice || result.Info.SwitchVoice != nil || result.Info.DeviceList[0].UUID == nil || *result.Info.DeviceList[0].LastTime != ^uint64(0) {
				t.Fatalf("安全资料精度或存在性错误: %+v, %v", result, err)
			}
		}},
		{"删除安全设备", http.MethodDelete, "/api/user/safety/devices", url.Values{"uuid": {"a/b? c&d=中文"}}, "", `{"rest_count":18446744073709551615}`, func(t *testing.T, c *Client) {
			result, err := c.DelSafeDevice(context.Background(), "a/b? c&d=中文")
			if err != nil || result.RestCount == nil || *result.RestCount != ^uint64(0) {
				t.Fatalf("设备数精度丢失: %+v, %v", result, err)
			}
		}},
		{"零步数", http.MethodPost, "/api/user/motion", nil, `{"device_id":"device","device_type":"type-string","step_count":0}`, `{"device_info":{"step_count":0,"is_apple_watch":false,"is_white_list":false}}`, func(t *testing.T, c *Client) {
			result, err := c.ReportMotion(context.Background(), "device", "type-string", 0)
			if err != nil || result.DeviceInfo == nil || result.DeviceInfo.StepCount == nil || *result.DeviceInfo.StepCount != 0 || result.DeviceInfo.IsAppleWatch == nil || *result.DeviceInfo.IsAppleWatch || result.DeviceInfo.IsLocalIphone != nil {
				t.Fatalf("运动结果错误: %+v, %v", result, err)
			}
		}},
		{"最大有符号步数", http.MethodPost, "/api/user/motion", nil, `{"device_id":"device","device_type":"type-string","step_count":9223372036854775807}`, `{}`, func(t *testing.T, c *Client) {
			_, err := c.ReportMotion(context.Background(), "device", "type-string", 1<<63-1)
			if err != nil {
				t.Fatal(err)
			}
		}},
	}
	for _, test := range cases {
		t.Run(test.name, func(t *testing.T) {
			var calls atomic.Int32
			client := testClient(t, func(w http.ResponseWriter, r *http.Request) {
				calls.Add(1)
				if r.Method != test.method || r.URL.Path != test.path || r.URL.Query().Encode() != test.query.Encode() {
					t.Errorf("路由或参数位置错误: %s %s", r.Method, r.URL)
				}
				body, err := io.ReadAll(r.Body)
				if err != nil {
					t.Error(err)
				}
				if test.body == "" {
					if len(body) != 0 {
						t.Errorf("不应携带请求正文: %s", body)
					}
				} else {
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

// borrowedReader 检测上传是否错误关闭调用方持有的数据源
type borrowedReader struct {
	*strings.Reader      // 借用的数据源
	closed          bool // 是否被关闭
}

// Close 记录错误的所有权转移
func (r *borrowedReader) Close() error {
	r.closed = true
	return nil
}

// TestUploadAvatar 验证 multipart file 内容和借用来源的关闭边界
func TestUploadAvatar(t *testing.T) {
	source := &borrowedReader{Reader: strings.NewReader("synthetic-avatar-bytes")}
	var calls atomic.Int32
	client := testClient(t, func(w http.ResponseWriter, r *http.Request) {
		calls.Add(1)
		if r.Method != http.MethodPost || r.URL.Path != "/api/user/avatar" {
			t.Errorf("上传路由错误: %s %s", r.Method, r.URL)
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
		defer func() { _ = part.Close() }()
		content, err := io.ReadAll(part)
		if err != nil {
			t.Error(err)
		}
		if part.FormName() != "file" || part.FileName() == "" || string(content) != "synthetic-avatar-bytes" {
			t.Errorf("文件分片错误: %q, %q", part.FormName(), content)
		}
		if _, err := reader.NextPart(); err != io.EOF {
			t.Errorf("不应添加 URL 或额外分片: %v", err)
		}
		_, _ = io.WriteString(w, `{"code":0,"data":{"base_response":{"code":0},"size":0,"offset":0,"final_md5":"","big_avatar_url":"large"}}`)
	})
	result, err := client.UploadAvatar(context.Background(), coreport.UploadSource{Reader: source, URL: "https://example.invalid/ignored"})
	if err != nil || result.Size == nil || *result.Size != 0 || result.FinalMD5 == nil || result.SmallAvatarURL != nil {
		t.Fatalf("上传结果错误: %+v, %v", result, err)
	}
	if source.closed {
		t.Error("借用的 Reader 被关闭")
	}
	if calls.Load() != 1 {
		t.Errorf("上传次数 = %d", calls.Load())
	}
}

// TestUploadAvatarURL 验证 URL-only 头像直接提交 Core 而不产生文件分片
func TestUploadAvatarURL(t *testing.T) {
	client := testClient(t, func(w http.ResponseWriter, r *http.Request) {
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
		value, err := io.ReadAll(part)
		if err != nil || part.FormName() != "url" || string(value) != "https://example.invalid/avatar.png" {
			t.Errorf("头像 URL 字段错误: field=%q value=%q err=%v", part.FormName(), value, err)
		}
		if _, err := reader.NextPart(); err != io.EOF {
			t.Errorf("URL-only 请求不应包含文件: %v", err)
		}
		_, _ = io.WriteString(w, `{"code":0,"data":{"base_response":{"code":0}}}`)
	})
	if _, err := client.UploadAvatar(context.Background(), coreport.UploadSource{URL: "https://example.invalid/avatar.png"}); err != nil {
		t.Fatal(err)
	}
}

// TestUploadNilSource 验证缺少来源时不发送空文件伪装成功
func TestUploadNilSource(t *testing.T) {
	var calls atomic.Int32
	client := testClient(t, func(w http.ResponseWriter, r *http.Request) { calls.Add(1) })
	_, err := client.UploadAvatar(context.Background(), coreport.UploadSource{})
	failure, ok := errors.AsType[*coreport.Error](err)
	if !ok || failure.Kind != coreport.ErrorInvalidArgument {
		t.Fatalf("应拒绝空来源: %v", err)
	}
	if calls.Load() != 0 {
		t.Errorf("空来源仍发送请求: %d", calls.Load())
	}
}

// TestFailures 验证写操作和读取操作的业务失败、格式失败与不重试约定
func TestFailures(t *testing.T) {
	cases := []struct {
		name     string              // 用例名称
		response string              // 人工响应
		kind     coreport.ErrorKind  // 预期错误类别
		code     int64               // 原始业务码
		invoke   func(*Client) error // 待验证调用
	}{
		{"基础业务失败", `{"code":0,"data":{"base_response":{"code":-1,"message":{"value":"资料失败"}}}}`, coreport.ErrorBusiness, -1, func(c *Client) error { _, err := c.GetProfile(context.Background()); return err }},
		{"更新逐项失败", `{"code":0,"data":{"code":0,"result":{"codes":[0,-2],"messages":[{}, {"content":"修改失败"}]}}}`, coreport.ErrorBusiness, -2, func(c *Client) error {
			_, err := c.UpdateProfile(context.Background(), coreport.UserUpdateProfileParam{})
			return err
		}},
		{"隐私顶层失败", `{"code":0,"data":{"code":-3}}`, coreport.ErrorBusiness, -3, func(c *Client) error { _, err := c.SetPrivacy(context.Background(), 1, 0); return err }},
		{"微信号失败", `{"code":0,"data":{"base_response":{"code":-4}}}`, coreport.ErrorBusiness, -4, func(c *Client) error { _, err := c.SetAlias(context.Background(), "alias"); return err }},
		{"删除外壳失败", `{"code":-5,"message":"拒绝"}`, coreport.ErrorBusiness, -5, func(c *Client) error { _, err := c.DelSafeDevice(context.Background(), "id"); return err }},
		{"步数响应损坏", `{"code":0,"data":`, coreport.ErrorMalformedResponse, 0, func(c *Client) error { _, err := c.ReportMotion(context.Background(), "id", "type", 0); return err }},
		{"安全设备空结果", `{"code":0,"data":null}`, coreport.ErrorMalformedResponse, 0, func(c *Client) error { _, err := c.GetSafetyInfo(context.Background()); return err }},
		{"头像外壳失败", `{"code":-6}`, coreport.ErrorBusiness, -6, func(c *Client) error {
			_, err := c.UploadAvatar(context.Background(), coreport.UploadSource{Reader: strings.NewReader("avatar")})
			return err
		}},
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
				t.Errorf("失败后重试请求: %d", calls.Load())
			}
		})
	}
}
