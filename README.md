[English](README.md) · [简体中文](README.zh-CN.md)

# Setu for AlonaBot

Ask for a random non-R18 illustration by typing a Chinese phrase in chat. The plugin requests original-size images, excludes AI works in its catalog query, and uploads validated image bytes to Core rather than posting an external link.

## Install

For AlonaBot Core **v0.6.0**, package this checkout with its matching CLI and install the archive built for the Core host. For example, for Linux amd64:

```sh
alonabot pack . --target linux/amd64
```

Pass the resulting archive path to `alonabot install --archive <archive>` on the Core host (or import the archive in WebUI). Build for the host’s actual OS/architecture. Installing a prior release may install a different SDK version.

## Usage

| Send in chat | Result |
| --- | --- |
| `来份色图` | One original image. |
| `来3份色图` or `来三份色图` | Three images. Both `二` and `两` mean two. |
| `来11份色图` | A Chinese limit notice, without contacting the image source. |

The entire message must match. No slash prefix, aliases, or tagging syntax are registered; `/setu` does not trigger the plugin.

## Configuration

| Setting | Default | Values and effect |
| --- | --- | --- |
| `max_pictures` | `10` | Integer 1–10; applies to all adapters. |
| `forward_mode` | `off` | On OneBot 11, `off` sends one image chain; `multi` forwards only batches of two or more; `always` forwards even a single image. Other adapters always receive one image chain. |

The plugin requests only missing images, for at most two replacement rounds. A catalog error, or an image server returning HTTP 429 or 5xx, ends the request. Failed delivery triggers one Chinese notice unless the request was canceled.

[Development and offline checks](docs/development.md) · [Architecture](ARCHITECTURE.md) · [Contributing](CONTRIBUTING.md)
