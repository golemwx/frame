package label

import (
	"context"
	"strings"

	"github.com/golemwx/frame/internal/coreport"
	"github.com/golemwx/frame/internal/host"
	"github.com/golemwx/frame/internal/util"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

// Dependencies 是标签宿主能力所需的共享依赖
type Dependencies struct {
	Core  coreport.Label // 底层 Core 标签能力
	State host.State     // 当前账号与就绪状态
}

// Service 实现 SDK 联系人标签能力
type Service struct {
	core  coreport.Label // 底层 Core 标签能力
	state host.State     // 当前账号与就绪状态
}

// New 创建标签宿主服务
func New(deps Dependencies) (*Service, error) {
	if util.IsNil(deps.Core) || util.IsNil(deps.State) {
		return nil, status.Error(codes.InvalidArgument, "标签宿主依赖不能为空")
	}
	return &Service{core: deps.Core, state: deps.State}, nil
}

// ready 检查调用上下文与宿主业务就绪状态
func (service *Service) ready(ctx context.Context) error {
	return util.CheckReady(ctx, service.state.Ready())
}

// checkBase 校验 Core 标签响应的基础状态
func checkBase(result *coreport.BaseResponseData) error {
	if result == nil || result.Code == nil {
		return status.Error(codes.Internal, "Core 标签响应缺少业务状态")
	}
	if *result.Code != 0 {
		return status.Error(codes.Unknown, "Core 标签操作失败")
	}
	return nil
}

// validateIDs 检查必需的标签标识
func validateIDs(ids []uint32, allowEmpty bool) error {
	if len(ids) == 0 && !allowEmpty {
		return status.Error(codes.InvalidArgument, "标签标识不能为空")
	}
	for _, id := range ids {
		if id == 0 {
			return status.Error(codes.InvalidArgument, "标签标识必须为正数")
		}
	}
	return nil
}

// validateName 检查标签名称是否为空白
func validateName(name string) error {
	if strings.TrimSpace(name) == "" {
		return status.Error(codes.InvalidArgument, "标签名称不能为空或空白")
	}
	return nil
}

// validateUsernames 检查联系人用户名列表
func validateUsernames(usernames []string) error {
	if len(usernames) == 0 {
		return status.Error(codes.InvalidArgument, "联系人用户名不能为空")
	}
	for _, username := range usernames {
		if strings.TrimSpace(username) == "" {
			return status.Error(codes.InvalidArgument, "联系人用户名不能为空或空白")
		}
	}
	return nil
}
