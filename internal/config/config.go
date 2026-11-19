package config

// Config 保存 Frame 配置，可直接序列化为 TOML
type Config struct {
	Owner   string        `toml:"owner"`   // 管理员选择器，空值禁用管理命令；语法由选择器解析器处理
	Core    CoreConfig    `toml:"core"`    // Core 接入配置
	Logging LoggingConfig `toml:"logging"` // 日志输出与轮转策略
}

// CoreConfig 保存 Core 接入参数，不包含 Core 私有配置
type CoreConfig struct {
	HTTP HTTPConfig `toml:"http"` // Web 模式使用的 HTTP 连接参数
}

// HTTPConfig 保存地址与鉴权参数
type HTTPConfig struct {
	BaseURL string `toml:"base_url" validate:"http_url"`                            // HTTP 或 HTTPS 服务地址
	Token   string `toml:"token" validate:"omitempty,printascii,excludesrune=0x20"` // 直接配置的鉴权值
}

// LoggingConfig 控制文本日志的输出和历史文件保留
type LoggingConfig struct {
	Level      string `toml:"level" validate:"oneof=debug info warn error"` // 最低输出级别
	Output     string `toml:"output" validate:"oneof=console file both"`    // 输出目标
	ANSI       bool   `toml:"ansi"`                                         // 在交互终端启用颜色，文件始终无颜色
	AddSource  bool   `toml:"add_source"`                                   // 是否记录调用源码位置
	MaxSize    int    `toml:"max_size" validate:"gt=0,lte=8796093022207"`   // 单个日志文件大小上限，单位 MiB
	MaxAge     int    `toml:"max_age" validate:"gte=0,lte=106751"`          // 保留天数，0 表示不限
	MaxBackups int    `toml:"max_backups" validate:"gte=0"`                 // 保留份数，0 表示不限
	Compress   string `toml:"compress" validate:"oneof=none gzip zstd"`     // 历史文件压缩方式
}

// Defaults 返回独立的默认配置，省略的 TOML 字段沿用这些值
func Defaults() Config {
	return Config{
		Core: CoreConfig{HTTP: HTTPConfig{BaseURL: "http://127.0.0.1:8080"}},
		Logging: LoggingConfig{
			Level:      "info",
			Output:     "both",
			ANSI:       true,
			MaxSize:    100,
			MaxAge:     7,
			MaxBackups: 10,
			Compress:   "gzip",
		},
	}
}
