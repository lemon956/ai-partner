# 系统架构与运行边界

本文描述当前代码的组件、数据和运行链路。整体概念、十一种模型能力、十四种用途及扩展边界集中在[框架说明](framework.md)，模型格式配置见[协议接入](model-protocols.md)，操作步骤见[后台配置](admin-configuration.md)。

## 范围与组件

个人单用户、单 Go 后端实例；PostgreSQL 17 + pgvector 保存配置目录、业务数据和任务。PC Web、管理后台与移动客户端分别实现界面，连接同一后端。Node.js 用于前端开发和构建，不是 Go 服务的运行依赖。移动端独立维护 Kotlin 原生 Android 工程与 ArkTS 原生鸿蒙工程。原 uni-app x 工程已退役。

```mermaid
flowchart TB
    PC[PC Web · React] -->|HTTP / SSE / 通话 WebSocket| API
    Admin[独立管理后台 · React] -->|管理 API| API[Go API / 身份校验]
    Native[Android Kotlin] -->|业务 API| API
    API --> Chat[会话与上下文编排]
    API --> Config[配置管理 / 模型目录]
    Chat --> Memory[短期上下文 / 长期记忆召回]
    Chat --> Models[用途绑定 → 模型操作 → 兼容配置 → 驱动]
    Models --> Providers[运营商 / 自托管模型服务]
    Chat --> Tools[工具规划与执行]
    Tools --> Search[搜索 / MCP]
    Tools --> Scheduler[日历 / 提醒 / 通知调度]
    Scheduler --> Connectors[设备日历连接器 / 通知渠道]
    Memory --> DB[(PostgreSQL + pgvector)]
    Config --> DB
    Chat --> DB
    Scheduler --> DB
    Workers[记忆任务 / 向量回填 / 模型异步任务] --> DB
    Workers --> Models
```

前端不持有模型密钥，也不直接调用运营商模型。模型只是执行某项能力的外部依赖；证据校验、记忆写入、日历命令、提醒执行和权限检查由业务代码负责。

## PC 与移动端的边界

| 入口 | 工程与技术 | 职责与产物 |
| --- | --- | --- |
| PC Web `/` | `frontend/`，React / TypeScript | 桌面聊天、记忆、日程、只读用量、本机设置；`frontend/dist/` |
| 管理后台 `/admin/` | `admin/`，React / TypeScript | 协议兼容配置、服务连接、模型操作、用途绑定、服务策略和部署；`admin/dist/` |
| 原生 Android | `android/`，Kotlin / Android SDK | 原生 UI、采集播放、日历、设备会话；不经 WebView 或 uni-app x 打包 |
| 原生鸿蒙 | `harmony/`，ArkTS / ArkUI | 设备会话、通话、Calendar Kit、分享与系统授权，Hvigor 构建 ARM64 HAP |
| 桌面日历连接器 | Go + GNOME/macOS/Windows helper | 在当前用户系统权限下读写日历，不增加浏览器通用系统权限 |

PC 不嵌入移动页面；移动端不嵌入 PC 管理后台。`shared/` 保存契约、能力/用途词汇、日期、音频回合及其他纯业务代码；Kotlin 客户端独立实现同一 API 契约，不直接执行 TypeScript。平台权限和 UI 分开维护。

Go 以 `server.frontend_dir`、`server.admin_dir` 提供 PC 和后台两份静态资源，可用 Compose 一起构建。Android 用 Gradle 独立打包，[鸿蒙客户端](harmony-client.md)使用 Hvigor。旧 `/client/` 返回 410，旧配置的 `server.mobile_dir` 仅在读取时忽略。构建与验收见[部署](deployment.md)与[Android](android-client.md)。

## 模型接入与业务用途

一次模型调用的解析顺序为：用途绑定选择模型和操作 → 合并操作默认值及用途参数 → 取得兼容声明和服务连接 → 驱动发送请求 → 映射并校验返回结果。模型操作可以覆盖连接，一个服务连接不等于固定某种模型协议。

- 能力描述输入/输出，例如文字对话、图片理解、图片生成、文本向量化、候选重排。
- 调用方式描述完整响应、流式响应、双向流、异步轮询或任务回调。
- 兼容声明描述路径、字段、事件、状态映射、默认值和参数表单。
- 驱动负责实际可执行的传输和编解码。新线格式需要新驱动；已有格式的新运营商通常只需配置。
- 用途描述业务目标，例如记忆提取、摘要和工具规划。这三项使用 `chat` 能力，可以独立选模型。

当前源码 34 个驱动，包括原生 HTTP/事件流/WebSocket、gRPC、WebRTC 和通用 JSON/异步任务处理。原生工具调用有独立规范化事件，业务执行器负责授权、幂等和结果回送。Live 会话及 HMAC 任务回调见[说明](live-tools-callbacks.md)。连接可配置静态凭据、OAuth2 客户端凭据、SigV4 或 HMAC；型号、资源、密钥和用途均由管理员配置。支持矩阵见[协议接入](model-protocols.md)。

## 请求与数据闭环

