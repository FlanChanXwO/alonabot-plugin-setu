# AlonaBot Setu Plugin

[简体中文](README.zh-CN.md)

Send “来份色图” in chat for one random SFW illustration at its original size by default. “来三张猫耳瑟图” requests three pictures tagged 猫耳. “来二份猫耳、白发色图” requests two with both tags. Counts accept Arabic numerals and Chinese numerals from 一 to 十, including 两. Separate tags with spaces or commas, including ， and 、. These phrases replace `/setu`.

## Set the per-request limit

`max_pictures` defaults to `10` and accepts integers from 1 to 10. Set it to `3`, for example, to allow “来三份色图”. “来四份色图” reports the limit without contacting the image source. This setting applies to every adapter and delivery mode.

## Choose how OneBot 11 sends pictures

Set `forward_mode` in the AlonaBot plugin configuration:

| Value | OneBot 11 delivery |
| --- | --- |
| `off` (default) | One image chain |
| `multi` | Direct for one image; merged forward for several |
| `always` | Merged forward even for one image |

Other adapters always receive one image chain. The plugin validates originals before sending and requests only the missing images, for up to two replacement rounds. An upstream 5xx ends the request immediately. If delivery fails, the plugin replies once in the current language.

## Choose a conversation rating

Set `content_mode` in the plugin configuration or override it in the AlonaBot conversation Profile.

| Value | Rating for each request |
| --- | --- |
| `sfw` (default) | SFW images. An explicit R18 request is rejected before contacting the source. |
| `r18` | R18 images. |
| `mix` | An equal chance of SFW or R18 per request. The entire batch and its replacements use the selected rating. |

Append `r18` as in “来二份白发色图 r18” to select R18 for this request in a conversation that allows it. The marker is case-insensitive. The official Agent's `alonabot-plugin-setu/get_setu_image` tool sends directly to the current conversation by default. It accepts optional `count` (default 1) and `tags` (for example `["白发", "r18"]`) and uses the same conversation rating and count limit. Administrators can require confirmation or disable it in Core tool policy.

## Revoke sent pictures automatically

Choose `none` (default), `sfw`, `r18`, or `all` for `auto_revoke_scope`. A conversation Profile can override it. `auto_revoke_delay` defaults to 30 seconds, and `0` disables revocation. The scope applies to the actual rating sent.

The adapter must support deletion and return message IDs. Grant the plugin permission to use the relevant adapter instance. Core restores revocation tasks that are still pending after a restart and skips tasks that became due while Core was offline.

## View today's fortune

Send `jrys`, `/jrys`, or `/今日运势` for a fortune card. Stars, illustration, and text within the same theme stay fixed for each conversation, user, and date, including after a component restart. `fortune_timezone` defaults to `Asia/Shanghai`.

Cards use the h2i Chromium backend. Run a matching h2i service and configure its plugin-accessible address in Core's rendering settings. See [h2i](https://github.com/AlonaBot/htmlrender) for deployment.

Five themes are included: Blue Archive (`arona`), Endfield (`endfield`), Persona 5 (`persona5`), Minecraft (`minecraft`), and Minimal (`minimal`). Go `html/template` files preserve the original styling, fonts, and assets.

### Choose a personal theme and tags

```text
/运势偏好 查看
/运势偏好 主题 蔚蓝档案
/运势偏好 标签 猫耳 白发
/运势偏好 重置主题
/运势偏好 重置标签
```

Preferences are shared across conversations on the same adapter instance. A theme change keeps stars and the illustration. A tag change keeps stars and fetches another illustration. Resetting a preference restores the conversation setting.

| Setting | Default and behavior |
| --- | --- |
| `fortune_enabled` | `true`; enables daily fortune in the conversation |
| `fortune_theme` | `random`, or one of the five fixed themes |
| `fortune_random_themes` | The first four themes; the first random choice stays fixed for that day |
| `fortune_tags` | Empty; raw search tags for fortune illustrations |
| `fortune_content_mode` | `sfw`, with `r18` and `mix` available in conversations allowing R18 |
| `fortune_allow_user_refresh` | `false`; permits ordinary users to refresh their own fortune in the current conversation when enabled |
| `fortune_auto_revoke_scope` | `none`, `sfw`, `r18`, or `all`; uses `auto_revoke_delay` |

All listed settings support conversation Profile overrides; the timezone is global. Fortune illustrations have their own rating setting. Tightening it to SFW blocks a saved adult illustration until refreshed. Rendering or delivery failures preserve the daily record; the cause is written to the Core log.

### Refresh and Agent tools

- `/刷新运势`: refresh your own fortune, restricted to administrators by default. Administrators can mention one user after the command to refresh that user's fortune in the current conversation.
- `/刷新本群运势`: chat or Core administrators clear today's results in the current group.
- `/刷新全局运势`: Core administrators clear all today's results.

The next view after a refresh draws a new result. The official Agent can call `get_today_fortune` directly by default. `refresh_my_fortune`, `refresh_group_fortune`, and `refresh_all_fortune` require confirmation by default and enforce the same permissions. Full tool names start with `alonabot-plugin-setu/`.

## Test and package locally

This release was built with AlonaBot SDK v0.8.0 and uses **component protocol 3.0**. We recommend Core v0.8.0. For source builds, use the CLI matching the SDK in `go.mod`. When migrating from protocol 2, upgrade Core and all components together.

Use the SDK and matching CLI specified by `go.mod`. Run `alonabot run .` and enter “来份色图” in the console. This accesses the live image source; see the [development guide](docs/agent/development.md) for offline checks.

For Linux amd64, run `alonabot pack . --tags setu_external_assets --target linux/amd64`. Themes and fonts ship in `assets/`, located by the SDK and loaded by h2i. Ordinary `go build` retains embedded resources, which the SDK extracts into a managed directory. See the [release guide](docs/agent/releasing.md) for the release workflow.

## Development

Generated from FlanChanXwO/alonabot-plugin-template and organized like the RSS plugin. CI and release builds use the SDK pinned in `go.mod` and its matching CLI.

[Usage](docs/agent/usage.md) · [Development](docs/agent/development.md) · [Architecture](ARCHITECTURE.md) · [Standards](docs/agent/coding-standards.md) · [Contributing](CONTRIBUTING.md)

## License

This plugin is licensed under [AGPL-3.0](LICENSE). Third-party resources retain their respective licenses and copyright notices.

The five fortune themes, text, and assets come from FlanChanXwO's [astrbot_plugin_setu](https://github.com/AstrBot-Elementary-School/astrbot_plugin_setu/tree/bb602c6/src/template), commit `bb602c6`, licensed under AGPL-3.0. The [Noto Sans SC OFL notice](assets/res/fonts/OFL-NotoSansSC.txt) is included; verify separate licensing for the other fonts before distribution.
