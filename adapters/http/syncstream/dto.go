package syncstream

import "encoding/json"

const (
	// topicInit Core 登录初始化聚合数据的 topic，不作为业务事件投递
	topicInit = "init"
	// frameMessage 承载同步数据的 SSE 默认事件名
	frameMessage = "message"
)

// pushData Core 推送的统一外层结构
type pushData struct {
	Type string          `json:"type"` // 同步数据的 topic
	Data json.RawMessage `json:"data"` // 按 topic 选择结构解码的载荷
}
