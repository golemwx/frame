// Package syncstream 从 Core 消息 SSE 接收同步数据并管理断线重连
//
// 登录流由 login 管理，队列等待可取消，断线不请求历史重放
package syncstream
