# 打包与发布自己的插件

按[开发指南](development.md)准备环境后，验证并生成本地归档：

```fish
go build ./...
go vet ./...
go test ./...
alonabot check .
alonabot test .
alonabot pack . --tags setu_external_assets --target linux/amd64 --out bin
```

模板支持 linux/amd64、linux/arm64、darwin/amd64、darwin/arm64、windows/amd64。归档包含插件声明、可执行文件、`assets/` 资源与 `LICENSE`。发布标签让资源保持外置，普通 Go 构建保留内嵌资源。保持版权人和年份准确。

## 准备版本

1. 完成[改名清单](development.md)，尤其是 `plugin.yaml` 身份和 `source: github.com/<owner>/<repo>`。
2. 设置 `plugin.yaml` 版本，初始示例为 `0.1.0`。添加对应的 `changelog/<版本>/en-US.md`、`zh-CN.md`，记录实际变更；首次发布前替换示例条目。先写一个版本标题，再写变更分类标题。遵循 [Core 更新日志约定](https://github.com/AlonaBot/AlonaBot/blob/main/changelog/README.zh-CN.md)，PR 链接放条目末尾，有用户操作要求时写明。
3. 按[贡献流程](../../CONTRIBUTING.zh-CN.md)审阅并合并。启用 GitHub Actions，允许 Release job 写入仓库内容。
4. 获维护者授权后，在发行 commit 创建并推送匹配标签：

```fish
git tag v0.1.0
git push origin v0.1.0
```

## 自动发布

推送 `v*` 标签触发[发布工作流](../../.github/workflows/release.yml)。工作流用 [release.sh](../../scripts/release.sh) 的 `--prepare-only` 模式校验版本、来源和双语 changelog，生成 `dist/notes.md`。随后使用 `go.mod` 锁定的 SDK 构建 CLI，运行测试和声明检查。共享动作打包并核验五个平台的归档与二进制，在隔离的 Core 中安装并启用本机包，成功后自动发布。打包时通过 `GOFLAGS=-tags=setu_external_assets` 保持资源外置。

本地打包省略 `--prepare-only`。

```fish
bash scripts/release.sh v0.1.0 FlanChanXwO/alonabot-plugin-setu
```

脚本重建 `dist/`，打包五个目标。`dist/notes.md` 分为 `## English` 与 `## 简体中文`，跳过首个版本标题，将分类统一为 `###` 并保留 fenced code。源码下载由 GitHub 提供。

重试失败发行前，先读取首个错误并解决原因。

通用安装与组件开发见[文档站](https://alonabot.github.io/)。跨组件改动与 Core 维护者协调，并纳入对应整合验证。
