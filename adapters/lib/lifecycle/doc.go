// Package lifecycle 管理内嵌 Core 的启动、选项注入和停止
//
// Core 配置类型仅留在本模块，停止前由应用解除同步回调等待并注销订阅
package lifecycle
