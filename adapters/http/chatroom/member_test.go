package chatroom

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"reflect"
	"testing"

	"github.com/golemwx/frame/internal/coreport"
)

// TestWriteRoutes 检查全部群写操作的 HTTP 形状及零值传递
func TestWriteRoutes(t *testing.T) {
	ctx := context.Background()
	cases := []struct {
		name   string              // 场景名
		method string              // 请求方法
		path   string              // 请求路径
		body   string              // 期望 JSON
		call   func(*Client) error // 被测操作
	}{
		{name: "创建", method: "POST", path: "/api/chatroom", body: `["u"]`, call: func(c *Client) error { _, e := c.Create(ctx, []string{"u"}); return e }},
		{name: "添加", method: "POST", path: "/api/chatroom/members", body: `{"chatroom":"r","usernames":["u"]}`, call: func(c *Client) error { _, e := c.AddMembers(ctx, "r", []string{"u"}); return e }},
		{name: "邀请", method: "POST", path: "/api/chatroom/members/invitations", body: `{"chatroom":"r","usernames":["u"]}`, call: func(c *Client) error { _, e := c.InviteMembers(ctx, "r", []string{"u"}); return e }},
		{name: "移除", method: "DELETE", path: "/api/chatroom/members", body: `{"chatroom":"r","usernames":["u"]}`, call: func(c *Client) error { _, e := c.RemoveMembers(ctx, "r", []string{"u"}); return e }},
		{name: "添加管理员", method: "POST", path: "/api/chatroom/admins", body: `{"chatroom":"r","usernames":["u"]}`, call: func(c *Client) error { _, e := c.AddAdmins(ctx, "r", []string{"u"}); return e }},
		{name: "移除管理员", method: "DELETE", path: "/api/chatroom/admins", body: `{"chatroom":"r","usernames":["u"]}`, call: func(c *Client) error { _, e := c.RemoveAdmins(ctx, "r", []string{"u"}); return e }},
		{name: "转让", method: "PUT", path: "/api/chatroom/owner", body: `{"chatroom":"r","username":"u"}`, call: func(c *Client) error { _, e := c.TransferOwner(ctx, "r", "u"); return e }},
		{name: "名称", method: "PUT", path: "/api/chatroom/name", body: `{"chatroom":"r","name":"name"}`, call: func(c *Client) error { _, e := c.SetName(ctx, "r", "name"); return e }},
		{name: "空备注", method: "PUT", path: "/api/chatroom/remark", body: `{"chatroom":"r","remark":""}`, call: func(c *Client) error { _, e := c.SetRemark(ctx, "r", ""); return e }},
		{name: "空公告零版本", method: "PUT", path: "/api/chatroom/announcement", body: `{"chatroom":"r","content":"","info_version":0}`, call: func(c *Client) error { _, e := c.SetAnnouncement(ctx, "r", "", 0); return e }},
		{name: "空群昵称", method: "PUT", path: "/api/chatroom/display-name", body: `{"chatroom":"r","display_name":""}`, call: func(c *Client) error { _, e := c.SetDisplayName(ctx, "r", ""); return e }},
		{name: "取消保存", method: "PUT", path: "/api/chatroom/saved-to-contacts", body: `{"chatroom":"r","enabled":false}`, call: func(c *Client) error { _, e := c.SetSavedToContacts(ctx, "r", false); return e }},
		{name: "退群", method: "DELETE", path: "/api/chatroom/a%2Fb", call: func(c *Client) error { _, e := c.Quit(ctx, "a/b"); return e }},
	}
	for _, tt := range cases {
		t.Run(tt.name, func(t *testing.T) {
			calls := 0
			client := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
				calls++
				if r.Method != tt.method || r.URL.EscapedPath() != tt.path {
					t.Errorf("%s %s", r.Method, r.URL.EscapedPath())
				}
				body, _ := io.ReadAll(r.Body)
				if tt.body == "" {
					if len(body) != 0 {
						t.Error("不应有 body")
					}
				} else {
					var got, want any
					if err := json.Unmarshal(body, &got); err != nil {
						t.Error(err)
					}
					if err := json.Unmarshal([]byte(tt.body), &want); err != nil {
						t.Fatal(err)
					}
					if !reflect.DeepEqual(got, want) {
						t.Errorf("%s", body)
					}
				}
				_, _ = io.WriteString(w, `{"code":0,"data":{"code":0,"base_response":{"code":0}}}`)
			})
			if err := tt.call(client); err != nil || calls != 1 {
				t.Fatalf("%v calls=%d", err, calls)
			}
		})
	}
}

// TestMemberResults 检查混合成员失败、缺失状态和邀请不造入群结果
func TestMemberResults(t *testing.T) {
	client := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		_, _ = io.WriteString(w, `{"code":0,"data":{"base_response":{"code":-3},"chatroom":{"value":"server-room"},"topic":{},"avatar_buffer":{"data":""},"member_count":3,"member_list":[{"username":{"value":"ok"},"status":0,"remark":{}},{"username":{"value":"fail"},"status":4294967295},{"username":{"value":"unknown"}}]}}`)
	})
	created, err := client.Create(context.Background(), []string{"request-only"})
	if err != nil || created.Chatroom != "server-room" || created.Result.Code != -3 || created.Contact == nil || created.Contact.AvatarData == nil || created.Topic == nil || *created.Topic != "" || len(created.Members) != 3 || len(created.Items) != 2 {
		t.Fatalf("%+v %v", created, err)
	}
	if created.Members[2].Status != nil || created.Members[0].OperationEntry == nil || created.Items[1].Code != 4294967295 {
		t.Fatal("状态丢失")
	}
	added, err := client.AddMembers(context.Background(), "r", []string{"u"})
	if err != nil || added.Result.Code != -3 || len(added.Items) != 2 {
		t.Fatalf("%+v %v", added, err)
	}
	removed, err := client.RemoveMembers(context.Background(), "r", []string{"u"})
	if err != nil || removed.Items[1].Code != 4294967295 {
		t.Fatalf("%+v %v", removed, err)
	}
	invited, err := client.InviteMembers(context.Background(), "r", []string{"u"})
	if err != nil || invited.Items != nil || invited.Result.Code != -3 {
		t.Fatalf("%+v %v", invited, err)
	}
}

// TestAddFailureNeverInvites 检查添加失败只发送一次，不自动切换路由
func TestAddFailureNeverInvites(t *testing.T) {
	calls := 0
	client := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		calls++
		if r.URL.Path != "/api/chatroom/members" {
			t.Error(r.URL)
		}
		_, _ = io.WriteString(w, `{"code":-1,"message":"失败"}`)
	})
	_, err := client.AddMembers(context.Background(), "r", []string{"u"})
	got, ok := errors.AsType[*coreport.Error](err)
	if !ok || got.Kind != coreport.ErrorBusiness || calls != 1 {
		t.Fatalf("%v calls=%d", err, calls)
	}
}
