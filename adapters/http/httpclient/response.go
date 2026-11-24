package httpclient

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"mime"
	"net/http"
	"reflect"
	"strconv"
	"strings"

	"github.com/golemwx/frame/internal/coreport"
)

const (
	// errorBodyLimit 是解析错误响应体时读取的最大字节数
	errorBodyLimit = 64 << 10
	// responseBodyLimit 是普通 JSON 响应体允许的最大字节数
	responseBodyLimit = 64 << 20
)

// errBodyTooLarge 表示响应体超过了读取上限
var errBodyTooLarge = errors.New("响应体超过读取上限")

// envelope Core 普通接口的统一响应外壳
type envelope struct {
	Code    *int64          `json:"code"`    // 业务码，0 表示成功
	Message string          `json:"message"` // 业务提示
	Data    json.RawMessage `json:"data"`    // 由能力域自行解码的业务数据
}

// decodeResponse 检查状态码和外壳业务码，成功时把 data 解码到 result
func decodeResponse(ctx context.Context, operation string, response *http.Response, result any) error {
	if err := statusError(operation, response); err != nil {
		return err
	}

	status := response.StatusCode
	body, err := readBody(response.Body, responseBodyLimit)
	if err != nil {
		return bodyError(ctx, operation, status, err)
	}

	parsed, err := parseEnvelope(body)
	if err != nil {
		return malformedError(operation, status, "响应外壳无法解析", err)
	}
	if *parsed.Code != 0 {
		return businessError(operation, status, parsed)
	}
	if result == nil {
		return nil
	}

	return decodeData(operation, status, parsed.Data, result)
}

// decodeData 把外壳中的 data 解码到能力域提供的具体 DTO
func decodeData(operation string, status int, data json.RawMessage, result any) error {
	if len(data) == 0 {
		return malformedError(operation, status, "响应缺少 data", nil)
	}
	if string(data) == "null" {
		// Core 的空切片或空指针会编码成 null，只有可空目标才接受
		if !nullable(result) {
			return malformedError(operation, status, "响应 data 为 null", nil)
		}
		return nil
	}
	if err := json.Unmarshal(data, result); err != nil {
		return malformedError(operation, status, "响应 data 无法解码", err)
	}

	return nil
}

// nullable 判断解码目标是否能够表达 null
func nullable(result any) bool {
	value := reflect.ValueOf(result)
	if value.Kind() != reflect.Pointer || value.IsNil() {
		return false
	}

	switch value.Elem().Kind() {
	case reflect.Slice, reflect.Map, reflect.Pointer, reflect.Interface:
		return true
	default:
		return false
	}
}

// statusError 把非 2xx 状态转换成 coreport 错误，2xx 返回 nil
func statusError(operation string, response *http.Response) error {
	status := response.StatusCode
	if status >= http.StatusOK && status < http.StatusMultipleChoices {
		return nil
	}

	result := &coreport.Error{
		Operation:  operation,
		Kind:       statusKind(status),
		HTTPStatus: status,
		Message:    "Core 返回 HTTP 状态 " + strconv.Itoa(status),
	}

	// 错误体只在限长内尝试按外壳解析，无法识别的内容不回显
	if body, err := readBody(response.Body, errorBodyLimit); err == nil {
		if parsed, err := parseEnvelope(body); err == nil {
			result.Code = *parsed.Code
			if parsed.Message != "" {
				result.Message = parsed.Message
			}
		}
	}

	return result
}

// statusKind 按 HTTP 状态码选择错误类别
func statusKind(status int) coreport.ErrorKind {
	switch status {
	case http.StatusBadRequest:
		return coreport.ErrorInvalidArgument
	case http.StatusUnauthorized, http.StatusForbidden:
		return coreport.ErrorUnauthorized
	case http.StatusServiceUnavailable:
		return coreport.ErrorNotReady
	default:
		return coreport.ErrorTransport
	}
}

// nonStreamError 解释本应是流却返回了普通内容的 2xx 响应
//
// Core 在未登录或首字节前失败时用 200 JSON 外壳报告错误
func nonStreamError(ctx context.Context, operation string, response *http.Response) error {
	status := response.StatusCode
	if !hasMediaType(response.Header, mimeJSON) {
		return malformedError(operation, status, "Core 未返回预期的流式内容", nil)
	}

	body, err := readBody(response.Body, errorBodyLimit)
	if err != nil {
		return bodyError(ctx, operation, status, err)
	}

	parsed, err := parseEnvelope(body)
	if err != nil {
		return malformedError(operation, status, "响应外壳无法解析", err)
	}
	if *parsed.Code != 0 {
		return businessError(operation, status, parsed)
	}

	return malformedError(operation, status, "Core 未返回预期的流式内容", nil)
}

// hasMediaType 判断响应的内容类型是否为指定媒体类型，忽略参数和大小写
func hasMediaType(header http.Header, want string) bool {
	mediaType, _, err := mime.ParseMediaType(header.Get("Content-Type"))
	if err != nil {
		return false
	}

	return strings.EqualFold(mediaType, want)
}

// readBody 在上限内读完响应体，超过上限时返回 errBodyTooLarge
func readBody(body io.Reader, limit int64) ([]byte, error) {
	data, err := io.ReadAll(io.LimitReader(body, limit+1))
	if err != nil {
		return nil, err
	}
	if int64(len(data)) > limit {
		return nil, errBodyTooLarge
	}

	return data, nil
}

// parseEnvelope 解析响应外壳，缺少业务码视为无效
func parseEnvelope(body []byte) (envelope, error) {
	var parsed envelope
	if err := json.Unmarshal(body, &parsed); err != nil {
		return envelope{}, err
	}
	if parsed.Code == nil {
		return envelope{}, errors.New("响应缺少 code")
	}

	return parsed, nil
}

// bodyError 区分响应体超限和读取中断
func bodyError(ctx context.Context, operation string, status int, err error) error {
	if errors.Is(err, errBodyTooLarge) {
		return malformedError(operation, status, "响应体超过读取上限", err)
	}

	failure := transportError(ctx, operation, err)
	if typed, ok := errors.AsType[*coreport.Error](failure); ok {
		typed.HTTPStatus = status
	}

	return failure
}

// businessError 生成外壳业务码非 0 的错误
func businessError(operation string, status int, parsed envelope) error {
	return &coreport.Error{
		Operation:  operation,
		Kind:       coreport.ErrorBusiness,
		HTTPStatus: status,
		Code:       *parsed.Code,
		Message:    parsed.Message,
	}
}

// malformedError 生成响应格式不符合约定的错误
func malformedError(operation string, status int, message string, cause error) error {
	return &coreport.Error{
		Operation:  operation,
		Kind:       coreport.ErrorMalformedResponse,
		HTTPStatus: status,
		Message:    message,
		Cause:      cause,
	}
}
