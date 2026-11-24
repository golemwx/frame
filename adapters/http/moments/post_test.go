package moments

import (
	"context"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"reflect"
	"strings"
	"testing"
	"time"

	"github.com/golemwx/frame/adapters/http/httpclient"
	"github.com/golemwx/frame/internal/coreport"
)

// trackedReader 记录本次发布独占媒体是否关闭
type trackedReader struct {
	io.Reader      // 媒体内容
	closed    bool // 已关闭状态
}

// Close 记录关闭，不影响其他来源
func (r *trackedReader) Close() error { r.closed = true; return nil }

// TestPostMultipart 验证媒体顺序、表单字段和本次独占流的释放
func TestPostMultipart(t *testing.T) {
	t.Parallel()
	for _, video := range []bool{false, true} {
		t.Run(map[bool]string{false: "images", true: "video"}[video], func(t *testing.T) {
			t.Parallel()
			first := &trackedReader{Reader: strings.NewReader("first")}
			second := &trackedReader{Reader: strings.NewReader("second")}
			firstFile := coreport.MomentsPostFile{Size: 5, Open: func() (io.ReadCloser, error) { return first, nil }}
			secondFile := coreport.MomentsPostFile{Size: 6, Open: func() (io.ReadCloser, error) { return second, nil }}
			params := coreport.MomentsPostParams{Content: "正文", ClientID: "client", Privacy: 0, WithUsers: []string{"u", "v"}, VisibleUsers: []string{"u", "v"}, Blacklist: []string{"x"}, AppName: "应用", AppID: "app"}
			if video {
				params.Video = &firstFile
				params.Cover = &secondFile
			} else {
				params.Images = []coreport.MomentsPostFile{firstFile, secondFile}
				params.ImagesURL = "https://example.invalid/3,https://example.invalid/4"
			}
			calls := 0
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				calls++
				if r.Method != "POST" || r.URL.Path != "/api/moments" {
					t.Errorf("发布路由错误: %s %s", r.Method, r.URL)
				}
				reader, err := r.MultipartReader()
				if err != nil {
					t.Error(err)
					w.WriteHeader(400)
					return
				}
				fields := make(map[string][]string)
				var files []string
				for {
					part, err := reader.NextPart()
					if errors.Is(err, io.EOF) {
						break
					}
					if err != nil {
						t.Error(err)
						return
					}
					data, err := io.ReadAll(part)
					if err != nil {
						t.Error(err)
						return
					}
					if part.FileName() != "" {
						files = append(files, part.FormName()+":"+string(data))
					} else {
						fields[part.FormName()] = append(fields[part.FormName()], string(data))
					}
					_ = part.Close()
				}
				wantFiles := []string{"images:first", "images:second"}
				if video {
					wantFiles = []string{"video:first", "cover:second"}
				}
				if !reflect.DeepEqual(files, wantFiles) {
					t.Errorf("素材顺序=%v", files)
				}
				want := map[string][]string{"content": {"正文"}, "client_id": {"client"}, "privacy": {"0"}, "with_users": {"u", "v"}, "visible_users": {"u", "v"}, "blacklist": {"x"}, "app_name": {"应用"}, "app_id": {"app"}, "images_url": {params.ImagesURL}, "video_url": {""}, "cover_url": {""}}
				if !reflect.DeepEqual(fields, want) {
					t.Errorf("表单=%v, 期望=%v", fields, want)
				}
				_, _ = io.WriteString(w, `{"code":0,"data":{"object":{"id":18446744073709551615},"spam_tips":"提示"}}`)
			}))
			defer server.Close()
			transport, _ := httpclient.New(httpclient.Options{BaseURL: server.URL})
			got, err := New(transport).Post(context.Background(), params)
			if err != nil || calls != 1 || !first.closed || !second.closed || got.Object == nil || got.Object.ID == nil || *got.Object.ID != 18446744073709551615 || got.SpamTips == nil || *got.SpamTips != "提示" {
				t.Fatalf("发布=%#v, 错误=%v, 次数=%d, 关闭=%v/%v", got, err, calls, first.closed, second.closed)
			}
		})
	}
}

// TestPostSources 验证纯文本和远程素材来源仍使用表单而非 JSON
func TestPostSources(t *testing.T) {
	t.Parallel()
	for _, params := range []coreport.MomentsPostParams{{Content: "正文"}, {ImagesURL: "https://example.invalid/i"}, {VideoURL: "https://example.invalid/v", CoverURL: "https://example.invalid/c"}} {
		t.Run(params.Content+params.ImagesURL+params.VideoURL, func(t *testing.T) {
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				if err := r.ParseMultipartForm(1024); err != nil {
					t.Error(err)
					return
				}
				if r.MultipartForm != nil {
					defer func() { _ = r.MultipartForm.RemoveAll() }()
				}
				if r.FormValue("content") != params.Content || r.FormValue("images_url") != params.ImagesURL || r.FormValue("video_url") != params.VideoURL || r.FormValue("cover_url") != params.CoverURL {
					t.Errorf("来源丢失: %v", r.Form)
				}
				_, _ = io.WriteString(w, `{"code":0,"data":{}}`)
			}))
			defer server.Close()
			transport, _ := httpclient.New(httpclient.Options{BaseURL: server.URL})
			if _, err := New(transport).Post(context.Background(), params); err != nil {
				t.Fatal(err)
			}
		})
	}
}

