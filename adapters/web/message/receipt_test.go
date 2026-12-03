package message

import (
	"context"
	"errors"
	"io"
	"math"
	"net/http"
	"testing"

	"github.com/golemwx/frame/internal/coreport"
)

// TestTextReceipts 验证巨大 ID、数字客户端标识、原始时间及混合逐项失败
func TestTextReceipts(t *testing.T) {
	client := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		_, _ = io.WriteString(w, `{"code":0,"data":{"base_response":{"code":0,"message":{}},"count":3,"list":[{"code":0,"receiver":{"value":"u"},"id":9007199254740993,"new_id":18446744073709551615,"client_id":18446744073709551614,"create_time":0,"server_time":4294967295,"type":1},{"code":-22,"receiver":{},"client_id":0,"type":4294967295},{"code":-44}],"unknown":0}}`)
	})
	result, err := client.SendText(context.Background(), "r", "text", "")
	if err != nil || result.Text == nil || len(result.Receipts) != 3 {
		t.Fatalf("结果=%+v err=%v", result, err)
	}
	first := result.Receipts[0]
	if *first.ID != 9007199254740993 || *first.NewID != math.MaxUint64 || *first.ClientID.Number != math.MaxUint64-1 || first.ClientID.Text != nil || first.CreateTime == nil || *first.CreateTime != 0 {
		t.Fatalf("首回执=%+v", first)
	}
	if result.Text.List[0].ServerTime == nil || *result.Text.List[0].ServerTime != math.MaxUint32 || result.Text.Unknown == nil || *result.Text.Unknown != 0 {
		t.Fatal("原始字段丢失")
	}
	second, third := result.Receipts[1], result.Receipts[2]
	if second.Code != -22 || second.CreateTime != nil || second.Type != nil || second.ClientID.Number == nil || *second.ClientID.Number != 0 || third.Code != -44 || third.ID != nil {
		t.Fatalf("逐项回执=%+v", result.Receipts)
	}
	if result.Text.List[1].Receiver == nil || result.Text.List[1].Receiver.Value != "" || result.Text.List[2].Receiver != nil {
		t.Fatal("wrapper 存在性丢失")
	}
}

// TestMediaReceipts 验证各媒体响应的字符串标识、可选字段和有符号 ID
func TestMediaReceipts(t *testing.T) {
	cases := []struct {
		name  string                         // 场景名称
		kind  responseKind                   // 响应类型
		data  string                         // 来源 JSON
		check func(coreport.SendResult) bool // 转换检查
	}{
		{"图片", responseImage, `{"base_response":{"code":-1,"message":{"value":"失败"}},"id":4294967295,"new_id":18446744073709551615,"client_id":{},"receiver":{"value":"u"},"size":0,"offset":0,"chunk_size":0,"create_time":0,"aes_key":"","file_id":"file","extend_xml":"xml"}`, func(r coreport.SendResult) bool {
			return r.Image != nil && r.Image.Offset != nil && r.Image.ChunkSize != nil && r.Result.Code == -1 && len(r.Receipts) == 1 && r.Receipts[0].ClientID.Text != nil && *r.Receipts[0].ClientID.Text == "" && r.Receipts[0].ClientID.Number == nil && r.Receipts[0].Code == -1 && r.Receipts[0].Media != nil && *r.Receipts[0].Media.Size == 0
		}},
		{"语音", responseVoice, `{"sender":"s","receiver":"u","offset":0,"size":-1,"create_time":0,"client_id":"voice-id","id":0,"duration":1234,"end_flag":1,"cancel_flag":0,"new_id":18446744073709551615}`, func(r coreport.SendResult) bool {
			return r.Voice != nil && *r.Voice.Size == -1 && *r.Voice.Duration == 1234 && len(r.Receipts) == 1 && r.Receipts[0].ClientID.Text != nil && *r.Receipts[0].ClientID.Text == "voice-id" && r.Receipts[0].ID != nil && *r.Receipts[0].ID == 0
		}},
		{"视频", responseVideo, `{"client_id":"video-id","id":9223372036854775807,"new_id":18446744073709551615,"thumb_offset":-1,"video_offset":9223372036854775807,"aes_key":"k","extend_xml":"x","action_flag":0}`, func(r coreport.SendResult) bool {
			return r.Video != nil && *r.Video.ThumbOffset == -1 && len(r.Receipts) == 1 && r.Receipts[0].CreateTime == nil && r.Receipts[0].Receiver == "" && *r.Receipts[0].ID == math.MaxInt64
		}},
		{"表情", responseEmoji, `{"count":2,"result":[{"code":-9,"offset":0,"size":-1,"md5":"m","id":0,"new_id":18446744073709551615},{"code":0}],"action_flag":0}`, func(r coreport.SendResult) bool {
			return r.Emoji != nil && r.Emoji.ActionFlag != nil && len(r.Receipts) == 2 && r.Receipts[0].Code == -9 && *r.Receipts[0].NewID == math.MaxUint64 && r.Receipts[1].ID == nil
		}},
		{"应用", responseApp, `{"app_id":"app","sender":"s","receiver":"u","id":0,"client_id":"18446744073709551615","create_time":-1,"type":0,"new_id":18446744073709551615,"aes_key":"k","extend_xml":"x","action_flag":0}`, func(r coreport.SendResult) bool {
			return r.App != nil && r.App.ActionFlag != nil && len(r.Receipts) == 1 && *r.Receipts[0].CreateTime == -1 && *r.Receipts[0].Type == 0 && r.Receipts[0].ClientID.Number == nil && *r.Receipts[0].ClientID.Text == "18446744073709551615"
		}},
		{"拍一拍", responsePat, `{"base_response":{"code":0},"self_message":"","suffix":"suffix","id":18446744073709551615,"suffix_version":-1}`, func(r coreport.SendResult) bool {
			return r.Pat != nil && r.Pat.SelfMessage != nil && len(r.Receipts) == 1 && *r.Receipts[0].ID == math.MaxUint64 && r.Receipts[0].NewID == nil && r.Receipts[0].CreateTime == nil
		}},
		{"无字段", responseVideo, `{}`, func(r coreport.SendResult) bool { return r.Video != nil && len(r.Receipts) == 0 }},
	}
	for _, tt := range cases {
		t.Run(tt.name, func(t *testing.T) {
			client := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
				_, _ = io.WriteString(w, `{"code":0,"data":`+tt.data+`}`)
			})
			result, err := client.sendJSON(context.Background(), "/fixture", struct{}{}, tt.kind)
			if err != nil || !tt.check(result) {
				t.Fatalf("结果=%+v 回执=%+v err=%v", result, result.Receipts, err)
			}
		})
	}
}

