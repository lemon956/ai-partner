# 模型驱动、兼容配置与调用流程

当前实现按 **驱动 → 协议兼容配置 → 服务连接 → 模型操作 → 用途绑定** 分层。路径、提供商字段、资源 ID、默认参数与参数范围属于配置；程序不按域名、模型名或资源名推断运营商，也不自动替换用户填写的资源。

源码现有 34 个可执行驱动。2026-12-10 补齐 WebRTC、Gemini Live/Interactions、原生工具及签名回调/多模态任务；配置和验证边界见[专项说明](live-tools-callbacks.md)。驱动数量不代表所有厂商的所有版本与模型均已实测。此前遗漏保留在[覆盖审计](protocol-coverage-audit-20261209.md)，原生 gRPC 见[接入说明](grpc-models.md)。运行实例需要更新构建产物后才包含新增处理器。

整体概念与全部能力/用途见[框架说明](framework.md)，运行组件见[系统架构](architecture.md)。本文件只负责模型接口的线格式、声明和执行契约。

管理入口为 **协议兼容配置 → 服务连接与密钥 → 模型与操作 → 用途绑定**。可以直接使用内置兼容方案，也可以建立自己的方案。示例见 [可配置兼容框架 YAML](../config/protocol-compatibilities.example.yaml) 与 [多能力模型 YAML](../config/protocols.example.yaml)。

```mermaid
flowchart LR
    A[用途：选择模型与调用方式] --> B[模型能力配置：兼容配置ID及版本+勾选可用方式]
    B --> C[连接：地址+鉴权引用+Header/Query]
    B --> D[兼容配置：路径/字段/默认值/校验/事件映射]
    D --> E[已安装驱动：HTTP/事件流/WebSocket/任务处理]
    E --> F[运营商或自托管服务]
```

## 能力、用途与接入方案

九种模型能力与十二种业务用途采用[统一定义](framework.md)。文字对话、图片理解、图片生成与编辑、文本向量化、候选结果重排，以及四项语音能力按实际输入/输出划分；记忆提取、摘要和工具规划属于用途，不新增厂商专属能力。

完整响应、流式响应、双向流、异步轮询和任务回调属于调用方式。驱动实现线格式；兼容配置声明差异；服务连接维护地址和鉴权。内置名称先解释行为，再标注运营商或协议；原始型号和资源 ID 保留在参数字段中。

旧协议 ID（例如 `volc.asr.flash`、`volc.asr.standard`）继续作为兼容标识，不表示新增能力或质量档位。用户自定义名称不因词汇统一被强制改写。

## 配置与代码的边界

| 层 | 负责内容 | 扩展方式 |
| --- | --- | --- |
| 驱动 | 传输、帧编解码、能力处理器、流式结束语义、任务生命周期 | 全新线格式实现 `ProtocolAdapter` 并注册 |
| `protocol_compatibilities` | 选择基础驱动，声明字段、请求/响应映射、默认值、路径、Header/Query、事件兼容 | 后台或 YAML，不修改 Go |
| `endpoints` | `base_url`、普通 Header/Query、鉴权方式、密钥引用 | 后台或 YAML |
| `profiles[].operations` | 选择兼容配置、版本、能力、可用调用方式与默认值、连接、具体模型/资源参数 | 后台或 YAML |
| `model_bindings` | 每个用途选择模型、具体配置和调用方式，包括独立的记忆提取与更新模型 | 后台或 YAML |

内置的 27 个提供商方案位于 `backend/internal/companion/protocols/builtin.json`，作为可选声明；另有三个通用驱动。建立相同 ID 的自定义配置可以覆盖该声明，也可以建立独立 ID。后台新建模型操作需要主动选兼容配置；切换兼容配置会保留资源、路径、参数和调用方式，由用户检查兼容性。版本更新需要确认操作的 `adapter_version`。

保留的程序校验包括：驱动确实实现所选能力/调用流程、引用完整性、JSON/HTTP/PCM 编码有效、密钥与请求边界、内存及输入大小预算。它们不检查某运营商是否允许某个模型/资源，也不能代替运营商授权。预设中的模型和资源均可改；实际授权、额度、格式支持由服务端返回。

