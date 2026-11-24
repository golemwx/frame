package moments

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"net/url"
	"reflect"
	"testing"

	"github.com/golemwx/frame/adapters/http/httpclient"
	"github.com/golemwx/frame/internal/coreport"
)

// TestRoutes 验证查询及互动路由，保留零值、大整数和逐项失败
func TestRoutes(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	tests := []struct {
		name   string                     // 子测试名称
		method string                     // HTTP 方法
		path   string                     // 请求路径
		query  url.Values                 // 查询参数
		body   string                     // JSON 请求体
		data   string                     // Core 原始数据
		call   func(*Client) (any, error) // 业务调用
	}{
		{"timeline", "GET", "/api/moments/timeline", url.Values{"first_page_md5": {"m"}, "max_id": {"18446744073709551615"}, "min_filter_id": {"2"}, "last_request_time": {"4294967295"}, "client_latest_id": {"3"}, "session": {"+/8="}, "update_scene": {"0"}, "pull_type": {"0"}, "min_id_for_pre_page": {"4"}, "min_id_for_unread": {"5"}}, "", `{"object_list":[{"id":18446744073709551615,"object_description":{"size":6,"value":"<xml/>"},"like_flag":0,"like_user_list":[{"comment_id":-1,"comment_id2":18446744073709551615}]}],"session":{"size":2,"data":"+/8="},"unread_list":[18446744073709551615],"advertise_list":[{"info":{"value":"广告"}}],"recommend_list":[{"info":{"value":"推荐"}}]}`, func(c *Client) (any, error) {
			return c.Timeline(ctx, coreport.MomentsTimelineParams{FirstPageMD5: "m", MaxID: 18446744073709551615, MinFilterID: 2, LastRequestTime: 4294967295, ClientLatestID: 3, Session: []byte{251, 255}, MinIDForPrePage: 4, MinIDForUnread: 5})
		}},
		{"user", "GET", "/api/moments/user", url.Values{"username": {""}, "first_page_md5": {""}, "max_id": {"0"}, "source": {"0"}, "min_filter_id": {"0"}, "last_request_time": {"0"}, "filter_type": {"0"}}, "", `{"limited_id":18446744073709551615,"continue_id":0,"return_tips":"提示","object_list":[]}`, func(c *Client) (any, error) { return c.UserPage(ctx, coreport.MomentsUserPageParams{}) }},
		{"detail", "GET", "/api/moments/18446744073709551615", nil, "", `{"object":{"id":18446744073709551615,"delete_flag":0}}`, func(c *Client) (any, error) { return c.Detail(ctx, 18446744073709551615) }},
		{"comment", "POST", "/api/moments/comment", nil, `{"id":18446744073709551615,"username":"author","type":2,"content":"回复","client_id":"client","receiver":"receiver","receiver_nickname":"昵称","reply_comment_id":-1,"reply_comment_id2":18446744073709551615,"object_create_time":-2147483648}`, `{"object":{"id":1,"comment_user_list":[{"reply_comment_id":-1,"reply_comment_id2":18446744073709551615}]}}`, func(c *Client) (any, error) {
			return c.Comment(ctx, coreport.MomentsCommentParams{ID: 18446744073709551615, Username: "author", Type: 2, Content: "回复", ClientID: "client", Receiver: "receiver", ReceiverNickname: "昵称", ReplyCommentID: -1, ReplyCommentID2: 18446744073709551615, ObjectCreateTime: -2147483648})
		}},
		{"operate", "POST", "/api/moments/operate", nil, `[{"id":18446744073709551615,"type":5,"extend":"+/8="}]`, `{"count":2,"list":[0,-3]}`, func(c *Client) (any, error) {
			return c.Operate(ctx, []coreport.MomentsOperation{{ID: 18446744073709551615, Type: 5, Extend: []byte{251, 255}}})
		}},
		{"delete", "DELETE", "/api/moments/18446744073709551615", nil, "", `{"count":1,"list":[-3]}`, func(c *Client) (any, error) { return c.Delete(ctx, 18446744073709551615) }},
		{"private", "PUT", "/api/moments/privacy", nil, `{"id":1,"privacy":false}`, `{"count":1,"list":[0]}`, func(c *Client) (any, error) { return c.SetPrivacy(ctx, 1, false) }},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			calls := 0
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				calls++
				if r.Method != tt.method || r.URL.Path != tt.path || r.URL.Query().Encode() != tt.query.Encode() {
					t.Errorf("请求不匹配: %s %s", r.Method, r.URL)
				}
				body, err := io.ReadAll(r.Body)
				if err != nil {
					t.Error(err)
				}
				if string(body) != tt.body {
					t.Errorf("请求=%s, 期望 %s", body, tt.body)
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
				t.Fatalf("响应=%#v, 请求次数=%d", got, calls)
			}
		})
	}
}

// TestFailures 验证基础错误、外层错误、整数溢出和无效数据
func TestFailures(t *testing.T) {
	t.Parallel()
	for _, body := range []string{`{"code":0,"data":{"base_response":{"code":-8,"message":{"value":"拒绝"}}}}`, `{"code":4,"message":"失败"}`, `{"code":0,"data":{"object":{"id":18446744073709551616}}}`, `{"code":0,"data":null}`, `not-json`} {
		t.Run(body, func(t *testing.T) {
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { _, _ = io.WriteString(w, body) }))
			defer server.Close()
			transport, _ := httpclient.New(httpclient.Options{BaseURL: server.URL})
			if _, err := New(transport).Detail(context.Background(), 1); err == nil {
				t.Fatal("错误被静默吞掉")
			}
		})
	}
}
