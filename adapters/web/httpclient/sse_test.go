package httpclient

import (
	"errors"
	"io"
	"strings"
	"testing"
	"testing/iotest"
)

// readFrames 读取全部帧直到流结束，返回帧和结束错误
func readFrames(reader *FrameReader) ([]Frame, error) {
	var frames []Frame

	for {
		frame, err := reader.Next()
		if err != nil {
			return frames, err
		}

		frames = append(frames, frame)
	}
}

// requireFrames 断言帧序列与期望一致
func requireFrames(t *testing.T, got []Frame, want []Frame) {
	t.Helper()

	if len(got) != len(want) {
		t.Fatalf("帧数量 = %d，期望 %d: %+v", len(got), len(want), got)
	}
	for index := range want {
		if got[index] != want[index] {
			t.Fatalf("第 %d 帧 = %+v，期望 %+v", index, got[index], want[index])
		}
	}
}

// TestFrameReaderParsesFrames 验证注释、具名事件、默认事件、多行 data、CRLF 和未知字段
func TestFrameReaderParsesFrames(t *testing.T) {
	stream := ": connected\n\n" +
		"event: qrcode\ndata: https://example.com/qr\n\n" +
		"data: {\"type\":\"a\"}\n\n" +
		"data: 第一行\r\ndata: 第二行\r\n\r\n" +
		"id: 7\nretry: 1000\nunknown: x\ndata:无空格\n\n" +
		"event: empty\n\n" +
		":\n" +
		"data\n\n"

	frames, err := readFrames(NewFrameReader(strings.NewReader(stream)))
	if !errors.Is(err, io.EOF) {
		t.Fatalf("结束错误 = %v", err)
	}

	requireFrames(t, frames, []Frame{
		{Comment: true, Data: "connected"},
		{Event: "qrcode", Data: "https://example.com/qr"},
		{Event: "message", Data: `{"type":"a"}`},
		{Event: "message", Data: "第一行\n第二行"},
		{Event: "message", Data: "无空格"},
		{Comment: true},
		{Event: "message", Data: ""},
	})
}

// TestFrameReaderSplitReads 验证网络逐字节到达时帧仍被完整拼接
func TestFrameReaderSplitReads(t *testing.T) {
	stream := "event: status\r\ndata: scanned\r\n\r\n: ping\n\ndata: a\ndata: b\n\n"

	frames, err := readFrames(NewFrameReader(iotest.OneByteReader(strings.NewReader(stream))))
	if !errors.Is(err, io.EOF) {
		t.Fatalf("结束错误 = %v", err)
	}

	requireFrames(t, frames, []Frame{
		{Event: "status", Data: "scanned"},
		{Comment: true, Data: "ping"},
		{Event: "message", Data: "a\nb"},
	})
}

// TestFrameReaderCommentInsideFrame 验证帧中间的注释不会丢失已累积的字段
func TestFrameReaderCommentInsideFrame(t *testing.T) {
	stream := "event: login\n: ping\ndata: success\n\n"

	frames, _ := readFrames(NewFrameReader(strings.NewReader(stream)))
	requireFrames(t, frames, []Frame{
		{Comment: true, Data: "ping"},
		{Event: "login", Data: "success"},
	})
}

// TestFrameReaderLargeFrame 验证超过行缓冲区的大帧不会被截断或丢弃
func TestFrameReaderLargeFrame(t *testing.T) {
	payload := strings.Repeat("x", 3*sseBufferSize+17)

	frames, _ := readFrames(NewFrameReader(strings.NewReader("data: " + payload + "\n\n")))
	if len(frames) != 1 || frames[0].Data != payload {
		t.Fatalf("大帧长度 = %d，期望 %d", len(frames[0].Data), len(payload))
	}
}

// TestFrameReaderFrameTooLarge 验证超限帧返回明确错误而不是默默丢弃
func TestFrameReaderFrameTooLarge(t *testing.T) {
	reader := NewFrameReader(strings.NewReader("data: " + strings.Repeat("x", 200) + "\n\n"))
	reader.limit = 100

	if _, err := reader.Next(); !errors.Is(err, ErrFrameTooLarge) {
		t.Fatalf("错误 = %v，期望帧超限", err)
	}

	// 多行累计同样受限
	reader = NewFrameReader(strings.NewReader(strings.Repeat("data: 0123456789\n", 20) + "\n"))
	reader.limit = 100
	if _, err := reader.Next(); !errors.Is(err, ErrFrameTooLarge) {
		t.Fatalf("错误 = %v，期望帧超限", err)
	}

	// 连续心跳不应累计到上限
	reader = NewFrameReader(strings.NewReader(strings.Repeat(": ping\n\n", 50)))
	reader.limit = 100
	if frames, err := readFrames(reader); !errors.Is(err, io.EOF) || len(frames) != 50 {
		t.Fatalf("心跳帧 = %d, %v", len(frames), err)
	}
}

// TestFrameReaderDropsUnterminatedFrame 验证流中断时未终止的帧不被派发
func TestFrameReaderDropsUnterminatedFrame(t *testing.T) {
	broken := errors.New("连接中断")
	stream := io.MultiReader(strings.NewReader("data: 完整\n\ndata: 半帧\n"), iotest.ErrReader(broken))

	frames, err := readFrames(NewFrameReader(stream))
	if !errors.Is(err, broken) {
		t.Fatalf("结束错误 = %v", err)
	}

	requireFrames(t, frames, []Frame{{Event: "message", Data: "完整"}})
}
