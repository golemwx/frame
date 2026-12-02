package message

import (
	"testing"

	"github.com/golemwx/frame/internal/coreport"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

// TestReceiptRejectsUnconfirmedResults 验证顶层成功不能掩盖缺失回执或业务失败
func TestReceiptRejectsUnconfirmedResults(t *testing.T) {
	for _, test := range []struct {
		name   string              // 用例名称
		result coreport.SendResult // Core 发送结果
		want   codes.Code          // 预期状态
	}{
		{name: "empty response", want: codes.Internal},
		{name: "missing receipt", result: coreport.SendResult{Result: coreport.OperationResult{
			BaseResponse: &coreport.BaseResponseData{Code: int32Pointer(0)},
		}}, want: codes.Internal},
		{name: "missing id", result: successfulSend(coreport.SendReceipt{Receiver: "alice"}), want: codes.Internal},
		{name: "zero id", result: successfulSend(coreport.SendReceipt{Receiver: "alice", NewID: uint64Pointer(0)}), want: codes.Internal},
		{name: "wrong receiver", result: successfulSend(coreport.SendReceipt{Receiver: "bob", NewID: uint64Pointer(1)}), want: codes.Internal},
		{name: "item failure", result: successfulSend(coreport.SendReceipt{Receiver: "alice", NewID: uint64Pointer(1), Code: -1}), want: codes.Unknown},
	} {
		t.Run(test.name, func(t *testing.T) {
			_, err := receipt(test.result, "alice")
			if status.Code(err) != test.want {
				t.Fatalf("receipt() error = %v, want %s", err, test.want)
			}
		})
	}
}
