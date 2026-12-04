# Changelog

## [Unreleased]

### Changed / 变更

- 适配专用回调 Context 与 SDK 分类包，源码依赖固定到 Core 提交 `eb43c618edc2`。 CI 与发布构建使用锁定的 SDK 版本。
- Use dedicated callback Context types and SDK category packages, with source builds pinned to Core commit `eb43c618edc2`. CI and release builds use the locked SDK version.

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
