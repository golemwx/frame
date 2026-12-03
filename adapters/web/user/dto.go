package user

// profileRequest 只发送明确提供的更新字段，空字符串和零值均保留
type profileRequest struct {
	Nickname  *string `json:"nickname,omitempty"`  // 可选昵称
	Gender    *int32  `json:"gender,omitempty"`    // 可选性别原始值
	Country   *string `json:"country,omitempty"`   // 可选国家或地区
	Province  *string `json:"province,omitempty"`  // 可选省份
	City      *string `json:"city,omitempty"`      // 可选城市
	Signature *string `json:"signature,omitempty"` // 可选签名
}

// privacyRequest 显式发送零值设置，避免误当作缺失
type privacyRequest struct {
	Function int32 `json:"function"` // 隐私功能编号
	Value    int32 `json:"value"`    // 隐私设置值
}

// aliasRequest 保存微信号原文
type aliasRequest struct {
	Alias string `json:"alias"` // 新微信号
}

// motionRequest 保留有符号步数和设备类型字符串
type motionRequest struct {
	DeviceID   string `json:"device_id"`   // 设备标识
	DeviceType string `json:"device_type"` // 设备类型
	StepCount  int64  `json:"step_count"`  // 当天步数，零值也必须发送
}
