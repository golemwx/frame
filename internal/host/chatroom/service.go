package chatroom

import (
	"context"
	"errors"
	"log/slog"
	"strings"

	"github.com/golemwx/frame/internal/cache"
	"github.com/golemwx/frame/internal/coreport"
	"github.com/golemwx/frame/internal/host"
	"github.com/golemwx/frame/internal/util"
	sdkchatroom "github.com/golemwx/sdk/business/chatroom"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

// Dependencies 是群聊宿主能力所需的共享依赖
type Dependencies struct {
	Core        coreport.Chatroom   // 底层 Core 能力
	ContactCore coreport.Contact    // 联系人详情与备注能力
	Contacts    *cache.ContactCache // 共享联系人缓存
	Members     *cache.MemberCache  // 共享群成员缓存
	State       host.State          // 当前账号与就绪状态
	Logger      *slog.Logger        // 诊断日志
}

// Service 实现 SDK 群聊能力
type Service struct {
	core        coreport.Chatroom   // 底层 Core 能力
	contactCore coreport.Contact    // 联系人详情与备注能力
	contacts    *cache.ContactCache // 共享联系人缓存
	members     *cache.MemberCache  // 共享群成员缓存
	state       host.State          // 当前账号与就绪状态
	logger      *slog.Logger        // 诊断日志
}

var _ sdkchatroom.Ability = (*Service)(nil)

// New 创建群聊宿主服务
func New(deps Dependencies) (*Service, error) {
	if util.IsNil(deps.Core) || util.IsNil(deps.ContactCore) || deps.Contacts == nil || deps.Members == nil || util.IsNil(deps.State) || deps.Logger == nil {
		return nil, status.Error(codes.InvalidArgument, "群聊宿主依赖不能为空")
	}
	return &Service{
		core: deps.Core, contactCore: deps.ContactCore, contacts: deps.Contacts,
		members: deps.Members, state: deps.State, logger: deps.Logger,
	}, nil
}

// ready 检查调用上下文与宿主业务就绪状态
func (service *Service) ready(ctx context.Context) error {
	return util.CheckReady(ctx, service.state.Ready())
}

// validateRoom 检查真实群用户名
func validateRoom(room string) error {
	if strings.TrimSpace(room) != room || !groupUsername(room) || room == "@chatroom" {
		return status.Error(codes.InvalidArgument, "群 username 无效")
	}
	return nil
}

// validateUsernames 检查非空且不重复的成员用户名
func validateUsernames(usernames []string) error {
	if len(usernames) == 0 {
		return status.Error(codes.InvalidArgument, "成员 username 列表不能为空")
	}
	seen := make(map[string]struct{}, len(usernames))
	for _, username := range usernames {
		if strings.TrimSpace(username) == "" || strings.TrimSpace(username) != username {
			return status.Error(codes.InvalidArgument, "成员 username 无效")
		}
		if _, exists := seen[username]; exists {
			return status.Error(codes.InvalidArgument, "成员 username 不能重复")
		}
		seen[username] = struct{}{}
	}
	return nil
}

// mapCacheError 将缓存查询错误转换为公共状态
func mapCacheError(err error) error {
	switch {
	case errors.Is(err, cache.ErrInvalidKey):
		return status.Error(codes.InvalidArgument, "群联系人选择器无效")
	case errors.Is(err, cache.ErrAmbiguous):
		return status.Error(codes.FailedPrecondition, "群联系人选择器不唯一")
	case errors.Is(err, cache.ErrNotFound), errors.Is(err, cache.ErrNotLoaded):
		return status.Error(codes.FailedPrecondition, "群资料尚未准备完成")
	default:
		return host.StatusError(err)
	}
}

// checkOperation 校验 Core 操作状态与必要响应
func checkOperation(result coreport.OperationResult) error {
	if result.Code != 0 {
		return status.Error(codes.Unknown, "Core 群聊操作失败")
	}
	if result.BaseResponse != nil {
		if result.BaseResponse.Code == nil {
			return status.Error(codes.Internal, "Core 群聊响应缺少业务状态")
		}
		if *result.BaseResponse.Code != 0 {
			return status.Error(codes.Unknown, "Core 群聊操作失败")
		}
	}
	if result.Raw != nil {
		if result.Raw.Code == nil {
			return status.Error(codes.Internal, "Core 群聊响应缺少业务状态")
		}
		if *result.Raw.Code != 0 {
			return status.Error(codes.Unknown, "Core 群聊操作失败")
		}
		if details := result.Raw.Result; details != nil {
			for _, code := range details.Codes {
				if code != 0 {
					return status.Error(codes.Unknown, "Core 群聊操作失败")
				}
			}
		}
	}
	if result.BaseResponse == nil && result.Raw == nil {
		return status.Error(codes.Internal, "Core 群聊响应为空")
	}
	return nil
}

// checkRawBaseResponse 校验 Core 查询的基础业务状态
func checkRawBaseResponse(raw *coreport.BaseResponseData) error {
	if raw == nil || raw.Code == nil {
		return status.Error(codes.Internal, "Core 群聊响应缺少业务状态")
	}
	if *raw.Code != 0 {
		return status.Error(codes.Unknown, "Core 群聊查询失败")
	}
	return nil
}

// groupUsername 检查群用户名后缀
func groupUsername(username string) bool {
	return strings.HasSuffix(username, "@chatroom")
}
