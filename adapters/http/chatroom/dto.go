package chatroom

import "github.com/golemwx/frame/internal/coreport"

// baseData 对应只含基础响应的操作
type baseData struct {
	BaseResponse *coreport.BaseResponseData `json:"base_response"` // 原始基础响应
}

// memberRequest 明确携带来源群和成员数组
type memberRequest struct {
	Chatroom  string   `json:"chatroom"`  // 来源群
	Usernames []string `json:"usernames"` // 指定成员
}

// ownerRequest 指定转让接收成员
type ownerRequest struct {
	Chatroom string `json:"chatroom"` // 来源群
	Username string `json:"username"` // 接收成员
}

// nameRequest 指定群名称
type nameRequest struct {
	Chatroom string `json:"chatroom"` // 来源群
	Name     string `json:"name"`     // 群名称
}

// remarkRequest 保留空备注
type remarkRequest struct {
	Chatroom string  `json:"chatroom"` // 来源群
	Remark   *string `json:"remark"`   // 备注，明确空串清除
}

// announcementRequest 保留空公告与版本零
type announcementRequest struct {
	Chatroom    string  `json:"chatroom"`     // 来源群
	Content     *string `json:"content"`      // 公告内容
	InfoVersion *uint32 `json:"info_version"` // 查询得到的版本
}

// displayNameRequest 保留明确空群昵称
type displayNameRequest struct {
	Chatroom    string  `json:"chatroom"`     // 来源群
	DisplayName *string `json:"display_name"` // 本人群昵称
}

// savedRequest 保留明确 false
type savedRequest struct {
	Chatroom string `json:"chatroom"` // 来源群
	Enabled  *bool  `json:"enabled"`  // 是否保存到通讯录
}
