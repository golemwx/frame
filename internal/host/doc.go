// Package host 装配并注册所有插件共享的 SDK 微信业务实现
//
// 本包定义宿主使用的账号与就绪查询，不管理账号生命周期
// 各业务子包由 app 构造，Register 只建立唯一 SDK Services
// 具体接口与调用边界见本目录的设计方案.md
package host
