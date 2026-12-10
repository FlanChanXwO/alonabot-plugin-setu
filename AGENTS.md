# Setu 开发约定

公开入口在根包 New；聊天路由由 internal/pictures.Register 装配，取图与校验在 internal/pictures。聊天短语和 Agent 工具共用会话 Profile 分级、数量和标签规则，校验原图后上传，保留回执并按配置登记撤回任务。

按任务读取 [架构](ARCHITECTURE.md)、[编码规范](docs/agent/coding-standards.md)、[开发指南](docs/agent/development.md)、[贡献指南](CONTRIBUTING.zh-CN.md)和[文档索引](docs/agent/index.md)。共享技能由个人模板子模块提供，本仓文档定义实际路径和验证方式。

- 修改使用独立 worktree；提交、推送、发行及部署按本次明确授权执行。
- 注释和内部维护文字用简体中文；日志、错误及 CLI 输出用英文；公开文档中英同步。
- New 每次创建独立状态；注册直接连接具名处理函数；状态、资源和生命周期由对应业务包持有。
- 仅在外部输入边界校验；错误保留原因与部分成功；新依赖先说明必要性并取得批准。
- 主路径集成测试随源码维护；细项验证放忽略的 *_local_test.go。真实平台与模拟端证据分别记录。
- SDK 在 CI 与发布时解析 @latest，CLI 从实际 SDK 模块构建。共享技能更新通过审阅子模块提交完成。
- ADR、spec、计划、凭据、运行数据与临时产物留在本机维护区或忽略路径。
