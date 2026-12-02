// Package message 实现 SDK 消息发送和直接撤回能力
//
// 发送结果只转换实际 Core 回执，不保存撤回元数据或发送历史
// 撤回只使用接收者与消息 ID，可选 Core 参数采用默认值
// 消息映射、媒体引用与错误边界见本目录的设计方案.md
package message
