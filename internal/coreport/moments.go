package coreport

import (
	"context"
	"io"
)

// MomentsTimelineParams 保存朋友圈时间线查询参数
type MomentsTimelineParams struct {
	FirstPageMD5    string // 首页内容摘要
	MaxID           uint64 // 最大朋友圈标识
	MinFilterID     uint64 // 最小过滤标识
	LastRequestTime uint32 // 上次请求时间
	ClientLatestID  uint64 // 客户端最新标识
	Session         []byte // Core 原始会话字节
	UpdateScene     uint32 // 更新场景
	PullType        uint32 // 拉取类型
	MinIDForPrePage uint64 // 前页最小标识
	MinIDForUnread  uint64 // 未读范围最小标识
}

// MomentsUserPageParams 保存朋友圈用户页查询参数
type MomentsUserPageParams struct {
	Username        string // 目标用户名，空值表示当前用户
	FirstPageMD5    string // 首页内容摘要
	MaxID           uint64 // 最大朋友圈标识
	Source          uint32 // Core 原始来源值
	MinFilterID     uint64 // 最小过滤标识
	LastRequestTime uint32 // 上次请求时间
	FilterType      uint32 // Core 原始过滤类型
}

// MomentsPostParams 保存朋友圈发布参数及延迟打开的媒体来源
type MomentsPostParams struct {
	Content      string            // 发布正文
	ClientID     string            // 客户端发布标识
	Privacy      uint32            // Core 原始可见范围值
	WithUsers    []string          // 提醒用户
	VisibleUsers []string          // 可见用户
	Blacklist    []string          // 不可见用户
	AppName      string            // 发布来源应用名
	AppID        string            // 发布来源应用标识
	ImagesURL    string            // 以半角逗号分隔的图片资源地址
	VideoURL     string            // 视频资源地址
	CoverURL     string            // 视频封面地址
	Images       []MomentsPostFile // 按顺序延迟打开的图片文件
	Video        *MomentsPostFile  // 延迟打开的视频文件
	Cover        *MomentsPostFile  // 延迟打开的封面文件
}

// MomentsCommentParams 保存朋友圈评论或点赞请求
type MomentsCommentParams struct {
	ID               uint64 // 朋友圈标识
	Username         string // 朋友圈作者用户名
	Type             uint32 // Core 原始评论类型
	Content          string // 评论正文
	ClientID         string // 客户端评论标识
	Receiver         string // 回复接收者用户名
	ReceiverNickname string // 回复接收者昵称
	ReplyCommentID   int32  // 被回复评论标识
	ReplyCommentID2  uint64 // 第二个独立回复标识
	ObjectCreateTime int32  // 朋友圈创建时间
}

// MomentsOperation 保存朋友圈操作请求
type MomentsOperation struct {
	ID     uint64 // 朋友圈或评论标识
	Type   uint32 // Core 域映射使用的操作类型
	Extend []byte // Core 操作扩展字节
}

// MomentsSyncResult 保存一页朋友圈同步数据和游标
type MomentsSyncResult struct {
	Unknown []*CommandData // 原始诊断命令，不进入 SDK 普通同步事件

	Objects    []*MomentsObject      // 朋友圈对象变更
	Operations []*MomentsInteraction // 互动变更
	Key        []byte                // 下次同步游标
	HasMore    bool                  // 表示是否还有后续数据
}

// Moments 提供朋友圈查询、发布、互动和同步
type Moments interface {
	// Timeline 获取朋友圈时间线
	Timeline(ctx context.Context, params MomentsTimelineParams) (MomentsTimelineResult, error)

	// UserPage 获取指定用户朋友圈
	UserPage(ctx context.Context, params MomentsUserPageParams) (MomentsUserPageResult, error)

	// Detail 查询单条朋友圈
	Detail(ctx context.Context, id uint64) (MomentsDetailResult, error)

	// Post 发布朋友圈
	Post(ctx context.Context, params MomentsPostParams) (MomentsPostResult, error)

	// Comment 发表评论或点赞
	Comment(ctx context.Context, params MomentsCommentParams) (MomentsCommentResult, error)

	// Operate 批量操作朋友圈
	Operate(ctx context.Context, operations []MomentsOperation) (MomentsOperateResult, error)

	// Sync 获取一页朋友圈互动同步
	Sync(ctx context.Context, key []byte) (MomentsSyncResult, error)

	// Delete 删除朋友圈
	Delete(ctx context.Context, id uint64) (MomentsOperateResult, error)

	// SetPrivacy 设置朋友圈公开状态
	SetPrivacy(ctx context.Context, id uint64, public bool) (MomentsOperateResult, error)
}

// MomentsPostFile 延迟打开朋友圈媒体，返回的流由本次调用关闭
type MomentsPostFile struct {
	Size int64                         // 文件字节数，未知时为零
	Open func() (io.ReadCloser, error) // 延迟取得本次操作独占的流
}
