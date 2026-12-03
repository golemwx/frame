package payment

// collectRequest 保存转账消息中的原始收款参数
type collectRequest struct {
	InvalidTime   string `json:"invalid_time"`   // 有效时间原文
	TransferID    string `json:"transfer_id"`    // 转账标识
	TransactionID string `json:"transaction_id"` // 交易标识
	ToUsername    string `json:"to_username"`    // 收款对象用户名
}

// detailRequest 保存红包详情查询参数
type detailRequest struct {
	NativeURL    string `json:"native_url"`    // 红包原始地址
	SendUsername string `json:"send_username"` // 发送者用户名
}

// listRequest 保留零值分页参数，由 Core 决定默认页大小
type listRequest struct {
	NativeURL string `json:"native_url"` // 红包原始地址
	Offset    int32  `json:"offset"`     // 列表偏移
	Limit     int32  `json:"limit"`      // 页大小，零值使用 Core 默认值
}

// grabRequest 保留领取入口和原始会话标识
type grabRequest struct {
	NativeURL       string `json:"native_url"`       // 红包原始地址
	InWay           int    `json:"in_way"`           // Core 领取入口
	SessionUsername string `json:"session_username"` // 来源会话用户名
}