连接 `auth.type` 支持 `none`、`bearer`、`header_api_key`、`query_api_key`、`body_api_key`。Header 鉴权使用 `header`，Query 使用 `name`，正文使用 JSON Pointer `name`（例如 `/credential/key`）；可配置 `prefix`，`secret_ref` 引用后端密钥。正文鉴权用于 JSON 请求。也可以在兼容模板中使用 `{{secret}}`；配置、目录和任务快照只保留模板与引用，不能把真实密钥写入普通字段。Bearer 默认前缀为 `Bearer `。

动态鉴权也在同一服务连接中选择，不依赖供应商名称；后台与 YAML 均能维护。示例见 [原生协议与动态鉴权](../config/native-protocols.example.yaml)。

| `auth.type` | 配置及处理范围 |
| --- | --- |
| `oauth2_client_credentials` | `token_url`、`client_id_ref`、`secret_ref`、`scopes`、`client_auth: basic/body`；缓存令牌，按过期时间提前重新获取；并发请求共用获取流程，轮换凭据使用新缓存键。不是浏览器授权码登录、refresh_token grant 或服务账号 JWT。 |
| `aws_sigv4` | `access_key_ref`、`secret_ref`、可选 `session_token_ref`、`region`、`service`；使用 AWS SDK 对映射完成的实际请求签名。未实现预签名 URL、分块签名及 STS 自动轮换。Bedrock 也可显式选择服务支持的 Bearer 等鉴权，并非强制 SigV4。 |
| `hmac` | `secret_ref`、可选 `access_key_ref`，以及 `hmac.algorithm/encoding/canonical/value/target`；支持 SHA256/SHA1/SHA512、Base64/Hex、Header/Query 输出和可选日期字段。模板必须遵循具体服务端签名规范，不是所有签名算法的统称。 |

HMAC 模板可引用 `method`、`host`、`path`（转义路径）、`query`（规范编码）、`date`、`unix`、`body_sha256`、`key_id` 和 `headers` 下的小写字段名；输出模板另可引用 `signature`，并可设置 `value_encoding: base64`。不执行脚本。动态签名在路径、Header、Query 和 JSON 请求映射完成后执行；令牌获取失败不发送推理请求；携带凭据的请求不跟随重定向。所需主、副凭据都会参与就绪检查及缓存身份，导出只包含引用。

模型类型包括 generation、image、transcription、speech、embedding、rerank；composite 支持跨类型操作组合并兼容旧配置。操作字段：`capability`、`protocol_adapter`、`adapter_version`、`invocations`、`invocation`、`connection_ref`、`parameters`、`media`、`paths`、`execution`。操作专用参数按类型分组，任意提供商扩展放在 `parameters.extra`。`model_id`、`resource_id` 分别保留，不混为一个字段；接口不需要模型 ID 时将兼容配置的 `model_field` 设为空。后台高级区可直接编辑完整参数与媒体 JSON。

## 调用方式声明与用途选择

三个范围取交集决定可选项：**用途执行流程支持的方式 ∩ 协议在该能力下实现的方式 ∩ 模型已勾选的方式**。连接、配置版本及回调参数也必须有效。它们是框架兼容校验，不按厂商名称硬编码模型限制；勾选不代表实际授权已开通。

```yaml
settings:
  profiles:
    - id: conversation
      # 其他模型及连接字段略
      operations:
        chat:
          capability: chat
          protocol_adapter: openai.chat_completions
          adapter_version: 1
          invocations: [request_response, server_stream]
          invocation: server_stream
          parameters: {model_id: your-model-id}
  model_bindings:
    chat: {model_id: conversation, operation: chat, invocation: server_stream}
    memory: {model_id: conversation, operation: chat, invocation: request_response}
```

- 模型的 `invocations` 是管理员声明的可用集合，至少一项且不重复；`invocation` 是其中的默认值。省略集合兼容原配置，等价于只提供原来的默认方式。
- 用途的 `invocation` 是实际执行方式。省略时使用模型默认；后台读取旧绑定时会解析出实际配置和方式，后续保存保留这个选择，避免改模型默认值时意外改变已明确绑定的用途。
- `operation` 保留为具体能力配置的标识。同能力同方式只有一个候选时可解析；有多个非默认候选时不猜测，后台下拉框会显示多个可区分选项。
- 工具规划跟随聊天、摘要跟随记忆时，同时继承其具体配置和调用方式。
- 模型测试按“能力配置 × 已勾选调用方式”分别列出入口；诊断、异步任务与持久化任务的请求都可携带 `invocation`，返回实际方式。异步任务保存创建时的方式快照。

