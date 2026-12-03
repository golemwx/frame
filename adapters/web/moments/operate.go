package moments

import (
	"context"
	"net/http"
	"strconv"
	"strings"

	"github.com/golemwx/frame/internal/coreport"
)

// Comment 保留作者、接收者和两个独立的回复标识
func (c *Client) Comment(ctx context.Context, params coreport.MomentsCommentParams) (coreport.MomentsCommentResult, error) {
	if params.ID == 0 || strings.TrimSpace(params.Username) == "" || (params.Type != 1 && params.Type != 2) {
		return coreport.MomentsCommentResult{}, invalid("Comment", "朋友圈标识、作者或互动类型无效")
	}
	body := commentRequest{ID: params.ID, Username: params.Username, Type: params.Type, Content: params.Content, ClientID: params.ClientID, Receiver: params.Receiver, ReceiverNickname: params.ReceiverNickname, ReplyCommentID: params.ReplyCommentID, ReplyCommentID2: params.ReplyCommentID2, ObjectCreateTime: params.ObjectCreateTime}
	var raw coreport.MomentsCommentResult
	err := c.client.DoJSON(ctx, http.MethodPost, "/api/moments/comment", nil, body, &raw)
	return raw, responseError("Comment", err, raw.BaseResponse)
}

// Operate 发送一次裸操作数组，保留逐项返回码
func (c *Client) Operate(ctx context.Context, operations []coreport.MomentsOperation) (coreport.MomentsOperateResult, error) {
	if len(operations) == 0 {
		return coreport.MomentsOperateResult{}, invalid("Operate", "操作列表不能为空")
	}
	body := make([]operationRequest, len(operations))
	for i, operation := range operations {
		if operation.ID == 0 || operation.Type < 1 || operation.Type > 5 {
			return coreport.MomentsOperateResult{}, invalid("Operate", "操作标识或类型无效")
		}
		body[i] = operationRequest{ID: operation.ID, Type: operation.Type, Extend: operation.Extend}
	}
	var raw coreport.MomentsOperateResult
	err := c.client.DoJSON(ctx, http.MethodPost, "/api/moments/operate", nil, body, &raw)
	return raw, responseError("Operate", err, raw.BaseResponse)
}

// Delete 使用 Core 的单条删除路由
func (c *Client) Delete(ctx context.Context, id uint64) (coreport.MomentsOperateResult, error) {
	if id == 0 {
		return coreport.MomentsOperateResult{}, invalid("Delete", "朋友圈标识必须大于零")
	}
	var raw coreport.MomentsOperateResult
	err := c.client.DoJSON(ctx, http.MethodDelete, "/api/moments/"+strconv.FormatUint(id, 10), nil, nil, &raw)
	return raw, responseError("Delete", err, raw.BaseResponse)
}

// SetPrivacy 显式发送公开或私密状态，不能省略 false
func (c *Client) SetPrivacy(ctx context.Context, id uint64, public bool) (coreport.MomentsOperateResult, error) {
	if id == 0 {
		return coreport.MomentsOperateResult{}, invalid("SetPrivacy", "朋友圈标识必须大于零")
	}
	var raw coreport.MomentsOperateResult
	err := c.client.DoJSON(ctx, http.MethodPut, "/api/moments/privacy", nil, privacyRequest{ID: id, Privacy: &public}, &raw)
	return raw, responseError("SetPrivacy", err, raw.BaseResponse)
}
