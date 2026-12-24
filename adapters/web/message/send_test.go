package message

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"io"
	"math"
	"net/http"
	"net/http/httptest"
	"reflect"
	"strings"
	"testing"

	"github.com/golemwx/frame/adapters/web/httpclient"
	"github.com/golemwx/frame/internal/coreport"
)

// newTestClient 建立仅连接本地测试服务器的适配器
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

// assertJSON 比较 JSON 结构，并通过 Number 保留精确整数
func assertJSON(t *testing.T, got []byte, want string) {
	t.Helper()
	decode := func(data []byte) any {
		decoder := json.NewDecoder(bytes.NewReader(data))
		decoder.UseNumber()
		var value any
		if err := decoder.Decode(&value); err != nil {
			t.Fatal(err)
		}
		return value
	}
	if !reflect.DeepEqual(decode(got), decode([]byte(want))) {
		t.Errorf("JSON = %s，期望 %s", got, want)
	}
}

// TestSendJSON 验证各 JSON 发送接口、准确字段及实际响应类型
func TestSendJSON(t *testing.T) {
	cases := []struct {
		name     string                                     // 场景名称
		path     string                                     // 期望路径
		body     string                                     // 期望 JSON
		response string                                     // Core 来源响应
		call     func(*Client) (coreport.SendResult, error) // 被测操作
		check    func(coreport.SendResult) bool             // 来源类型检查
	}{
		{"文本", "text", `{"receiver":"r","content":" <>&\n正文 ","remind":"u,v"}`, `{"list":[{"new_id":18446744073709551615}]}`, func(c *Client) (coreport.SendResult, error) {
			return c.SendText(context.Background(), "r", " <>&\n正文 ", "u,v")
		}, func(r coreport.SendResult) bool { return r.Text != nil }},
		{"拍一拍", "pat", `{"receiver":"r","patted_username":"p"}`, `{"id":18446744073709551615}`, func(c *Client) (coreport.SendResult, error) { return c.SendPat(context.Background(), "r", "p") }, func(r coreport.SendResult) bool { return r.Pat != nil }},
		{"引用", "quote", `{"receiver":"r","content":"reply","refer":{"type":1,"new_id":18446744073709551615,"from_user":"wxid_from","chat_user":"wxid_member","display_name":"昵称","content":"原消息","source":"","create_time":1700000000}}`, `{"new_id":18446744073709551615}`, func(c *Client) (coreport.SendResult, error) {
			return c.SendQuote(context.Background(), "r", "reply", coreport.QuoteReference{
				Type: 1, NewID: math.MaxUint64, FromUser: "wxid_from", ChatUser: "wxid_member",
				DisplayName: "昵称", Content: "原消息", CreateTime: 1700000000,
			})
		}, func(r coreport.SendResult) bool { return r.App != nil }},
		{"应用", "app", `{"receiver":"r","xml":"<msg>&原文</msg>","type":-3}`, `{}`, func(c *Client) (coreport.SendResult, error) {
			return c.SendApp(context.Background(), "r", "<msg>&原文</msg>", -3)
		}, func(r coreport.SendResult) bool { return r.App != nil }},
		{"链接", "link", `{"receiver":"r","title":"t","desc":"d","url":"https://invalid.local/a?x=1&b=2","thumb_url":"thumb"}`, `{}`, func(c *Client) (coreport.SendResult, error) {
			return c.SendLink(context.Background(), "r", "t", "d", "https://invalid.local/a?x=1&b=2", "thumb")
		}, func(r coreport.SendResult) bool { return r.App != nil }},
		{"音乐", "music", `{"receiver":"r","song":"t","singer":"d","link":"url","url":"data","cover":"album","lyric":"line\nline","mid":"mid","app":{"id":"app","name":"name","version":54}}`, `{}`, func(c *Client) (coreport.SendResult, error) {
			return c.SendMusic(context.Background(), "r", coreport.Music{Title: "t", Description: "d", URL: "url", DataURL: "data", AlbumURL: "album", Lyric: "line\nline", MID: "mid", Statextstr: "state", AppID: "app", AppName: "name", AppVersion: 54})
		}, func(r coreport.SendResult) bool { return r.App != nil }},
		{"位置", "position", `{"receiver":"r","label":"label","name":"name","lon":113.25,"lat":23.75,"scale":15.5}`, `{}`, func(c *Client) (coreport.SendResult, error) {
			return c.SendPosition(context.Background(), "r", "label", "name", 113.25, 23.75, 15.5)
		}, func(r coreport.SendResult) bool { return r.Text != nil }},
		{"名片", "namecard", `{"receiver":"r","username":"u","nickname":"n","alias":""}`, `{}`, func(c *Client) (coreport.SendResult, error) {
			return c.SendNameCard(context.Background(), "r", "u", "n", "")
		}, func(r coreport.SendResult) bool { return r.Text != nil }},
		{"空记录", "record", `{"receiver":"r","title":"","description":"","from_scene":0,"is_chat_room":false,"items":null}`, `{}`, func(c *Client) (coreport.SendResult, error) {
			return c.SendRecord(context.Background(), "r", coreport.Record{})
		}, func(r coreport.SendResult) bool { return r.App != nil }},
		{"空笔记", "note", `{"receiver":"r","title":"","description":"","author":"","editor":"","edit_time":0,"items":[]}`, `{}`, func(c *Client) (coreport.SendResult, error) {
			return c.SendNote(context.Background(), "r", coreport.Note{Items: []coreport.RecordItem{}})
		}, func(r coreport.SendResult) bool { return r.App != nil }},
	}
	for _, tt := range cases {
		t.Run(tt.name, func(t *testing.T) {
			calls := 0
			client := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
				calls++
				if r.Method != http.MethodPost || r.URL.Path != "/api/message/"+tt.path || r.URL.RawQuery != "" {
					t.Errorf("请求 = %s %s", r.Method, r.URL)
				}
				if r.Header.Get("Authorization") != "Bearer adapter-test" || r.Header.Get("Content-Type") != "application/json" {
					t.Errorf("请求头 = %v", r.Header)
				}
				body, err := io.ReadAll(r.Body)
				if err != nil {
					t.Error(err)
					return
				}
				assertJSON(t, body, tt.body)
				_, _ = io.WriteString(w, `{"code":0,"data":`+tt.response+`}`)
			})
			result, err := tt.call(client)
			if err != nil || !tt.check(result) || calls != 1 {
				t.Fatalf("结果=%+v err=%v calls=%d", result, err, calls)
			}
		})
	}
}

