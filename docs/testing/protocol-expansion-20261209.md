# 原生模型协议与动态鉴权扩展验证 · 2026-12-09

## 交付和限制

源码新增四个可执行驱动：`bedrock.converse`、`dashscope.asr.task`、`dashscope.tts.task`、`openai.realtime.transcription`。源码驱动共 29 个；其中提供商声明 27 个，通用驱动两个。新增三组可选服务预设；服务连接可维护 OAuth2 客户端凭据、SigV4、HMAC，后台与 YAML 使用同一配置结构。

本次新增驱动均为**模拟上游验证通过，未做真实供应商账号验收**。已有火山音频直传的真实调用记录不作为这些驱动通过的证据。未重建运行容器、未改正式模型目录、未调用新供应商付费接口，也未进行麦克风或移动设备验收。源码和静态资源构建完成不代表现有服务已经运行新版本。

整体协议补齐仍未完成，缺项见[审计清单](../protocol-coverage-audit-20261209.md)。原生工具调用、Gemini Live/Interactions、gRPC、WebRTC、回调和更广泛异步产物仍需实现，不能通过增加一个配置名称宣称支持。

## 逐项验证

| 项目 | 测试输入和实际结果 | 验证层次 |
| --- | --- | --- |
| OAuth 客户端凭据 | 16 个并发请求共用令牌获取；模拟过期重新获取；轮换 Client ID 改变缓存身份；Basic/body 两种客户端鉴权；令牌端重定向拒绝且不调用模型；错误不包含测试凭据 | 本地模拟 HTTP |
| 文字/图片共享鉴权 | 混合 16 个文字和图片请求只取一次令牌；长图片请求单独设置 HTTP 超时，不复制含互斥锁的客户端 | 本地模拟 HTTP + race |
| 签名 WebSocket | 实际握手 GET 与自定义路径参与 HMAC，模拟上游独立计算相同签名；非 GET 握手配置拒绝 | 本地模拟 WebSocket + race |
| SigV4 | 映射后的路径和正文被签名，区域/服务正确，包含临时会话凭据；普通请求中不暴露 Secret Access Key | SDK + 本地模拟 HTTP |
| HMAC | RFC 4231 固定向量吻合；正文保持不变；Query 签名、日期和整体 Base64 封装；非文本模板输出拒绝 | 已知向量 + 单元测试 |
| Bedrock | 原生 system/messages/image 输入；完整文字响应与二进制增量结果一致；原生输入/输出 Token 计数归一化；截断、CRC 错、超大包和缺少结束事件失败 | 本地模拟 HTTP / EventStream |
| DashScope ASR | run-task 后等 task-started；实时 PCM 和上传 WAV；上传字节逐字节重组一致；临时/最终分句 ID 一致；文件结束发 finish-task 并等 task-finished；错误和其他任务 ID 被拒绝 | 本地模拟 WebSocket |
| DashScope TTS | 增量 continue-task 输入、finish-task 收尾；二进制音频和 JSON 分开处理；跨帧半采样拼接；MP3/PCM 保持、WAV 头和长度正确；空音频、半采样尾巴、提前结束、外来任务、断流失败；取消关闭连接 | 本地模拟 WebSocket + race |
| Realtime transcription | session.created → session.update/updated；16 kHz 音频转 24 kHz；本地提交或服务端 VAD；增量字幕累加与定稿替换；无效初始化、失败分句、空标识和未知事件失败 | 本地模拟 WebSocket + race |
| 可选预设 | 新预设可验证、迁移幂等；添加不自动启用用途；模型、音色、区域、地址及鉴权都保留配置字段 | 后端 API 测试 |
| 配置持久化 | 原生 YAML 片段并入既有配置，保留既有聊天绑定；七个新原生操作和五个示例端点写入独立 PG 后读取，操作与鉴权引用保留 | 独立 PostgreSQL/pgvector |
| 后台鉴权配置 | 主缺少 Session Token 时不误报完整配置；补齐后就绪，快照与导出不包含主、副凭据值；主副凭据引用去重；切换旧 API Key 到 OAuth 时使用 Authorization，不继承旧 Header/前缀；保留同类型的用户编辑；Scopes 输入逻辑已调整 | TypeScript 测试及构建；Scopes 未浏览器实测 |

## 回归结果

| 检查 | 最终结果 |
| --- | --- |
| 全部后端测试，独立 PG | 200 个顶层通过；含子项 304 项通过，0 失败；1 项 Caddy 外部程序校验跳过 |
| 新增协议与鉴权 race | 15 个顶层、含子项 37 项通过，0 失败，未报告竞态 |
| 管理后台 | 28 项测试通过，TypeScript 与生产构建通过 |
| 客户端共享代码 | 63 项测试通过 |
| PC Web | TypeScript 与生产构建通过 |
| 移动 Web | uni-app x 5.34 编译通过；未进行原生安装验收 |
| Go 生产构建及 vet | 通过；无 Git 元数据的工作目录使用 `-buildvcs=false` |

后端完整执行使用隔离 PostgreSQL；测试创建和清理自己的 schema，不访问正式业务表。Go 原始日志：`.build/protocol-expansion-db-tests-20261209.jsonl`、`.build/protocol-expansion-race-tests-20261209.jsonl`；脱敏摘要见[执行证据](evidence/protocol-expansion-20261209.json)。本报告不表示整个项目用例均已重测；历史条目的结果继续保留。

集成过程中修复了：图片调用复制带锁客户端、配置快照丢失解析后鉴权导致副凭据缺失误报、WebSocket 签名未明确握手 GET 方法、OAuth 切换继承旧 Header、Scopes 无法自然连续输入、TTS 提前结束等待、PCM 跨帧对齐及输出 MIME、原生用量字段遗漏。原生配置示例是合并片段，测试也按合并执行；它不是可直接替换整个配置的独立部署文件。

## 配置和部署

配置片段：[原生协议与动态鉴权](../../config/native-protocols.example.yaml)。后台可从新预设添加为草稿，填写账号授权的模型/音色及密钥，再保存并选择用途。示例占位名称不代表已有模型或免费额度。

升级需要重新构建前后端和运行镜像。数据库目录不会因为安装新驱动而自动改绑；已工作的火山音频直传和既有模型保持原有选择。未准备新供应商账号时，原生协议的真实调用一栏继续保持未验收，不能仅以握手或静音样本获得有效文字/音频的保证。

## 官方契约依据

- [OAuth2 client_credentials](https://www.rfc-editor.org/rfc/rfc6749#section-4.4)
- [AWS SigV4 请求签名](https://docs.aws.amazon.com/IAM/latest/UserGuide/reference_sigv-create-signed-request.html)
- [Bedrock ConverseStream](https://docs.aws.amazon.com/bedrock/latest/APIReference/API_runtime_ConverseStream.html)
- [DashScope ASR 原生 WebSocket](https://help.aliyun.com/zh/model-studio/websocket-for-paraformer-real-time-service)
- [CosyVoice 原生 WebSocket](https://help.aliyun.com/en/model-studio/cosyvoice-websocket-api)
- [OpenAI Realtime transcription](https://developers.openai.com/api/docs/guides/realtime-transcription)
