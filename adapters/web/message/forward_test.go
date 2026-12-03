package message

import (
	"context"
	"io"
	"math"
	"net/http"
	"testing"

	"github.com/golemwx/frame/internal/coreport"
)

// TestForwardXML 验证完整 XML 原文及对应响应类型，不走上传接口
func TestForwardXML(t *testing.T) {
	cases := []struct {
		name  string                                                                      // 媒体类型
		call  func(*Client, context.Context, string, string) (coreport.SendResult, error) // 转发操作
		check func(coreport.SendResult) bool                                              // 原始响应类型检查
	}{
		{"image", (*Client).ForwardXMLImage, func(r coreport.SendResult) bool { return r.Image != nil }},
		{"video", (*Client).ForwardXMLVideo, func(r coreport.SendResult) bool { return r.Video != nil }},
		{"file", (*Client).ForwardXMLFile, func(r coreport.SendResult) bool { return r.App != nil }},
	}
	for _, tt := range cases {
		t.Run(tt.name, func(t *testing.T) {
			calls := 0
			client := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
				calls++
				if r.Method != "POST" || r.URL.Path != "/api/message/forward/xml/"+tt.name {
					t.Errorf("请求=%s %s", r.Method, r.URL)
				}
				body, _ := io.ReadAll(r.Body)
				assertJSON(t, body, `{"receiver":"r","xml":" <msg>\n&amp;<x/> </msg> "}`)
				_, _ = io.WriteString(w, `{"code":0,"data":{}}`)
			})
			result, err := tt.call(client, context.Background(), "r", " <msg>\n&amp;<x/> </msg> ")
			if err != nil || calls != 1 || !tt.check(result) {
				t.Fatalf("结果=%+v err=%v calls=%d", result, err, calls)
			}
		})
	}
}

// TestForwardCDN 验证 CDN 资源字段、巨大附件长度和可选版本不丢失
func TestForwardCDN(t *testing.T) {
	cases := []struct {
		name string                                     // 场景名称
		path string                                     // 转发路径
		body string                                     // 期望 JSON
		call func(*Client) (coreport.SendResult, error) // 被测操作
	}{
		{"图片", "image", `{"receiver":"r","aes_key":"key","file_id":"mid","big_file_id":"big","thumb_aes_key":"tk","thumb_id":"thumb","file_size":1,"big_file_size":2,"thumb_size":3,"thumb_height":4,"thumb_width":5,"encrypt_version":6}`, func(c *Client) (coreport.SendResult, error) {
			return c.ForwardCDNImage(context.Background(), "r", coreport.ImageInfo{AESKey: "key", FileID: "mid", BigFileID: "big", ThumbAESKey: "tk", ThumbID: "thumb", FileSize: 1, BigFileSize: 2, ThumbSize: 3, ThumbHeight: 4, ThumbWidth: 5, EncryptVersion: 6})
		}},
		{"视频省略版本", "video", `{"receiver":"r","aes_key":"key","file_id":"file","file_md5":"md5","new_md5":"new","thumb_id":"thumb","thumb_aes_key":"tk","file_size":1,"duration":2,"thumb_size":3,"thumb_width":4,"thumb_height":5}`, func(c *Client) (coreport.SendResult, error) {
			return c.ForwardCDNVideo(context.Background(), "r", coreport.VideoInfo{AESKey: "key", FileID: "file", MD5: "md5", NewMD5: "new", ThumbID: "thumb", ThumbAESKey: "tk", FileSize: 1, Duration: 2, ThumbSize: 3, ThumbWidth: 4, ThumbHeight: 5})
		}},
		{"视频明确零版本", "video", `{"receiver":"r","aes_key":"","file_id":"","file_size":0,"duration":0,"encrypt_version":0}`, func(c *Client) (coreport.SendResult, error) {
			return c.ForwardCDNVideo(context.Background(), "r", coreport.VideoInfo{EncryptVersion: new(uint32(0))})
		}},
		{"附件", "file", `{"receiver":"r","file_name":"name","file_id":"file","aes_key":"key","file_size":18446744073709551615,"file_md5":"md5","attach_id":"attach","file_ext":"zip","encrypt_version":1,"is_large_file":true,"app_id":"app","sdk_version":"sdk"}`, func(c *Client) (coreport.SendResult, error) {
			return c.ForwardCDNFile(context.Background(), "r", coreport.FileInfo{FileName: "name", FileID: "file", AESKey: "key", FileSize: math.MaxUint64, MD5: "md5", AttachID: "attach", FileExt: "zip", EncryptVersion: 1, IsLargeFile: true, AppID: "app", SDKVersion: "sdk"})
		}},
	}
	for _, tt := range cases {
		t.Run(tt.name, func(t *testing.T) {
			calls := 0
			client := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
				calls++
				if r.Method != "POST" || r.URL.Path != "/api/message/forward/cdn/"+tt.path {
					t.Errorf("请求=%s %s", r.Method, r.URL)
				}
				body, _ := io.ReadAll(r.Body)
				assertJSON(t, body, tt.body)
				_, _ = io.WriteString(w, `{"code":0,"data":{}}`)
			})
			if _, err := tt.call(client); err != nil || calls != 1 {
				t.Fatalf("err=%v calls=%d", err, calls)
			}
		})
	}
}

// TestRevoke 验证所有 uint64 原样传递，零参数也不被历史记录拦截
func TestRevoke(t *testing.T) {
	for _, huge := range []bool{false, true} {
		t.Run(map[bool]string{false: "零值", true: "大整数"}[huge], func(t *testing.T) {
			var newID, clientID, createTime uint64
			want := `{"receiver":"r","new_id":0,"client_id":0,"create_time":0}`
			if huge {
				newID = math.MaxUint64
				clientID = 9007199254740993
				createTime = math.MaxUint64 - 1
				want = `{"receiver":"r","new_id":18446744073709551615,"client_id":9007199254740993,"create_time":18446744073709551614}`
			}
			client := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
				if r.Method != "POST" || r.URL.Path != "/api/message/revoke" {
					t.Errorf("请求=%s %s", r.Method, r.URL)
				}
				body, _ := io.ReadAll(r.Body)
				assertJSON(t, body, want)
				_, _ = io.WriteString(w, `{"code":0,"data":{"base_response":{"code":-7,"message":{"value":"超期"}},"introduction":"","sys_wording":"无权"}}`)
			})
			result, err := client.Revoke(context.Background(), "r", newID, clientID, createTime)
			if err != nil || result.Raw == nil || result.Result.Code != -7 || result.Result.Message != "超期" || result.Introduction == nil || *result.Introduction != "" || result.SystemWording == nil || *result.SystemWording != "无权" {
				t.Fatalf("结果=%+v err=%v", result, err)
			}
		})
	}
}
