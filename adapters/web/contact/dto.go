package contact

// friendRequest 对应发送好友申请的 JSON
type friendRequest struct {
	V1      string `json:"v1"`      // 目标校验参数
	V2      string `json:"v2"`      // 申请票据
	Content string `json:"content"` // 申请附言
	Scene   uint32 `json:"scene"`   // 原始申请场景
}

// friendVerification 对应通过验证的 JSON
type friendVerification struct {
	V1    string `json:"v1"`    // 目标校验参数
	V2    string `json:"v2"`    // 验证票据
	Scene uint32 `json:"scene"` // 原始验证场景
}

// remarkRequest 保留明确的空备注
type remarkRequest struct {
	Username string  `json:"username"` // 目标用户名
	Remark   *string `json:"remark"`   // 新备注，空串表示清除
}
