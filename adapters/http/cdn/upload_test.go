package cdn

import (
	"context"
	"errors"
	"io"
	"math"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/golemwx/frame/adapters/http/httpclient"
	"github.com/golemwx/frame/internal/coreport"
)

// newTestClient 建立只连接本地服务器的媒体适配器
func newTestClient(t *testing.T, handler http.HandlerFunc) *Client {
	t.Helper()
	server := httptest.NewServer(handler)
	t.Cleanup(server.Close)
	transport, err := httpclient.New(httpclient.Options{BaseURL: server.URL, Token: "adapter-test", Client: server.Client()})
	if err != nil {
		t.Fatal(err)
	}
	return New(transport)
}

// borrowedReader 记录上传来源是否被错误关闭
type borrowedReader struct {
	io.Reader      // 借用的数据来源
	closed    bool // 是否调用 Close
}

// Close 记录关闭行为
func (r *borrowedReader) Close() error { r.closed = true; return nil }

// TestUploadSingle 验证所有单文件路径、用途及 Reader 优先和 URL 原样传递
func TestUploadSingle(t *testing.T) {
	cases := []struct {
		name     string                                                             // 场景名称
		path     string                                                             // 预期路径
		purpose  string                                                             // 预期用途
		response string                                                             // 原始响应
		call     func(*Client, coreport.UploadSource) (coreport.MediaResult, error) // 上传操作
		check    func(coreport.MediaResult) bool                                    // 原始结构检查
	}{
		{"聊天图片", "/api/cdn/upload/image", "chat", `{"file_id":"f","new_msg_id":18446744073709551615,"thumb_size":3,"thumb_md5":"tm","thumb_width":2,"thumb_height":1}`, func(c *Client, s coreport.UploadSource) (coreport.MediaResult, error) {
			return c.UploadImage(context.Background(), s, coreport.UploadChat)
		}, func(r coreport.MediaResult) bool {
			return r.Image != nil && *r.NewMessageID == math.MaxUint64 && r.Thumb == nil
		}},
		{"记录图片", "/api/cdn/upload/image", "record", `{"file_id":"f","file_type":1,"thumb_id":"t","thumb_aes_key":"tk","thumb_file_type":1}`, func(c *Client, s coreport.UploadSource) (coreport.MediaResult, error) {
			return c.UploadImage(context.Background(), s, coreport.UploadRecord)
		}, func(r coreport.MediaResult) bool { return r.Image != nil && r.Thumb != nil && *r.Thumb.FileType == 1 }},
		{"默认用途图片", "/api/cdn/upload/image", "", `{}`, func(c *Client, s coreport.UploadSource) (coreport.MediaResult, error) {
			return c.UploadImage(context.Background(), s, "")
		}, func(r coreport.MediaResult) bool { return r.Image != nil && r.Thumb == nil }},
		{"文件", "/api/cdn/upload/file", "", `{"file_id":"f"}`, func(c *Client, s coreport.UploadSource) (coreport.MediaResult, error) {
			return c.UploadFile(context.Background(), s)
		}, func(r coreport.MediaResult) bool { return r.File != nil }},
		{"朋友圈图片", "/api/cdn/upload/moments/image", "", `{"file_url":"url","thumb_url":"thumb","file_key":"k","file_size":0}`, func(c *Client, s coreport.UploadSource) (coreport.MediaResult, error) {
			return c.UploadMomentsImage(context.Background(), s)
		}, func(r coreport.MediaResult) bool {
			return r.MomentsImage != nil && r.Image == nil && *r.URL == "url" && *r.FileKey == "k" && *r.Size == 0 && *r.Thumb.URL == "thumb"
		}},
	}
	for _, tt := range cases {
		for _, useReader := range []bool{false, true} {
			t.Run(tt.name+map[bool]string{false: "/URL", true: "/Reader"}[useReader], func(t *testing.T) {
				reader := &borrowedReader{Reader: strings.NewReader("payload")}
				source := coreport.UploadSource{URL: "https://unreachable.invalid/a?x=1&y=2", Name: "素材.bin", Size: 7}
				if useReader {
					source.Reader = reader
				}
				calls := 0
				client := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
					calls++
					if r.Method != "POST" || r.URL.Path != tt.path || r.Header.Get("Authorization") != "Bearer adapter-test" {
						t.Errorf("请求=%s %s headers=%v", r.Method, r.URL, r.Header)
					}
					if err := r.ParseMultipartForm(1024); err != nil {
						t.Error(err)
						return
					}
					defer func() { _ = r.MultipartForm.RemoveAll() }()
					if r.FormValue("purpose") != tt.purpose {
						t.Errorf("用途=%s", r.FormValue("purpose"))
					}
					if tt.path == "/api/cdn/upload/file" && r.FormValue("name") != "素材.bin" {
						t.Error("文件名丢失")
					}
					if useReader {
						if _, exists := r.MultipartForm.Value["url"]; exists {
							t.Error("Reader 存在时仍传 URL")
						}
						part, header, err := r.FormFile("file")
						if err != nil {
							t.Error(err)
							return
						}
						defer func() { _ = part.Close() }()
						body, _ := io.ReadAll(part)
						if string(body) != "payload" || header.Filename != "素材.bin" {
							t.Errorf("文件=%s name=%s", body, header.Filename)
						}
					} else if r.FormValue("url") != source.URL || len(r.MultipartForm.File) != 0 {
						t.Error("URL 来源错误")
					}
					_, _ = io.WriteString(w, `{"code":0,"data":`+tt.response+`}`)
				})
				result, err := tt.call(client, source)
				if err != nil || calls != 1 || reader.closed || !tt.check(result) {
					t.Fatalf("结果=%+v err=%v calls=%d closed=%v", result, err, calls, reader.closed)
				}
			})
		}
	}
}

