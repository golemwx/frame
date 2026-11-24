package coreport

import "context"

// PaymentCollectMoneyParams 保存收款请求
type PaymentCollectMoneyParams struct {
	InvalidTime   string // 收款有效时间
	TransferID    string // 转账标识
	TransactionID string // 交易标识
	ToUsername    string // 收款对象用户名
}

// PaymentQueryHongBaoDetailParams 保存红包详情查询请求
type PaymentQueryHongBaoDetailParams struct {
	NativeURL    string // 红包原始链接
	SendUsername string // 发送者用户名
}

// PaymentQueryHongBaoListParams 保存红包列表查询请求
type PaymentQueryHongBaoListParams struct {
	NativeURL string // 红包原始链接
	Offset    int32  // 列表偏移
	Limit     int32  // 列表长度
}

// PaymentGrabHongBaoParams 保存领取红包请求
type PaymentGrabHongBaoParams struct {
	NativeURL       string // 红包原始链接
	InWay           int    // Core 原始领取入口
	SessionUsername string // 来源会话用户名
}

// Payment 提供银行卡、收款及红包操作
type Payment interface {
	// GetBankCardList 获取银行卡列表
	GetBankCardList(ctx context.Context) (PaymentTenPayResult, error)

	// GeneratePayQCode 生成收款二维码
	GeneratePayQCode(ctx context.Context) (PaymentF2FQRCodeResult, error)

	// CollectMoney 发起收款
	CollectMoney(ctx context.Context, params PaymentCollectMoneyParams) (PaymentTenPayResult, error)

	// QueryHongBaoDetail 查询红包详情
	QueryHongBaoDetail(ctx context.Context, params PaymentQueryHongBaoDetailParams) (PaymentHongBaoResult, error)

	// QueryHongBaoList 查询红包记录列表
	QueryHongBaoList(ctx context.Context, params PaymentQueryHongBaoListParams) (PaymentHongBaoResult, error)

	// GrabHongBao 领取红包
	GrabHongBao(ctx context.Context, params PaymentGrabHongBaoParams) (PaymentHongBaoResult, error)
}
