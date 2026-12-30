# 实时通话协议

[通话流程](../voice-principles.md) · [后台配置](../realtime-voice.md)

## 链路与消息

客户端先通过已登录的 HTTP 会话获取一次性通话票据，再连接 Go 的 WebSocket。票据有效期 30 秒、只能使用一次、绑定聊天和登录凭据。个人访问令牌、模型 Key 不放进 WebSocket URL；用户退出或设备会话被撤销后，连接会在后续校验中结束。

```text
POST /api/voice/sessions    {"conversation_id":"…"}
GET  /api/voice/realtime?ticket=一次性票据
```

如果服务端在发放票据时返回 `native_ticket_header`，支持该方式的原生客户端可以通过 `X-Partner-Voice-Ticket` 请求头传递票据。配置反向代理时需转发该请求头及 WebSocket 升级请求。

客户端上行音频是单声道 16 kHz、有符号 PCM16 小端序，每 40 ms 一包（1280 字节）。自然静音持续发送，采集和服务端结果接收并行。Go 检查包大小与实时发送速率，只允许一个活动通话。

| 方向 | 事件 | 作用 |
| --- | --- | --- |
| 客户端 → Go | 二进制音频帧 | 持续 PCM 上传 |
| 客户端 → Go | `input.mute` | 静音／恢复，重建识别连接隔离迟到结果 |
| 客户端 → Go | `response.interrupt` | 取消当前回答与合成 |
| 客户端 → Go | `audio.ack` | 确认音频片段已消费，补充发送额度 |
| 客户端 → Go | `session.stop` | 挂断 |
| Go → 客户端 | `session.ready` / `input.ready` | 首次通话／恢复识别已就绪 |
| Go → 客户端 | `asr.partial` / `asr.final` | 临时字幕／定稿文字 |
| Go → 客户端 | `chat.event` | 消息、文字增量、工具结果、图片和完成事件 |
| Go → 客户端 | `audio.delta` / `audio.done` | 24 kHz 单声道 PCM 音频块／合成结束 |
| Go → 客户端 | `response.interrupted` / `response.done` | 回答中断／本轮结束 |
| Go → 客户端 | `warning` / `error` | 局部播报失败／通话失败 |

此表是本应用的客户端协议，不是宣称所有供应商都遵守同一套语音接口。Go 的 `ASRStream`、`SpeechStream` 与 `VoiceStreamProvider` 隔离供应商差异；当前包含火山 ASR、TTS 适配，接入其他协议时实现对应适配器。

Go 只在最终识别完成后提交用户轮次，按 item ID 去重；`conversation.item.done` 不当作识别定稿。每轮调用与 HTTP 聊天共用业务入口，包括记忆检索、工具执行、消息保存、语义即时记忆和周期提取。

临时字幕不入库、不触发工具或记忆。助手回复被打断时保留已有文字并标记 `interrupted`；上下文已有中断提示。通话音频只用于传输和播放，不保存到业务数据库。

## 播放与取消

聊天文字按短语／分句送入 TTS，同一轮使用 WebSocket 的 text + flush 批次，边返回音频边播放；每轮结束发送 close。打断时取消本轮上下文并关闭其 TTS 连接，新一轮使用新连接，不依赖供应商尚未明确保证的打断后连接复用行为。

PC 网页用 Web Audio 调度 PCM 音频，Android 使用 AudioTrack，原生鸿蒙使用 AudioRenderer。客户端在收音的同时播放助手回复。

播放端消费后发送确认，Go 最多保留约一秒的未确认音频额度；系统硬件播放缓冲另计。Android 采用播放进度确认。音频不会无限积压；网络与播放错误会明确结束或提示失败。

本地语音检测优先清空播放缓存并请求打断，云端 ASR 仍持续识别后续话语。Go 同时取消旧聊天、合成和发送，所有音频与聊天增量带轮次标识，迟到的旧结果被丢弃。静音会关闭当前识别连接，恢复时新建连接，避免旧转写跨静音边界进入聊天。

官方协议：[实时 ASR](https://docs.volcengine.com/docs/doubao-voice/real-time-speech-recognition?lang=en)、[TTS 3.0 WebSocket](https://docs.volcengine.com/docs/doubao-voice/seed-tts-3-0-websocket?lang=zh)。

## 播放状态与用量

音频窗口累计发送字节和有效消费确认，排空不会消耗下一轮播放额度。`response.playback` 单独报告 completed/interrupted/failed/unconfirmed，与文字生成结束分开；记录可通过会话 voice-playback 接口查询。设备消费确认不代表本人确实听到。上下文对未完整播放的回复加入提示，避免默认已经传达全文。

记录每轮首个文字、首个音频和完整处理耗时，用于定位识别之后的模型与播报延迟。临时ASR字幕不触发记忆或工具，最终文字共用会话处理流程；打断取消后续生成与音频，不撤销已经完成的工具写入。语音用量进入统一统计；供应商未返回Token时保持未知，实时识别同时记录上传PCM秒数，合成记录提交字符数。消息朗读可关联所属对话。

## 独立通话与开场

普通会话列表默认展示聊天。通过 `?kind=call` 可单独读取通话记录，`?kind=all` 同时读取两类会话。通话文字和聊天消息分别保存。

原生 Android 拨号时可播放本地提示音，接通后开始计时。通话记录保存文字，不保存整段电话录音。

接通后首次静默5秒可触发一次开场。初期PCM活动与ASR speech/partial/final都会抑制这次开场，避免等待识别定稿时抢话。话题优先级为即将开始的日历日程、合适的长期事实/事件/约定、允许跟进且尚未解决的生活事件；缺少这些时才把公开兴趣简化为检索词，通过已配置的搜索寻找有可信发布时间的近7天新闻。搜索关闭、失败或日期不明时使用自然闲聊，不编造热点。开场只保存助手消息，不伪造用户消息或用户记忆证据；真实用户发言继续沿用记忆与工具流程。

## 形象如何配合说话

启用[通话形象](../call-avatar.md)后，模型可以在每轮语音前指定最多三个动作，给出相对本轮语音开头的开始时间和持续时间。例如先挥手，再微笑。客户端用实际加载的骨骼和表情执行动作，动作指令不进入朗读、字幕和记忆。

智能镜头默认展示半身。模型可以在这轮回复中选择一次临时构图，播报结束后恢复。只有角色包含完整身体时才提供全身构图。选定固定或手动镜头后，构图由用户控制。

## 其他实时传输与会话

除现有 WebSocket/gRPC 外，后端也可选 `gemini.live` 和 `openai.realtime.webrtc` 的识别、音频输出或生成操作。客户端通话页面与 ASR → 聊天/记忆/工具 → TTS 流水线继续保留，每个位置独立选模型。新会话的模态、原生工具、ICE及恢复配置见[专项说明](../live-tools-callbacks.md)。PC 网页收音仍需安全上下文和麦克风授权。手机实时通话请使用原生客户端。
