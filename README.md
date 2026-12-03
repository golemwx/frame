# Golem Frame

> [!WARNING]
> **免责声明**
>
> 1. 本项目为个人研究学习项目，仅供技术研究与学习交流，请遵守所在地法律法规，勿用于任何商业用途或非法行为。
> 2. 本项目与任何第三方公司及其产品不存在隶属、合作或授权关系，涉及的名称与商标归各自权利人所有。
> 3. 使用本项目可能违反第三方平台的用户协议，由此产生的账号限制、封禁、数据丢失等后果由使用者自行承担。
> 4. 禁止将本项目用于发送骚扰或垃圾信息、批量营销、侵犯他人隐私、诈骗等损害他人权益的行为。
> 5. 本项目按“现状”提供，不附带任何明示或暗示的保证，作者不对使用或无法使用本项目造成的任何直接或间接损失承担责任。
> 6. 作者保留随时修改、停止更新或停止分发本项目的权利，无需另行通知。
> 7. 下载、运行或以任何方式使用本项目，即视为您已阅读并同意以上全部内容，并自行承担使用带来的风险与后果；如不同意，请立即停止使用并删除。

> [!IMPORTANT]
> 使用本项目存在封号风险，请勿使用大号直接登录。
>
> 使用小号登录后，先养养号，风控期间不要进行高危操作。


聊天机器人的共享框架，负责联系人与群成员缓存、插件管理、事件调度及 SDK 平台业务实现

Web 和 Embed 入口均接入共享应用，按同一流程启动插件、同步 Core 事件、准备缓存并在退出时收尾。各任务状态和验证边界见 [开发任务与验收](docs/开发任务与验收.md)

## 使用方式

### 1. 下载并选择版本

