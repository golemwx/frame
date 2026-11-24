package label

import (
	"context"
	"net/http"
	"strings"

	"github.com/golemwx/frame/adapters/http/httpclient"
	"github.com/golemwx/frame/internal/coreport"
)

var _ coreport.Label = (*Client)(nil)

// Client 接入联系人标签 HTTP 能力，不更新联系人缓存
type Client struct {
	client *httpclient.Client // 共享传输客户端
}

// New 创建标签客户端
func New(client *httpclient.Client) *Client { return &Client{client: client} }

// List 获取账号标签列表
func (c *Client) List(ctx context.Context) (coreport.LabelGetContactListResult, error) {
	var raw coreport.LabelGetContactListResult
	err := c.client.DoJSON(ctx, http.MethodGet, "/api/label", nil, nil, &raw)
	if err == nil {
		err = checkBase("label.List", raw.BaseResponse)
	}
	return raw, err
}

// Add 新建指定名称的标签
func (c *Client) Add(ctx context.Context, name string) (coreport.LabelAddContactResult, error) {
	if strings.TrimSpace(name) == "" {
		return coreport.LabelAddContactResult{}, invalid("label.Add", "标签名称不能为空")
	}
	var raw coreport.LabelAddContactResult
	err := c.client.DoJSON(ctx, http.MethodPost, "/api/label", nil, nameRequest{Name: name}, &raw)
	if err == nil {
		err = checkBase("label.Add", raw.BaseResponse)
	}
	return raw, err
}

// Delete 通过裸无符号标识数组删除标签
func (c *Client) Delete(ctx context.Context, ids []uint32) (coreport.LabelDeleteContactResult, error) {
	if len(ids) == 0 || !validIDs(ids) {
		return coreport.LabelDeleteContactResult{}, invalid("label.Delete", "标签标识不能为空且必须大于零")
	}
	var raw coreport.LabelDeleteContactResult
	err := c.client.DoJSON(ctx, http.MethodDelete, "/api/label", nil, ids, &raw)
	if err == nil {
		err = checkBase("label.Delete", raw.BaseResponse)
	}
	return raw, err
}

// Update 修改标签名称，不改变标签标识
func (c *Client) Update(ctx context.Context, id uint32, name string) (coreport.LabelUpdateContactResult, error) {
	if id == 0 || strings.TrimSpace(name) == "" {
		return coreport.LabelUpdateContactResult{}, invalid("label.Update", "标签标识和名称无效")
	}
	var raw coreport.LabelUpdateContactResult
	err := c.client.DoJSON(ctx, http.MethodPut, "/api/label", nil, updateRequest{ID: id, Name: name}, &raw)
	if err == nil {
		err = checkBase("label.Update", raw.BaseResponse)
	}
	return raw, err
}

// ModifyContactLabels 替换联系人标签，显式空数组表示清空
func (c *Client) ModifyContactLabels(ctx context.Context, usernames []string, ids []uint32) (coreport.LabelModifyContactListResult, error) {
	if len(usernames) == 0 || ids == nil || !validIDs(ids) {
		return coreport.LabelModifyContactListResult{}, invalid("label.ModifyContactLabels", "联系人不能为空，标签集合必须显式提供")
	}
	for _, username := range usernames {
		if strings.TrimSpace(username) == "" {
			return coreport.LabelModifyContactListResult{}, invalid("label.ModifyContactLabels", "联系人用户名不能为空")
		}
	}
	var raw coreport.LabelModifyContactListResult
	err := c.client.DoJSON(ctx, http.MethodPut, "/api/label/contacts", nil, contactsRequest{Usernames: usernames, IDs: ids}, &raw)
	if err == nil {
		err = checkBase("label.ModifyContactLabels", raw.BaseResponse)
	}
	return raw, err
}

// validIDs 检查列表中的标签标识均为正数
func validIDs(ids []uint32) bool {
	for _, id := range ids {
		if id == 0 {
			return false
		}
	}
	return true
}

// invalid 生成可识别的标签参数错误
func invalid(operation, message string) error {
	return &coreport.Error{Operation: operation, Kind: coreport.ErrorInvalidArgument, Message: message}
}

// checkBase 检查标签协议返回码并保留原始错误码
func checkBase(operation string, response *coreport.BaseResponseData) error {
	if response == nil || response.Code == nil || *response.Code == 0 {
		return nil
	}
	message := "Core 标签操作失败"
	if response.Message != nil {
		message = response.Message.Value
	}
	return &coreport.Error{Operation: operation, Kind: coreport.ErrorBusiness, HTTPStatus: http.StatusOK, Code: int64(*response.Code), Message: message}
}