// TestUploadVideoSources 验证各视频路径、用途和正文封面的独立来源矩阵
func TestUploadVideoSources(t *testing.T) {
	for _, purpose := range []string{"chat", "record", "moments"} {
		for _, videoReader := range []bool{false, true} {
			for _, thumbKind := range []string{"none", "url", "reader"} {
				t.Run(purpose+map[bool]string{false: "/URL/", true: "/Reader/"}[videoReader]+thumbKind, func(t *testing.T) {
					video := &borrowedReader{Reader: strings.NewReader("video")}
					thumb := &borrowedReader{Reader: strings.NewReader("thumb")}
					source := coreport.VideoSource{Video: coreport.UploadSource{URL: "video-url", Name: "v.mp4"}}
					if videoReader {
						source.Video.Reader = video
					}
					if thumbKind != "none" {
						source.Thumb = &coreport.UploadSource{URL: "thumb-url", Name: "t.jpg"}
					}
					if thumbKind == "reader" {
						source.Thumb.Reader = thumb
					}
					client := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
						path := "/api/cdn/upload/video"
						if purpose == "moments" {
							path = "/api/cdn/upload/moments/video"
						}
						if r.Method != "POST" || r.URL.Path != path {
							t.Errorf("请求=%s %s", r.Method, r.URL)
						}
						if err := r.ParseMultipartForm(1024); err != nil {
							t.Error(err)
							return
						}
						defer func() { _ = r.MultipartForm.RemoveAll() }()
						if purpose == "moments" {
							if _, ok := r.MultipartForm.Value["purpose"]; ok {
								t.Error("朋友圈混入聊天用途")
							}
						} else if r.FormValue("purpose") != purpose {
							t.Error("用途丢失")
						}
						if videoReader {
							if len(r.MultipartForm.File["video_file"]) != 1 || r.FormValue("video_url") != "" {
								t.Error("视频 Reader 错误")
							}
						} else if r.FormValue("video_url") != "video-url" || len(r.MultipartForm.File["video_file"]) != 0 {
							t.Error("视频 URL 错误")
						}
						switch thumbKind {
						case "none":
							if len(r.MultipartForm.File["thumb_file"]) != 0 || r.FormValue("thumb_url") != "" {
								t.Error("伪造封面")
							}
						case "url":
							if r.FormValue("thumb_url") != "thumb-url" || len(r.MultipartForm.File["thumb_file"]) != 0 {
								t.Error("封面 URL 错误")
							}
						case "reader":
							if len(r.MultipartForm.File["thumb_file"]) != 1 || r.FormValue("thumb_url") != "" {
								t.Error("封面 Reader 错误")
							}
						}
						if purpose == "moments" {
							_, _ = io.WriteString(w, `{"code":0,"data":{"file_url":"url","thumb_url":"thumb","file_id":"file","file_key":"key","file_md5":"md5","file_size":123,"video_width":3,"video_height":4,"duration":1.25}}`)
						} else {
							_, _ = io.WriteString(w, `{"code":0,"data":{"file_id":"file","file_type":4,"thumb_file_type":1,"thumb_id":"thumb","duration":1.25}}`)
						}
					})
					var result coreport.MediaResult
					var err error
					if purpose == "moments" {
						result, err = client.UploadMomentsVideo(context.Background(), source)
					} else {
						result, err = client.UploadVideo(context.Background(), source, coreport.UploadPurpose(purpose))
					}
					if err != nil || video.closed || thumb.closed || result.Duration == nil || *result.Duration != 1.25 || result.CreateTime != nil {
						t.Fatalf("结果=%+v err=%v closed=%v/%v", result, err, video.closed, thumb.closed)
					}
					if purpose == "moments" {
						if result.MomentsVideo == nil || result.Video != nil || *result.URL != "url" || *result.FileKey != "key" || *result.Thumb.URL != "thumb" {
							t.Fatalf("朋友圈结果=%+v", result)
						}
					} else if result.Video == nil || result.Thumb == nil || *result.Thumb.FileType != 1 {
						t.Fatalf("聊天结果=%+v", result)
					}
				})
			}
		}
	}
}

