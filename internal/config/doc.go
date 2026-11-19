// Package config 读取 Frame 配置、确定运行路径并校验运行参数
// 配置不存在时序列化代码默认值并创建模板，未知字段和非法值返回错误
// 事件及缓存策略由所属包自行固定，不通过 TOML 暴露
package config
