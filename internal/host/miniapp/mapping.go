package miniapp

import (
	"bytes"

	"github.com/golemwx/frame/internal/coreport"
	"github.com/golemwx/frame/internal/util"
	miniapptype "github.com/golemwx/sdk/types/miniapp"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

// convertResult 将 Core 内层业务结果转换为 SDK 结果
func convertResult(source *coreport.MiniappResult) *miniapptype.Result {
	if source == nil {
		return nil
	}
	return &miniapptype.Result{Code: source.Code, Error: source.Error}
}

// convertScopeInfo 将 Core 授权范围转换为 SDK 授权范围
func convertScopeInfo(source *coreport.MiniappScopeInfo) *miniapptype.ScopeInfo {
	if source == nil {
		return nil
	}
	return &miniapptype.ScopeInfo{
		Scope:           util.DerefOr(source.Scope, ""),
		Description:     util.DerefOr(source.Description, ""),
		AuthState:       util.DerefOr(source.AuthState, int32(0)),
		ExtendDesc:      util.DerefOr(source.ExtendDesc, ""),
		AuthDescription: util.DerefOr(source.AuthDescription, ""),
	}
}

// convertJSLoginResult 将 Core 登录结果转换为 SDK 登录结果
func convertJSLoginResult(source coreport.MiniappJSLoginResult) *miniapptype.JSLoginResult {
	return &miniapptype.JSLoginResult{
		JsapiResult:   convertResult(source.JSAPIResult),
		Code:          util.DerefOr(source.Code, ""),
		ScopeInfo:     convertScopeInfo(source.ScopeInfo),
		AppName:       util.DerefOr(source.AppName, ""),
		AppIcon:       util.DerefOr(source.AppIcon, ""),
		OpenID:        util.DerefOr(source.OpenID, ""),
		SessionKey:    util.DerefOr(source.SessionKey, ""),
		SessionTicket: util.DerefOr(source.SessionTicket, ""),
		Lifespan:      util.DerefOr(source.Lifespan, int32(0)),
		State:         util.DerefOr(source.State, ""),
		Signature:     util.DerefOr(source.Signature, ""),
	}
}

// convertJSOperateResult 将 Core 数据操作结果转换为 SDK 结果
func convertJSOperateResult(source coreport.MiniappJSOperateResult) *miniapptype.JSOperateResult {
	return &miniapptype.JSOperateResult{
		JsapiResult:   convertResult(source.JSAPIResult),
		Data:          bytes.Clone(source.Data),
		ScopeInfo:     convertScopeInfo(source.ScopeInfo),
		AppName:       util.DerefOr(source.AppName, ""),
		AppIcon:       util.DerefOr(source.AppIcon, ""),
		CancelWording: util.DerefOr(source.CancelWording, ""),
		AllowWording:  util.DerefOr(source.AllowWording, ""),
		ApplyWording:  util.DerefOr(source.ApplyWording, ""),
	}
}

// convertVerifyCodeResult 将 Core 验证码结果转换为 SDK 结果
func convertVerifyCodeResult(source coreport.MiniappCheckVerifyCodeResult) *miniapptype.VerifyCodeResult {
	return &miniapptype.VerifyCodeResult{
		Status:        util.DerefOr(source.Status, int32(0)),
		EncryptedData: util.DerefOr(source.EncryptedData, ""),
		Iv:            util.DerefOr(source.IV, ""),
		ShowMobile:    util.DerefOr(source.ShowMobile, ""),
		CloudID:       util.DerefOr(source.CloudID, ""),
	}
}

// convertPhoneItems 将 Core 手机号列表转换为 SDK 手机号列表
func convertPhoneItems(source []coreport.MiniappPhoneItem) []*miniapptype.PhoneItem {
	if source == nil {
		return nil
	}
	items := make([]*miniapptype.PhoneItem, len(source))
	for index, item := range source {
		items[index] = &miniapptype.PhoneItem{
			Mobile:        item.Mobile,
			ShowMobile:    item.ShowMobile,
			NeedAuth:      item.NeedAuth,
			AllowSendSms:  item.AllowSendSMS,
			EncryptedData: item.EncryptedData,
			Iv:            item.IV,
			IsWechat:      item.IsWechat,
			IsCheck:       item.IsCheck,
		}
	}
	return items
}

// convertUsageItems 将 Core 使用记录条目转换为 SDK 条目
func convertUsageItems(source []*coreport.MiniappUsageItem) ([]*miniapptype.UsageItem, error) {
	if source == nil {
		return nil, nil
	}
	items := make([]*miniapptype.UsageItem, len(source))
	for index, item := range source {
		if item == nil {
			return nil, status.Error(codes.Internal, "Core 小程序使用记录包含空条目")
		}
		items[index] = &miniapptype.UsageItem{
			Username:    util.DerefOr(item.Username, ""),
			UpdateTime:  util.DerefOr(item.UpdateTime, uint32(0)),
			VersionType: util.DerefOr(item.VersionType, uint32(0)),
			Order:       util.DerefOr(item.Order, int64(0)),
			IsFromOuter: util.DerefOr(item.IsFromOuter, false),
			AppDesc:     util.DerefOr(item.AppDesc, ""),
		}
	}
	return items, nil
}
