package chatroom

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

// newTestClient 构造隔离的人工 Core 客户端
func newTestClient(t *testing.T, handler http.HandlerFunc) *Client {
	t.Helper()
	server := httptest.NewServer(handler)
	t.Cleanup(server.Close)
	client, err := httpclient.New(httpclient.Options{BaseURL: server.URL})
	if err != nil {
		t.Fatal(err)
	}
	return New(client)
}

// TestQueries 检查逐段转义、来源群、名单资料和二维码字节
func TestQueries(t *testing.T) {
	client := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		if r.Method != "GET" {
			t.Error(r.Method)
		}
		var data string
		switch r.URL.EscapedPath() {
		case "/api/chatroom/a%2Fb":
			data = `{"base_response":{"code":0},"announcement":"","info_version":0,"announcement_publish_time":2147483647,"tools":{"app_list":[{"related_msg_id":18446744073709551615}]}}`
		case "/api/chatroom/qrcode/a%2Fb":
			data = `{"base_response":{"code":0},"qrcode_buffer":{"data":"AAEC"},"style":0,"footer_wording":"页脚"}`
		case "/api/chatroom/members/a%2Fb":
			data = `{"base_response":{"code":0},"chatroom":"a/b","server_version":0,"result":{"count":1,"info_mask":0,"list":[{"username":"u","display_name":"","flag":0,"inviter_username":"i","small_avatar_url":"url"}]}}`
		default:
			t.Error(r.URL)
			data = `{}`
		}
		_, _ = io.WriteString(w, `{"code":0,"data":`+data+`}`)
	})
	ctx := context.Background()
	info, err := client.Info(ctx, "a/b")
	if err != nil || info.Chatroom != "a/b" || info.Announcement == nil || *info.Announcement != "" || *info.InfoVersion != 0 || *info.AnnouncementPublishTime != 2147483647 || *info.Tools.AppList[0].RelatedMsgID != ^uint64(0) {
		t.Fatalf("%+v %v", info, err)
	}
	qr, err := client.QRCode(ctx, "a/b")
	if err != nil || !reflect.DeepEqual(qr.Image, []byte{0, 1, 2}) || qr.Raw == nil || *qr.Style != 0 {
		t.Fatalf("%+v %v", qr, err)
	}
	members, err := client.ListMembers(ctx, "a/b")
	if err != nil || members.Chatroom != "a/b" || *members.Count != 1 || *members.ServerVersion != 0 || len(members.Members) != 1 {
		t.Fatalf("%+v %v", members, err)
	}
	m := members.Members[0]
	if m.Room != "a/b" || m.ListEntry == nil || *m.Flags != 0 || m.DisplayName == nil || *m.InviterUsername != "i" {
		t.Fatalf("%+v", m)
	}
}

// TestMemberDetail 检查使用来源群专用路由及独立票据
func TestMemberDetail(t *testing.T) {
	client := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		var body memberRequest
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			t.Error(err)
		}
		if r.Method != "POST" || r.URL.Path != "/api/chatroom/members/detail" || body.Chatroom != "room" || !reflect.DeepEqual(body.Usernames, []string{"u"}) {
			t.Errorf("%s %+v", r.URL, body)
		}
		_, _ = io.WriteString(w, `{"code":0,"data":{"contact_list":[{"username":{"value":"u"},"alias":"a"}],"ticket":[{"username":"u","ticket":"t"}],"code":[-4]}}`)
	})
	got, err := client.MemberDetail(context.Background(), "room", []string{"u"})
	if err != nil || got.Raw == nil || got.Codes[0] != -4 || *got.Contacts[0].Alias != "a" || *got.Tickets[0].Ticket != "t" || got.Items != nil {
		t.Fatalf("%+v %v", got, err)
	}
}

// TestQueryFailure 检查基础业务失败和缺失状态不会变成成功空资料
func TestQueryFailure(t *testing.T) {
	cases := []struct {
		name string             // 场景名
		body string             // 响应
		kind coreport.ErrorKind // 错误类别
	}{
		{name: "业务失败", body: `{"code":0,"data":{"base_response":{"code":-8,"message":{"value":"拒绝"}}}}`, kind: coreport.ErrorBusiness},
		{name: "缺失状态", body: `{"code":0,"data":{}}`, kind: coreport.ErrorMalformedResponse},
	}
	for _, tt := range cases {
		t.Run(tt.name, func(t *testing.T) {
			client := newTestClient(t, func(w http.ResponseWriter, r *http.Request) { _, _ = io.WriteString(w, tt.body) })
			_, err := client.Info(context.Background(), "r")
			got, ok := errors.AsType[*coreport.Error](err)
			if !ok || got.Kind != tt.kind {
				t.Fatal(err)
			}
			_, err = client.QRCode(context.Background(), "r")
			got, ok = errors.AsType[*coreport.Error](err)
			if !ok || got.Kind != tt.kind {
				t.Fatal(err)
			}
		})
	}
}