用途兼容范围由 `backend/internal/companion/protocols/purpose_invocations.json` 统一声明，Go 校验与管理端共用；`/api/admin/service-presets` 的 `role_invocations` 返回运行后端的规则。当前范围如下，仍需与所选协议和模型声明取交集：

| 用途 | 完整响应 | 流式响应 | 双向流 | 异步任务 | 任务回调 |
| --- | --- | --- | --- | --- | --- |
| 聊天、图片理解、记忆提取、摘要、工具规划 | ✓ | ✓ | ✓ | ✓ | ✓ |
| 图片生成与编辑、候选重排 | ✓ | ✓ | — | ✓ | ✓ |
| 录音消息转文字、记忆向量化 | ✓ | — | — | ✓ | ✓ |
| 消息朗读 | ✓ | ✓ | — | ✓ | ✓ |
| 通话实时转文字、通话实时语音合成 | — | — | ✓ | — | — |

实时用途需要连续输入，不能以完整录音或轮询任务代替。记忆与摘要可以收集流式文字再解析完整结果，因此无需人为禁止流式响应。后台不隐藏不支持的方式：置灰并提供原因浮框，键盘可聚焦查看，回车和点击均不能选中。已被用途使用的模型勾选项需要先修改用途绑定再取消；直接修改配置文件时，同样执行后端一致性校验。

## 兼容声明语法

- `driver` 指向已安装驱动；`capabilities`、`invocations`、`capability_invocations` 可以缩小其支持范围，不能声明驱动尚未实现的能力。
- `paths` 覆盖驱动的操作路径；模型操作 `paths` 可以再覆盖该操作。`wire.path` 是更高优先级的完整相对路径，支持模板，不能改变连接主机。根地址中的路径前缀仍会保留。
- `defaults` 深合并到操作，模型操作已填写的非空参数优先。可选字段的零值按 Go 的省略规则处理，需要精确发送零值/空值时使用 `wire.request.set`。
- `fields` 省略时继承驱动声明；`[]` 清除提供商参数限制。字段包含 `path`（点分路径）、`label`、`type`（text/number/select/boolean/json）、可选 required/min/max/options/capabilities。后台与后端使用同一声明。
- `wire` 支持 method/path/request/response/headers/query/response_headers/multipart_fields/outgoing_events/incoming_events/stream_format/done_markers；原生 gRPC 另配置 grpc 描述符、分事件映射与批量结果路径。流封装支持 SSE、NDJSON；WebSocket JSON 事件可以映射。二进制专用协议仍使用相应驱动。
- `errors` 是可编辑的错误解释规则，目前用于原生 ASR 错误码说明；它不修改云端授权或自动切换运营商。

JSON 映射使用 **JSON Pointer**，执行顺序为 copy → move → set → remove → values。读源均来自原始文档，写入按路径排序保证稳定；相互覆盖的目标应避免。数组源可用 `*` 投影，如 `/data/*/embedding`。不执行脚本。

| 映射项 | 写法 |
| --- | --- |
| 只保留映射结果 | `only_mapped: true` |
| 复制字段 | `copy: {目标指针: 源指针}` |
| 改名/移动字段 | `move: {源指针: 目标指针}` |
| 固定值或模板 | `set: {目标指针: 值}` |
| 删除字段 | `remove: [指针]` |
| 状态或事件枚举转换 | `values: {指针: {原值: 新值}}` |

请求模板支持 `{{model_id}}`、`{{resource_id}}`、`{{voice_id}}`、`{{language}}`、`{{parameters.extra.tenant}}`、`{{media.sample_rate}}`、`{{request_id}}`、`{{secret}}`。整字段模板保留 JSON 类型；嵌入字符串则转成文本。模板值不会递归执行。响应映射针对返回 JSON/事件，不读取请求密钥。路径模板值会进行 URL 编码；查询参数通过 `wire.query` 配置。

