package contact

import (
	"context"
	"errors"
	"fmt"
	"testing"

	basev3 "github.com/golemwx/core/proto/generate/base/v3"
	contactv3 "github.com/golemwx/core/proto/generate/contact/v3"
	messagev3 "github.com/golemwx/core/proto/generate/message/v3"
	"github.com/golemwx/core/transport"
	"github.com/golemwx/frame/internal/coreport"
	"google.golang.org/protobuf/types/known/wrapperspb"
)

// TestContactPresenceAndIndependentArrays 验证 wrapper、空头像及独立票据数组不被合并
func TestContactPresenceAndIndependentArrays(t *testing.T) {
	response := &contactv3.GetContactResponse{ContactCount: new(int32(2)), Code: []int32{0, -44},
		ContactList: []*messagev3.ModifyContact{{Username: wrapperspb.String("first"), Nickname: &wrapperspb.StringValue{}, AvatarBuffer: &basev3.Buffer{Data: []byte{}}}, {Username: wrapperspb.String("second"), BitValue: new(uint32(0))}},
		Ticket:      []*contactv3.GetContactResponseVerifyUserValidTicket{{Username: new("second"), Ticket: new("ticket")}}, SendMessageTicketList: [][]byte{{0, 255}}}
	result := ProjectQuery(convertContactQueryData(response))
	if len(result.Contacts) != 2 || len(result.Items) != 2 || result.Items[1].Result.Code != -44 {
		t.Fatalf("逐项状态错误: %+v", result)
	}
	if result.Contacts[0].Nickname == nil || *result.Contacts[0].Nickname != "" || result.Contacts[0].AvatarData == nil {
		t.Fatal("明确空值丢失")
	}
	if result.Contacts[1].Nickname != nil || result.Contacts[1].AvatarData != nil || result.Contacts[1].BitValue == nil {
		t.Fatal("缺失值被补齐")
	}
	if len(result.Tickets) != 1 || *result.Tickets[0].Username != "second" || len(result.SendMessageTickets) != 1 {
		t.Fatal("独立数组被错误关联")
	}
	response.Code = []int32{0}
	if result := ProjectQuery(convertContactQueryData(response)); len(result.Items) != 0 {
		t.Fatal("数量不对应时仍形成了条目状态")
	}
}

// TestSearchProjectionKeepsSourcesSeparate 验证单一匹配用户、搜索列表及两类票据不混淆
func TestSearchProjectionKeepsSourcesSeparate(t *testing.T) {
	response := &contactv3.SearchContactResponse{Username: wrapperspb.String("primary"), AntispamTicket: new("request-ticket"),
		ContactList: []*contactv3.SearchContactResponseSearchContactItem{{Username: wrapperspb.String("related"), Nickname: &wrapperspb.StringValue{}, AvatarBuffer: &basev3.Buffer{Data: []byte{}}}}}
	result := ProjectSearch(convertSearchContactData(response))
	if result.Raw == nil || result.V1 != "primary" || result.V2 != "request-ticket" || result.AntispamTicket != "request-ticket" {
		t.Fatalf("搜索票据转换错误: %+v", result)
	}
	if len(result.Contacts) != 1 || result.Contacts[0].Username != "related" || result.Contacts[0].Nickname == nil || result.Contacts[0].AvatarData == nil {
		t.Fatalf("搜索联系人列表丢失: %+v", result.Contacts)
	}
	if result.Contacts[0].VerifyFlag != nil || result.Contacts[0].ContactType != nil || result.Contacts[0].Raw != nil {
		t.Fatal("搜索条目生成了未提供的来源字段")
	}
}

// TestContactErrors 验证业务码及取消链不被解释为成功
func TestContactErrors(t *testing.T) {
	for _, test := range []struct {
		name  string
		cause error
		kind  coreport.ErrorKind
		code  int64
	}{
		{"cancel", fmt.Errorf("底层: %w", context.Canceled), coreport.ErrorCanceled, 0},
		{"deadline", fmt.Errorf("底层: %w", context.DeadlineExceeded), coreport.ErrorDeadline, 0},
		{"business", transport.BaseError{Err: transport.ResponseError{Code: -44, Message: "业务失败"}}, coreport.ErrorBusiness, -44},
		{"business_pointer", &transport.ResponseError{Code: -22, Message: "拒收"}, coreport.ErrorBusiness, -22},
	} {
		t.Run(test.name, func(t *testing.T) {
			err := callError("contact.test", test.cause)
			result, ok := errors.AsType[*coreport.Error](err)
			if !ok || result.Kind != test.kind || result.Code != test.code || !errors.Is(err, test.cause) {
				t.Fatalf("错误链丢失: %v", err)
			}
		})
	}
}
