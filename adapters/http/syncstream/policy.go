package syncstream

import "time"

const (
	// streamIdleTimeout 是同步流网络读取的固定空闲期限
	streamIdleTimeout = 45 * time.Second
	// reconnectMin 是同步流断线后的固定起始退避
	reconnectMin = time.Second
	// reconnectMax 是同步流断线后的固定最大退避
	reconnectMax = 30 * time.Second
)
