package coreport

// ErrorKind Core 调用错误的分类
type ErrorKind string

const (
	ErrorCanceled          ErrorKind = "canceled"           // 表示调用被取消
	ErrorDeadline          ErrorKind = "deadline"           // 表示调用超过期限
	ErrorTransport         ErrorKind = "transport"          // 表示传输或连接失败
	ErrorUnauthorized      ErrorKind = "unauthorized"       // 表示 Core 拒绝认证
	ErrorNotReady          ErrorKind = "not_ready"          // 表示 Core 尚未就绪
	ErrorInvalidArgument   ErrorKind = "invalid_argument"   // 表示输入参数无效
	ErrorBusiness          ErrorKind = "business"           // 表示 Core 返回业务失败
	ErrorMalformedResponse ErrorKind = "malformed_response" // 表示响应格式无效
	ErrorUnsupported       ErrorKind = "unsupported"        // 表示当前 Core 接入方式不支持该操作
)

// Error 描述一次 Core 调用失败并保留底层原因
type Error struct {
	Operation  string    // 发生错误的操作名
	Kind       ErrorKind // 错误分类
	HTTPStatus int       // 可选的 HTTP 状态码
	Code       int64     // Core 原样返回的业务码
	Message    string    // 可读错误说明
	Cause      error     // 底层错误
}

// Error 格式化 Core 调用错误
func (e *Error) Error() string {
	if e == nil {
		return "coreport: <nil>"
	}

	message := e.Message
	if message == "" && e.Cause != nil {
		message = e.Cause.Error()
	}
	if message == "" {
		message = "core call failed"
	}

	if e.Operation != "" {
		return e.Operation + ": " + message
	}
	return message
}

// Unwrap 返回底层错误以供 errors.Is 和 errors.As 检查
func (e *Error) Unwrap() error {
	if e == nil {
		return nil
	}
	return e.Cause
}
