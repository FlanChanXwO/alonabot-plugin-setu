English · [简体中文](README.zh-CN.md)

# Setu for AlonaBot

<a href="https://hits.sh/github.com/FlanChanXwO/alonabot-plugin-setu/"><img src="https://hits.sh/github.com/FlanChanXwO/alonabot-plugin-setu.svg?style=flat-square&amp;label=Views&amp;color=22B8CF" alt="Views"></a>

Send `来份色图` in chat to get a random illustration at its original size. The catalog query excludes R18 and AI-generated works; replies contain images, not external links.

## Install

Build for the Core host with the **AlonaBot v0.6.0** CLI. For Linux amd64:

```sh
alonabot pack . --target linux/amd64
```

On the Core host, run `alonabot install --archive <archive>` or import the generated archive in WebUI.

## Usage

| Send in chat | Result |
| --- | --- |
| `来份色图` | One original image. |
| `来3份色图` or `来三份色图` | Three images. Both `二` and `两` mean two. |
| `来11份色图` | A Chinese limit notice, without contacting the image source. |

Send the phrase as the whole message, without a slash prefix. `/setu` is not a command.

## Configuration

| Setting | Default | Values and effect |
| --- | --- | --- |
| `max_pictures` | `10` | Integer 1–10; applies to all adapters. |
| `forward_mode` | `off` | On OneBot 11, `off` sends one image chain; `multi` forwards only batches of two or more; `always` forwards even a single image. Other adapters always receive one image chain. |

[Configuration schema](plugin_config_schema.json) · [Architecture](ARCHITECTURE.md) · [Development and offline checks](docs/development.md) · [Contributing](CONTRIBUTING.md)
