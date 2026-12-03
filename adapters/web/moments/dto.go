package moments

import "github.com/golemwx/frame/internal/coreport"

// syncResponse 朋友圈同步的实际 JSON 字段
type syncResponse struct {
	Objects    []*coreport.MomentsObject      `json:"objects"`    // 对象变更
	Operations []*coreport.MomentsInteraction `json:"operations"` // 互动变更
	Unknown    []*coreport.CommandData        `json:"unknown"`    // 未识别原始命令
	Key        []byte                         `json:"key"`        // 下一页游标
	HasMore    bool                           `json:"has_more"`   // 是否还有后续页
}

// commentRequest 评论或点赞请求，两个回复标识独立保留
type commentRequest struct {
	ID               uint64 `json:"id"`                 // 朋友圈标识
	Username         string `json:"username"`           // 作者用户名
	Type             uint32 `json:"type"`               // 互动类型
	Content          string `json:"content"`            // 评论正文
	ClientID         string `json:"client_id"`          // 客户端互动标识
	Receiver         string `json:"receiver"`           // 回复接收者
	ReceiverNickname string `json:"receiver_nickname"`  // 回复接收者昵称
	ReplyCommentID   int32  `json:"reply_comment_id"`   // 首个回复标识
	ReplyCommentID2  uint64 `json:"reply_comment_id2"`  // 第二个回复标识
	ObjectCreateTime int32  `json:"object_create_time"` // 对象创建时间
}

// operationRequest 单项朋友圈操作
type operationRequest struct {
	ID     uint64 `json:"id"`     // 操作目标标识
	Type   uint32 `json:"type"`   // 原始操作类型
	Extend []byte `json:"extend"` // 标准 Base64 编码的扩展数据
}

// privacyRequest 保留显式 false 的可见性请求
type privacyRequest struct {
	ID      uint64 `json:"id"`      // 朋友圈标识
	Privacy *bool  `json:"privacy"` // true 公开，false 私密
}
