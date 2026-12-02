# Golem Frame

微信机器人的共享框架，负责联系人与群成员缓存、插件管理、事件调度及 SDK 微信业务实现

HTTP 和 Embed 入口均接入共享应用，按同一流程启动插件、同步 Core 事件、准备缓存并在退出时收尾。各任务状态和验证边界见 [开发任务与验收](docs/开发任务与验收.md)

## 开发文档

- [框架架构设计](docs/框架架构设计.md)：已确认的职责、目录、双模式和审阅记录
- [详细设计方案](docs/详细设计方案.md)：跨包契约、数据流、参数和包内文档索引
- [开发任务与验收](docs/开发任务与验收.md)：任务依赖、目录所有权和验证标准
- [Core 接入能力映射](adapters/接入能力映射.md)：公开 HTTP 操作、Embed 对应入口和接入差异

主要包及两个 adapter 的能力包中均有 `设计方案.md`，开发前先读取对应文档。`AGENTS.md` 固定已确认的项目边界

## 模块与业务状态

共享根模块不包含 main。`adapters/http` 和 `adapters/embed` 各有独立模块与入口。HTTP 连接已运行的 Core；Embed 在同一进程内启停 Core，构建需要私有 Core 源码

在聚合开发工作区中，可从 Frame 根目录启动 HTTP 入口（以下 Core 地址端口为 8081）：

```powershell
go run ./adapters/http -core-url http://127.0.0.1:8081
```

Frame 的 `data/`、`plugins/` 和隐藏 `.run/` 均相对启动工作目录解析，与可执行文件位置无关。使用 GoLand 或其他 IDE 时，将 Run Configuration 的 Working directory 设为包含这些目录的 Frame 运行目录；从其他工作目录启动时，也会使用该工作目录下的资源。

不传 `-core-url` 时使用配置中的 `core.http.base_url`，鉴权值始终从配置读取。`-config` 只覆盖配置文件路径，不改变缓存、日志和插件部署目录。加 `-message-probe` 可仅打印解析后的消息，此模式要求 Core 已在线，不发起扫码，也不启动插件、命令或事件队列。按 `Ctrl+C` 停止 Frame，HTTP 模式不会主动登出 Core

正式模式会先加载插件，再查询 Core 状态。未登录时自动发起扫码；Core 提供的二维码地址和人工验证提示写到终端 `stderr`，不会写入 Frame 的常规日志文件。有推送插件时，插件也可通过 `system::login` 获得二维码。已有会话但暂时离线时，等待 Core 恢复，不重新扫码

Frame 的单实例锁位于启动工作目录下的隐藏 `.run/frame.lock`，插件锁也写入同一 `.run/`。Frame 配置默认读取 `data/frame.toml`，外部插件从 `plugins/` 扫描，插件配置位于 `plugins/config.toml`。`info` 级启动日志显示实际扫描目录、已登记的内建 `pm`、`cm`，以及外部插件的发现数和启动结果。只有 `plugins/config.toml`、没有插件二进制时，外部插件发现数为 0，内建命令仍可用

```powershell
task check:web
task build:web
# 私有 Core 固定版本可独立解析后再执行
task test:embed
task build:embed
```

Taskfile 强制使用 `GOWORK=off`，三个模块分别检查。根模块和 HTTP 模块已固定公开 SDK `v0.0.0-20261201145955-d240294dd3c6`，可脱离聚合工作区独立测试和构建，不依赖私有 Core。Embed 当前通过含私有 Core 源码的工作区验证；其固定的私有 Core `v1.0.0` 尚不能独立解析，因此上述 Embed Task 仍不属于已通过的独立构建。依赖与当日验证结果见[开发任务与验收](docs/开发任务与验收.md#21-本轮修复与验证状态2026-12-02)。构建产物位于忽略的 `build/`

配置包默认读取 Frame 启动工作目录下的 `data/frame.toml`，首启缺失时将默认配置序列化为 TOML，也可预先复制 `examples/frame.toml`。HTTP 的 `-config` 指定的自定义路径仍按调用方给定路径读取。日常配置项包括 HTTP 地址、Token 和日志（`logging`）。管理员选择器填写根字段 `owner`。修改 Frame 配置后需重启应用。

插件业务配置集中在 `plugins/config.toml`，不是 `plugins/data/` 中的独立配置文件。启动扫描和 `/pm load meituan` 都会在缺少 `[meituan.config]` 时写入插件声明的默认模板，不覆盖已有业务表或启停策略。若模板缺少必填值，按模板填好后再次执行 `/pm load meituan`。

业务包各自定义固定超时。`events` 固定队列容量 128、最大在途数 32、单次观察 5s、单次消费 10s。两个缓存各自每分钟保存一次

日志仅输出文本，`logging.output` 支持 `console`、`file` 和 `both`，默认 `both`。控制台使用 console-slog，文件位于 `data/logs/golem_frame.log`，按大小和每日零点轮转；默认单文件 100 MiB、保留 7 天和 10 份备份、gzip 压缩。本仓库不提交运行缓存、插件二进制或 Core 会话资料
