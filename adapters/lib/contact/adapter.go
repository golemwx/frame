package contact

import (
	"context"

	service "github.com/golemwx/core/service/contact"
	"github.com/golemwx/frame/internal/coreport"
)

// Adapter 直接调用 Core 联系人服务
type Adapter struct{}

// New 创建联系人接入
func New() *Adapter { return &Adapter{} }

var _ coreport.Contact = (*Adapter)(nil)

// List 查询 Core 已分页汇总的用户名
func (adapter *Adapter) List(ctx context.Context) ([]string, error) {
	result, err := service.List(ctx)
	return result, callError("contact.List", err)
}

// Detail 查询联系人并保留独立的票据与状态数组
func (adapter *Adapter) Detail(ctx context.Context, usernames []string) (coreport.ContactQueryResult, error) {
	response, err := service.Detail(ctx, usernames)
	if err != nil {
		return coreport.ContactQueryResult{}, callError("contact.Detail", err)
	}
	if response == nil {
		return coreport.ContactQueryResult{}, malformed("contact.Detail")
	}
	return ProjectQuery(convertContactQueryData(response)), nil
}

// Search 保留搜索外壳与条目的各自来源
func (adapter *Adapter) Search(ctx context.Context, params coreport.SearchContactParams) (coreport.SearchContactResult, error) {
	response, err := service.Search(ctx, params.Keyword, params.FromScene, params.SearchScene)
	if err != nil {
		return coreport.SearchContactResult{}, callError("contact.Search", err)
	}
	if response == nil {
		return coreport.SearchContactResult{}, malformed("contact.Search")
	}
	raw := convertSearchContactData(response)
	result := ProjectSearch(raw)
	result.Result = BaseResult(raw.BaseResponse)
	if raw.AntispamTicket != nil {
		result.AntispamTicket = *raw.AntispamTicket
	}
	return result, nil
}

// SendRequest 提交申请，不推断好友关系已经成立
func (adapter *Adapter) SendRequest(ctx context.Context, params coreport.FriendRequest) (coreport.ContactOperationResult, error) {
	response, err := service.SendRequest(ctx, params.V1, params.V2, params.Content, params.Scene)
	if err != nil {
		return coreport.ContactOperationResult{}, callError("contact.SendRequest", err)
	}
	if response == nil {
		return coreport.ContactOperationResult{}, malformed("contact.SendRequest")
	}
	return projectVerification(convertContactOperationData(response)), nil
}

// PassVerify 通过指定好友申请
func (adapter *Adapter) PassVerify(ctx context.Context, params coreport.FriendVerification) (coreport.ContactOperationResult, error) {
	response, err := service.PassVerify(ctx, params.V1, params.V2, params.Scene)
	if err != nil {
		return coreport.ContactOperationResult{}, callError("contact.PassVerify", err)
	}
	if response == nil {
		return coreport.ContactOperationResult{}, malformed("contact.PassVerify")
	}
	return projectVerification(convertContactOperationData(response)), nil
}

// SetRemark 设置或清空备注
func (adapter *Adapter) SetRemark(ctx context.Context, username, remark string) (coreport.OperationResult, error) {
	response, err := service.SetRemark(ctx, username, remark)
	if err != nil {
		return coreport.OperationResult{}, callError("contact.SetRemark", err)
	}
	if response == nil {
		return coreport.OperationResult{}, malformed("contact.SetRemark")
	}
	return OperateResult(convertOperateData(response)), nil
}

// Blacklist 直接传递明确的黑名单状态
func (adapter *Adapter) Blacklist(ctx context.Context, username string, enabled bool) (coreport.OperationResult, error) {
	response, err := service.Blacklist(ctx, username, enabled)
	if err != nil {
		return coreport.OperationResult{}, callError("contact.Blacklist", err)
	}
	if response == nil {
		return coreport.OperationResult{}, malformed("contact.Blacklist")
	}
	return OperateResult(convertOperateData(response)), nil
}

// Delete 删除指定联系人
func (adapter *Adapter) Delete(ctx context.Context, username string) (coreport.OperationResult, error) {
	response, err := service.Delete(ctx, username)
	if err != nil {
		return coreport.OperationResult{}, callError("contact.Delete", err)
	}
	if response == nil {
		return coreport.OperationResult{}, malformed("contact.Delete")
	}
	return OperateResult(convertOperateData(response)), nil
}

// malformed 拒绝将空 Core 响应作为成功
func malformed(operation string) error {
	return &coreport.Error{Operation: operation, Kind: coreport.ErrorMalformedResponse, Message: "Core 返回空响应"}
}
