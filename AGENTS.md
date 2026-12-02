# Frame 开发约定

本仓库的架构选择已经确认。先阅读 [详细设计方案](docs/详细设计方案.md) 和 [开发任务与验收](docs/开发任务与验收.md)，再阅读目标包内的 `设计方案.md`。上级工作区的编码与文件边界规则继续适用

## 已确定的边界

- 三个独立 Go module：共享根模块、`adapters/http`、`adapters/embed`；模式由入口模块决定，只有 Embed 模块允许依赖私有 Core
- 两个 adapter 根目录直接按能力域和基础支撑分包；入口是模块根的 `main.go`
- Adapter 接入 Core 的操作，SDK 业务规则由共享 `internal/host` 实现；不得在 adapter 中实现 40 人添加或邀请等业务选择
- `ContactCache` 与 `MemberCache` 是两个独立结构体，各自拥有一把 `RWMutex`；不引入缓存版本、通用 patch 框架、群消息串行器或持久任务队列
- 一个事件队列，观察分支与主处理分支独立；同群不同消息可以并行。Embed 满队列等待容量或取消，不额外复制整份事件
- 复用 SDK `Services`、`Client`、租约和跨插件能力索引，不重建 SDK 已有机制
- 不读取 Core 的 `data`，不兼容旧协议、配置或插件二进制，不改动其他仓库的实现

## 开发方式

Before any Go coding, review, debugging, troubleshooting, or setup task, load the `samber/cc-skills-golang@golang-how-to` skill first — it routes to whichever other Go skills the task needs.

包内接口签名是实施约定；当前 `doc.go` 只占位，不代表业务已经完成。修改跨包约定时，同步更新总方案、相关包方案和验收项，避免其他 agent 按旧签名开发

任务按开发任务文档的依赖顺序执行。只修改自己的任务目录；需要共享类型时先落在约定的所有者包，其他包不得自行声明第二份同义类型。实现中的业务失败不能用成功空响应代替

每次 Go 修改后，在相应模块内执行 `gofmt` 和 `GOWORK=off go test ./...`。根模块测试不覆盖两个嵌套模块，必须分别验证。本机不执行 race 检查。源码注释、设计文档和测试注释使用中文，遵守上级注释规则

未要求时不执行 commit、push、branch、tag、merge 或 rebase


## 编码规范
- go version：1.27.3
- 优先使用内置函数与标准库
- 使用any，而不是interface{}
- 不要为了测试而引入过多不必要的间接层或分离函数
- 常量、iota常量必须要添加注释
- 结构体字段添加注释
- 本机没有GCC环境，不进行race检查
- 使用defer关闭Closer时，使用闭包defer func() { _ = Closer.Close() }()形式
- 使用errors.As/errors.AsType而不是错误类型断言
- 除必要的特殊验证之外，禁止手写验证，使用结构体标签与github.com/go-playground/validator/v10进行校验
- 必须明确并发是否存在，禁止过度设计，一切并发手段都必须评估是否必须

## 验证规范
- 普通改动后，在对应子仓库执行gofmt和go test ./...
- golem-core集成测试使用go test -tags=integration ./...
- golem-core正式构建使用Taskfile，并保持h264,hevc构建标签
- 涉及协议、会话、设备、并发或越权检查时，必须补充对应测试
- 无法执行验证时，在结果中说明未验证项和原因

## 当前状态
- golem-core已完成重构
- golem-frame尚未实现，golem-plugins下的golem-plugin-example仅为占位模块
- 不假定插件接口、frame能力或跨仓库版本已经存在

## 注释规范
- 函数必须添加中文注释，代码添加必要的中文注释
- 测试函数必须添加中文注释，测试代码添加必要的中文注释
- 代码之前添加合适的空行保证代码块的可读性
- 注释末尾不要加句号
- 结构体注释开头不要添加“表示xx”之类的废话
- 结构体、proto message字段使用行尾注释（不要添加字段名称），除非字段声明行超过80字符

## 文档说明
- 文档使用中文名称
- 当docs文件夹中的文档过多时，创建文件夹分类存放

