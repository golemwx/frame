package favorite

import (
	"context"

	"github.com/golemwx/frame/internal/coreport"
	"github.com/golemwx/frame/internal/host"
	"github.com/golemwx/frame/internal/util"
	favoritetype "github.com/golemwx/sdk/types/favorite"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

// Dependencies 是收藏宿主能力所需的共享依赖
type Dependencies struct {
	Core  coreport.Favorite // 底层 Core 收藏能力
	State host.State        // 当前账号与就绪状态
}

// Service 实现 SDK 收藏能力
type Service struct {
	core  coreport.Favorite // 底层 Core 收藏能力
	state host.State        // 当前账号与就绪状态
}

// New 创建收藏宿主服务
func New(deps Dependencies) (*Service, error) {
	if util.IsNil(deps.Core) || util.IsNil(deps.State) {
		return nil, status.Error(codes.InvalidArgument, "收藏宿主依赖不能为空")
	}
	return &Service{core: deps.Core, state: deps.State}, nil
}

// ready 检查调用上下文与宿主业务就绪状态
func (service *Service) ready(ctx context.Context) error {
	return util.CheckReady(ctx, service.state.Ready())
}

// checkBase 校验 Core 收藏响应的基础状态
func checkBase(result *coreport.BaseResponseData) error {
	if result == nil || result.Code == nil {
		return status.Error(codes.Internal, "Core 收藏响应缺少业务状态")
	}
	if *result.Code != 0 {
		return status.Error(codes.Unknown, "Core 收藏操作失败")
	}
	return nil
}

// checkCount 校验 Core 返回的可选条目数量
func checkCount(count *uint32, actual int) error {
	if count != nil && uint64(*count) != uint64(actual) {
		return status.Error(codes.Internal, "Core 收藏响应数量与结果不一致")
	}
	return nil
}

// projectCDNItems 将 SDK 检查项转换为共享 Core 参数
func projectCDNItems(items []*favoritetype.CDNItem) ([]coreport.FavoriteCDNItem, error) {
	projected := make([]coreport.FavoriteCDNItem, len(items))
	for index, item := range items {
		if item == nil {
			return nil, status.Error(codes.InvalidArgument, "收藏 CDN 检查项不能为空")
		}
		isThumb := uint32(0)
		if item.GetIsThumbnail() {
			isThumb = 1
		}
		projected[index] = coreport.FavoriteCDNItem{
			ID: item.GetID(), MD5: item.GetMd5(), Head256MD5: item.GetHead256MD5(), Size: item.GetSize(),
			SourceType: item.GetSourceType(), SourceID: item.GetSourceID(), IsThumb: isThumb,
		}
	}
	return projected, nil
}
