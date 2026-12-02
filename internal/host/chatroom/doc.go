// Package chatroom 实现 SDK 群资料、成员查询与群管理能力
//
// 群资料复用联系人缓存，成员资料保存在独立成员缓存
// 添加成员每次先查询 Core 群人数，写入与事件统一交给 parser
// 具体方法、部分失败和设置语义见本目录的设计方案.md
package chatroom
