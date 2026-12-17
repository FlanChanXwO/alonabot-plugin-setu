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

## Test and package locally

Source builds require **component protocol 3.0**. Build the CLI from the SDK pinned in `go.mod`. Upgrade Core and all components together; protocol 2 packages cannot run on this Core.

Use the SDK and matching CLI specified by `go.mod`. Run `alonabot run .` and enter “来份色图” in the console. This accesses the live image source; see the [development guide](docs/agent/development.md) for offline checks.

For Linux amd64, run `alonabot pack . --target linux/amd64`. See the [contribution guide](CONTRIBUTING.md#packaging-and-release) for the release workflow.

## Development

Generated from FlanChanXwO/alonabot-plugin-template and organized like the RSS plugin. CI and release builds use the SDK pinned in `go.mod` and its matching CLI.

[Usage](docs/agent/usage.md) · [Development](docs/agent/development.md) · [Architecture](ARCHITECTURE.md) · [Standards](docs/agent/coding-standards.md) · [Contributing](CONTRIBUTING.md)

## License

This plugin is licensed under [AGPL-3.0](LICENSE). Third-party resources retain their respective licenses and copyright notices.
