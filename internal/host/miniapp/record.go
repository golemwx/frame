package miniapp

import (
	"context"

	"github.com/golemwx/frame/internal/host"
	"github.com/golemwx/frame/internal/util"
	miniapptype "github.com/golemwx/sdk/types/miniapp"
)

// GetRecord 获取小程序使用记录
func (service *Service) GetRecord(ctx context.Context) (*miniapptype.UsageRecord, error) {
	if err := service.ready(ctx); err != nil {
		return nil, err
	}

	result, err := service.core.GetRecord(ctx)
	if err != nil {
		return nil, host.StatusError(err)
	}
	if err := checkBase(result.BaseResponse); err != nil {
		return nil, err
	}
	if err := checkMiniappResult(result.Result); err != nil {
		return nil, err
	}
	starList, err := convertUsageItems(result.StarList)
	if err != nil {
		return nil, err
	}
	historyList, err := convertUsageItems(result.HistoryList)
	if err != nil {
		return nil, err
	}
	return &miniapptype.UsageRecord{
		Result:      convertResult(result.Result),
		StarList:    starList,
		HistoryList: historyList,
		Status:      util.DerefOr(result.Status, uint32(0)),
	}, nil
}

// AddRecord 添加小程序使用记录
func (service *Service) AddRecord(ctx context.Context, username string) error {
	if err := service.ready(ctx); err != nil {
		return err
	}
	if err := requireText(username, "小程序用户名"); err != nil {
		return err
	}
	if err := service.core.AddRecord(ctx, username); err != nil {
		return host.StatusError(err)
	}
	return nil
}

// GetUserOpenID 查询业务用户 OpenID
func (service *Service) GetUserOpenID(ctx context.Context, appID, username string) (*miniapptype.UserOpenID, error) {
	if err := service.ready(ctx); err != nil {
		return nil, err
	}
	if err := requireText(appID, "小程序标识"); err != nil {
		return nil, err
	}
	if err := requireText(username, "业务用户名"); err != nil {
		return nil, err
	}

	result, err := service.core.GetUserOpenID(ctx, appID, username)
	if err != nil {
		return nil, host.StatusError(err)
	}
	if err := checkBase(result.BaseResponse); err != nil {
		return nil, err
	}
	return &miniapptype.UserOpenID{
		OpenID:         util.DerefOr(result.OpenID, ""),
		Nickname:       util.DerefOr(result.Nickname, ""),
		AvatarURL:      util.DerefOr(result.AvatarURL, ""),
		Signature:      util.DerefOr(result.Signature, ""),
		FriendRelation: util.DerefOr(result.FriendRelation, uint32(0)),
	}, nil
}