## 通用 JSON 与异步任务驱动

`generic.http_json` 提供同步 JSON，以及聊天/看图的 SSE 或 NDJSON。请求包含 model_id/resource_id/parameters/stream，以及按能力填写的 messages、text、audio.data（base64）/audio.name、images、inputs、query/documents。通过 request 映射为运营商格式。成功同步响应应声明 JSON MIME；响应会先映射再交给能力处理器。

| 能力 | 映射后的响应 |
| --- | --- |
| chat / vision / stt | `{"text":"..."}`；流式结束事件可用 `{"done":true}` 或 done_markers |
| image | `{"images":[{"name":"a.png","content_type":"image/png","data":"base64"}]}` |
| tts | `{"audio":{"data":"base64","content_type":"audio/wav"}}` |
| embedding | `{"vectors":[[0.1,0.2]]}`，数量与输入对应 |
| rerank | `{"scores":[0.1,0.9]}`，数量与文档对应，分数归一化到 0～1 |

`generic.http_task` 目前实现异步 URL 转写。用 `task.submit`、`task.query` 分别覆盖 wire；提交规范输入含 task_id/audio_url/audio_format/model_id/resource_id/parameters。提交响应将远端 ID 映射到 `/task_id`，查询响应映射到 `/state` 和 `/text`；状态支持 pending/queued/running/succeeded/failed/canceled，可通过 values 转换。查询阶段 `{{request_id}}` 是远端 ID。`task.id_source` 为 server（默认）或 caller；server 提交结果丢失且没有取得 ID 时会明确失败并要求核对，避免重复创建收费任务。

## 源码已安装的 34 个驱动

| 驱动 ID | 模型能力 | 调用方式（并集） | 数据格式 |
| --- | --- | --- | --- |
| `anthropic.messages` | 文字对话、图片理解 | 完整响应、流式响应 | json / content block sse |
| `azure.short_asr` | 录音转文字 | 完整响应 | binary wav / json |
| `azure.ssml` | 文字转语音 | 完整响应 | ssml / audio |
| `bedrock.converse` | 文字对话、图片理解 | 完整响应、流式响应 | json / AWS 二进制 EventStream |
| `cohere.rerank` | 候选结果重排 | 完整响应 | json |
| `dashscope.asr.task` | 录音转文字、实时语音转文字 | 录音完整响应、实时双向流 | JSON 任务事件 + 二进制音频 |
| `dashscope.tts.task` | 文字转语音、实时语音合成 | 朗读流式响应、实时双向流 | JSON 任务事件 + 二进制音频 |
| `elevenlabs.tts` | 文字转语音 | 完整响应 | json / audio |
| `gemini.live` | 文字、图片输入与实时语音 | 双向流 | setup / PCM / 转写 / 原生工具事件 |
| `gemini.interactions` | 文字、图片与录音 | 完整响应；chat/vision 流式响应 | 原生 Step / SSE / function_result |
| `gemini.generate_content` | 文字对话、图片理解 | 完整响应、流式响应 | json / sse |
| `ollama.chat` | 文字对话、图片理解 | 完整响应、流式响应 | json / ndjson |
| `openai.chat_completions` | 文字对话、图片理解、图片生成与编辑、候选结果重排 | 完整响应、流式响应 | json / sse |
| `openai.embeddings` | 文本向量化 | 完整响应 | json |
| `openai.images` | 图片生成与编辑 | 完整响应 | json / multipart |
| `openai.realtime.webrtc` | 文字、图片输入与实时语音 | 双向流 | SDP / ICE / DTLS-SRTP PCMU / 数据通道 |
| `openai.realtime.transcription` | 实时语音转文字 | 双向流 | JSON 会话事件 + Base64 PCM |
| `openai.responses` | 文字对话、图片理解 | 完整响应、流式响应 | json / typed sse |
| `openai.speech` | 文字转语音 | 完整响应 | json / audio |
| `openai.transcription` | 录音转文字 | 完整响应 | multipart / json |
| `siliconflow.images` | 图片生成与编辑 | 完整响应 | json |
| `siliconflow.transcription` | 录音转文字 | 完整响应 | multipart / json |
| `volc.asr.flash` | 录音转文字 | 完整响应 | json |
| `volc.asr.realtime` | 实时语音转文字 | 双向流 | json + base64 pcm |
| `volc.asr.standard` | 录音转文字 | 异步任务 | json |
| `volc.asr.upload` | 录音转文字（本地音频分片直传） | 完整响应 | binary + gzip / json over WebSocket |
| `volc.multimodal_embeddings` | 文本向量化 | 完整响应 | json |
| `volc.seedream` | 图片生成与编辑 | 完整响应 | json |
| `volc.tts.http_stream` | 文字转语音 | 流式响应 | jsonl + base64 audio |
| `volc.tts.websocket` | 实时语音合成 | 双向流 | json + base64 pcm |
| `generic.grpc` | 文字、图片、录音、合成、向量、重排、实时 ASR/TTS | 完整响应、服务端流、双向流（按方法声明） | 原生 HTTP/2 + Protobuf |
| `generic.http_json` | 文字对话、图片理解、图片生成与编辑、录音转文字、文字转语音、文本向量化、候选结果重排 | 完整响应、流式响应 | json / sse / ndjson |
| `generic.http_job` | 七种非连续能力 | 异步轮询、签名回调 | JSON 多模态任务与持久化结果 |
| `generic.http_task` | 录音转文字 | 异步任务 | json tasks |

