package contact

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

// newTestClient 用人工 Core HTTP 响应构造客户端
func newTestClient(t *testing.T, handler http.HandlerFunc) *Client {
	t.Helper()
	server := httptest.NewServer(handler)
	t.Cleanup(server.Close)
	client, err := httpclient.New(httpclient.Options{BaseURL: server.URL, Token: "secret"})
	if err != nil {
		t.Fatal(err)
	}
	return New(client)
}

// TestList 检查用户名数组而非详情对象
func TestList(t *testing.T) {
	client := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		if r.Method != "GET" || r.URL.Path != "/api/contact" || r.Header.Get("Authorization") != "Bearer secret" {
			t.Error("请求不匹配")
		}
		_, _ = io.WriteString(w, `{"code":0,"data":["u","room@chatroom"]}`)
	})
	got, err := client.List(context.Background())
	if err != nil || !reflect.DeepEqual(got, []string{"u", "room@chatroom"}) {
		t.Fatalf("%v %v", got, err)
	}
}

// TestDetail 检查裸数组和独立的状态、票据、资料，禁止猜测逐项对应
func TestDetail(t *testing.T) {
	client := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		body, _ := io.ReadAll(r.Body)
		if r.Method != "POST" || r.URL.Path != "/api/contact/detail" || string(body) != `["u","missing"]` {
			t.Errorf("请求不匹配: %s", body)
		}
		_, _ = io.WriteString(w, `{"code":0,"data":{"contact_count":1,"contact_list":[{"username":{"value":"u"},"nickname":{},"gender":0,"avatar_buffer":{"data":""},"bit_mask":4294967295}],"code":[0,-1],"ticket":[{"username":"u","ticket":"verify"},{}],"send_message_ticket_list":["AAE="]}}`)
	})
	got, err := client.Detail(context.Background(), []string{"u", "missing"})
	if err != nil {
		t.Fatal(err)
	}
	if got.Raw == nil || got.Items != nil || len(got.Codes) != 2 || got.Codes[1] != -1 || len(got.Contacts) != 1 {
		t.Fatalf("%+v", got)
	}
	c := got.Contacts[0]
	if c.Nickname == nil || *c.Nickname != "" || c.Gender == nil || *c.Gender != 0 || c.AvatarData == nil || *c.BitMask != 4294967295 {
		t.Fatalf("出现性丢失: %+v", c)
	}
	if len(got.Tickets) != 2 || got.Tickets[1].Username != nil || *got.Tickets[0].Ticket != "verify" || !reflect.DeepEqual(got.SendMessageTickets[0], []byte{0, 1}) {
		t.Fatal("票据丢失")
	}
}

// TestSearch 检查查询参数和 signed/unsigned 搜索来源差异
func TestSearch(t *testing.T) {
	client := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		q := r.URL.Query()
		if r.Method != "GET" || r.URL.Path != "/api/contact/search" || q.Get("keyword") != "a & b" || q.Get("from_scene") != "0" || q.Get("search_scene") != "4294967295" {
			t.Errorf("%s", r.URL)
		}
		_, _ = io.WriteString(w, `{"code":0,"data":{"base_response":{"code":-4,"message":{"value":"拒绝"}},"username":{"value":"v1"},"verify_flag":-1,"antispam_ticket":"v2","contact_list":[{"username":{"value":"second"},"verify_flag":4294967295}],"open_im_contact_list":[{"username":"open","big_avatar":"url"}]}}`)
	})
	got, err := client.Search(context.Background(), coreport.SearchContactParams{Keyword: "a & b", SearchScene: 4294967295})
	if err != nil {
		t.Fatal(err)
	}
	if got.V1 != "v1" || got.V2 != "v2" || got.Result.Code != -4 || got.Result.Message != "拒绝" || len(got.Contacts) != 3 {
		t.Fatalf("%+v", got)
	}
	if got.Contacts[0].VerifyFlag != nil || *got.Raw.VerifyFlag != -1 || *got.Contacts[1].VerifyFlag != 4294967295 {
		t.Fatal("标志类型混淆")
	}
}

// TestQueryMalformed 检查错误外壳、非法整数与缺失数据
func TestQueryMalformed(t *testing.T) {
	cases := []struct {
		name string             // 场景名
		body string             // 人工响应
		kind coreport.ErrorKind // 期望错误类别
	}{
		{name: "业务失败", body: `{"code":-1,"message":"失败"}`, kind: coreport.ErrorBusiness},
		{name: "整数溢出", body: `{"code":0,"data":{"contact_count":2147483648}}`, kind: coreport.ErrorMalformedResponse},
		{name: "缺失数据", body: `{"code":0}`, kind: coreport.ErrorMalformedResponse},
	}
	for _, tt := range cases {
		t.Run(tt.name, func(t *testing.T) {
			client := newTestClient(t, func(w http.ResponseWriter, r *http.Request) { _, _ = io.WriteString(w, tt.body) })
			_, err := client.Detail(context.Background(), []string{"u"})
			got, ok := errors.AsType[*coreport.Error](err)
			if !ok || got.Kind != tt.kind {
				t.Fatalf("%v", err)
			}
		})
	}
}

// TestProjectionPresence 检查群扩展和头像空壳、空 bytes 的差异
func TestProjectionPresence(t *testing.T) {
	var raw coreport.ContactRecord
	err := json.Unmarshal([]byte(`{"username":{"value":"r"},"remark":{},"alias":"","avatar_buffer":{},"chatroom_owner":"owner","members":{"count":0,"info_mask":0,"list":[{"username":"u","display_name":"","chatroom_member_flag":0,"inviter_username":"i"}]}}`), &raw)
	if err != nil {
		t.Fatal(err)
	}
	got := FromRecord(&raw)
	if got.AvatarData != nil || got.Remark == nil || got.Alias == nil || got.Chatroom == nil || got.Chatroom.Announcement != nil {
		t.Fatalf("%+v", got)
	}
	m := got.Chatroom.Members.Members[0]
	if m.Room != "r" || m.Username != "u" || m.Flags == nil || *m.Flags != 0 || m.DisplayName == nil || *m.InviterUsername != "i" {
		t.Fatalf("%+v", m)
	}
	if FromRecord(nil).Raw != nil || Text(nil) != nil || BufferBytes(nil) != nil {
		t.Fatal("nil 不应生成字段")
	}
}
