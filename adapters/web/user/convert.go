package user

import (
	"net/http"

	"github.com/golemwx/frame/internal/coreport"
)

// checkCode 检查原始返回码，缺失值不补成成功状态
func checkCode(operation string, code *int32, message string) error {
	if code == nil || *code == 0 {
		return nil
	}
	return &coreport.Error{Operation: operation, Kind: coreport.ErrorBusiness, HTTPStatus: http.StatusOK, Code: int64(*code), Message: message}
}

// checkBase 检查微信基础响应，不丢弃空包装和可选值
func checkBase(operation string, base *coreport.BaseResponseData) error {
	if base == nil {
		return nil
	}
	message := "账号操作失败"
	if base.Message != nil {
		message = base.Message.Value
	}
	return checkCode(operation, base.Code, message)
}

// checkOperate 检查顶层及逐项操作码，失败时仍返回原始结果
func checkOperate(operation string, result coreport.UserOperateResult) error {
	if err := checkCode(operation, result.Code, "账号操作失败"); err != nil {
		return err
	}
	if result.Result != nil {
		for i, code := range result.Result.Codes {
			message := "账号逐项操作失败"
			if i < len(result.Result.Messages) && result.Result.Messages[i] != nil && result.Result.Messages[i].Content != nil {
				message = *result.Result.Messages[i].Content
			}
			if err := checkCode(operation, &code, message); err != nil {
				return err
			}
		}
	}
	return nil
}
