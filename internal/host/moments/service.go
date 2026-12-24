package moments

import (
	"context"

	"github.com/golemwx/frame/internal/coreport"
	"github.com/golemwx/frame/internal/host"
	"github.com/golemwx/frame/internal/util"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

// Dependencies 是朋友圈宿主能力所需的共享依赖
type Dependencies struct {
	Core  coreport.Moments // 底层 Core 朋友圈能力
	State host.State       // 当前账号与就绪状态
}

// Service 实现 SDK 朋友圈能力
type Service struct {
	core  coreport.Moments // 底层 Core 朋友圈能力
	state host.State       // 当前账号与就绪状态
}

// New 创建朋友圈宿主服务
func New(deps Dependencies) (*Service, error) {
	if util.IsNil(deps.Core) || util.IsNil(deps.State) {
		return nil, status.Error(codes.InvalidArgument, "朋友圈宿主依赖不能为空")
	}
	return &Service{core: deps.Core, state: deps.State}, nil
}

// ready 检查调用上下文与宿主业务就绪状态
func (service *Service) ready(ctx context.Context) error {
	return util.CheckReady(ctx, service.state.Ready())
}

// checkBase 校验 Core 朋友圈响应的可选基础失败状态
func checkBase(result *coreport.BaseResponseData) error {
	if result == nil || result.Code == nil || *result.Code == 0 {
		return nil
	}
	return status.Error(codes.Unknown, "Core 朋友圈操作失败")
}

// checkCount 校验 Core 返回的可选数量与列表长度是否一致
func checkCount(count *uint32, actual int) error {
	if count != nil && uint64(*count) != uint64(actual) {
		return status.Error(codes.Internal, "Core 朋友圈响应数量与列表不一致")
	}
	return nil
}
