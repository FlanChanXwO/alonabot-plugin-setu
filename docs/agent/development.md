# 开发 Setu

使用 asdf 管理 Go 1.27.5。克隆时初始化个人模板子模块：

```fish
git clone --recurse-submodules https://github.com/FlanChanXwO/alonabot-plugin-setu.git
cd alonabot-plugin-setu
go mod download github.com/AlonaBot/AlonaBot
set -l sdk (go list -m -f '{{.Dir}}' github.com/AlonaBot/AlonaBot)
env GOTOOLCHAIN=(go env GOVERSION) go -C "$sdk" install ./cmd/alonabot
alonabot run . --tags setu_external_assets --data-dir ./data
```

已有检出执行 git submodule update --init --recursive。共享技能由 .shared/plugin-template 固定模板提交，.agents/skills 通过相对软链接引用。更新时审阅并提交子模块引用；CI 自动初始化。

```fish
go build ./...
go vet ./...
go test -race ./...
golangci-lint run
alonabot check .
alonabot test .
alonabot check . --tags setu_external_assets
env GOFLAGS=-tags=setu_external_assets alonabot test .
```

根入口集成测试守住公开行为与持久状态，细项测试放在忽略的 *_local_test.go；五平台构建由 CI 执行。共享 SDK 的间接依赖随 go mod tidy 维护。实际平台联调需要独立测试账号。

## SDK 与质量门禁

CI 与发布使用 `go.mod` 锁定的 SDK 和配套 CLI，避免自动降级到不兼容的组件协议。[Component quality](../../.github/workflows/ci.yml) 在 PR 中检查仓库范围和空白，涉及组件时运行 gofmt、lint、构建和单测。手动运行时追加注释检查、vet、竞态测试、五平台构建、组件声明检查和离线加载。既有 Dependabot 继续维护依赖更新。

## 验证运势模板

运势模板在 `assets/fortune/<主题>/`，字体在 `assets/res/fonts/`。模板元数据用 `template.json`，内容用 `index.gohtml`、`index.css` 和 `text.json`。SDK `component.PackageDir` 定位受管资产，`render.Request.Assets` 传递资源，h2i 加载相对路径引用。

发布与 CLI 开发使用 `setu_external_assets` 标签，资源随安装包分发。普通 `go build` 通过 `component.FromFS` 提供同一份工程资源，由 SDK 释放；两种模式共用运势资源读取路径。单独使用带标签的二进制时，需要按组件安装包部署完整 `assets/`。

视觉验收将原版 Jinja2 与 Go 模板填入相同用户名、日期、星级、文案和配图，使用同一 h2i Chromium、字体、视口与透明背景，逐张检查完整图片。模板修改后检查五套主题的换行、裁切和装饰位置。

运势的保存、刷新权限和分级收紧由根入口集成测试守住，偏好、工具和卡片渲染等细项留在本地 `fortune_local_test.go`。实际卡片渲染和真实平台发送分别记录。来源和字体许可见 [README 许可证](../../README.zh-CN.md#许可证)。