// TestStructuredRecord 验证记录和笔记的所有嵌套字段不使用 Go 字段名
func TestStructuredRecord(t *testing.T) {
	media := &coreport.RecordMedia{FileID: "file", AESKey: "key", Size: math.MaxUint64, MD5: "md5", Head256MD5: "head", Format: "mp4", FileType: 4, EncryptVersion: 1, Duration: 1.25, ThumbID: "thumb", ThumbAESKey: "tk", ThumbSize: 9, ThumbMD5: "tm", ThumbHead256MD5: "th", ThumbWidth: 2, ThumbHeight: 3, ThumbFileType: 1}
	item := coreport.RecordItem{DataType: 4, DataID: "id", HTMLID: "html", DataSourceID: "source", Title: "title", Description: "desc", Sender: "sender", SourceName: "source-name", SourceHeadURL: "head-url", SourceTime: "time", CreateTime: 42, LocalID: 7, NewMessageID: "18446744073709551615", MessageUUID: "uuid", Source: &coreport.RecordSource{FromUser: "from", RealChatName: "room", HashUsername: "hash"}, Media: media, Emoji: &coreport.RecordEmoji{MD5: "e", Type: 1, GameType: 2, GameContent: 3, URL: "url", EncryptURL: "enc", AESKey: "aes", ExternURL: "ext", ExternMD5: "em", ShowRewardTips: 4, Width: 5, Height: 6}, Location: &coreport.RecordPosition{Label: "l", Latitude: 2.5, Longitude: 3.5, Scale: 7, Name: "n", POIID: "poi", FromPOIList: true}}
	const itemJSON = `{"datatype":4,"data_id":"id","html_id":"html","data_source_id":"source","title":"title","description":"desc","sender":"sender","source_name":"source-name","source_head_url":"head-url","source_time":"time","create_time":42,"local_id":7,"new_msg_id":"18446744073709551615","message_uuid":"uuid","source":{"from_user":"from","real_chat_name":"room","hash_username":"hash"},"media":{"file_id":"file","aes_key":"key","file_size":18446744073709551615,"file_md5":"md5","head256_md5":"head","format":"mp4","file_type":4,"encrypt_version":1,"duration":1.25,"thumb_id":"thumb","thumb_aes_key":"tk","thumb_size":9,"thumb_md5":"tm","thumb_head256_md5":"th","thumb_width":2,"thumb_height":3,"thumb_file_type":1},"emoji":{"md5":"e","type":1,"game_type":2,"game_content":3,"url":"url","encrypt_url":"enc","aes_key":"aes","extern_url":"ext","extern_md5":"em","show_reward_tips":4,"width":5,"height":6},"location":{"label":"l","lat":2.5,"lng":3.5,"scale":7,"name":"n","poi_id":"poi","from_poi_list":true}}` // 完整条目的预期编码
	for _, note := range []bool{false, true} {
		t.Run(map[bool]string{false: "记录", true: "笔记"}[note], func(t *testing.T) {
			client := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
				var body map[string]json.RawMessage
				if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
					t.Error(err)
					return
				}
				assertJSON(t, body["items"], "["+itemJSON+"]")
				if note {
					if r.URL.Path != "/api/message/note" {
						t.Errorf("路径=%s", r.URL.Path)
					}
					html, _ := json.Marshal((*recordMedia)(media))
					assertJSON(t, body["html"], string(html))
					if string(body["edit_time"]) != "99" || string(body["author"]) != `"author"` || string(body["editor"]) != `"editor"` {
						t.Error("笔记字段丢失")
					}
				} else if r.URL.Path != "/api/message/record" || string(body["from_scene"]) != "8" || string(body["is_chat_room"]) != "true" {
					t.Error("记录字段丢失")
				}
				_, _ = io.WriteString(w, `{"code":0,"data":{}}`)
			})
			var err error
			if note {
				_, err = client.SendNote(context.Background(), "r", coreport.Note{Author: "author", Editor: "editor", EditTime: 99, Items: []coreport.RecordItem{item}, HTML: media})
			} else {
				_, err = client.SendRecord(context.Background(), "r", coreport.Record{FromScene: 8, IsChatRoom: true, Items: []coreport.RecordItem{item}})
			}
			if err != nil {
				t.Fatal(err)
			}
		})
	}
}