### 文字对话、图片和记忆

1. 校验设备身份、输入和会话；同一会话同时只允许一个回复。
2. 保存用户消息，按消息语义安排记忆意图任务；周期整理按已完成轮次安排。
3. 组装人格、近期原文、会话摘要/状态、相关长期记忆及真实工具结果；受上下文预算约束。
4. 按用途调用文字、图片理解或图片生成操作，通过 SSE 逐步返回文字和图片。
5. 保存最终或中断回复。记忆任务独立核对用户证据并事务提交；回复里声称“记住”不作为成功证据。

长期记忆由证据、置信度、有效时间和版本管理；关键词、可选向量、可选重排及时间系数共同决定召回。衰减只影响优先级，不降低事实置信度。向量命名空间包含有效模型、连接、协议及兼容映射，防止切换后混用。修正、遗忘与来源删除会清理派生数据并使旧任务失效。详见[记忆系统](memory.md)。

### 实时通话与语音消息

实时通话为持续收音 → 流式转文字 → 原有对话/记忆/工具 → 增量语音合成 → 客户端播放。实时识别、合成与聊天模型分别选择，插话会取消旧回合的生成和播放。通话有独立记录，不把整通 PCM 音频录入数据库。

语音消息可以保存可播放音频与转写结果：音频引用随消息保存，字节在 `message_audio`；单独“转写到输入框”和单条朗读属于独立接口，不等同于持久化语音消息。异步转写上传需要暂存时，`model_media` 提供短期、单文件拉取入口，到期清理。

浏览器收音要求安全上下文和实际 API/权限；安全回环 HTTP 可用，局域网 HTTP 禁止录音。原生 Android 通过系统权限使用麦克风；原移动 Web 已退役。详情见[实时通话](realtime-voice.md)和[访问说明](server-access.md)。

### 工具、日历、提醒和通知

规划用途输出结构化工具计划；Go 根据用户请求、允许列表、参数、版本和时区执行，并记录 `tool_runs`。搜索结果与外部文档作为不可信资料参与回答，不扩大权限。

日历写入通过后端设备命令或已授权的外部工具完成；连接器回执决定实际同步状态。定时安排统一写为系统日历日程与原生闹铃，后端不另建独立提醒；其他生活事件关心、费用提示仍可生成应用消息及外部发件箱。已经提交和设备实际弹出通知是不同状态。

模型兼容配置不替代工具连接器。搜索内置协议、MCP Streamable HTTP、系统日历与 Web Push/Webhook 各有已实现执行路径；任意工具协议、通用工作流编辑器和系统时钟 App 闹钟不在当前实现范围。详见[工具与提醒](tools-and-reminders.md)。

## 配置来源与持久化

| 领域 | 主要结构或表 | 责任 |
| --- | --- | --- |
| 文件配置 | YAML + ConfigManager | 人格、记忆策略、工具/通知、运行参数、密钥；校验后原子替换，文件权限 0600 |
| 模型目录 | `protocol_compatibilities`、`model_endpoints`、`models`、`model_bindings` | 兼容声明、连接、操作、用途；事务和目录版本检查 |
| 会话与媒体 | `conversations`、`messages`、`message_audio` | 消息、通话元数据、图片和可播放语音 |
| 记忆 | `memories`、`memory_evidence`、`memory_embeddings`、`memory_recalls`、`memory_clock` | 原文证据、版本、派生向量、召回解释和任务失效时钟 |
| 模型后台任务 | `jobs`、`model_tasks`、`model_media` | 记忆整理/向量回填，以及独立的供应商异步任务和媒体暂存 |
| 工具和调度 | `tool_runs`、`calendar_events`、`reminders`、`reminder_occurrences`、`device_commands` | 实际执行与状态；不依赖聊天连接常驻 |
| 通知与事件 | `notifications`、`notification_outbox`、`push_subscriptions`、`event_subscriptions`、`received_events` | 回执、幂等键、事件来源与重试 |
| 身份与诊断 | `auth_sessions`、`model_checks`、`purpose_checks`、`purpose_binding_versions`、`model_usage` | 会话类型、独立模型/用途验证、用途修订号、真实调用用量 |

非空环境变量覆盖对应 YAML 项。模型目录首次可由 YAML 初始化，已有库通过显式导入更新；重载文件不覆盖数据库模型目录。导出 YAML 合并当前目录并脱敏。文件与目录版本独立，不进行无版本的自动双向同步。

实际密钥留在环境变量或受保护 YAML，目录只保存引用。普通客户端偏好保存在设备上，不等于服务配置；修改字号不应写入模型目录或后台策略。

## 任务、并发和恢复

数据库迁移嵌入 Go 二进制，当前版本 **18**，由事务 advisory lock 串行执行。1–9 涵盖基础聊天、记忆、工具、会话、预设和管理身份；10 增加通话记录，11 增加语音消息，12 增加异步模型任务和媒体暂存，13 增加协议兼容配置表，14 增加模型任务回调，15 增加用途独立验证/绑定修订与完整回复音频存储上限，16 增加消息文件附件及持久化视频生成关联；17 停用历史用户提醒与未发送队列，保留历史，转为仅系统日历执行；18 增加机器人会话归属和人物快照。

