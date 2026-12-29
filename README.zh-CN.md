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

## 查看今日运势

发送 `jrys`、`/jrys` 或 `/今日运势`，插件会回复一张运势卡片。同一会话、用户和日期的星级、配图及同主题文案保持固定，组件重启后仍可继续查看。日期按 `fortune_timezone` 计算，默认 `Asia/Shanghai`。

卡片使用 h2i 的 Chromium 后端。先运行配套的 h2i 服务，在 Core 的渲染设置中配置插件可访问的地址；具体部署见 [h2i](https://github.com/AlonaBot/htmlrender)。

内置五套主题：蔚蓝档案（`arona`）、终末地（`endfield`）、女神异闻录 5（`persona5`）、我的世界（`minecraft`）和简约（`minimal`）。模板使用 Go `html/template`，保留原版样式、字体与素材。

### 设置个人主题和标签

```text
/运势偏好 查看
/运势偏好 主题 蔚蓝档案
/运势偏好 标签 猫耳 白发
/运势偏好 重置主题
/运势偏好 重置标签
```

个人偏好在同一适配器实例的各会话之间共享。切换主题保留星级和配图；修改标签后保留星级并重新获取配图。重置偏好后沿用会话配置。

| 配置 | 默认值与作用 |
| --- | --- |
| `fortune_enabled` | `true`，可按会话关闭今日运势 |
| `fortune_theme` | `random`，也可选择上述五套固定主题 |
| `fortune_random_themes` | 随机选择前四套主题；当日首次选择后固定 |
| `fortune_tags` | 空，指定运势配图的原始搜索标签 |
| `fortune_content_mode` | `sfw`，也支持 `r18`、`mix`，成人配图要求会话允许 R18 |
| `fortune_allow_user_refresh` | `false`，开启后普通用户可刷新自己在当前会话的运势 |
| `fortune_auto_revoke_scope` | `none`，支持 `sfw`、`r18`、`all`，沿用 `auto_revoke_delay` |

除时区外，上述配置都支持会话 Profile 覆盖。运势配图独立分级；收紧为 SFW 时，已保存的成人配图会要求刷新。渲染或发送失败保留当日结果，具体原因见 Core 日志。

### 刷新运势和 Agent 工具

- `/刷新运势`：刷新自己，默认只有管理员可用；管理员在命令后 At 一位用户，可刷新该用户在当前会话的运势。
- `/刷新本群运势`：群管理员或 Core 管理员清理当前群今天的结果。
- `/刷新全局运势`：Core 管理员清理全局今天的结果。

刷新后，下次查看会重新抽取。官方 Agent 可调用默认允许的 `get_today_fortune`；`refresh_my_fortune`、`refresh_group_fortune` 和 `refresh_all_fortune` 默认要求确认，并沿用相应权限。工具完整名称以 `alonabot-plugin-setu/` 开头。

## 本地验证与打包

本版本使用 AlonaBot SDK v0.8.0 构建，采用**组件协议 3.0**，建议配套使用 Core v0.8.0。从源码构建时，请使用与 `go.mod` 中 SDK 版本匹配的 CLI。从协议 2 升级时，请一起更新 Core 和所有组件。

使用与本仓 `go.mod` 匹配的 SDK 与 CLI，运行 `alonabot run .` 后在控制台输入「来份色图」。该命令访问真实图源；离线验证见[开发指南](docs/agent/development.md)。

Linux amd64 打包：`alonabot pack . --tags setu_external_assets --target linux/amd64`。主题和字体随包放在 `assets/`，由 SDK 定位，h2i 加载。普通 `go build` 保留内嵌资源，并由 SDK 释放到受管目录。维护者发布步骤见[发布指南](docs/agent/releasing.md)。

## 工程与开发

基于个人模板创建，工程维护方式沿用 RSS 插件。CI 和发行使用 `go.mod` 锁定的 SDK 与配套 CLI。

[使用](docs/agent/usage.md) · [开发](docs/agent/development.md) · [架构](ARCHITECTURE.md) · [规范](docs/agent/coding-standards.md) · [贡献](CONTRIBUTING.zh-CN.md)

## 许可证

本插件采用 [AGPL-3.0](LICENSE)，第三方资源保留各自的许可证与版权声明。

五套运势主题、文案和资源移植自 FlanChanXwO 的 [astrbot_plugin_setu](https://github.com/AstrBot-Elementary-School/astrbot_plugin_setu/tree/bb602c6/src/template)（提交 `bb602c6`，AGPL-3.0）。Noto Sans SC 的 [OFL 原文](assets/res/fonts/OFL-NotoSansSC.txt)随资源保留；发行前需核实其他字体的独立授权。
