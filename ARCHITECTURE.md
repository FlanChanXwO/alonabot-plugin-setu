# Setu 架构 / Architecture

本页维护入口、依赖与状态所有者；调整职责或持久化语义时同步更新。This page owns entry points, dependency direction and state ownership.

进程入口 → 根包 New → internal/pictures 的 Register → 业务函数。依赖只向 SDK、标准库和既有依赖流动。The executable calls the public New constructor, which creates an independent plugin and delegates registration to the internal package.

internal/pictures 按注册、消息／命令处理和业务操作分文件；只有实际需要的包。

短语与 Agent 工具共用同一取图和发送流程。插件实例持有 HTTP 客户端与共享下载队列；Core 提供会话配置快照，管理已上传媒体并持久化撤回任务。 Chat phrases and the Agent tool share image retrieval and delivery. The plugin owns its HTTP client and shared download slots. Core owns conversation configuration snapshots, uploaded media, and persisted revocation tasks.

公开入口测试驱动真实 Core 与受管存储；外部服务使用本地 HTTP／Adapter 替身。编译检查依赖，审查检查职责与许可。Public-entry integration tests exercise the real Core and storage; platform fixtures are reported separately from live-platform use.