// borrowedReader 记录适配器是否错误关闭调用方来源
type borrowedReader struct {
	io.Reader      // 借用的数据来源
	closed    bool // 是否调用 Close
}

// Close 记录错误的关闭行为
func (r *borrowedReader) Close() error { r.closed = true; return nil }

// TestSendMultipart 验证各媒体发送表单及 Reader 优先、文件名和时长单位
func TestSendMultipart(t *testing.T) {
	for _, kind := range []string{"image", "voice", "emoji", "file"} {
		for _, useReader := range []bool{false, true} {
			t.Run(kind+map[bool]string{false: "URL", true: "Reader"}[useReader], func(t *testing.T) {
				reader := &borrowedReader{Reader: strings.NewReader("payload")}
				source := coreport.UploadSource{URL: "https://unused.invalid/a?token=x&v=2", Name: "媒体.bin", Size: 7}
				if useReader {
					source.Reader = reader
				}
				client := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
					if r.Method != "POST" || r.URL.Path != "/api/message/"+kind {
						t.Errorf("请求=%s %s", r.Method, r.URL)
					}
					if err := r.ParseMultipartForm(1024); err != nil {
						t.Error(err)
						return
					}
					defer func() { _ = r.MultipartForm.RemoveAll() }()
					if r.FormValue("receiver") != "r" {
						t.Error("接收者丢失")
					}
					if useReader {
						if _, ok := r.MultipartForm.Value["url"]; ok {
							t.Error("Reader 存在时仍传 URL")
						}
						part, header, err := r.FormFile("file")
						if err != nil {
							t.Error(err)
							return
						}
						defer func() { _ = part.Close() }()
						body, _ := io.ReadAll(part)
						if string(body) != "payload" || header.Filename != "媒体.bin" {
							t.Errorf("part=%s name=%s", body, header.Filename)
						}
					} else if r.FormValue("url") != source.URL || len(r.MultipartForm.File) != 0 {
						t.Error("URL 来源错误")
					}
					if kind == "voice" && (r.FormValue("duration") != "12345" || r.FormValue("format") != "4") {
						t.Error("语音参数错误")
					}
					if (kind == "image" || kind == "emoji") && r.FormValue("refer_id") != "18446744073709551615" {
						t.Error("引用 ID 损失")
					}
					if kind == "file" && r.FormValue("name") != "媒体.bin" {
						t.Error("文件名丢失")
					}
					if kind == "emoji" && r.FormValue("md5") != "existing" {
						t.Error("MD5 丢失")
					}
					_, _ = io.WriteString(w, `{"code":0,"data":{}}`)
				})
				var err error
				switch kind {
				case "image":
					_, err = client.SendImage(context.Background(), "r", source, math.MaxUint64)
				case "voice":
					_, err = client.SendVoice(context.Background(), "r", source, 12345, 4)
				case "emoji":
					_, err = client.SendEmoji(context.Background(), "r", "existing", source, math.MaxUint64)
				case "file":
					_, err = client.SendFile(context.Background(), "r", source)
				}
				if err != nil || reader.closed {
					t.Fatalf("err=%v closed=%v", err, reader.closed)
				}
			})
		}
	}
}

