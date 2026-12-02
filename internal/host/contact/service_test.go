package contact

import (
	"context"
	"io"
	"log/slog"
	"testing"

	"github.com/golemwx/frame/internal/cache"
	"github.com/golemwx/frame/internal/coreport"
	contacttype "github.com/golemwx/sdk/types/contact"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

// TestNew 验证构造参数与 SDK 能力实现
func TestNew(t *testing.T) {
	core := &contactCore{}
	contacts := cache.NewContactCacheWithCore(core)
	state := &contactState{ready: true}
	owner := &contactOwner{}
	logger := slog.New(slog.NewTextHandler(io.Discard, nil))

	if _, err := New(Dependencies{Core: core, Contacts: contacts, State: state, Owner: owner, Logger: logger}); err != nil {
		t.Fatalf("New() error = %v", err)
	}
	if _, err := New(Dependencies{}); status.Code(err) != codes.InvalidArgument {
		t.Fatalf("New(empty) error = %v, want InvalidArgument", err)
	}
}

// TestServiceQueries 验证联系人查询与搜索不伪造缓存关系
func TestServiceQueries(t *testing.T) {
	core := &contactCore{
		search: func(_ context.Context, params coreport.SearchContactParams) (coreport.SearchContactResult, error) {
			if params.Keyword != "Alice" || params.FromScene != 0 || params.SearchScene != 0 {
				t.Fatalf("Search params = %+v", params)
			}
			return coreport.SearchContactResult{
				Raw:      &coreport.SearchContactData{},
				Contacts: []coreport.ContactData{{Username: "alice", Nickname: stringPointer("Alice")}},
				Result:   coreport.OperationResult{BaseResponse: &coreport.BaseResponseData{Code: int32Pointer(0)}},
			}, nil
		},
	}
	service, contacts := newTestService(t, core, true)
	contacts.SetLoaded(true)
	if _, err := service.List(t.Context()); err != nil {
		t.Fatalf("List() error = %v", err)
	}

	contact, err := service.Search(t.Context(), "Alice")
	if err != nil {
		t.Fatalf("Search() error = %v", err)
	}
	if contact.GetUsername() != "alice" || len(contacts.List()) != 0 {
		t.Fatalf("Search() = %+v, cached contacts = %v", contact, contacts.List())
	}
	if _, err := service.Search(t.Context(), "  "); status.Code(err) != codes.InvalidArgument {
		t.Fatalf("Search(blank) error = %v, want InvalidArgument", err)
	}
}

// TestServiceReadinessAndOwner 验证就绪检查与固定管理员绑定
func TestServiceReadinessAndOwner(t *testing.T) {
	core := &contactCore{}
	service, contacts := newTestService(t, core, false)
	if _, err := service.Get(t.Context(), "alice"); status.Code(err) != codes.FailedPrecondition {
		t.Fatalf("Get() error = %v, want FailedPrecondition", err)
	}

	service.state.(*contactState).ready = true
	if _, err := service.List(t.Context()); status.Code(err) != codes.FailedPrecondition {
		t.Fatalf("List(unloaded) error = %v, want FailedPrecondition", err)
	}

	if _, err := service.GetOwner(t.Context()); status.Code(err) != codes.FailedPrecondition {
		t.Fatalf("GetOwner(unbound) error = %v, want FailedPrecondition", err)
	}
	service.owner.(*contactOwner).username = "alice"
	if _, err := contacts.Apply(&contacttype.Contact{Username: "alice"}); err != nil {
		t.Fatal(err)
	}
	owner, err := service.GetOwner(t.Context())
	if err != nil || owner.GetUsername() != "alice" {
		t.Fatalf("GetOwner() = (%v, %v)", owner, err)
	}
}

// TestRefreshAppliesDetailsWithoutPublishing 验证刷新直接更新缓存且不发布事件
func TestRefreshAppliesDetailsWithoutPublishing(t *testing.T) {
	core := &contactCore{
		list: func(context.Context) ([]string, error) { return []string{"alice", "bob"}, nil },
		detail: func(_ context.Context, usernames []string) (coreport.ContactQueryResult, error) {
			if len(usernames) != 1 {
				t.Fatalf("Detail usernames = %v, want one target per query", usernames)
			}
			return coreport.ContactQueryResult{
				Raw:      &coreport.ContactQueryData{},
				Contacts: []coreport.ContactData{{Username: usernames[0]}},
				Codes:    []int32{0},
			}, nil
		},
	}
	service, contacts := newTestService(t, core, true)
	result, err := service.Refresh(t.Context(), "")
	if err != nil || result.Queried != 2 || result.Failed != 0 {
		t.Fatalf("Refresh() = (%+v, %v)", result, err)
	}
	for _, username := range []string{"alice", "bob"} {
		if _, err := contacts.Get(username); err != nil {
			t.Errorf("refreshed contact %q missing: %v", username, err)
		}
	}
}

// newTestService 创建联系人测试服务与共享缓存
func newTestService(t *testing.T, core *contactCore, ready bool) (*Service, *cache.ContactCache) {
	t.Helper()
	contacts := cache.NewContactCacheWithCore(core)
	service, err := New(Dependencies{
		Core:     core,
		Contacts: contacts,
		State:    &contactState{ready: ready},
		Owner:    &contactOwner{},
		Logger:   slog.New(slog.NewTextHandler(io.Discard, nil)),
	})
	if err != nil {
		t.Fatal(err)
	}
	return service, contacts
}

// contactState 提供测试就绪状态
type contactState struct {
	ready bool // 当前是否就绪
}

// Account 返回测试账号资料
func (state *contactState) Account() (*contacttype.Contact, error) {
	return &contacttype.Contact{Username: "self"}, nil
}

// Ready 返回测试指定的就绪状态
func (state *contactState) Ready() bool { return state.ready }

// contactOwner 提供测试管理员绑定
type contactOwner struct {
	username string // 已绑定用户名
}

// Username 返回测试管理员绑定
func (owner *contactOwner) Username() string { return owner.username }

// contactCore 提供人工联系人响应
type contactCore struct {
	list   func(context.Context) ([]string, error)                              // 列表查询回调
	detail func(context.Context, []string) (coreport.ContactQueryResult, error) // 联系人详情回调
	// 搜索回调
	search func(context.Context, coreport.SearchContactParams) (coreport.SearchContactResult, error)
}

// List 执行测试联系人列表回调
func (core *contactCore) List(ctx context.Context) ([]string, error) {
	if core.list != nil {
		return core.list(ctx)
	}
	return nil, nil
}

// Detail 执行测试联系人详情回调
func (core *contactCore) Detail(ctx context.Context, usernames []string) (coreport.ContactQueryResult, error) {
	if core.detail != nil {
		return core.detail(ctx, usernames)
	}
	return coreport.ContactQueryResult{}, nil
}

// Search 执行测试联系人搜索回调
func (core *contactCore) Search(ctx context.Context, params coreport.SearchContactParams) (coreport.SearchContactResult, error) {
	if core.search != nil {
		return core.search(ctx, params)
	}
	return coreport.SearchContactResult{}, nil
}

// SendRequest 返回测试好友请求结果
func (*contactCore) SendRequest(context.Context, coreport.FriendRequest) (coreport.ContactOperationResult, error) {
	return coreport.ContactOperationResult{}, nil
}

// PassVerify 返回测试好友验证结果
func (*contactCore) PassVerify(context.Context, coreport.FriendVerification) (coreport.ContactOperationResult, error) {
	return coreport.ContactOperationResult{}, nil
}

// SetRemark 返回测试备注设置结果
func (*contactCore) SetRemark(context.Context, string, string) (coreport.OperationResult, error) {
	return coreport.OperationResult{}, nil
}

// Blacklist 返回测试黑名单结果
func (*contactCore) Blacklist(context.Context, string, bool) (coreport.OperationResult, error) {
	return coreport.OperationResult{}, nil
}

// Delete 返回测试联系人删除结果
func (*contactCore) Delete(context.Context, string) (coreport.OperationResult, error) {
	return coreport.OperationResult{}, nil
}

// stringPointer 创建字符串指针
func stringPointer(value string) *string { return &value }

// int32Pointer 创建有符号数值指针
func int32Pointer(value int32) *int32 { return &value }
