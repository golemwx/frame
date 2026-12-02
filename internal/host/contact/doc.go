// Package contact 实现 SDK 联系人查询与管理能力
//
// 查询读取 ContactCache 副本，Core 成功操作通过 parser 更新缓存并发布事件
// 本包不维护第二份联系人资料，不保存或推断微信协议状态
// 方法映射、Owner 与选择器规则见本目录的设计方案.md
package contact
