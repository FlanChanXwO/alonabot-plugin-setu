# Setu plugin coding standards

[简体中文](coding-standards.zh-CN.md) · [Development guide](development.md)

Use the Go version in `go.mod` and format with `gofmt`. Follow the [Google Go Style Guide](https://google.github.io/styleguide/go/) and use the [AlonaBot maintainer standards](https://github.com/AlonaBot/AlonaBot/blob/main/docs/agent/standards/README.md) for framework details.

## Layout and ownership

- Assemble the plugin in root `plugin.go`; use `cmd/<component>/main.go` for the executable. Keep the manifest, configuration schema, and bilingual READMEs at the root. Put usage, development, and release guides in `docs/`.
- Add an `internal/<responsibility>` package only when it owns a distinct concern. The principal source file usually follows the package name. Register a few fixed chat entries in `internal/handler/root.go`; reserve `routes.go` for an actual route table. A one-file plugin need not split its implementation.
- Keep chat, HTTP, RPC, and Agent tool registration separate when present. Shared behavior belongs to its owning package, not forwarding helpers or catch-all packages.
- Keep assets and localization at the paths the packaging process uses. Do not add empty directories or runtime i18n for fixed-language plugins.

## Names, comments, and behavior

- Name packages, fields, and constants by responsibility. Keep constants in the owning package rather than a repository-wide constants hub. Register handlers using typed SDK APIs or regex matchers; use Raw only when those cannot express the contract.
- Write Go documentation comments in Simplified Chinese. Begin exported declarations and named functions and methods with the identifier and describe the responsibility. Separate parameters and returns; put preconditions and extra notes before the returns. Explain fields only when the name and type leave something unclear.
- Validate configuration, command inputs, and external responses at their boundaries. Preserve error chains with `%w` and return partial results with their errors intact. Log at the responsible layer without passing a logger through each call or logging sensitive data. Use a decision table only to clarify multiple independent conditions.
- A structure-only change preserves commands, aliases, defaults, permissions, route IDs, registration order, and stored behavior. Where GORM is used, prefer models and structured clauses. Put necessary hand-written SQL in separate files and migrations under `migrations/` next to the owning store. Do not add a storage layer to a plugin that does not use one.

## CI and verification

- The shared baseline is `gofmt`, `go vet ./...`, `go test -race ./...`, pure Go builds for five targets, and matching-SDK `alonabot check .` and offline `alonabot test .`. Select checks by changed paths; a documentation-only change does not need the full Go suite.
- Reuse integration tests through the public entry point. Report checks that ran, distinguish simulated adapters from live tests, and do not treat a migration PR's CI as evidence for a stacked refactor PR.

## This plugin

`internal/handler/root.go` registers the sole regex directly; `internal/pictures` owns the catalog and downloads. Retain the original Chinese replies without runtime i18n.
