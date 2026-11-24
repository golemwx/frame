package payment

import (
	"encoding/json"
	"net/http"
	"strconv"

	"github.com/golemwx/frame/internal/coreport"
)

// checkCode 检查支付返回码，不更改可选字段
func checkCode(operation string, code *int32, message *string) error {
	if code == nil || *code == 0 {
		return nil
	}
	text := "支付操作失败"
	if message != nil && *message != "" {
		text = *message
	}
	return &coreport.Error{Operation: operation, Kind: coreport.ErrorBusiness, HTTPStatus: http.StatusOK, Code: int64(*code), Message: text}
}

// checkPlatform 检查微信基础响应与支付平台的两层状态
func checkPlatform(operation string, base *coreport.BaseResponseData, code, errorType *int32, message, errorMessage *string) error {
	if base != nil {
		var text *string
		if base.Message != nil {
			text = &base.Message.Value
		}
		if err := checkCode(operation, base.Code, text); err != nil {
			return err
		}
	}
	if message == nil || *message == "" {
		message = errorMessage
	}
	if err := checkCode(operation, code, message); err != nil {
		return err
	}
	if errorMessage == nil || *errorMessage == "" {
		errorMessage = message
	}
	return checkCode(operation, errorType, errorMessage)
}

// checkJSON 检查内层支付 JSON，领取操作还必须明确确认领取成功
func checkJSON(operation string, data []byte, grabbed bool) error {
	var result struct {
		RetCode       json.Number `json:"retcode"`       // 精确的原始业务码
		RetMsg        string      `json:"retmsg"`        // 原始业务提示
		ReceiveStatus *int32      `json:"receiveStatus"` // 红包领取状态
		StatusMessage string      `json:"statusMess"`    // 红包状态提示
	}
	if err := json.Unmarshal(data, &result); err != nil {
		return malformed(operation, "支付内层 JSON 无法解析", err)
	}
	code, err := strconv.ParseInt(string(result.RetCode), 10, 32)
	if err != nil {
		return malformed(operation, "支付内层 retcode 缺失或无效", err)
	}
	status := int32(code)
	if err := checkCode(operation, &status, &result.RetMsg); err != nil {
		return err
	}
	if grabbed {
		if result.ReceiveStatus == nil {
			return malformed(operation, "红包响应缺少 receiveStatus", nil)
		}
		if *result.ReceiveStatus != 2 {
			message := result.StatusMessage
			if message == "" {
				message = "服务端未确认红包领取成功"
			}
			return &coreport.Error{Operation: operation, Kind: coreport.ErrorBusiness, HTTPStatus: http.StatusOK, Message: message}
		}
	}
	return nil
}

// checkTenPay 检查文本缓冲中的支付结果而非仅检查 HTTP 外壳
func checkTenPay(operation string, result coreport.PaymentTenPayResult) error {
	if err := checkPlatform(operation, result.BaseResponse, result.Code, result.ErrorType, result.Message, result.ErrorMessage); err != nil {
		return err
	}
	if result.Text == nil || result.Text.Value == nil {
		return malformed(operation, "支付响应缺少 text.value", nil)
	}
	return checkJSON(operation, []byte(*result.Text.Value), false)
}

// checkHongBao 检查 Base64 解码后的红包响应，保留原始字节
func checkHongBao(operation string, result coreport.PaymentHongBaoResult, grabbed bool) error {
	if err := checkPlatform(operation, result.BaseResponse, result.Code, result.ErrorType, result.Message, result.ErrorMessage); err != nil {
		return err
	}
	if result.Text == nil {
		return malformed(operation, "红包响应缺少 text", nil)
	}
	return checkJSON(operation, result.Text.Data, grabbed)
}

// malformed 创建支付响应格式错误，不包含支付原始正文
func malformed(operation, message string, cause error) error {
	return &coreport.Error{Operation: operation, Kind: coreport.ErrorMalformedResponse, HTTPStatus: http.StatusOK, Message: message, Cause: cause}
}
