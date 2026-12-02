package cdn

import (
	"context"
	"errors"
	"io"
)

var errSizeMismatch = errors.New("上传流大小与声明值不一致")

// exactReader 限制上传读取范围，并在 Core 返回前核实完整流长
type exactReader struct {
	ctx     context.Context // 本次读取上下文
	source  io.Reader       // 调用方借用的来源
	size    int64           // 准确声明字节数
	read    int64           // 已消费字节数
	checked bool            // 已确认流尾
}

// Read 按声明长度读取上传来源
func (reader *exactReader) Read(buffer []byte) (int, error) {
	if err := reader.ctx.Err(); err != nil {
		return 0, err
	}
	if len(buffer) == 0 {
		return 0, nil
	}
	if reader.checked {
		return 0, io.EOF
	}
	if reader.read == reader.size {
		var extra [1]byte
		n, err := reader.source.Read(extra[:])
		if n > 0 {
			return 0, errSizeMismatch
		}
		if err == io.EOF {
			reader.checked = true
		}
		return 0, err
	}

	remaining := reader.size - reader.read
	if int64(len(buffer)) > remaining {
		buffer = buffer[:int(remaining)]
	}
	n, err := reader.source.Read(buffer)
	reader.read += int64(n)
	return n, err
}

// finish 消费剩余来源并核对准确长度
func (reader *exactReader) finish() error {
	if _, err := io.Copy(io.Discard, reader); err != nil {
		return err
	}
	if reader.read != reader.size {
		return errSizeMismatch
	}
	return nil
}
