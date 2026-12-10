# Setu 架构 / Architecture

`cmd/alonabot-plugin-setu` → `plugin.New` → `handler.Register` → `request.Handler` → `pictures.Source`

- **注册 / Routing**：每次构建插件只注册一个公开的聊天正则（ID：`setu`），不注册斜杠命令。Each plugin instance registers one public full-message regex, not a slash command.
- **请求处理 / Delivery**：`internal/handler/request` 解析数量、读取当前配置，通过 SDK 上传原图，并在普通消息链和 OneBot 11 合并转发之间选择。The request handler validates the count, uploads managed images, and selects direct or forwarded delivery.
- **图源 / Image source**：`internal/pictures` 持有实例独享的 HTTP 客户端与容量为 3 的下载队列，校验分级、地址和内容，按缺额补图；成功时保持候选顺序。The source owns an instance-local HTTP client and three download slots. It filters the catalog, validates original images, and fills missing slots without changing the order of successful candidates.

插件不维护数据库。集成测试通过公开入口运行真实 Core 和媒体 RPC；图源、图片和适配器均使用本地夹具，不证明真实平台投递。
The plugin has no database. Integration tests exercise Core and its media API with local HTTP and adapter fixtures, not live delivery.
