package coreport

// PaymentTenPayResult 腾讯支付响应
type PaymentTenPayResult struct {
	BaseResponse *BaseResponseData `json:"base_response"` // 基础响应
	Text         *TextBufferData   `json:"text"`          // 响应文本，长度为字段1，内容为字段2
	Code         *int32            `json:"code"`          // 平台返回码
	Message      *string           `json:"message"`       // 平台消息
	CGICmd       *int32            `json:"cgi_cmd"`       // CGI命令ID
	ErrorType    *int32            `json:"error_type"`    // 支付错误类型
	ErrorMessage *string           `json:"error_message"` // 支付错误消息
}

// PaymentHongBaoResult 红包通用响应
type PaymentHongBaoResult struct {
	BaseResponse *BaseResponseData `json:"base_response"` // 基础响应
	Text         *BufferData       `json:"text"`          // 返回文本（JSON字符串）
	Code         *int32            `json:"code"`          // 平台返回码
	Message      *string           `json:"message"`       // 平台消息
	CGICommand   *int32            `json:"cgi_command"`   // CGI命令ID
	ErrorType    *int32            `json:"error_type"`    // 错误类型
	ErrorMessage *string           `json:"error_message"` // 错误消息
}

// PaymentF2FQRCodeResult F2F支付二维码响应
type PaymentF2FQRCodeResult struct {
	BaseResponse *BaseResponseData `json:"base_response"` // 基础响应
	QRCodeURL    *string           `json:"qrcode_url"`    // 二维码URL
	QRCodeData   *string           `json:"qrcode_data"`   // 二维码数据
	ExpireTime   *uint32           `json:"expire_time"`   // 过期时间
}
