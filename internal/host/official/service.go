package official

import (
	"context"

	"github.com/golemwx/frame/internal/coreport"
	"github.com/golemwx/frame/internal/host"
	"github.com/golemwx/frame/internal/util"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

// Dependencies 是公众号宿主能力所需的共享依赖
type Dependencies struct {
	Core  coreport.Official // 底层 Core 公众号能力
	State host.State        // 当前账号与就绪状态
}

// Service 实现 SDK 公众号能力
type Service struct {
	core  coreport.Official // 底层 Core 公众号能力
	state host.State        // 当前账号与就绪状态
}

// New 创建公众号宿主服务
func New(deps Dependencies) (*Service, error) {
	if util.IsNil(deps.Core) || util.IsNil(deps.State) {
		return nil, status.Error(codes.InvalidArgument, "公众号宿主依赖不能为空")
	}
	return &Service{core: deps.Core, state: deps.State}, nil
}

// ready 检查调用上下文与宿主业务就绪状态
func (service *Service) ready(ctx context.Context) error {
	return util.CheckReady(ctx, service.state.Ready())
}

// checkBase 校验 Core 公众号响应的基础状态
func checkBase(result *coreport.BaseResponseData) error {
	if result == nil || result.Code == nil {
		return status.Error(codes.Internal, "Core 公众号响应缺少业务状态")
	}
	if *result.Code != 0 {
		return status.Error(codes.Unknown, "Core 公众号操作失败")
	}
	return nil
}

// checkCount 校验 Core 返回的可选数量与列表长度是否一致
func checkCount(count *uint32, actual int) error {
	if count != nil && uint64(*count) != uint64(actual) {
		return status.Error(codes.Internal, "Core 公众号响应数量与列表不一致")
	}
	return nil
}

// cloneStrings 复制字符串列表并保留 nil 与空列表的区别
func cloneStrings(source []string) []string {
	if source == nil {
		return nil
	}
	result := make([]string, len(source))
	copy(result, source)
	return result
}

// cloneBytes 复制字节切片并保留 nil 与空切片的区别
func cloneBytes(source []byte) []byte {
	if source == nil {
		return nil
	}
	result := make([]byte, len(source))
	copy(result, source)
	return result
}

// cloneByteSlices 复制字节切片列表并保留各项空值
func cloneByteSlices(source [][]byte) [][]byte {
	if source == nil {
		return nil
	}
	result := make([][]byte, len(source))
	for index, item := range source {
		result[index] = cloneBytes(item)
	}
	return result
}
