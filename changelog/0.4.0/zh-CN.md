# 0.4.0 - 2026-12-24

**需要 Core 0.7。** 请将 Core 和全部组件一起升级，旧版 Core 无法加载本版本。已有的配置、会话 Profile 覆盖和取图命令继续可用。

## 新增

- 新增今日运势、个人主题和标签偏好，以及本人、指定用户、群和全局刷新。官方 Agent 可以查看运势，刷新工具默认要求确认，群和全局刷新工具仅限相应管理员（[#8](https://github.com/FlanChanXwO/alonabot-plugin-setu/pull/8)）。
- 运势按会话、用户和日期保存星级、配图和主题文案，组件重启后结果不变。配图分级、时区和会话 Profile 覆盖可单独设置（[#8](https://github.com/FlanChanXwO/alonabot-plugin-setu/pull/8)）。
- 提供蔚蓝档案、终末地、女神异闻录 5、我的世界和简约五套主题，需要配置 h2i 服务（[#8](https://github.com/FlanChanXwO/alonabot-plugin-setu/pull/8)）。

## 变更

- 插件改用 AlonaBot 0.7 的 SDK 和组件协议 3.0（[#9](https://github.com/FlanChanXwO/alonabot-plugin-setu/pull/9)、[#10](https://github.com/FlanChanXwO/alonabot-plugin-setu/pull/10)）。
- 插件与贡献采用 AGPL-3.0，保留移植来源和第三方版权说明。
- 发布包将主题和字体放在 `assets/`，普通 Go 构建仍内嵌这些资源。
