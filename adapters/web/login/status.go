package login

import (
	"context"
	"net/http"
	"time"

	"github.com/golemwx/frame/internal/coreport"
)

// operationStatus 状态查询在错误中的操作名
const operationStatus = http.MethodGet + " " + pathStatus

// Status 查询当前 Core 登录状态
func (c *Client) Status(ctx context.Context) (coreport.LoginState, error) {
	var data statusData
	if err := c.client.DoJSON(ctx, http.MethodGet, pathStatus, nil, nil, &data); err != nil {
		return coreport.LoginState{Status: coreport.LoginUnknown}, err
	}

	state := coreport.LoginState{Status: coreport.LoginUnknown, Account: convertAccount(data.User)}

	var err error
	if state.LoginAt, err = parseTime(data.Login); err != nil {
		return state, malformed("登录时间无法解析: "+data.Login, err)
	}
	if state.UpdatedAt, err = parseTime(data.Refresh); err != nil {
		return state, malformed("状态更新时间无法解析: "+data.Refresh, err)
	}

	// 未识别的状态保持 Unknown 并带上原值，不能当成在线
	switch data.Status {
	case statusUnLoggedIn:
		state.Status = coreport.LoginUnLoggedIn
	case statusLoggedIn:
		state.Status = coreport.LoginLoggedIn
	case statusOffline:
		state.Status = coreport.LoginOffline
	case statusOnline:
		state.Status = coreport.LoginOnline
	default:
		return state, malformed("未识别的登录状态: "+data.Status, nil)
	}

	return state, nil
}

// convertAccount 转换 Core 会话中的账号资料，没有用户名时视为没有账号
func convertAccount(user *userData) *coreport.ContactData {
	if user == nil || user.Username == "" {
		return nil
	}

	account := &coreport.ContactData{Username: user.Username}
	if user.Nickname != "" {
		account.Nickname = &user.Nickname
	}
	if user.Alias != "" {
		account.Alias = &user.Alias
	}

	return account
}

// parseTime 解析 Core 本地时间文本，空串表示 Core 没有提供
func parseTime(text string) (*time.Time, error) {
	if text == "" {
		return nil, nil
	}

	parsed, err := time.ParseInLocation(time.DateTime, text, time.Local)
	if err != nil {
		return nil, err
	}

	return &parsed, nil
}

// malformed 构造状态响应格式错误
func malformed(message string, cause error) error {
	return &coreport.Error{
		Operation:  operationStatus,
		Kind:       coreport.ErrorMalformedResponse,
		HTTPStatus: http.StatusOK,
		Message:    message,
		Cause:      cause,
	}
}
