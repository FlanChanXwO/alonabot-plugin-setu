# Setu 架构 / Architecture

本页维护入口、依赖与状态所有者；调整职责或持久化语义时同步更新。

## 根入口组装三个业务包

`cmd/alonabot-plugin-setu` → 根包 `New` → 插画、发送、运势注册。

- `internal/illustration`：解析数量和标签，应用取图的会话分级；图源只查询目录和下载原图。短语与图片工具共用插画流程。
- `internal/delivery`：上传整批图片，组织图片链或 OneBot 合并转发，保留发送回执并登记撤回。原持久任务名 `revoke_pictures` 和 JSON 负载保持稳定。
- `internal/fortune`：生成和刷新每日结果，维护个人偏好，执行 Go 模板并通过 SDK 调用 h2i Chromium。聊天与工具共用权限及业务入口。

依赖方向：根包向三个业务包；`illustration` 向 `delivery`；`fortune` 向插画接口与 `delivery`；发送包独立于图源和运势。各包使用 SDK、标准库和既有存储依赖。

## 状态由实际所有者持有

根入口每次创建独立图源与运势状态。同一图源的 HTTP 客户端、下载队列由插画与运势共享。发送使用 Core 受管媒体和持久任务。

主题资源统一放在 `assets/`。发布通过 `setu_external_assets` 标签将资源外置到安装包；普通 Go 构建使用 SDK `component.FromFS`，由 Core 释放资源。运势首次使用时经 `component.PackageDir` 读取同一目录，主题加载结果由本实例持有。渲染通过 `render.Request.Assets` 传递资源，保留原 CSS 引用，字体由 h2i 加载。

运势记录以实例、会话、用户和日期为复合主键；个人偏好以实例、用户为主键。首次建表由 SDK 版本化迁移执行。配图字节、星级、随机主题和各主题文案保存到受管数据库，组件重启后继续使用。

个人运势与偏好按实例用户串行；群／全局刷新与这些操作互斥。HTTP 取图和渲染在数据库事务外执行。切换主题保留配图，修改标签在同一事务内保存偏好并清除相关配图。

## 用实际入口验收

公开入口集成测试使用真实 Core、受管 SQLite 和媒体 RPC；图源、渲染和 Adapter 使用明确标注的替身。浏览器视觉验收另用原 Jinja2 模板与 Go 模板，在同一 h2i Chromium、字体、输入与截图参数下比较完整结果。
