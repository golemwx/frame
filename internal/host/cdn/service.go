package cdn

import (
	"context"
	"errors"
	"io"
	"log/slog"

	"github.com/golemwx/frame/internal/coreport"
	"github.com/golemwx/frame/internal/host"
	"github.com/golemwx/frame/internal/util"
	sdkcdn "github.com/golemwx/sdk/business/cdn"
	cdntype "github.com/golemwx/sdk/types/cdn"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

// Dependencies 是 CDN 宿主能力所需的共享依赖
type Dependencies struct {
	Core   coreport.CDN // 底层 Core 能力
	State  host.State   // 当前账号与就绪状态
	Logger *slog.Logger // 诊断日志
}

// Service 实现 SDK 完整 CDN 媒体能力
type Service struct {
	core   coreport.CDN // 底层 Core 能力
	state  host.State   // 当前账号与就绪状态
	logger *slog.Logger // 诊断日志
}

var _ sdkcdn.Ability = (*Service)(nil)

// New 创建 CDN 宿主服务
func New(deps Dependencies) (*Service, error) {
	if util.IsNil(deps.Core) || util.IsNil(deps.State) || deps.Logger == nil {
		return nil, status.Error(codes.InvalidArgument, "CDN 宿主依赖不能为空")
	}
	return &Service{core: deps.Core, state: deps.State, logger: deps.Logger}, nil
}

// ready 检查调用上下文与宿主业务就绪状态
func (service *Service) ready(ctx context.Context) error {
	return util.CheckReady(ctx, service.state.Ready())
}

// purpose 转换已声明的媒体上传用途
func purpose(value cdntype.UploadPurpose) (coreport.UploadPurpose, error) {
	switch value {
	case cdntype.UploadPurposeUnspecified, cdntype.UploadPurposeChat:
		return coreport.UploadChat, nil
	case cdntype.UploadPurposeRecord:
		return coreport.UploadRecord, nil
	default:
		return "", status.Error(codes.InvalidArgument, "媒体上传用途无效")
	}
}

// validateSource 检查借用来源与准确声明长度
func validateSource(ctx context.Context, source io.Reader, size int64) (*exactReader, error) {
	if util.IsNil(source) || size < 0 {
		return nil, status.Error(codes.InvalidArgument, "上传流不能为空且大小不能为负数")
	}
	return &exactReader{ctx: ctx, source: source, size: size}, nil
}

// uploadError 区分来源长度错误与上游调用错误
func uploadError(err error) error {
	if err == nil {
		return nil
	}
	if errors.Is(err, errSizeMismatch) {
		return status.Error(codes.InvalidArgument, "上传流的实际大小与声明大小不一致")
	}
	return host.StatusError(err)
}
