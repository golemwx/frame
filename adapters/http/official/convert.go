package official

import (
	"net/http"

	"github.com/golemwx/frame/internal/coreport"
)

// checkCode 检查原始返回码，不把缺失字段补成零值
func checkCode(operation string, code *int32, message string) error {
	if code == nil || *code == 0 {
		return nil
	}
	return &coreport.Error{Operation: operation, Kind: coreport.ErrorBusiness, HTTPStatus: http.StatusOK, Code: int64(*code), Message: message}
}

// checkBase 检查微信基础响应，保留原始包装字段
func checkBase(operation string, base *coreport.BaseResponseData) error {
	if base == nil {
		return nil
	}
	message := "公众号操作失败"
	if base.Message != nil {
		message = base.Message.Value
	}
	return checkCode(operation, base.Code, message)
}

// checkOperate 检查顶层和逐项操作日志，不推断缺失状态
func checkOperate(operation string, result coreport.OfficialOperateResult) error {
	if err := checkCode(operation, result.Code, "公众号操作失败"); err != nil {
		return err
	}
	if result.Result != nil {
		for i, code := range result.Result.Codes {
			message := "公众号逐项操作失败"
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
