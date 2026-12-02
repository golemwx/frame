package httpclient

import (
	"context"
	"errors"
	"io"
	"maps"
	"mime/multipart"
	"net/http"
	"net/textproto"
	"net/url"
	"slices"
	"strings"

	"github.com/golemwx/frame/internal/coreport"
)

// mimeOctetStream 是文件分片缺省使用的内容类型
const mimeOctetStream = "application/octet-stream"

// Part 一个 multipart 文件分片
type Part struct {
	Field       string    // 表单字段名
	Name        string    // 文件名，空值使用字段名
	ContentType string    // 分片内容类型，空值使用 application/octet-stream
	Reader      io.Reader // 借用的数据来源，客户端不关闭
}

// sourceError 标记来自调用方数据来源的读取失败
type sourceError struct {
	cause error // 数据来源返回的原始错误
}

// Error 返回数据来源的错误文本
func (e *sourceError) Error() string {
	return e.cause.Error()
}

// Unwrap 返回数据来源的原始错误
func (e *sourceError) Unwrap() error {
	return e.cause
}

// sourceReader 包装借用的数据来源，把读取失败与网络写入失败区分开
type sourceReader struct {
	reader io.Reader // 调用方提供的数据来源
}

// Read 读取数据来源并标记非 EOF 的失败
func (s sourceReader) Read(buffer []byte) (int, error) {
	count, err := s.reader.Read(buffer)
	// io.Copy 以相等比较识别 EOF，这里保持原值
	if err != nil && err != io.EOF {
		err = &sourceError{cause: err}
	}

	return count, err
}

// targetWriter 包装下载目标，把目标写入失败与网络读取失败区分开
type targetWriter struct {
	writer io.Writer // 调用方提供的下载目标
	err    error     // 目标返回的首个写入错误
}

// Write 写入下载目标并记录失败
func (t *targetWriter) Write(data []byte) (int, error) {
	count, err := t.writer.Write(data)
	if err != nil && t.err == nil {
		t.err = err
	}

	return count, err
}

// Upload 以 multipart 表单发送一次上传请求并解码响应外壳
//
// 表单边写边发不整体缓存；返回后不再读取 files 中借用的 Reader
func (c *Client) Upload(ctx context.Context, method, path string, fields url.Values, files []Part, result any) error {
	operation := method + " " + path

	for _, file := range files {
		if file.Field == "" || file.Reader == nil {
			return &coreport.Error{Operation: operation, Kind: coreport.ErrorInvalidArgument, Message: "上传分片缺少字段名或数据来源"}
		}
	}

	ctx, cancel := context.WithTimeout(ctx, requestTimeout)
	defer cancel()

	reader, writer := io.Pipe()
	form := multipart.NewWriter(writer)

	request, err := c.newRequest(ctx, operation, method, path, nil, reader)
	if err != nil {
		return err
	}
	request.Header.Set("Accept", mimeJSON)
	request.Header.Set("Content-Type", form.FormDataContentType())

	// 写协程把表单编码进管道，管道读端关闭后写入立即失败并退出
	written := make(chan error, 1)
	go func() {
		err := writeForm(form, fields, files)
		_ = writer.CloseWithError(err)
		written <- err
	}()

	response, err := c.httpClient.Do(request)

	// 请求结束后关闭读端并等待写协程，保证返回后不再触碰借用的 Reader
	_ = reader.Close()
	writeErr := <-written

	if response != nil {
		defer func() { _ = response.Body.Close() }()
	}
	if source, ok := errors.AsType[*sourceError](writeErr); ok && ctx.Err() == nil {
		return &coreport.Error{Operation: operation, Kind: coreport.ErrorInvalidArgument, Message: "上传数据读取失败", Cause: source.cause}
	}
	if err != nil {
		return transportError(ctx, operation, err)
	}

	return decodeResponse(ctx, operation, response, result)
}

// writeForm 按稳定顺序写出普通字段和文件分片并结束表单
func writeForm(form *multipart.Writer, fields url.Values, files []Part) error {
	for _, key := range slices.Sorted(maps.Keys(fields)) {
		for _, value := range fields[key] {
			if err := form.WriteField(key, value); err != nil {
				return err
			}
		}
	}

	for _, file := range files {
		// 没有文件名的分片会被服务端当成普通字段
		name := file.Name
		if name == "" {
			name = file.Field
		}
		contentType := file.ContentType
		if contentType == "" {
			contentType = mimeOctetStream
		}

		header := make(textproto.MIMEHeader)
		header.Set("Content-Disposition", multipart.FileContentDisposition(file.Field, name))
		header.Set("Content-Type", contentType)

		part, err := form.CreatePart(header)
		if err != nil {
			return err
		}
		if _, err := io.Copy(part, sourceReader{reader: file.Reader}); err != nil {
			return err
		}
	}

	return form.Close()
}

// DownloadTo 把 Core 下载流直接写入 target，不整体缓存
//
// 首字节前的 JSON 错误外壳不会写入 target，流中断时返回复制错误
func (c *Client) DownloadTo(ctx context.Context, path string, query url.Values, target io.Writer) error {
	operation := http.MethodGet + " " + path

	if target == nil {
		return &coreport.Error{Operation: operation, Kind: coreport.ErrorInvalidArgument, Message: "下载目标为空"}
	}

	request, err := c.newRequest(ctx, operation, http.MethodGet, path, query, nil)
	if err != nil {
		return err
	}

	response, err := c.httpClient.Do(request)
	if err != nil {
		return transportError(ctx, operation, err)
	}
	defer func() { _ = response.Body.Close() }()

	if err := statusError(operation, response); err != nil {
		return err
	}
	attachment := isAttachment(response.Header)
	if !attachment && hasMediaType(response.Header, mimeJSON) {
		return nonStreamError(ctx, operation, response)
	}

	output := &targetWriter{writer: target}
	size, err := io.Copy(output, response.Body)
	if err != nil {
		if output.err != nil {
			return &coreport.Error{
				Operation:  operation,
				Kind:       coreport.ErrorTransport,
				HTTPStatus: response.StatusCode,
				Message:    "下载内容写入目标失败",
				Cause:      output.err,
			}
		}
		return bodyError(ctx, operation, response.StatusCode, err)
	}
	if size == 0 && (!attachment || response.StatusCode != http.StatusOK) {
		return malformedError(operation, response.StatusCode, "Core 未返回下载内容", nil)
	}

	return nil
}

// isAttachment 区分 Core 明确返回的文件与 JSON 错误外壳或空响应
func isAttachment(header http.Header) bool {
	disposition, _, _ := strings.Cut(header.Get("Content-Disposition"), ";")
	return strings.EqualFold(strings.TrimSpace(disposition), "attachment")
}
