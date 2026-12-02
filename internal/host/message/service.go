package message

import (
	"context"
	"log/slog"

	"github.com/golemwx/frame/internal/coreport"
	"github.com/golemwx/frame/internal/host"
	"github.com/golemwx/frame/internal/util"
	sdkmessage "github.com/golemwx/sdk/business/message"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

// Dependencies 是消息宿主能力所需的共享依赖
type Dependencies struct {
	Core      coreport.Message // 底层 Core 能力
	Publisher host.Publisher   // 唯一 SDK 事件入口
	State     host.State       // 当前账号与就绪状态
	Logger    *slog.Logger     // 诊断日志
}

// Service 实现 SDK 消息能力
type Service struct {
	core      coreport.Message // 底层 Core 能力
	publisher host.Publisher   // 唯一 SDK 事件入口
	state     host.State       // 当前账号与就绪状态
	logger    *slog.Logger     // 诊断日志
}

var _ sdkmessage.Ability = (*Service)(nil)

// New 创建消息宿主服务
func New(deps Dependencies) (*Service, error) {
	if util.IsNil(deps.Core) || util.IsNil(deps.Publisher) || util.IsNil(deps.State) || deps.Logger == nil {
		return nil, status.Error(codes.InvalidArgument, "消息宿主依赖不能为空")
	}
	return &Service{
		core: deps.Core, publisher: deps.Publisher, state: deps.State, logger: deps.Logger,
	}, nil
}

// ready 检查调用上下文与宿主业务就绪状态
func (service *Service) ready(ctx context.Context) error {
	return util.CheckReady(ctx, service.state.Ready())
}