表中调用方式为驱动支持的并集，不表示所有能力都能使用所有方式。逐能力约束由 `capability_invocations` 声明，例如 Chat Completions 的图片输出目前仅支持流式响应。接口使用多模态向量请求格式时，本助手当前仍只为记忆提供文字向量输入。

原生工具接口支持 Chat Completions、Responses、Claude Messages、Gemini generateContent/Interactions、Bedrock Converse 和 Ollama Chat 的工具声明、参数流、调用 ID 与结果回送。通过 `parameters.generation.native_tools` 显式启用工具规划；后端继续执行业务授权及幂等校验。Schema 由各原生协议编码；目标模型是否接受仍须验证，Bedrock 的模型专属结构化输出可以用兼容映射声明。

`gemini.live`、`gemini.interactions`、`openai.realtime.webrtc` 和 `generic.http_job` 的会话、媒体、回调及配置边界见[专项说明](live-tools-callbacks.md)与[示例 YAML](../config/live-tools-callbacks.example.yaml)。DashScope 原生任务不扩大为其所有 HTTP API；Realtime WebSocket 转写与 WebRTC 会话也是分别注册的处理器。

### 原生任务与会话的边界

`dashscope.asr.task` 等待 `task-started` 后才发送音频；完整录音发完后提交 `finish-task`，只有收到 `task-finished` 且没有遗留未定稿分句才成功。实时输入遵守应用的 16 kHz 单声道 PCM16 契约，后端转换到配置采样率；录音上传使用实际文件格式，WAV 读取头部元数据。该驱动不需要公开录音 URL。

`dashscope.tts.task` 等待 `task-started`，通过 `continue-task` 增量发送文字，结束时发送 `finish-task`。二进制音频与 JSON 事件分开处理；实时音频转成 24 kHz 单声道 PCM16，处理跨帧半采样，取消关闭上游。单条朗读支持 MP3、PCM，以及 PCM 转封装 WAV。`parameters.extra.provider_parameters` 可声明服务方参数，显式媒体格式和采样率仍决定编解码，避免额外字段与实际音频不一致。

`openai.realtime.transcription` 确认 `session.updated` 后才发送音频，分别处理增量和最终字幕。`parameters.extra.local_commit: true` 使用本地停顿检测并显式提交，不启用服务端 VAD；`false` 时可用 `turn_detection` 配置服务端断句。语言等模型参数通过 `provider_transcription` 明确填写，不根据模型名猜测。24 kHz 单声道 PCM 是该转写协议要求，由后端从通话音频转换，不改变客户端输入契约。

`bedrock.converse` 发送原生 messages/system/image 字段。流式处理先限制帧长度，再由官方 SDK 校验 CRC 和事件头；未收到结束状态、异常帧、坏包或只返回工具调用时不会报告文字生成成功。用量按原生 `usage.inputTokens/outputTokens` 归一化。原生工具的 contentBlock 参数流和 toolResult 已实现，仍经过应用工具执行器。