// TestSendVideoSources 验证视频正文和封面分别选择来源及缺省封面
func TestSendVideoSources(t *testing.T) {
	for _, videoReader := range []bool{false, true} {
		for _, thumbKind := range []string{"none", "url", "reader"} {
			t.Run(map[bool]string{false: "URL", true: "Reader"}[videoReader]+"/"+thumbKind, func(t *testing.T) {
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
					if r.Method != "POST" || r.URL.Path != "/api/message/video" {
						t.Errorf("请求=%s %s", r.Method, r.URL)
					}
					if err := r.ParseMultipartForm(1024); err != nil {
						t.Error(err)
						return
					}
					defer func() { _ = r.MultipartForm.RemoveAll() }()
					if r.FormValue("duration") != "12" || r.FormValue("refer_id") != "18446744073709551615" {
						t.Error("视频参数错误")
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
						if r.FormValue("thumb_url") != "thumb-url" {
							t.Error("封面 URL 丢失")
						}
					case "reader":
						if len(r.MultipartForm.File["thumb_file"]) != 1 || r.FormValue("thumb_url") != "" {
							t.Error("封面 Reader 错误")
						}
					}
					_, _ = io.WriteString(w, `{"code":0,"data":{"new_id":18446744073709551615,"client_id":"video-client","id":-1}}`)
				})
				result, err := client.SendVideo(context.Background(), "r", source, 12, math.MaxUint64)
				if err != nil || video.closed || thumb.closed {
					t.Fatalf("err=%v closed=%v/%v", err, video.closed, thumb.closed)
				}
				if result.Video == nil || *result.Video.ID != -1 || len(result.Receipts) != 1 || result.Receipts[0].ID != nil || result.Receipts[0].CreateTime != nil {
					t.Fatalf("视频回执=%+v", result)
				}
			})
		}
	}
}

// TestSendSourcesInvalid 验证缺少来源时不发送请求，明确空封面不当作缺省
func TestSendSourcesInvalid(t *testing.T) {
	calls := 0
	client := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		calls++
		_, _ = io.WriteString(w, `{"code":0,"data":{}}`)
	})
	tests := []struct {
		name string                              // 场景名称
		call func() (coreport.SendResult, error) // 被测操作
	}{
		{"图片", func() (coreport.SendResult, error) {
			return client.SendImage(context.Background(), "r", coreport.UploadSource{}, 0)
		}},
		{"语音", func() (coreport.SendResult, error) {
			return client.SendVoice(context.Background(), "r", coreport.UploadSource{}, 0, 0)
		}},
		{"表情", func() (coreport.SendResult, error) {
			return client.SendEmoji(context.Background(), "r", "", coreport.UploadSource{}, 0)
		}},
		{"文件", func() (coreport.SendResult, error) {
			return client.SendFile(context.Background(), "r", coreport.UploadSource{})
		}},
		{"视频", func() (coreport.SendResult, error) {
			return client.SendVideo(context.Background(), "r", coreport.VideoSource{}, 0, 0)
		}},
		{"明确空封面", func() (coreport.SendResult, error) {
			return client.SendVideo(context.Background(), "r", coreport.VideoSource{Video: coreport.UploadSource{URL: "video"}, Thumb: &coreport.UploadSource{}}, 0, 0)
		}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, err := tt.call()
			typed, ok := errors.AsType[*coreport.Error](err)
			if !ok || typed.Kind != coreport.ErrorInvalidArgument {
				t.Fatalf("err=%v", err)
			}
		})
	}
	if calls != 0 {
		t.Fatalf("无效来源发送 %d 次请求", calls)
	}
}

// TestSendEmojiMD5Only 验证仅 MD5 的成功空列表，不捏造回执
func TestSendEmojiMD5Only(t *testing.T) {
	client := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		if err := r.ParseMultipartForm(1024); err != nil {
			t.Error(err)
			return
		}
		defer func() { _ = r.MultipartForm.RemoveAll() }()
		if r.FormValue("md5") != "md5" || len(r.MultipartForm.File) != 0 || r.FormValue("url") != "" {
			t.Error("MD5-only 参数错误")
		}
		_, _ = io.WriteString(w, `{"code":0,"data":{"count":0,"result":[]}}`)
	})
	result, err := client.SendEmoji(context.Background(), "r", "md5", coreport.UploadSource{}, 0)
	if err != nil || result.Emoji == nil || len(result.Receipts) != 0 {
		t.Fatalf("结果=%+v err=%v", result, err)
	}
}
