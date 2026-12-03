package user

import (
	"context"
	"errors"
	"io"
	"net/http"
	"sync/atomic"
	"testing"

	"github.com/golemwx/frame/internal/coreport"
)

// TestMotionReadFailure 验证步数响应读取中断后不重复上报
func TestMotionReadFailure(t *testing.T) {
	var calls atomic.Int32
	client := testClient(t, func(w http.ResponseWriter, r *http.Request) {
		calls.Add(1)
		_, _ = io.Copy(io.Discard, r.Body)
		w.Header().Set("Content-Length", "1000")
		_, _ = io.WriteString(w, `{"code":0,"data":{}}`)
	})
	_, err := client.ReportMotion(context.Background(), "id", "type", 0)
	failure, ok := errors.AsType[*coreport.Error](err)
	if !ok || failure.Kind != coreport.ErrorTransport {
		t.Fatalf("应报告响应读取失败: %v", err)
	}
	if calls.Load() != 1 {
		t.Errorf("步数被重复上报: %d", calls.Load())
	}
}

// TestCanceledUser 验证取消上下文不会发送账号写请求
func TestCanceledUser(t *testing.T) {
	var calls atomic.Int32
	client := testClient(t, func(w http.ResponseWriter, r *http.Request) { calls.Add(1) })
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	_, err := client.SetPrivacy(ctx, 1, 0)
	failure, ok := errors.AsType[*coreport.Error](err)
	if !ok || failure.Kind != coreport.ErrorCanceled || !errors.Is(err, context.Canceled) {
		t.Fatalf("取消信号丢失: %v", err)
	}
	if calls.Load() != 0 {
		t.Errorf("取消后仍发送请求: %d", calls.Load())
	}
}

// failingSource 在读取头像数据时返回人工错误并记录关闭情况
type failingSource struct {
	err    error // 读取错误
	closed bool  // 是否被客户端关闭
}

// Read 返回人工来源错误
func (s *failingSource) Read([]byte) (int, error) {
	return 0, s.err
}

// Close 记录错误的来源关闭操作
func (s *failingSource) Close() error {
	s.closed = true
	return nil
}

// TestAvatarSourceFailure 验证上传来源失败可追溯且不关闭借用来源
func TestAvatarSourceFailure(t *testing.T) {
	cause := errors.New("synthetic source failure")
	source := &failingSource{err: cause}
	var calls atomic.Int32
	client := testClient(t, func(w http.ResponseWriter, r *http.Request) {
		calls.Add(1)
		_, _ = io.Copy(io.Discard, r.Body)
		_, _ = io.WriteString(w, `{"code":0,"data":{}}`)
	})
	_, err := client.UploadAvatar(context.Background(), coreport.UploadSource{Reader: source})
	failure, ok := errors.AsType[*coreport.Error](err)
	if !ok || failure.Kind != coreport.ErrorInvalidArgument || !errors.Is(err, cause) {
		t.Fatalf("上传来源错误丢失: %v", err)
	}
	if source.closed {
		t.Error("错误地关闭了调用方来源")
	}
	if calls.Load() > 1 {
		t.Errorf("上传来源失败后重试: %d", calls.Load())
	}
}
