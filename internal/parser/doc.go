// Package parser 将 Core 接入数据转换为 SDK 消息及业务变更事件
//
// 资料更新复用缓存的比较入口，事件在缓存锁释放后提交给 Publisher
// 本包不创建队列、不调用插件，也不依赖具体 Core 或 adapter
// 具体输入、宿主更新入口及验证要求见本目录的设计方案.md
package parser
