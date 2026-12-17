# AlonaBot 色图插件

[English](README.md)

在聊天里发「来份色图」，默认回复一张随机的普通原图。「来三张猫耳瑟图」按数量和标签取图，也可以发送「来二份猫耳、白发色图」。数量支持阿拉伯数字和「一」到「十」，包括「两」。标签用空白、逗号或顿号分隔。由 `/setu` 升级时，请改用短语。

## 设置单次发送上限

`max_pictures` 默认是 `10`，可设为 1–10 的整数。例如设为 `3` 后，「来三份色图」照常发图；「来四份色图」会提示上限，且不请求图源。这个设置适用于所有适配器和发送方式。

## 配置 OneBot 11 的发送形式

在 AlonaBot 的插件配置中修改 `forward_mode`：

| 值 | OneBot 11 的发送方式 |
| --- | --- |
| `off`（默认） | 一条图片消息链 |
| `multi` | 单图直发，多图合并转发 |
| `always` | 单图、多图都合并转发 |

其他适配器始终收到一条图片消息链。插件验证原图后才发送，失效图片只补缺额，最多补两轮。上游返回 5xx 时直接结束；无法发图时按当前语言回复一条提示。

## 选择会话分级

在插件配置中设置 `content_mode`，也可在 AlonaBot 的会话 Profile 中覆盖该字段。

| 值 | 每次请求的分级 |
| --- | --- |
| `sfw`（默认） | 普通图片。显式要求 R18 时直接提示。 |
| `r18` | R18 图片。 |
| `mix` | 每次等概率选普通或 R18，同批图片与补图沿用同一分级。 |

「来二份白发色图 r18」在允许 R18 的会话中为本次请求选择 R18，后缀忽略大小写。官方 Agent 的 `alonabot-plugin-setu/get_setu_image` 工具默认可直接发图到当前会话。它接受可选的 `count`（默认 1）和 `tags`（例如 `["白发", "r18"]`），沿用同一会话分级与数量限制。管理员可在 Core 工具策略中要求确认或关闭工具。

## 设置自动撤回

`auto_revoke_scope` 可选 `none`（默认）、`sfw`、`r18` 或 `all`，支持会话 Profile 覆盖。`auto_revoke_delay` 默认 30 秒，设为 `0` 可关闭。范围按本次实际发送的图片分级匹配。

开启后，Adapter 必须支持撤回并返回消息 ID，管理员还需向插件授予对应 Adapter 实例许可。Core 重启后恢复仍未到期的撤回任务，跳过停机期间已到期的任务。

## 本地验证与打包

从源码构建的插件仅支持**组件协议 3.0**。请用 `go.mod` 锁定的 SDK 构建 CLI，并成套升级 Core 和全部组件，不能混用协议 2 的包。

使用与本仓 `go.mod` 匹配的 SDK 与 CLI，运行 `alonabot run .` 后在控制台输入「来份色图」。该命令访问真实图源；离线验证见[开发指南](docs/agent/development.md)。

Linux amd64 打包：`alonabot pack . --target linux/amd64`。维护者发布步骤见[贡献指南](CONTRIBUTING.zh-CN.md#打包与发布)。

## 工程与开发

基于个人模板创建，工程维护方式沿用 RSS 插件。CI 和发行使用 `go.mod` 锁定的 SDK 与配套 CLI。

[使用](docs/agent/usage.md) · [开发](docs/agent/development.md) · [架构](ARCHITECTURE.md) · [规范](docs/agent/coding-standards.md) · [贡献](CONTRIBUTING.zh-CN.md)

## 许可证

本插件采用 [AGPL-3.0](LICENSE)，第三方资源保留各自的许可证与版权声明。
