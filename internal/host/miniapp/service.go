package miniapp

import (
	"bytes"
	"context"
	"encoding/json"
	"strings"

	"github.com/golemwx/frame/internal/coreport"
	"github.com/golemwx/frame/internal/host"
	"github.com/golemwx/frame/internal/util"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

// Dependencies 是小程序宿主能力所需的共享依赖
type Dependencies struct {
	Core  coreport.Miniapp // 底层 Core 小程序能力
	State host.State       // 当前账号与就绪状态
}

// Service 实现 SDK 小程序能力
type Service struct {
	core  coreport.Miniapp // 底层 Core 小程序能力
	state host.State       // 当前账号与就绪状态
}

// New 创建小程序宿主服务
func New(deps Dependencies) (*Service, error) {
	if util.IsNil(deps.Core) || util.IsNil(deps.State) {
		return nil, status.Error(codes.InvalidArgument, "小程序宿主依赖不能为空")
	}
	return &Service{core: deps.Core, state: deps.State}, nil
}

// ready 检查调用上下文与宿主业务就绪状态
func (service *Service) ready(ctx context.Context) error {
	return util.CheckReady(ctx, service.state.Ready())
}

// requireText 检查必填文本非空白且保留原始参数
func requireText(value, field string) error {
	if strings.TrimSpace(value) == "" {
		return status.Error(codes.InvalidArgument, field+"不能为空或空白")
	}
	return nil
}

// validateData 检查原始 JSON 数据非空且不是 null
func validateData(data []byte) error {
	trimmed := bytes.TrimSpace(data)
	if len(trimmed) == 0 || bytes.Equal(trimmed, []byte("null")) {
		return status.Error(codes.InvalidArgument, "小程序操作数据不能为空或 null")
	}
	if !json.Valid(trimmed) {
		return status.Error(codes.InvalidArgument, "小程序操作数据必须为有效 JSON")
	}
	return nil
}

// checkMobileOperate 检查手机号验证码操作值
func checkMobileOperate(operate int32) error {
	if operate != 0 && operate != 1 {
		return status.Error(codes.InvalidArgument, "手机号操作值必须为零或一")
	}
	return nil
}

// checkBase 校验 Core 小程序响应的基础状态
func checkBase(result *coreport.BaseResponseData) error {
	if result == nil || result.Code == nil {
		return status.Error(codes.Internal, "Core 小程序响应缺少业务状态")
	}
	if *result.Code != 0 {
		return status.Error(codes.Unknown, "Core 小程序操作失败")
	}
	return nil
}

// checkMiniappResult 校验 Core 返回的内层业务状态
func checkMiniappResult(result *coreport.MiniappResult) error {
	if result == nil || result.Code == 0 {
		return nil
	}
	return status.Error(codes.Unknown, "Core 小程序操作失败")
}

// checkUnsignedStatus 校验无符号业务状态字段
func checkUnsignedStatus(value *uint32) error {
	if value != nil && *value != 0 {
		return status.Error(codes.Unknown, "Core 小程序操作失败")
	}
	return nil
}

// checkSignedStatus 校验有符号业务状态字段
func checkSignedStatus(value *int32) error {
	if value != nil && *value != 0 {
		return status.Error(codes.Unknown, "Core 小程序操作失败")
	}
	return nil
}

// requireResultText 检查 Core 返回的关键字符串非空
func requireResultText(value, message string) error {
	if strings.TrimSpace(value) == "" {
		return status.Error(codes.Internal, message)
	}
	return nil
}