// TestUploadInvalid 验证空来源和明确空封面不发送网络请求
func TestUploadInvalid(t *testing.T) {
	calls := 0
	client := newTestClient(t, func(w http.ResponseWriter, r *http.Request) { calls++ })
	cases := []struct {
		name string                               // 场景名称
		call func() (coreport.MediaResult, error) // 上传操作
	}{
		{"图片", func() (coreport.MediaResult, error) {
			return client.UploadImage(context.Background(), coreport.UploadSource{}, coreport.UploadChat)
		}},
		{"文件", func() (coreport.MediaResult, error) {
			return client.UploadFile(context.Background(), coreport.UploadSource{})
		}},
		{"朋友圈图片", func() (coreport.MediaResult, error) {
			return client.UploadMomentsImage(context.Background(), coreport.UploadSource{})
		}},
		{"视频", func() (coreport.MediaResult, error) {
			return client.UploadVideo(context.Background(), coreport.VideoSource{}, coreport.UploadChat)
		}},
		{"朋友圈视频", func() (coreport.MediaResult, error) {
			return client.UploadMomentsVideo(context.Background(), coreport.VideoSource{})
		}},
		{"空封面", func() (coreport.MediaResult, error) {
			return client.UploadVideo(context.Background(), coreport.VideoSource{Video: coreport.UploadSource{URL: "video"}, Thumb: &coreport.UploadSource{}}, coreport.UploadRecord)
		}},
		{"朋友圈空封面", func() (coreport.MediaResult, error) {
			return client.UploadMomentsVideo(context.Background(), coreport.VideoSource{Video: coreport.UploadSource{URL: "video"}, Thumb: &coreport.UploadSource{}})
		}},
	}
	for _, tt := range cases {
		t.Run(tt.name, func(t *testing.T) {
			_, err := tt.call()
			got, ok := errors.AsType[*coreport.Error](err)
			if !ok || got.Kind != coreport.ErrorInvalidArgument {
				t.Fatalf("err=%v", err)
			}
		})
	}
	if calls != 0 {
		t.Errorf("无效来源发送 %d 次请求", calls)
	}
}

// TestUploadFailures 验证外壳失败、类型错误及取消不重试
func TestUploadFailures(t *testing.T) {
	cases := []struct {
		name string             // 场景名称
		body string             // 响应体
		kind coreport.ErrorKind // 期望错误
	}{
		{"业务失败", `{"code":-8,"message":"失败"}`, coreport.ErrorBusiness},
		{"畸形", `{"code":0,"data":{"file_size":4294967296}}`, coreport.ErrorMalformedResponse},
		{"空数据", `{"code":0,"data":null}`, coreport.ErrorMalformedResponse},
	}
	for _, tt := range cases {
		t.Run(tt.name, func(t *testing.T) {
			calls := 0
			client := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
				calls++
				_, _ = io.Copy(io.Discard, r.Body)
				_, _ = io.WriteString(w, tt.body)
			})
			_, err := client.UploadFile(context.Background(), coreport.UploadSource{URL: "file-url"})
			got, ok := errors.AsType[*coreport.Error](err)
			if !ok || got.Kind != tt.kind || calls != 1 {
				t.Fatalf("err=%v calls=%d", err, calls)
			}
		})
	}
	t.Run("取消", func(t *testing.T) {
		calls := 0
		client := newTestClient(t, func(w http.ResponseWriter, r *http.Request) { calls++ })
		ctx, cancel := context.WithCancel(context.Background())
		cancel()
		reader := &borrowedReader{Reader: strings.NewReader("data")}
		_, err := client.UploadFile(ctx, coreport.UploadSource{Reader: reader})
		if !errors.Is(err, context.Canceled) || calls != 0 || reader.closed {
			t.Fatalf("err=%v calls=%d closed=%v", err, calls, reader.closed)
		}
	})
}
