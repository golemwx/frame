package user

import (
	"context"

	"github.com/golemwx/frame/internal/coreport"
	"github.com/golemwx/frame/internal/host"
	"github.com/golemwx/frame/internal/util"
	sdkuser "github.com/golemwx/sdk/business/user"
	usertype "github.com/golemwx/sdk/types/user"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

// Dependencies 是当前账号宿主能力所需的共享依赖
type Dependencies struct {
	Core  coreport.User // 底层 Core 当前账号能力
	State host.State    // 当前账号与就绪状态
}

// Service 实现 SDK 当前账号能力
type Service struct {
	core  coreport.User // 底层 Core 当前账号能力
	state host.State    // 当前账号与就绪状态
}

var _ sdkuser.Ability = (*Service)(nil)

// New 创建当前账号宿主服务
func New(deps Dependencies) (*Service, error) {
	if util.IsNil(deps.Core) || util.IsNil(deps.State) {
		return nil, status.Error(codes.InvalidArgument, "当前账号宿主依赖不能为空")
	}
	return &Service{core: deps.Core, state: deps.State}, nil
}

// ready 检查调用上下文与宿主业务就绪状态
func (service *Service) ready(ctx context.Context) error {
	return util.CheckReady(ctx, service.state.Ready())
}

// checkBase 校验 Core 当前账号响应的基础业务状态
func checkBase(result *coreport.BaseResponseData) error {
	if result == nil || result.Code == nil {
		return status.Error(codes.Internal, "Core 当前账号响应缺少业务状态")
	}
	if *result.Code != 0 {
		return status.Error(codes.Unknown, "Core 当前账号操作失败")
	}
	return nil
}

// convertOperateResult 校验单条操作日志并转换 SDK 操作结果
func convertOperateResult(result coreport.UserOperateResult) (*usertype.OperateResult, error) {
	if result.Code == nil {
		return nil, status.Error(codes.Internal, "Core 当前账号操作响应缺少业务状态")
	}
	if *result.Code != 0 {
		return nil, status.Error(codes.Unknown, "Core 当前账号操作失败")
	}
	details := result.Result
	if details == nil || details.Count == nil || *details.Count != 1 || len(details.Codes) != 1 {
		return nil, status.Error(codes.Internal, "Core 当前账号操作响应未确认单条结果")
	}
	if details.Codes[0] != 0 {
		return nil, status.Error(codes.Unknown, "Core 当前账号操作失败")
	}

	converted := &usertype.OperateResult{
		Code:  *result.Code,
		Count: *details.Count,
		Codes: append([]int32(nil), details.Codes...),
	}
	if details.Messages != nil {
		converted.Messages = make([]*usertype.OperateError, len(details.Messages))
		for index, item := range details.Messages {
			if item == nil {
				return nil, status.Error(codes.Internal, "Core 当前账号操作消息包含空项")
			}
			converted.Messages[index] = &usertype.OperateError{
				Title:   util.DerefOr(item.Title, ""),
				Content: util.DerefOr(item.Content, ""),
			}
		}
	}
	return converted, nil
}

// stringValue 从 Core 字符串包装器读取实际文本
func stringValue(value *coreport.StringValue) string {
	if value == nil {
		return ""
	}
	return value.Value
}

// cloneBytes 复制 Core 字节结果，避免与响应共享底层数组
func cloneBytes(value []byte) []byte {
	if value == nil {
		return nil
	}
	result := make([]byte, len(value))
	copy(result, value)
	return result
}

// clonePointer 复制可选请求字段，保留缺失、空值和零值
func clonePointer[T any](value *T) *T {
	if value == nil {
		return nil
	}
	cloned := *value
	return &cloned
}
