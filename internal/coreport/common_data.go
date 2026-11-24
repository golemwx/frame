package coreport

// BaseResponseData 基础响应
type BaseResponseData struct {
	Code    *int32       `json:"code"`    // 返回码，0 表示成功
	Message *StringValue `json:"message"` // 错误信息
}

// BufferData 字节缓冲区
type BufferData struct {
	Size *uint32 `json:"size"` // 数据长度
	Data []byte  `json:"data"` // 数据内容
}

// TextBufferData UTF-8 文本缓冲区，字段编号与 Buffer 一致，JSON 保留可读文本
type TextBufferData struct {
	Size  *uint32 `json:"size"`  // UTF-8 字节长度
	Value *string `json:"value"` // 文本内容
}

// OperateData 操作响应
type OperateData struct {
	Code   *int32          `json:"code"`   // 返回码
	Result *OperateDetails `json:"result"` // 操作返回结果
}

// OperateDetails 操作结果
type OperateDetails struct {
	Count    *uint32                `json:"count"`    // 操作结果数量
	Codes    []int32                `json:"codes"`    // 与命令顺序对应的返回码
	Messages []*OperateErrorMessage `json:"messages"` // 与命令顺序对应的错误信息
}

// OperateErrorMessage 操作日志错误信息
type OperateErrorMessage struct {
	Content *string `json:"content"` // 错误正文
	Title   *string `json:"title"`   // 错误标题
}

// CommandData 命令项
type CommandData struct {
	ID     *int32      `json:"id"`     // 命令 ID
	Buffer *BufferData `json:"buffer"` // 命令数据
}

// StringValue 保留原始 wrapper 外壳，空外壳与缺失外壳不同
type StringValue struct {
	Value string `json:"value"` // wrapper 中的值
}

// UInt32Value 保留原始 wrapper 外壳，空外壳与缺失外壳不同
type UInt32Value struct {
	Value uint32 `json:"value"` // wrapper 中的值
}

// UInt64Value 保留原始 wrapper 外壳，空外壳与缺失外壳不同
type UInt64Value struct {
	Value uint64 `json:"value"` // wrapper 中的值
}
