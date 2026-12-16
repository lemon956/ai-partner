# 文档入口

[网站](https://lemon956.github.io/ai-partner/) · [快速开始](quickstart.md) · [工作原理](principles.md) · [发布与维护](publishing.md)

## 配置指南

[安装与登录](quickstart.md) → [接通第一个模型](admin-configuration.md) → [设置机器人](companion-biographies.md)。按需开启[记忆](memory-settings.md)、[通话](realtime-voice.md)、[联网](web-search.md)和[模型路由](model-routers.md)。

## 工作原理

[一次回答的流程](principles.md) · [模型选择](routing-principles.md) · [记忆召回](memory.md) · [语音链路](voice-principles.md) · [搜索来源](search-principles.md)

## 开发与参考

[开发与测试](development.md) · [后台字段参考](admin-reference.md)

### 更多专题

| 目标 | 阅读顺序 |
| --- | --- |
| 理解整体框架 | [框架概念](framework.md) → [系统架构](architecture.md) → [后台配置](admin-configuration.md) |
| 部署并开始使用 | [镜像安装](quickstart.md)或[源码构建](deployment.md) → [服务访问](server-access.md) → [后台配置](admin-configuration.md) |
| 接入模型或自托管服务 | [能力与用途](framework.md#模型能力按输入和输出区分) → [协议接入](model-protocols.md) → [兼容配置 YAML](../config/protocol-compatibilities.example.yaml) |
| 批量导入模型或建立角色背景 | [火山模型探测](ark-model-discovery.md) / [人物生平库](companion-biographies.md) |
| 按请求选择模型 | [模型路由使用说明](model-routers.md) · [全局策略样例](design/global-routing.example.yaml) · [独立路由样例](design/router-models.example.yaml) · [设计与后续规划](design/router-models.md) |
| 理解记忆与 RAG | [记忆系统](memory.md) → [记忆实验室](memory-lab.md) → [900 题综合报告](testing/memory-exam-20261215.md) → [中文记忆评测与论文依据](testing/memory-benchmark-20261214.md) → [多路召回验收](testing/memory-fusion-20261215.md) → [0.8.6 记忆验收](testing/memory-p0-20261214.md) → [架构中的请求闭环](architecture.md#请求与数据闭环) → [记忆闭环验收](testing/memory-closure-report-20261204.md) |
| 联网搜索与网页读取 | [浏览器、搜索策略和可选 API](web-search.md) |
| 接入日历或提醒 | [工具与系统日历](tools-and-reminders.md) → [MCP](mcp-presets.md) → [本地日历连接器](calendar-connectors.md) |
| 配置图片、音频与视频附件 | [聊天媒体与视频](chat-media.md) → [环境音与插话策略](voice-interruption.md) |
| 配置语音与实时通话 | [能力/调用方式](framework.md) → [实时通话](realtime-voice.md) → [HTTPS 与访问](server-access.md) |
| 管理设备隐私、机器人与语音状态 | [隐私与机器人](privacy-and-companions.md) |
| 安装移动客户端 | [下载 Android APK](https://github.com/lemon956/ai-partner/releases/download/android-v0.8.8/partner-android.apk) / [Android 连接](android-client.md) / [鸿蒙签名与打包图解](harmony-client.md) / [移动端维护范围](client.md) |
| 查看当前验证范围 | [测试入口与思维导图](testing/README.md) → 对应专项报告和逐例证据 |

## 文档职责

| 文档 | 负责内容 |
| --- | --- |
| `framework.md` | 统一概念、十一种模型能力、十四种用途、调用方式、命名、扩展边界 |
| `architecture.md` | 组件职责、跨端边界、数据、身份、任务和恢复；当前数据库版本 |
| `model-protocols.md` | 驱动与兼容声明字段、映射语法、已支持矩阵、异步模型任务 |
| `admin-configuration.md` | 页面对应关系、保存范围、配置步骤、测试与导入导出 |
| `memory.md` | 短长期记忆、语义/周期更新、证据、置信度、时间衰减、召回、修正与遗忘 |
| `tools-and-reminders.md` | 工具规划/执行、搜索、系统日历、其他消息及送达边界 |
| `deployment.md`、`server-access.md`、`gateway.md`、`lan-https.md` | 构建启动、网络入口、HTTPS、证书与网关配置 |
| `android-client.md`、`client.md`、`calendar-connectors.md` | 各平台工程、构建和系统集成边界 |
| `services.md`、`volcengine.md`、`model-evaluation.md` | 可选外部服务与供应商专项配置/选型证据，不定义基础能力 |
| `testing/` | 版本化测试用例、思维导图、执行报告和证据 |
| `design/` | 界面设计依据和实施范围，不替代产品或平台验收 |

## 术语约定

- 能力描述输入/输出；用途描述业务目标；调用方式描述请求生命周期。
- 驱动实现线格式；兼容配置声明格式差异；服务连接保存地址和鉴权；模型操作组合这些配置。
- 记忆、RAG、工具执行、提醒调度和系统权限是业务链路，不是供应商型号或单个协议。
- “模型目录”统一指兼容配置、连接、模型/操作及用途绑定；旧文档中的“模型库”“功能模型分配”在维护指南中改用这些具体术语。
- 未配置、已关闭、待验证、测试失败、排队、已同步、已投递分别表达实际状态，不把它们写成同一种“可用”。

## 配置示例

- [完整部署配置](../config/partner.example.yaml)：服务参数、人格、记忆、工具与通知。
- [多能力模型配置](../config/protocols.example.yaml)：模型操作与用途独立配置。
- [自定义兼容配置](../config/protocol-compatibilities.example.yaml)：JSON 映射、自托管识别及服务端任务 ID。

示例地址、型号和资源不是账号授权或免费额度保证。密钥填写在本机环境变量或受保护配置中，不放进文档、前端或测试报告。
