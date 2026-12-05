# Changelog

## [Unreleased]

### Changed / 变更

- 适配专用回调 Context 与 SDK 分类包。 CI 与发布构建继续通过 `go get github.com/AlonaBot/AlonaBot@latest` 选择最新发布的 SDK。
- Use dedicated callback Context types and SDK category packages. CI and release builds continue selecting the latest published SDK with `go get github.com/AlonaBot/AlonaBot@latest`.

## [0.2.3]

- Preserve the AstrBot logo animation in a smaller WebP for plugin-store listing.


## [0.2.2]

- Resolve the latest AlonaBot SDK for CI and release builds.


## [0.2.1]

- Add a configurable per-request picture limit with a Chinese notice for requests above it.

## [0.2.0]

- Replace the `/setu` command with Chinese chat phrases for one to ten non-R18 illustrations.
- Add OneBot 11 merged-forward modes for multiple images or all requests.
- Validate original images, replace unusable results, and use a bounded download queue for batches.
