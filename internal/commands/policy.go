package commands

import "time"

const (
	// commandTimeout 是单次插件命令处理的期限
	commandTimeout = 10 * time.Second
	// adminTimeout 是单次内建管理操作的期限
	adminTimeout = 60 * time.Second
)