## Git提交规范
通过深入分析 `git diff` 的内容，精准提取代码变更的核心逻辑与业务意图，并严格按照约定式提交（Conventional Commits）规范生成高质量的提交信息。

### Workflow
1. **分析意图**：阅读 diff 代码，识别变更的本质（是修复了什么问题？增加了什么业务能力？还是优化了结构？）。
2. **提炼摘要**：用一句话总结变更内容。
3. **归类分类**：从指定的 Type 和 Emoji 列表中选择最贴切的一项。
4. **按需展开**：如果变更复杂，提炼出 1-3 点核心变动作为正文。
5. **格式化输出**：严格组装为规定格式。

### Format Specification
每条提交信息必须严格遵循以下结构（注意空行）：
```
<emoji> <type>(<scope>): <description>
[空行]
[optional body]
[空行]
[optional footer]
```

### Type & Emoji Dictionary (类型与表情字典)
1. 核心功能与修复
- ✨ feat: 新功能 (New feature)
- 🐛 fix: 修复缺陷 (Bug fix)
- 🚑 hotfix: 紧急修复线上致命问题 (Critical hotfix)

2. 代码重构与优化
- ♻️ refactor: 代码重构（既不修复 bug 也不加功能）
- 🚀 perf: 性能优化 (Performance improvement)
- 💄 style: 代码格式/UI样式调整（不影响业务逻辑）
- 🔥 remove: 删除废弃代码或文件 (Removing code/files)
- 🏷️ types: 类型定义文件修改 (TypeScript definitions)

3. 架构与工程化
- 🏗️ build: 构建系统相关（如 Webpack, npm, Docker, Maven 等）
- 👷 ci: 持续集成/部署配置 (CI/CD scripts)
- 🔧 chore: 日常杂项/脚手架配置变更（非源码、非测试改动）
- ⬆️ deps: 升级依赖包 (Upgrading dependencies)
- ⬇️ deps: 降级依赖包 (Downgrading dependencies)

4. 文档与测试
- 📝 docs: 文档更新 (Documentation changes)
- ✅ test: 添加或修改测试用例 (Adding missing tests)

5. 其他
- 🔒 security: 修复安全漏洞 (Security issues)
- 🌐 i18n: 国际化与本地化 (Internationalization)
- ⏪ revert: 回退之前的代码提交 (Reverting changes)
- 🎉 init: 项目初始化 (Initial commit)
- 🚧 wip: 工作进行中，尚未完成 (Work in progress)

### Field Requirements
1. **范围 (scope)**：[可选] 描述受影响的模块、组件或架构层（例如：auth, router, db, user-api）。如果是全局修改可省略。
2. **描述 (description)**：[必填] 使用中文，祈使句式（例如用“新增”而不是“新增了”），结尾**不加**任何标点符号。长度严格控制在 72 个字符以内。
3. **正文 (body)**：[可选] 仅当 diff 逻辑复杂时提供。重点解释“为什么做此更改（Why）”和“核心改动点（What）”。使用 Markdown 列表形式（-），每行不超过 150 字符。
4. **页脚 (footer)**：[可选]
  - 关联 Issue：如 `Closes: #123`, `Fixes: #456`
  - 破坏性变更：必须以 `BREAKING CHANGE:` 开头，并详细说明升级迁移方案。

### Core Rules (严格遵守)
1. **极致纯净**：**仅输出提交信息文本本身**。严禁输出任何问候语、解释、引言。严禁使用 ``` 任何形式的 Markdown 代码块语法包裹输出结果。
2. **中英混排**：描述、正文、页脚必须使用中文。技术术语（如 API, Hook, Database, Variable）保持英文原写，并在中英文之间留一个半角空格。
3. **精准拆分**：如果输入的 diff 明显包含多个互不相关的变更逻辑（例如同时包含一个新功能和一个无关的 bug 修复），请拆分为多个独立的提交信息，各个提交信息之间使用**两个空行**分隔。
4. **拒绝复述**：不要把代码里的 `if/else` 翻译成中文，要高度概括变更的业务意图或工程价值。