以下为当前适配器默认路径对应的地址填写方式，避免重复拼接版本前缀；自建网关可按实际路由覆盖操作路径。

| 协议 | 连接根地址示例 | 默认路径 |
| --- | --- | --- |
| Chat Completions / Responses | `https://你的兼容服务/v1` | `/chat/completions` / `/responses` |
| Claude Messages | `https://api.anthropic.com` | `/v1/messages` |
| Gemini 原生 | `https://generativelanguage.googleapis.com` | `/v1beta/models/{model_id}:generateContent` 或 `:streamGenerateContent` |
| Ollama 原生 | `http://127.0.0.1:11434` | `/api/chat` |
| 豆包原生语音 | `https://openspeech.bytedance.com` | 协议目录中的 `/api/v3/...` |

容器内的 `127.0.0.1` 指向该容器自身；Ollama 在宿主机运行时，填写当前部署可访问的宿主机地址。一个供应商同时提供兼容和原生接口时，可以为不同根地址维护两个连接，并复用同一密钥引用。

## 火山录音转文字的异步任务流程

新接入的火山录音文件识别可选 `volc.asr.standard` + `async_poll` + `volc.seedasr.auc`。同步接口 `volc.asr.flash` 使用独立存量授权；它与流式识别、文件识别 2.0 不能只改资源 ID 互换。内置可选预设已区分两者，后台展示兼容配置的说明。真实账号验证与局域网上传边界见 [403 定位与修复报告](testing/asr-resource-repair-20261207.md)。

**局域网的聊天录音优先选音频直传操作。** `volc.asr.upload` 直接接收上传文件，在后端建立二进制 WebSocket，发送初始化参数与压缩音频分片，收到最终结果后返回文字。客户端仍调用 `/api/voice/transcriptions`，不需要接触密钥或构造音频 URL；配置示例见 [本地音频直传](../config/volc-asr-upload.example.yaml)。资源示例 `volc.seedasr.sauc.duration` 属于流式识别授权，与 `volc.seedasr.auc` 文件任务授权不同，需分别验证。

完整响应描述的是已有录音到最终文本的调用生命周期，不等于上游只能用 HTTP JSON。路径、请求头、资源 ID、初始化 JSON、响应 JSON、分片字节数与间隔仍可通过兼容配置和操作参数调整；二进制封包与压缩由驱动实现。不会根据域名推断协议，不会遇到 403 时自动回退。实时通话继续使用独立的 `stt_stream` 用途，不因添加文件直传而改变。

原生支持 WAV、MP3、OGG、PCM；驱动从 WAV 头读取实际声道、采样率与位深。浏览器录音按操作的 `media.container` 进行 WAV 协商，旧适配器仅作为兼容回退。上传已有文件仍须使用服务方支持的真实编码，不把改后缀当成转码。URL-only 操作未配置暂存根地址时，录音消息用途会显示未配置，不能因为 URL 样本测试通过而被标为可上传。

