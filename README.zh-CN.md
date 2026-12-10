[English](README.md) · 简体中文

# AlonaBot Setu 插件

<p align="center">
  <a href="https://github.com/FlanChanXwO/alonabot-plugin-setu/actions/workflows/ci.yml"><img src="https://github.com/FlanChanXwO/alonabot-plugin-setu/actions/workflows/ci.yml/badge.svg?branch=main" alt="Quality gate"></a>
  <a href="LICENSE"><img src="https://img.shields.io/badge/License-MIT-blue?style=flat-square" alt="MIT"></a>
  <a href="go.mod"><img src="https://img.shields.io/badge/Go-1.27.3-00ADD8?style=flat-square&amp;logo=go&amp;logoColor=white" alt="Go 1.27.3"></a>
  <a href="#安装"><img src="https://img.shields.io/badge/AlonaBot-v0.6.0-22B8CF?style=flat-square" alt="AlonaBot Core v0.6.0"></a>
  <a href="https://hits.sh/github.com/FlanChanXwO/alonabot-plugin-setu/"><img src="https://hits.sh/github.com/FlanChanXwO/alonabot-plugin-setu.svg?style=flat-square&amp;label=Views&amp;color=22B8CF" alt="Views"></a>
</p>

发送 `来份色图` 即可获取随机插画原图。图源查询排除 R18 和 AI 作品，插件发送图片而非外链。

## 安装

用与 **AlonaBot Core v0.6.0** 匹配的 CLI 为 Core 主机打包。以 Linux amd64 为例：

```sh
alonabot pack . --target linux/amd64
```

在 Core 主机执行 `alonabot install --archive <归档路径>`，或在 WebUI 导入生成的归档。

## 用法

| 发送到聊天的文本 | 效果 |
| --- | --- |
| `来份色图` | 一张原图。 |
| `来3份色图` 或 `来三份色图` | 三张原图；两张可以写「二」或「两」。 |
| `来11份色图` | 提示可请求的范围，不访问图源。 |

整条消息必须匹配，不需要 `/` 前缀；`/setu` 不会触发。

## 配置

| 配置项 | 默认值 | 取值与效果 |
| --- | --- | --- |
| `max_pictures` | `10` | 整数 1～10，约束所有适配器的单次请求张数。 |
| `forward_mode` | `off` | OneBot 11：`off` 用一条图片消息链；`multi` 仅多图合并转发；`always` 单图也合并转发。其他适配器始终发送一条图片消息链。 |

[配置字段](plugin_config_schema.json) · [架构](ARCHITECTURE.md) · [开发与离线验证](docs/development.zh-CN.md) · [贡献指南](CONTRIBUTING.zh-CN.md)
