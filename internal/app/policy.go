package app

import "time"

const (
	// loginPollInterval 是登录状态检查的固定间隔
	loginPollInterval = 5 * time.Second
	// shutdownTimeout 是应用停止阶段的总时间预算
	shutdownTimeout = 60 * time.Second
)
