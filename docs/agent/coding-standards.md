# Setu 插件编码规范

共用基线见[模板编码规范](../../.shared/plugin-template/docs/agent/coding-standards.md)，以下说明本仓实际职责与约定。

[开发指南](development.md)

使用 `go.mod` 指定的 Go 版本和 `gofmt`。通用 Go 写法参照 [Google Go Style Guide](https://google.github.io/styleguide/go/)；框架规则见 [AlonaBot 维护规范](https://github.com/AlonaBot/AlonaBot/blob/main/docs/agent/standards/README.md)。

## 目录与职责

- 根目录用 `plugin.go` 组装插件，`cmd/<组件名>/main.go` 提供可执行入口；组件声明、配置 Schema 和双语 README 留在根目录。`docs/agent/` 放中文使用、开发和发布说明；不另维护英文副本。
- 有明确职责才建 `internal/<职责>`；主文件通常与包同名。功能包在 `handler.go` 的 `Register` 登记聊天入口，工具处理函数放 `tool.go`。一文件插件不用为了统一形式拆包。
- HTTP、RPC、Agent 工具与聊天入口按用途区分，只建实际使用的入口。共享行为放到所属业务包，不靠转发函数或兜底包凑层次。
- 已使用的运行时资源与本地化按现有打包路径组织，不新增空目录，也不为固定语种的插件强加 i18n。

## 命名、注释与行为

- 包、字段和常量按职责命名；常量集中在所属包，不建立全仓常量中心。注册函数只绑定入口，优先 SDK 类型化处理器或正则匹配，只有现有能力不能表达时才用 Raw。
- Go 文档注释使用简体中文；导出声明及具名函数、方法首句以标识符开头，说明职责。按实际契约说明参数、返回值及前置条件。字段只解释名字和类型说不清的含义。
- 在配置、命令输入、外部响应等边界校验。错误用 `%w` 保留原因，部分结果和错误原样返回；日志只在负责处理的一层记录，不逐层传 logger、不记录敏感数据。多组独立条件才考虑决策表。
- 纯重构不改命令、别名、默认值、权限、路由 ID、注册顺序及存储行为。使用 GORM 的插件优先模型和结构化查询；确需手写 SQL 时独立放文件，迁移放存储包下的 `migrations/`。不使用数据库的插件不建存储模块。

## CI 与验证

- 共同基线：`gofmt`、注释检查、`golangci-lint run`、`go vet ./...`、`go test -race ./...`、五平台纯 Go 构建、SDK 同版本 `alonabot check .` 和离线 `alonabot test .`。按改动路径选任务；纯文档改动不需要运行完整 Go 检查。
- 优先复用经过公开入口的集成测试。记录实际执行的检查，不把模拟平台结果说成线上验证，也不把迁移 PR 的 CI 当作堆叠重构 PR 的 CI。

## 本插件的约定

先按功能分包，功能内用文件分层：`handler.go`、`tool.go` 读取会话并回复，业务文件只接收 `context.Context`、配置和业务类型。各包职责与依赖方向见[架构](../../ARCHITECTURE.md)，新的持久化代码只放 `internal/store`。

`internal/store` 经 SDK `gormdb` 访问受管 SQLite，使用结构化条件和版本化建表迁移。图片和文案落库后才渲染；能向用户说明的失败使用专门文案，其余只提示失败，原因写入日志。五套主题的 HTML 结构、样式与素材随原版迁移，Go 模板继续转义用户文字。

主题资源只维护根目录 `assets/`。优先使用 SDK 的组件资源、渲染 Assets、受管媒体、迁移和持久任务能力；保留图源、权限、固定结果与撤回等业务规则。普通构建与外置发布共用资源读取路径，不自建资源释放或字体 URL 转换。
