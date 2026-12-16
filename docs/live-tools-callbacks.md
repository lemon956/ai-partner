# 实时会话、原生工具与模型任务回调

这几项按可执行协议接入模型框架，仍使用“兼容配置 → 服务连接 → 模型操作 → 用途绑定”。[完整配置示例](../config/live-tools-callbacks.example.yaml)可以合并到配置文件，后台也能编辑相同字段。新增服务预设只建立草稿，不会更换现有模型或用途。

## 原生工具调用

Chat Completions、Responses、Claude Messages、Gemini generateContent、Gemini Interactions、Bedrock Converse 和 Ollama Chat 支持统一的工具声明、调用 ID、参数增量和结果回送。协议各自编码函数或内容块，不用文字 JSON 计划冒充原生函数协议。WebRTC 与 Live 也提供实时工具事件和匹配结果接口。

在“模型与操作”的 chat 操作中勾选“工具规划使用原生函数协议”，再在“用途绑定”选择为工具规划模型。默认继续使用原来的 JSON 规划方式。传输报错时不会静默切换协议。

参数必须完整形成 JSON 对象，且调用必须在声明列表中；截断、重复 ID、名称冲突、结束后继续输出都拒绝执行。业务工具仍经过允许列表、用户写操作授权、追问、幂等执行和实际结果记录。结果回送失败不会重新执行已完成的操作。Claude/Gemini 的签名和 Responses 的原始输出项在下一工具轮保留，仅回送原协议，不作为授权依据。后台的普通文字测试不等于已验证模型的工具能力，工具专项用例单独记录。

## Gemini Interactions

`gemini.interactions` 使用原生 Step 输入和输出，支持 chat/vision 的完整响应及 SSE、image/stt/tts 的完整响应。工具参数按 `step.start/delta/stop` 汇集，结果编码为 `function_result`。输出格式使用 `response_format`，默认 `store=false`，可在 `parameters.extra.interaction` 显式配置。每个能力单独填写模型；未承诺同一型号支持所有模态。

`NativeRequest.PreviousID` 可显式引用服务端交互 ID；此时开启保存，调用方需要管理保留期限。普通聊天仍携带应用构建的上下文，不自动把供应商会话当作记忆库。后台任务可以选择通用任务驱动并按服务方状态/结果配置映射，不能把一次同步响应视为后台任务。

## Gemini Live

`gemini.live` 使用原生双向 WebSocket；收到 `setupComplete` 才发送输入。可用于 chat/vision、实时转写和音频输出。输入音频为应用的 16 kHz 单声道 PCM16，输出按 MIME 采样率转换为应用的 24 kHz PCM16；支持输入字幕、输出文字/音频、打断和轮次结束。

通过 `parameters.extra.setup` 设置模型支持的模态、音色、转写及会话配置。原生音频模型可能只接受 AUDIO 输出，应按模型配置，不能认为所有 Live 模型都支持 TEXT。将其作为独立识别或合成用途时仍是生成式 Live 会话；转写质量、是否逐字朗读、音质和成本需要实测。

后端 `OpenLive` 提供持续会话接口，支持 `toolCall`、匹配的 `toolResponse`、`toolCallCancellation`、`goAway` 和恢复句柄。取消后拒绝回送对应结果。恢复由调用方显式携带句柄，不盲目重放音频或写操作。现有聊天和工具规划按调用建立会话并携带类型化历史；独立语音流水线仍通过 ASR、应用聊天/记忆/工具和 TTS 执行，不自动替换为供应商全托管助手。

## WebRTC

`openai.realtime.webrtc` 在后端通过 SDP multipart 与配置的调用接口协商，建立 ICE、DTLS/SRTP 音轨和 `oai-events` 数据通道。密钥保留在后端。纯 Go 运行层协商 PCMU/G.711，应用 PCM 与 8 kHz PCMU 之间转换，不依赖本机音频编解码器。仅接受其他编码的提供商需要相应 codec 驱动，不能只改协议名称。