// TestSendFailures 验证 HTTP、外壳、畸形响应和精确整数错误不会自动重发
func TestSendFailures(t *testing.T) {
	cases := []struct {
		name   string             // 场景名称
		status int                // HTTP 状态
		body   string             // 响应内容
		kind   coreport.ErrorKind // 错误类型
	}{
		{"鉴权", 401, `{"code":401,"message":"denied"}`, coreport.ErrorUnauthorized},
		{"服务失败", 503, `{"code":-1,"message":"offline"}`, coreport.ErrorNotReady},
		{"外壳失败", 200, `{"code":-22,"message":"拒收"}`, coreport.ErrorBusiness},
		{"畸形", 200, `{`, coreport.ErrorMalformedResponse},
		{"缺少数据", 200, `{"code":0}`, coreport.ErrorMalformedResponse},
		{"空数据", 200, `{"code":0,"data":null}`, coreport.ErrorMalformedResponse},
		{"溢出", 200, `{"code":0,"data":{"list":[{"new_id":18446744073709551616}]}}`, coreport.ErrorMalformedResponse},
		{"类型不符", 200, `{"code":0,"data":{"list":[{"client_id":"123"}]}}`, coreport.ErrorMalformedResponse},
	}
	for _, tt := range cases {
		t.Run(tt.name, func(t *testing.T) {
			calls := 0
			client := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
				calls++
				w.WriteHeader(tt.status)
				_, _ = io.WriteString(w, tt.body)
			})
			_, err := client.SendText(context.Background(), "r", "text", "")
			got, ok := errors.AsType[*coreport.Error](err)
			if !ok || got.Kind != tt.kind || calls != 1 {
				t.Fatalf("err=%v calls=%d", err, calls)
			}
			if tt.name == "外壳失败" && (got.Code != -22 || got.Message != "拒收") {
				t.Fatalf("外壳字段=%+v", got)
			}
		})
	}
}

// TestSendCanceled 验证调用前取消不会发送或重发请求
func TestSendCanceled(t *testing.T) {
	calls := 0
	client := newTestClient(t, func(w http.ResponseWriter, r *http.Request) { calls++ })
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	_, err := client.SendText(ctx, "r", "text", "")
	typed, ok := errors.AsType[*coreport.Error](err)
	if !ok || typed.Kind != coreport.ErrorCanceled || !errors.Is(err, context.Canceled) || calls != 0 {
		t.Fatalf("err=%v calls=%d", err, calls)
	}
}