记忆任务使用 `FOR UPDATE SKIP LOCKED` 领取，意图/即时任务有独立通道；原有 running 任务在单实例重启时恢复。周期游标、证据、内容版本与 epoch 使重复、旧批次和遗忘后的任务不能重新写回旧事实。

供应商异步任务保存完整模型、连接和兼容声明快照及远端 ID，配置随后变化不改写在途任务的查询格式。客户端指定 ID 与服务端分配 ID 的提交恢复策略不同；未知服务端 ID 时不能盲目重提。调度/通知另有版本、幂等和租约，不能把所有任务当成一种通用状态机。

同会话的回复互斥、活动取消和通话连接在进程内维护，当前不支持多个后端实例同时接管。扩展多实例前须补充跨实例互斥、取消传播和任务接管策略。

## 身份、访问与权限

根访问令牌用于个人部署入口。普通浏览器/设备会话调用业务 API，管理会话调用配置 API；`partner_session` 与 `partner_admin_session` 分开。标头 `X-Partner-Client: admin` 仅选择凭据，不授予管理权限。原生设备凭据绑定服务地址并可撤销；模型密钥不下发。

Go 同源提供网页，也可由 Caddy/Nginx 代理；HTTP/SSE、WebSocket 和通知分别配置所需转发。后台可配置网关并发布，端口映射、DNS 和进程环境由部署层管理。安全上下文不会替浏览器获得系统日历权限；需相应原生桥接/连接器和本人系统授权。

## API 领域索引

| 领域 | 主要入口 |
| --- | --- |
| 服务状态与身份 | `/api/health`、业务/管理会话接口、`/api/capabilities` |
| 文件配置 | `/api/admin/config`、`/reload`、`/export` |
| 模型接入 | `/api/admin/catalog`、`/import`、`/api/admin/protocols`、`/api/admin/service-presets` |
| 模型测试与任务 | `/api/admin/models/{id}/test`、`/api/admin/model-tasks` 及状态/取消 |
| 对话与媒体 | `/api/conversations`、消息/取消接口、`/api/voice/transcriptions`、`/api/voice/speech` |
| 实时通话 | `/api/voice/sessions`、`/api/voice/realtime`；一次性票据连接 WebSocket |
| 记忆 | `/api/memories`、召回解释、会话 memory-state、memory-jobs |
| 日历、提醒与通知 | 对应业务列表/编辑接口、设备命令与回执、外部事件入口 |
| 用量与业务导出 | `/api/usage`、`/api/export` |

API 契约和用户界面命名可分别演进。内部 ID 保持兼容，界面按能力、用途和状态解释，不以商品档位创建新能力。

## 开源与可重复部署

服务地址、模型、密钥引用、前端目录、网关与证书入口通过配置表达，不把开发机 IP 或临时目录作为通用默认值。镜像构建、初始化、迁移、备份与升级按项目部署文档重复执行；证书准备、分发和状态由产品流程提供，系统要求本人确认的安装、信任或权限步骤保留为明确操作。模型兼容配置可导入导出，不依赖一次性浏览器修改云控制台才能重建软件配置。

## 代码入口与验收

| 范围 | 入口 |
| --- | --- |
| 概念与前端名称 | `shared/contracts.ts`、`shared/model-framework.ts` |
| 协议执行 | `protocol_registry.go`、`protocol_compatibility.go`、`protocol_transform.go` |
| 目录与配置 | `catalog.go`、`config_file.go`、`types.go` |
| 对话与记忆 | `server.go`、`memory*.go` |
| 工具与提醒 | `tools.go`、`calendar.go`、`reminders.go`、`notification_worker.go` |
| 语音与模型任务 | `voice*.go`、`model_tasks.go`、`model_task_runner.go` |
| 部署与客户端 | `compose.yaml`、`deploy/`、`frontend/`、`admin/`、`android/`、`connectors/` |

相对 Go 文件均位于 `backend/internal/companion/`。详细代码目录可从仓库浏览，不把静态文档当作完整 OpenAPI 规范。

配置通过、模拟上游通过、真实云服务通过与真机通过是不同层级。已实现可配置 gRPC、Realtime WebRTC 和七种能力的异步任务/签名回调；这些本地验证不自动等于真实云服务验收。视频业务入口、知识图谱、任意工具协议编辑器和完整多实例部署不在已有实现中。原生麦克风、日历、推送和后台行为按设备验收，历史报告不自动转成当前通过。测试用例与证据见[测试入口](testing/README.md)。

## 客户端隐私与多机器人

Android 集中管理隐私访问；每轮报告有界权限状态，规划器可请求同设备、同用户消息绑定的授权按钮，服务器不授予操作系统权限。各机器人通过 conversations.companion_id 及人物快照区分短期上下文与记录，共享个人长期记忆。默认角色仍由后台维护，审核添加其他角色不切换默认。详见[隐私与机器人](privacy-and-companions.md)。
