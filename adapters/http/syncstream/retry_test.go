package syncstream

import (
	"context"
	"testing"
	"time"
)

// TestBackoffGrowsToMaxAndResets 验证退避从起点指数增长到上限，并在重置后回到起点
func TestBackoffGrowsToMaxAndResets(t *testing.T) {
	retry := backoff{min: reconnectMin, max: reconnectMax}

	want := []time.Duration{
		time.Second, 2 * time.Second, 4 * time.Second, 8 * time.Second,
		16 * time.Second, 30 * time.Second, 30 * time.Second,
	}
	for index, expected := range want {
		if got := retry.next(); got != expected {
			t.Fatalf("第 %d 次退避为 %v，期望 %v", index+1, got, expected)
		}
	}

	retry.reset()
	if got := retry.next(); got != time.Second {
		t.Fatalf("重置后退避为 %v", got)
	}
}

// TestSleepStopsOnCancel 验证退避等待可被取消
func TestSleepStopsOnCancel(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	if sleep(ctx, time.Hour) {
		t.Fatal("已取消的上下文不应等满时长")
	}
	if !sleep(context.Background(), time.Millisecond) {
		t.Fatal("未取消时应等满时长")
	}
}