从 [Frame Releases](https://github.com/golemwx/frame/releases) 下载适合目标操作系统和架构的二进制，使用发行版不需要安装 Go 或 Task

| 版本 | 适用方式 | 启动前准备 |
| --- | --- | --- |
| `golem-frame-web` | Frame 与 Core 分别运行，适合独立部署或修改 Frame | 从 [Core Releases](https://github.com/golemwx/core/releases) 下载 Core，按其说明启动 HTTP 服务并开启消息 SSE |
| `golem-frame-embed` | 一个进程内运行 Frame 与 Core | 无需单独启动 Core，首次登录按终端提示操作 |

以下示例假设已将下载的文件重命名为 `golem-frame-web` 或 `golem-frame-embed`，Windows 保留 `.exe  后缀。请选择其中一种运行方式

### 2. 准备运行目录和配置

创建独立的 Frame 运行目录，将二进制放入其中，之后均从该目录启动。Frame 自有文件按以下位置读写，目录和运行文件按需创建：

```text
frame/
├── golem-frame-web[.exe]       # 或 golem-frame-embed[.exe]
├── data/
│   ├── frame.toml             # Frame 配置
│   ├── contacts.json          # 联系人缓存，包含群联系人
│   ├── members.json           # 群成员缓存
│   └── logs/golem_frame.log   # 默认日志文件
├── plugins/
│   ├── config.toml            # 外部插件配置
│   └── golem-plugin-example[.exe]
└── .run/                      # Frame 与插件的单实例锁
```

先创建 `data/frame.toml`，可复制[配置示例](examples/frame.toml)，也可使用下面的最小配置。未列出的字段沿用默认值；文件不存在时，首次启动会自动生成默认配置，之后可停止进程再修改

```toml
# 将 owner_id 替换为管理员的实际 username
owner = "username::owner_id"

[core]
base_url = "http://127.0.0.1:8080"
# 与 Core HTTP 服务使用相同的 Token，只填值，不加 Bearer 前缀
token = ""

[logging]
level = "info"
output = "both"
```

`owner` 指定可执行管理命令的账号，支持裸 username、`username::值`、`nickname::值` 和 `remark::值`，建议使用稳定的 username。昵称和备注必须唯一匹配；留空或未成功绑定管理员时，`/pm`、`/cm` 不可用，普通插件仍可按自身规则工作

Web 模式的 `base_url`、`token` 必须与独立 Core 的 HTTP 服务一致；Embed 不使用这两项连接内嵌 Core。Frame 配置只在启动时读取，修改后需要重启

### 3. 启动和登录

在运行目录中，根据所选版本执行一个启动命令：

| 版本 | Windows PowerShell | Linux / macOS |
| --- | --- | --- |
| Web | `.\golem-frame-web.exe` | `./golem-frame-web` |
| Embed | `.\golem-frame-embed.exe` | `./golem-frame-embed` |

Linux / macOS 下载后先执行 `chmod +x ./golem-frame-web` 或 `chmod +x ./golem-frame-embed` 授予执行权限。Web 模式先启动独立 Core，再启动 Frame

未登录时，Frame 会自动开始登录流程；打开终端输出的二维码地址扫码，若出现人工验证提示，按提示完成操作。已有有效在线会话时无需重复扫码。出现 `Frame 业务已就绪` 日志后，可使用依赖账号和缓存的业务能力


### 4. 安装和配置插件

从插件作者的发行版获取二进制，或按插件说明自行构建，确保操作系统、架构和 SDK 契约匹配。将文件直接放入 `plugins/`，不放在子目录中。文件名必须与插件 ID 一致：

- Windows：`golem-plugin-<id>.exe`，例如 `golem-plugin-example.exe`
- Linux / macOS：`golem-plugin-<id>`，例如 `golem-plugin-example`，并执行 `chmod +x ./plugins/golem-plugin-example`

启动时自动扫描并加载目录中的插件，默认启用；运行后新增插件，可由管理员发送 `/pm load example` 加载，命令中的 `example` 是插件 ID

插件配置集中保存在 `plugins/config.toml`，每个插件一个同名表，示例见[插件配置示例](examples/plugins.toml)。如插件声明了默认业务配置，首次加载时会补入对应的 `[插件ID.config]`；按该插件的说明填写必填项。因缺少配置而加载失败时，填写后再次发送 `/pm load example`

保存 `plugins/config.toml` 后，Frame 会自动检测、校验并应用变更；`/pm reload` 用于重启插件进程，不是重新读取配置的命令。更新插件二进制时，可先 `/pm unload example`，替换文件，再 `/pm load example`

### 5. 在聊天中管理

以下命令由 `owner` 对应的管理员账号在与机器人的私聊或群聊中发送，不在终端执行。`pm`、`cm` 是内建插件，无需下载，也不能卸载或停用

| 命令 | 用途 |
| --- | --- |
| `/pm`、`/pm --help` | 查看插件管理帮助 |
| `/pm list` | 列出插件及运行状态，包含内建插件 |
| `/pm info example` | 查看指定插件的状态和元数据 |
| `/pm load example` | 加载新部署或已卸载的外部插件 |
| `/pm unload example` | 卸载外部插件，保留文件及磁盘配置 |
| `/pm enable example` | 启用已加载插件，并保存启用策略 |
| `/pm disable example` | 停用已加载插件，并保存停用策略 |
| `/pm reload example` | 重新启动已登记的外部插件 |
| `/cm contact` | 刷新联系人清单及资料 |
| `/cm contact "remark::同事"` | 刷新选择器唯一匹配的联系人 |
| `/cm chatroom` | 在群内刷新当前群资料及成员；私聊中需指定群 |
| `/cm chatroom "nickname::测试群"` | 刷新指定群的资料及成员 |

选择器含空格时用引号包围。`/golem` 为保留命令，当前不提供管理功能。具体插件的业务命令以该插件的使用说明为准

### 6. 停止与常见问题

在终端按 `Ctrl+C` 正常停止。Web 模式不会主动登出或停止独立 Core；Embed 会收尾内嵌 Core。同一运行目录只运行一个 Frame 实例，切换版本前先停止已有进程

| 现象 | 检查项 |
| --- | --- |
| Web 无法连接或鉴权失败 | Core 是否已启动，地址和 Token 是否一致，Token 是否误填了 `Bearer ` 前缀 |
| 账号在线但收不到消息 | Core 是否开启消息 SSE，Frame 日志中是否存在订阅或重连错误；断线期间不重放消息 |
| 管理命令提示无权限 | `owner` 是否填写并唯一匹配，是否由管理员账号发出，账号和缓存是否已准备完成 |
| 插件发现数为 0 | 当前工作目录、插件文件名、直属目录位置及执行权限；只有配置文件不等于已安装插件 |
| 插件加载失败 | 查看启动日志及 `/pm info <id>`；尚未登记时可能没有详情，补齐配置或修正文件后重新加载 |
| 启动后使用了另一套配置或缓存 | 检查工作目录；资源相对启动目录解析，不相对二进制所在目录解析 |

## 开发文档

- [框架架构设计](docs/框架架构设计.md)：已确认的职责、目录、双模式和审阅记录
- [详细设计方案](docs/详细设计方案.md)：跨包契约、数据流、参数和包内文档索引
- [开发任务与验收](docs/开发任务与验收.md)：任务依赖、目录所有权和验证标准
- [构建与发布](docs/构建与发布.md)：版本选择、跨平台 Task 和 tag 发布流程
- [Core 接入能力映射](adapters/接入能力映射.md)：公开 HTTP 操作、Embed 对应入口和接入差异

主要包及两个 adapter 的能力包中均有 `设计方案.md`，开发前先读取对应文档。`AGENTS.md` 固定已确认的项目边界

## 模块与业务状态

共享根模块不包含 main。`adapters/web` 和 `adapters/embed` 各有独立模块与入口。Web 连接已运行的 Core；Embed 在同一进程内启停 Core，构建需要私有 Core 源码

Core 闭源，[Core 公开仓库](https://github.com/golemwx/core)仅发布二进制，不提供可供 Embed 构建的 Go 源码。使用 Web 版时，先从 [Core Releases](https://github.com/golemwx/core/releases) 下载并启动 Core；使用 Embed 版时，直接下载 [Frame Releases](https://github.com/golemwx/frame/releases) 中对应平台的 `golem-frame-embed`，运行时无需另启 Core。开发和修改 Frame 默认使用 Web 模块，不需要 Core 源码权限

独立检出 Frame 后，在 `adapters/web` 目录启动 Web 入口（以下 Core 地址端口为 8081）：

```powershell
go run . -core-url http://127.0.0.1:8081
```

在聚合开发工作区中，也可从 Frame 根目录启动 Web 入口：

```powershell
go run ./adapters/web -core-url http://127.0.0.1:8081
```

Frame 的 `data/`、`plugins/` 和隐藏 `.run/` 均相对启动工作目录解析，与可执行文件位置无关。使用 GoLand 或其他 IDE 时，将 Run Configuration 的 Working directory 设为包含这些目录的 Frame 运行目录；从其他工作目录启动时，也会使用该工作目录下的资源。

不传 `-core-url` 时使用配置中的 `core.base_url`，鉴权值始终从配置读取。`-config` 只覆盖配置文件路径，不改变缓存、日志和插件部署目录。加 `-message-probe` 可仅打印解析后的消息，此模式要求 Core 已在线，不发起扫码，也不启动插件、命令或事件队列。按 `Ctrl+C` 停止 Frame，Web 模式不会主动登出 Core

正式模式会先加载插件，再查询 Core 状态。未登录时自动发起扫码；Core 提供的二维码地址和人工验证提示写到终端 `stderr`，不会写入 Frame 的常规日志文件。有推送插件时，插件也可通过 `system::login` 获得二维码。已有会话但暂时离线时，等待 Core 恢复，不重新扫码

Frame 的单实例锁位于启动工作目录下的隐藏 `.run/frame.lock`，插件锁也写入同一 `.run/`。Frame 配置默认读取 `data/frame.toml`，外部插件从 `plugins/` 扫描，插件配置位于 `plugins/config.toml`。`info` 级启动日志显示实际扫描目录、已登记的内建 `pm`、`cm`，以及外部插件的发现数和启动结果。只有 `plugins/config.toml`、没有插件二进制时，外部插件发现数为 0，内建命令仍可用

```powershell
task check:web
task build:web
task build:web GOOS=linux GOARCH=arm64
task build:web:all
```

以上 Task 命令在 Frame 根目录执行。`build:web` 默认构建当前平台，也可传入 `GOOS`、`GOARCH` 指定目标；`:all` 任务按 Taskfile 中的平台清单逐一交叉构建。产物文件名中的版本由 `git describe --tags --always` 取得：HEAD 正好位于 tag 时使用 tag，否则使用最近可达 tag 加提交距离和短 hash；仓库没有 tag 时使用短 commit。构建产物位于忽略的 `build/`

Taskfile 强制使用 `GOWORK=off`，三个模块分别检查。根模块和 Web 模块的依赖以各自 `go.mod` 为准，可脱离聚合工作区独立测试和构建，不依赖私有 Core。`test:embed`、`build:embed`、`build:embed:all` 及同时覆盖两种入口的任务仅供已具备 Core 源码权限的维护者使用；下载 Embed 发行版无需这些权限。各轮验证环境和结果见[开发任务与验收](docs/开发任务与验收.md)

维护者推送 `v*` tag 后，`release.yml` 分别调用 Task 测试并构建 Web、Embed 的全部目标平台，两个任务均成功后将二进制直接附加到该 tag 的 GitHub Release，具体见[构建与发布](docs/构建与发布.md)

配置包默认读取 Frame 启动工作目录下的 `data/frame.toml`，首启缺失时将默认配置序列化为 TOML，也可预先复制 `examples/frame.toml`。Web 的 `-config` 指定的自定义路径仍按调用方给定路径读取。日常配置项包括 HTTP 地址、Token 和日志（`logging`）。管理员选择器填写根字段 `owner`。修改 Frame 配置后需重启应用。

插件业务配置集中在 `plugins/config.toml`，不是 `plugins/data/` 中的独立配置文件。启动扫描和 `/pm load meituan` 都会在缺少 `[meituan.config]` 时写入插件声明的默认模板，不覆盖已有业务表或启停策略。若模板缺少必填值，按模板填好后再次执行 `/pm load meituan`。

业务包各自定义固定超时。`events` 固定队列容量 128、最大在途数 32、单次观察 5s、单次消费 10s。两个缓存各自每分钟保存一次

日志仅输出文本，`logging.output` 支持 `console`、`file` 和 `both`，默认 `both`。控制台使用 console-slog，文件位于 `data/logs/golem_frame.log`，按大小和每日零点轮转；默认单文件 100 MiB、保留 7 天和 10 份备份、gzip 压缩。本仓库不提交运行缓存、插件二进制或 Core 会话资料
