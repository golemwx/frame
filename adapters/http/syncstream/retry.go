package syncstream

import (
	"context"
	"time"
)

// backoff 保存带上限的指数退避进度，只由监督任务使用
type backoff struct {
	min     time.Duration // 起始退避
	max     time.Duration // 退避上限
	current time.Duration // 下一次退避，零值表示从起始退避开始
}

// next 返回本次退避时长，并把下一次退避翻倍到上限
func (b *backoff) next() time.Duration {
	delay := b.current
	if delay <= 0 {
		delay = b.min
	}

	b.current = min(delay*2, b.max)

	return min(delay, b.max)
}

// reset 在确认连接健康后回到起始退避
func (b *backoff) reset() {
	b.current = 0
}

// sleep 等待指定时长，上下文结束时提前返回 false
func sleep(ctx context.Context, delay time.Duration) bool {
	timer := time.NewTimer(delay)
	defer timer.Stop()

	select {
	case <-ctx.Done():
		return false
	case <-timer.C:
		return true
	}
}
