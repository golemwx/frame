package events

import "time"

const (
	// queueCapacity 是 Frame 唯一事件队列的固定容量
	queueCapacity = 128
	// maxInflight 是允许同时处理的事件数
	maxInflight = 32
	// observerTimeout 是单次观察回调的期限
	observerTimeout = 5 * time.Second
	// consumerTimeout 是单次消费回调的期限
	consumerTimeout = 10 * time.Second
)