// TestPostCleanup 验证后续打开失败、服务器失败和取消均释放已打开流
func TestPostCleanup(t *testing.T) {
	t.Parallel()
	sentinel := errors.New("打开失败")
	first := &trackedReader{Reader: strings.NewReader("data")}
	params := coreport.MomentsPostParams{Images: []coreport.MomentsPostFile{{Open: func() (io.ReadCloser, error) { return first, nil }}, {Open: func() (io.ReadCloser, error) { return nil, sentinel }}}}
	_, err := New(nil).Post(context.Background(), params)
	if !errors.Is(err, sentinel) || !first.closed {
		t.Fatalf("打开失败未释放: 错误=%v,关闭=%v", err, first.closed)
	}
	for _, body := range []string{`{"code":5,"message":"拒绝"}`, `{"code":0,"data":{"base_response":{"code":-1}}}`} {
		t.Run(body, func(t *testing.T) {
			reader := &trackedReader{Reader: strings.NewReader("data")}
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				_, _ = io.Copy(io.Discard, r.Body)
				_, _ = io.WriteString(w, body)
			}))
			defer server.Close()
			transport, _ := httpclient.New(httpclient.Options{BaseURL: server.URL})
			_, err := New(transport).Post(context.Background(), coreport.MomentsPostParams{Images: []coreport.MomentsPostFile{{Open: func() (io.ReadCloser, error) { return reader, nil }}}})
			if err == nil || !reader.closed {
				t.Fatalf("失败未释放: 错误=%v,关闭=%v", err, reader.closed)
			}
		})
	}
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	opened := false
	_, err = New(nil).Post(ctx, coreport.MomentsPostParams{Images: []coreport.MomentsPostFile{{Open: func() (io.ReadCloser, error) { opened = true; return io.NopCloser(strings.NewReader("")), nil }}}})
	if !errors.Is(err, context.Canceled) || opened {
		t.Fatalf("取消后仍打开来源: 错误=%v,打开=%v", err, opened)
	}
}

// TestInvalidArguments 验证素材冲突和标识错误在任何来源打开前被拒绝
func TestInvalidArguments(t *testing.T) {
	t.Parallel()
	c := New(nil)
	ctx := context.Background()
	opened := false
	file := coreport.MomentsPostFile{Open: func() (io.ReadCloser, error) { opened = true; return io.NopCloser(strings.NewReader("")), nil }}
	calls := []func() error{
		func() error { _, err := c.Detail(ctx, 0); return err },
		func() error { _, err := c.Delete(ctx, 0); return err },
		func() error { _, err := c.SetPrivacy(ctx, 0, false); return err },
		func() error { _, err := c.Comment(ctx, coreport.MomentsCommentParams{ID: 1, Type: 1}); return err },
		func() error { _, err := c.Operate(ctx, nil); return err },
		func() error { _, err := c.Operate(ctx, []coreport.MomentsOperation{{ID: 1, Type: 6}}); return err },
		func() error {
			_, err := c.Post(ctx, coreport.MomentsPostParams{Images: []coreport.MomentsPostFile{file}, Video: &file})
			return err
		},
		func() error {
			_, err := c.Post(ctx, coreport.MomentsPostParams{Images: []coreport.MomentsPostFile{file}, ImagesURL: strings.Repeat("https://example.invalid/i,", 9)})
			return err
		},
		func() error {
			_, err := c.Post(ctx, coreport.MomentsPostParams{Images: []coreport.MomentsPostFile{{}}})
			return err
		},
	}
	for _, call := range calls {
		var domain *coreport.Error
		if err := call(); !errors.As(err, &domain) || domain.Kind != coreport.ErrorInvalidArgument {
			t.Fatalf("应返回参数错误: %v", err)
		}
	}
	if opened {
		t.Fatal("参数错误仍打开了素材")
	}
}

// TestPostExpiredBeforeOpen 验证打开媒体前的期限错误不会被误报为主动取消
func TestPostExpiredBeforeOpen(t *testing.T) {
	t.Parallel()

	ctx, cancel := context.WithDeadline(context.Background(), time.Unix(0, 0))
	defer cancel()

	opened := false
	file := coreport.MomentsPostFile{Open: func() (io.ReadCloser, error) {
		opened = true
		return io.NopCloser(strings.NewReader("image")), nil
	}}

	_, err := new(Client).Post(ctx, coreport.MomentsPostParams{Images: []coreport.MomentsPostFile{file}})
	domain, ok := errors.AsType[*coreport.Error](err)
	if !ok || domain.Kind != coreport.ErrorDeadline || !errors.Is(err, context.DeadlineExceeded) {
		t.Fatalf("期望保留期限错误，得到 %v", err)
	}
	if opened {
		t.Fatal("期限已过仍打开了媒体")
	}
}
