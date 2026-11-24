package httpclient

import (
	"bufio"
	"bytes"
	"errors"
	"io"
	"strings"
)

const (
	maxFrameSize   = 32 << 20  // 单个 SSE 帧允许的最大字节数
	sseBufferSize  = 32 << 10  // SSE 行读取缓冲区大小
	sseDefaultName = "message" // 未声明 event 字段时的事件名
)

// ErrFrameTooLarge 表示单个 SSE 帧超过大小上限
var ErrFrameTooLarge = errors.New("SSE 帧超过大小上限")

// Frame 一个 SSE 事件帧或一行注释
type Frame struct {
	Comment bool   // 是否为注释行，注释不携带事件
	Event   string // 事件名，未声明时为 message
	Data    string // data 字段内容，多行以换行连接；注释行时为注释文本
}

// FrameReader 从字节流中逐个解析 SSE 帧，不支持并发调用
type FrameReader struct {
	reader  *bufio.Reader   // 带缓冲的底层流
	limit   int             // 单帧大小上限
	event   string          // 当前帧已读到的事件名
	data    strings.Builder // 当前帧已读到的 data
	hasData bool            // 当前帧是否出现过 data 字段
	size    int             // 当前帧已消耗的字节数
}

// NewFrameReader 创建 SSE 帧解析器，不接管底层流的关闭
func NewFrameReader(reader io.Reader) *FrameReader {
	return &FrameReader{reader: bufio.NewReaderSize(reader, sseBufferSize), limit: maxFrameSize}
}

// Next 返回下一个事件帧或注释行，流结束时丢弃未终止的帧并返回底层错误
func (r *FrameReader) Next() (Frame, error) {
	for {
		line, err := r.readLine()
		if err != nil {
			return Frame{}, err
		}

		// 空行终止一个帧，没有 data 的帧按规范不派发
		if len(line) == 0 {
			if !r.hasData {
				r.reset()
				continue
			}

			frame := Frame{Event: r.event, Data: r.data.String()}
			if frame.Event == "" {
				frame.Event = sseDefaultName
			}
			r.reset()

			return frame, nil
		}

		// 注释行立即交给调用方用于确认连接和心跳，不打断正在累积的帧
		if line[0] == ':' {
			if !r.hasData && r.event == "" {
				r.size = 0
			}

			return Frame{Comment: true, Data: strings.TrimPrefix(string(line[1:]), " ")}, nil
		}

		field, value, _ := bytes.Cut(line, []byte{':'})
		value = bytes.TrimPrefix(value, []byte{' '})

		// id、retry 和未知字段直接忽略
		switch string(field) {
		case "event":
			r.event = string(value)
		case "data":
			if r.hasData {
				r.data.WriteByte('\n')
			}
			r.data.Write(value)
			r.hasData = true
		}
	}
}

// reset 清空当前帧的累积状态
func (r *FrameReader) reset() {
	r.event = ""
	r.data.Reset()
	r.hasData = false
	r.size = 0
}

// readLine 读取一行并去掉行尾，当前帧累计大小超过上限时返回错误
func (r *FrameReader) readLine() ([]byte, error) {
	var line []byte

	for {
		chunk, err := r.reader.ReadSlice('\n')
		r.size += len(chunk)
		if r.size > r.limit {
			return nil, ErrFrameTooLarge
		}

		// 缓冲区装不下整行时继续拼接
		if errors.Is(err, bufio.ErrBufferFull) {
			line = append(line, chunk...)
			continue
		}
		if err != nil {
			return nil, err
		}

		if line != nil {
			line = append(line, chunk...)
		} else {
			line = chunk
		}

		line = bytes.TrimSuffix(line, []byte{'\n'})
		return bytes.TrimSuffix(line, []byte{'\r'}), nil
	}
}
