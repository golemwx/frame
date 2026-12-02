package contact

import (
	"context"
	"errors"
	"log/slog"

	"github.com/golemwx/frame/internal/cache"
	"github.com/golemwx/frame/internal/coreport"
	"github.com/golemwx/frame/internal/host"
	"github.com/golemwx/frame/internal/util"
	sdkcontact "github.com/golemwx/sdk/business/contact"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

// OwnerBinding 返回 app 已解析并固定的管理员 username
type OwnerBinding interface {
	Username() string
}

// Dependencies 是联系人宿主能力所需的共享依赖
type Dependencies struct {
	Core     coreport.Contact    // 底层 Core 能力
	Contacts *cache.ContactCache // 共享联系人缓存
	State    host.State          // 当前账号与就绪状态
	Owner    OwnerBinding        // 管理员绑定
	Logger   *slog.Logger        // 诊断日志
}

// Service 实现 SDK 联系人能力
type Service struct {
	core     coreport.Contact    // 底层 Core 能力
	contacts *cache.ContactCache // 共享联系人缓存
	state    host.State          // 当前账号与就绪状态
	owner    OwnerBinding        // 管理员绑定
	logger   *slog.Logger        // 诊断日志
}

var _ sdkcontact.Ability = (*Service)(nil)

// New 创建联系人宿主服务
func New(deps Dependencies) (*Service, error) {
	if util.IsNil(deps.Core) || deps.Contacts == nil || util.IsNil(deps.State) || util.IsNil(deps.Owner) || deps.Logger == nil {
		return nil, status.Error(codes.InvalidArgument, "联系人宿主依赖不能为空")
	}

	return &Service{
		core:     deps.Core,
		contacts: deps.Contacts,
		state:    deps.State,
		owner:    deps.Owner,
		logger:   deps.Logger,
	}, nil
}

// ready 检查调用上下文与宿主业务就绪状态
func (service *Service) ready(ctx context.Context) error {
	return util.CheckReady(ctx, service.state.Ready())
}

// mapCacheError 将缓存查询错误转换为公共状态
func mapCacheError(err error) error {
	switch {
	case errors.Is(err, cache.ErrInvalidKey):
		return status.Error(codes.InvalidArgument, "联系人选择器无效")
	case errors.Is(err, cache.ErrAmbiguous):
		return status.Error(codes.FailedPrecondition, "联系人选择器匹配到多个联系人")
	case errors.Is(err, cache.ErrNotFound):
		return status.Error(codes.FailedPrecondition, "联系人资料尚未准备完成")
	default:
		return host.StatusError(err)
	}
}

// checkOperation 校验 Core 操作状态与必要响应
func checkOperation(result coreport.OperationResult) error {
	if result.Code != 0 {
		return status.Error(codes.Unknown, "Core 联系人操作失败")
	}
	if result.BaseResponse != nil {
		if result.BaseResponse.Code == nil {
			return status.Error(codes.Internal, "Core 联系人响应缺少业务状态")
		}
		if *result.BaseResponse.Code != 0 {
			return status.Error(codes.Unknown, "Core 联系人操作失败")
		}
	}
	if result.Raw != nil {
		if result.Raw.Code == nil {
			return status.Error(codes.Internal, "Core 联系人响应缺少业务状态")
		}
		if *result.Raw.Code != 0 {
			return status.Error(codes.Unknown, "Core 联系人操作失败")
		}
		if details := result.Raw.Result; details != nil {
			for _, code := range details.Codes {
				if code != 0 {
					return status.Error(codes.Unknown, "Core 联系人操作失败")
				}
			}
		}
	}
	if result.BaseResponse == nil && result.Raw == nil {
		return status.Error(codes.Internal, "Core 联系人响应为空")
	}
	return nil
}