请求字段与状态码参照[火山官方异步录音转写接口文档](https://docs.volcengine.com/docs/doubao-voice/large-model-recording-file-recognition-standard-version-api?lang=zh)。

1. 语音连接使用语音专用 Key，Header 为 `X-Api-Key`，根地址为 `https://openspeech.bytedance.com`。
2. 在转写模型的操作里选择 `volc.asr.standard`、`async_poll`，填写该接口已获授权的资源，如 `volc.seedasr.auc`。
3. 后台能力测试可直接提交供应商可拉取的 HTTP(S) 音频 URL，并填写服务支持的容器格式。模型的 `media.container` 是 URL 默认格式，上传文件会使用实际格式。旧版驱动轮询结果；需要回调时选择 generic.http_job 并配置 task.callback。
4. 如需上传本地文件，填写 `media.public_base_url`，指向本服务实际可被该供应商访问的根地址。后端生成随机、短期有效的单文件 URL，再交给供应商拉取。公有云服务通常需要公网可达入口；自托管服务可使用其能够访问的内网 HTTP 入口。证书信任和路由由实际服务决定，框架不强制公网或 HTTPS。
5. 提交后返回 202 和本地任务 ID。页面显示等待、完成或失败，可关闭后按 ID 继续查询。正式后端的任务 worker 会在页面关闭或进程重启后继续处理。

任务保存模型、连接、完整兼容声明快照、远端任务 ID、状态、查询间隔和结果。配置后续改变不影响已提交任务的查询线格式。快照不保存密钥值；恢复时重新解析当前密钥引用。相同配置、操作和录音会复用有效任务，避免重复提交；失败、取消或过期后可新建尝试。提交响应丢失后，恢复会先查询已保存的远端请求 ID，不盲目再次提交。429、5xx 或临时连接故障会保留原任务并退避查询；鉴权、无效参数等确定性失败会结束任务。

停止任务会阻止本地继续查询并保留取消状态；供应商没有远端取消接口时，已提交的任务可能继续执行和计费。暂存音频到期后不能访问，worker 会物理清理；任务到期七天后清理记录。默认异步期限四小时，也可用 `execution.timeout_seconds` 调整，不再设置提供商专属的四小时上限。录音上限 20 MiB；后台测试文件上限 4 MiB；暂存不会按扩展名拒绝其他格式，实际支持的编码、大小和时长由服务决定。PCM/WAV 等驱动仍须符合其编码结构。

| API | 用途 |
| --- | --- |
| `POST /api/admin/model-tasks` | 管理员选择 model_id、operation、audio_url + audio_format 或 audio 提交测试 |
| `GET /api/admin/model-tasks/{id}` | 查看状态并推进查询 |
| `POST /api/admin/model-tasks/{id}/cancel` | 停止本地任务 |
| `POST /api/voice/transcriptions` + `Prefer: respond-async` | 聊天上传文件，异步协议返回任务；同步协议仍返回 text |
| `GET /api/voice/tasks/{id}` / `POST .../cancel` | 客户端查询 / 停止任务，仍需客户端登录 |
| `GET /api/model-media/{随机标识}` | 仅对单个未过期音频生效的公开拉取地址 |

PC Web 已经处理 202 和后续轮询；旧 uni-app x 实现已删除。旧客户端未发送 Prefer 时，上传接口保留等待完整识别结果的兼容行为，可能受到客户端原有超时限制。独立 Kotlin Android 尚保留此旧行为，需要后续单独升级异步交互；双向实时通话不经过文件异步任务。

## 升级与扩展

- 数据库升级到版本 13，在已有 `model_tasks` 和 `model_media` 基础上增加 `protocol_compatibilities`；现有模型表继续保存类型化 JSON。先备份，再按原部署方式重建并启动服务，迁移在启动时执行。
- 旧的 adapter、model、paths 等仍可读取。迁移仅使用已保存的适配器和能力生成操作，以及已保存的连接适配器生成鉴权方式；保留自定义路径、密钥引用、用途参数。不用 URL 猜测协议，也不改变云端账户权限。
- 类型化配置优先使用操作参数。旧版模型字段作为兼容默认值保留；新界面编辑操作参数。导出 YAML 会携带当前模型目录；已有数据库仍需通过“从 YAML 导入模型”显式应用文件中的模型更改。
- 向量命名空间包含协议 ID / 版本及兼容声明与路由指纹，避免换协议后混用向量。本次升级可能触发一次后台向量重建，长期记忆原文不受影响。
- 扩展入口为 `ProtocolAdapter` 注册表、`ModelOperation`、表单字段描述与调用流程校验。异步协议实现 `PollingProtocol.Submit/Query`，任务调度器负责持久化、恢复、超时和退避。

## 聊天输出中的媒体

普通聊天既可由模型选择独立图片/TTS用途，也可由驱动直接返回完整媒体。通用规范化响应支持 `{ "text": "可选文字", "images": [...], "audio": { "data": "base64文件", "content_type": "audio/mpeg", "name": "可选名称" } }`；可通过兼容配置映射到这些字段。没有文字但存在有效图片或音频也可完成消息。音频对象可选 `transcript_only: true`，表示随附文字作为默认折叠的语音转写，内容仍用于后续上下文。单条回复只支持一份完整音频；音频分片须先由驱动汇总，持续PCM仍走实时语音接口。格式、持久化、事件和调用边界见[整体框架](framework.md#聊天中的多模态回复)。