可用于文字/图片输入、实时识别和语音输出。实时识别创建 transcription 会话，输出字幕后仍交给现有聊天链；生成会话使用 realtime 类型。`parameters.extra.session` 声明供应商配置，`ice_servers` 和 `ice_transport_policy` 声明 STUN/TURN/中继；没有强制公共中继。`local_commit:true` 用本地 VAD 提交分句，需配合模型允许的 `session.audio.input.turn_detection`，不能同时假定任意模型都支持服务端 VAD。跨 UDP 网络的可达性、TURN、代理和防火墙需按部署验证。

这是后端到供应商的 WebRTC 接入，客户端继续使用现有通话界面和录音传输。浏览器录音来源规则仍生效：安全的 localhost 可录音，局域网 HTTP 禁止录音，移动 Web 实时通话仍按产品要求关闭。安装证书不是新增协议的前置配置动作。

## 通用任务与签名回调

`generic.http_job` 支持七种非连续能力的 `async_poll` 和 `async_callback`。`generic.http_task` 保留旧 URL 录音任务契约。新版任务按能力统一输入和输出：

| 数据 | 字段 |
| --- | --- |
| 提交请求 | `task_id`、`model_id`、`resource_id`、`capability`、`parameters`、`input`、`callback_url` |
| input | `text`、`messages`、`images`、`audio`（Base64）、`audio_name`、`audio_url`、`inputs`、`query`、`documents` |
| 提交/查询/回调 | `task_id`、`state`、`output` |
| output | `text`、`images`（有效 PNG/JPEG Base64）、`audio`（Base64）+`content_type`、`vectors`、`scores` |
| state | pending/queued/running/succeeded/failed/canceled |

用 `task.submit/query/cancel` 配置各阶段 HTTP 方法、路径和字段映射；`{{request_id}}` 在查询/取消时为远端 ID。只在明确配置取消接口时发出远端取消请求，否则保留“本地已停止、远端可能继续执行”的真实状态。

回调在兼容配置的 `task.callback` 声明可达根地址、密钥引用、签名及时间戳 Header、算法、编码、签名模板和结果映射。支持 HMAC SHA256/SHA512、Hex/Base64、签名版本前缀、Base64 编码密钥和可配置时间窗口。默认 300 秒，最多 900 秒；时间戳为 Unix 秒。签名对原始正文验证，通过后才映射 JSON。示例提供 Standard Webhooks 风格配置，其他签名格式必须按厂商文档映射，不能当作任意验签算法通用替代。

提交前持久化不可变的模型/连接/操作/兼容快照，密钥只保存引用。回调地址为 `/api/model-callbacks/{本地任务ID}`，不要求管理员令牌，但每次通知必须验签。同事件、同正文幂等接收；同事件不同正文拒绝。早到事件先写入收件表，取得远端 ID 后核对并应用。终态不能被重复、迟到通知恢复。任务输入在终态清除，结果和回调事件随旧任务清理。

服务重启后按保存的远端 ID 继续查询或等待回调；提交结果丢失且 ID 未确认时明确失败并要求核对，不重复创建收费任务。回调模式不会默认轮询供应商；浏览器查询的是本地持久化状态。后台普通任务测试、通用多模态任务测试都可以按 ID 恢复并停止。

## 官方依据与验证边界

- [Google Live 协议](https://aistudio.google.com/api-reference/live)、[Interactions API](https://aistudio.google.com/api-reference/interactions-api/create-interaction)。
- [OpenAI WebRTC](https://developers.openai.com/api/docs/guides/voice-webrtc?api=realtime)、[实时转写](https://developers.openai.com/api/docs/guides/realtime-transcription)。
- [Pion WebRTC](https://pkg.go.dev/github.com/pion/webrtc/v4)。

专项使用本地原生协议对端、真实 WebRTC 加密音轨和隔离 PostgreSQL 验证，不调用真实付费服务。真实厂商权限、模型可用性、实际音质、延迟及外部网络没有因此自动验收通过。逐项证据见[专项测试报告](testing/protocol-closure-20261210.md)。
