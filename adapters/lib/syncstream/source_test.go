package syncstream

import (
	"context"
	"errors"
	"io"
	"log/slog"
	"sync"
	"testing"

	basev3 "github.com/golemwx/core/proto/generate/base/v3"
	messagev3 "github.com/golemwx/core/proto/generate/message/v3"
	coresync "github.com/golemwx/core/service/sync"
	"github.com/golemwx/frame/internal/coreport"
	"google.golang.org/protobuf/types/known/wrapperspb"
)

// TestConvertEventTypesAndPresence 验证消息原始 ID、图片字节和类型错配保护
func TestConvertEventTypesAndPresence(t *testing.T) {
	event, err := convertEvent(coresync.Event{Kind: coresync.EventNewMessage, Data: &messagev3.NewMessage{
		ID:          new(int32(-7)),
		NewID:       new(uint64(18446744073709551615)),
		ImageBuffer: &basev3.Buffer{Data: []byte{0, 255}},
		Content:     wrapperspb.String(""),
	}})
	if err != nil || event.Message == nil || event.Message.Raw.ID == nil || *event.Message.Raw.ID != -7 ||
		event.Message.NewID != 18446744073709551615 || event.Message.Raw.ImageBuffer == nil || event.Message.Content != "" {
		t.Fatalf("消息映射错误: %+v %v", event, err)
	}
	_, err = convertEvent(coresync.Event{Kind: coresync.EventNewMessage, Data: &messagev3.ModifyContact{}})
	result, ok := errors.AsType[*coreport.Error](err)
	if !ok || result.Kind != coreport.ErrorMalformedResponse {
		t.Fatalf("载荷类型错配未分类: %v", err)
	}
}

// TestSyncBackpressureAndStop 验证队列满阻塞、取消等待并先注销再返回
func TestSyncBackpressureAndStop(t *testing.T) {
	var handler coresync.EventHandler
	unsubscribed := false
	source := New(slog.New(slog.NewTextHandler(io.Discard, nil)))
	source.subscribe = func(candidate coresync.EventHandler) (func(), error) {
		handler = candidate
		return func() { unsubscribed = true }, nil
	}
	entered := make(chan struct{})
	ctx, cancel := context.WithCancel(context.Background())
	stop, err := source.Start(ctx, func(runCtx context.Context, _ coreport.Event) error {
		close(entered)
		<-runCtx.Done()
		return runCtx.Err()
	})
	if err != nil {
		t.Fatal(err)
	}
	event := coresync.Event{Kind: coresync.EventModifyContact, Data: &messagev3.ModifyContact{Username: wrapperspb.String("user")}}
	callback := make(chan struct{})
	go func() { handler(event); close(callback) }()
	<-entered
	if err := stop(); err != nil {
		t.Fatal(err)
	}
	<-callback
	if !unsubscribed {
		t.Fatal("停止未先注销 Core 回调")
	}
	cancel()
}

// TestSyncConcurrentCallbacks 验证 Core 并发回调安全且每事件只同步交付一次
func TestSyncConcurrentCallbacks(t *testing.T) {
	var handler coresync.EventHandler
	var unsubscribed sync.Once
	source := New(slog.New(slog.NewTextHandler(io.Discard, nil)))
	source.subscribe = func(candidate coresync.EventHandler) (func(), error) {
		handler = candidate
		return func() { unsubscribed.Do(func() {}) }, nil
	}
	var calls int
	var lock sync.Mutex
	stop, err := source.Start(context.Background(), func(_ context.Context, _ coreport.Event) error { lock.Lock(); calls++; lock.Unlock(); return nil })
	if err != nil {
		t.Fatal(err)
	}
	var callbacks sync.WaitGroup
	for range 32 {
		callbacks.Add(1)
		go func() {
			defer callbacks.Done()
			handler(coresync.Event{Kind: coresync.EventModifyContact, Data: &messagev3.ModifyContact{Username: wrapperspb.String("user")}})
		}()
	}
	callbacks.Wait()
	if err := stop(); err != nil {
		t.Fatal(err)
	}
	if calls != 32 {
		t.Fatalf("交付次数错误: %d", calls)
	}
}
