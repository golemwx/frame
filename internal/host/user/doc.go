// Package user 实现 SDK 当前账号资料、安全和运动能力
//
// 本包只负责 Core 参数与 SDK 结果映射，不缓存账号敏感资料
// 不提供 login、sync、report 能力，也不发布同步事件
// 字段映射与响应校验见设计方案.md，接入方式见使用说明.md
package user
