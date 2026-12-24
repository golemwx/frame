package payment

import (
	"context"

	"github.com/golemwx/frame/internal/coreport"
	"github.com/golemwx/frame/internal/host"
	"github.com/golemwx/frame/internal/util"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

// Dependencies 是支付宿主能力所需的共享依赖
type Dependencies struct {
	Core  coreport.Payment // 底层 Core 支付能力
	State host.State       // 当前账号与就绪状态
}

// Service 实现 SDK 支付能力
type Service struct {
	core  coreport.Payment // 底层 Core 支付能力
	state host.State       // 当前账号与就绪状态
}

// New 创建支付宿主服务
func New(deps Dependencies) (*Service, error) {
	if util.IsNil(deps.Core) || util.IsNil(deps.State) {
		return nil, status.Error(codes.InvalidArgument, "支付宿主依赖不能为空")
	}
	return &Service{core: deps.Core, state: deps.State}, nil
}

// ready 检查调用上下文与宿主业务就绪状态
func (service *Service) ready(ctx context.Context) error {
	return util.CheckReady(ctx, service.state.Ready())
}

// checkBase 校验 Core 支付响应中可选的显式基础失败状态
func checkBase(result *coreport.BaseResponseData) error {
	if result == nil || result.Code == nil || *result.Code == 0 {
		return nil
	}
	return status.Error(codes.Unknown, "Core 支付操作失败")
}
