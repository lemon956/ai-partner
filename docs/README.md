# 栖伴文档

[官网](https://lemon956.github.io/ai-partner/) · [快速开始](quickstart.md) · [和栖伴过一天](companion.md)

## 先聊起来

1. 用[镜像安装](quickstart.md)或[从源码部署](deployment.md)启动服务。
2. 在管理后台打开[模型接入](admin-configuration.md)，选择手动接入或火山方舟导入。
3. [给伙伴起名字、选风格](companion-biographies.md)，在网页或手机开始对话。

| 想做什么 | 去哪里看 |
| --- | --- |
| 在浏览器里聊 | [Web 客户端](web-client.md) |
| 在手机上聊 | [Android 安装](android-client.md) · [鸿蒙签名与打包](harmony-client.md) · [隐私与权限](privacy-and-companions.md) |
| 记住近况和约定 | [配置记忆](memory-settings.md) · [记忆评测](memory-lab.md) |
| 打电话、发图片和语音 | [实时通话](realtime-voice.md) · [3D 通话形象](call-avatar.md) · [聊天媒体](chat-media.md) |
| 用系统日历提醒 | [日程和生活事件](tools-and-reminders.md) · [日历连接器](calendar-connectors.md) |
| 接入外部工具 | [联网搜索](web-search.md) · [MCP 工具](mcp-presets.md) · [地图](map-sources.md) |
| 查看费用和设置提醒 | [用量与预算](usage-budget.md) · [价格来源与计费规则](design/model-pricing.md) |
| 设置模型和备用服务 | [模型路由](model-routers.md) · [后台字段](admin-reference.md) · [外部服务](services.md) |
| 查看一次请求 | [链路追踪](agent-tracing.md) · [模型测试](model-evaluation.md) |
| 让设备连上服务 | [局域网访问](deployment.md#局域网访问) · [HTTPS 引导](lan-https.md) · [网关配置](gateway.md) |

## 工作原理

[系统架构](principles.md) · [记忆系统](memory.md) · [记忆评测](memory-lab.md) · [工具执行](tools-and-reminders.md) · [实时通话](voice-principles.md)

## 开发与维护

[开发与测试](development.md) · [镜像、安装包和网站发布](publishing.md) · [备份与恢复](deployment.md#数据与配置备份)

配置示例包括[服务和工具](../config/partner.example.yaml)、[多能力模型](../config/protocols.example.yaml)、[协议兼容](../config/protocol-compatibilities.example.yaml)及[全局路由](design/global-routing.example.yaml)。使用自己的服务地址和密钥，提交或分享前检查敏感信息。
