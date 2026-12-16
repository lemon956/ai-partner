# 双向流式语音通话

当前通话采用「流式 ASR → 原有聊天、记忆与工具 → 流式 TTS」。聊天模型、记忆模型、工具规划模型与两项实时语音模型独立配置。原有录音转写、上传录音、单条朗读继续使用各自 HTTP 接口。

当前入口为 PC 网页和 Kotlin 原生 Android。原 uni-app x 移动网页及 iOS/鸿蒙工程已移除，`/client/` 返回 410。

## 启用

1. 在项目目录执行 `sudo docker compose up -d --build`，部署新后端及 PC 与管理后台两份静态产物。
2. 打开 `/admin` →「服务连接与密钥」，填写具有实时语音服务权限的 API Key。实时 ASR 与实时 TTS 默认引用 `PARTNER_MODEL_VOLCENGINE_SPEECH_KEY`，也可分别使用不同的密钥引用。
3. 在「用途绑定」确认「通话实时转文字」「通话实时语音合成」已选择模型；消息框的 STT、TTS 是另外两个用途。
4. 在「语音通话设置」选择「双向流式通话」，调整识别档位、停顿断句、插话和通话时长。语音参数用于下一次通话，通话中不切换模型。
5. 返回聊天页，点击电话按钮，在准备页开始通话并授权麦克风。识别字幕实时显示，定稿后保存到独立的通话记录，不混入文字聊天；可静音、插话、手动打断或挂断。

浏览器收音支持受信任 HTTPS，以及浏览器认可的安全回环 HTTP localhost/127.0.0.1。局域网 HTTP 不提供收音。原生Android可使用可达的HTTP/WS或HTTPS/WSS后端。反向代理需要允许 WebSocket Upgrade，并将连接空闲超时设为适合持续通话的值。麦克风权限仅在主动开始通话时申请。

手机通过局域网 IP 使用时，可以启用项目自带的 HTTPS 入口；标准部署、网页扫码与手机信任步骤见 [局域网 HTTPS](lan-https.md)。

也可在 `.env` 设置语音 Key；Compose 已转发该变量。后台保存 Key 时写入的是容器配置文件，不能把宿主机配置文件与已有 Docker 配置卷当作同一个文件。无需把密钥放进客户端或发送到聊天中。

## 配置与预设

新增模型用途和能力：

| 用途 | 能力 | 可选预设模型示例 | 协议兼容配置示例 |
| --- | --- | --- | --- |
| `realtime_stt` | `stt_stream` | `seed-asr-realtime-2.0` | `volc.asr.realtime` |
| `realtime_tts` | `tts_stream` | `doubao-seed-tts-3.0` | `volc.tts.websocket` |
| `stt` | `stt` | 原有录音识别模型 | HTTP 录音转写 |
| `tts` | `tts` | 原有朗读模型 | HTTP 音频合成 |

API 根地址仍填写 `https://…`，后端流式适配器将连接转换为 WSS，不需要在普通 HTTP 模型接口中硬填 WebSocket 地址。新配置在模型操作或兼容声明中维护路径；连接中的旧 `paths` 仅用于兼容导入。该模型表为可选示例，通用能力与用途见[整体框架](framework.md)。

首次部署预设：

```dotenv
PARTNER_INITIAL_MODEL_PRESET=volcengine-companion-streaming-v4
```

v4 有独立的一次性应用标记与模型库备份。对于已存在 Character 等火山方案模型的配置，只补充实时连接、模型与缺失的实时绑定，保留其他模型选择和参数；新配置则继承按任务选择的默认模型。重复启动不覆盖手动修改。添加服务预设作为草稿时仍不自动绑定任何用途。

语音设置示例，合并到 `settings`：

```yaml
voice:
  transport: streaming       # streaming / vad_http
  asr_delay: medium          # low / medium / high
  session_minutes: 30        # 1–120
  silence_ms: 750            # 服务端断句停顿阈值
  threshold: 0.015           # 本地快速插话检测门限
  minimum_ms: 250            # 分段 HTTP 模式最短有效音频
  maximum_ms: 30000          # 分段 HTTP 模式每段收音上限
  max_playback_characters: 8000
  barge_in: true
```

`vad_http` 保留旧通话方案：端侧分段、HTTP 转写、分句音频播放。切换模式不会改变消息框录音和单条朗读用途。配置了 Key 只代表凭据存在，服务是否开通仍需测试确认。

## 链路与消息

客户端先通过已登录的 HTTP 会话获取一次性通话票据，再连接 Go 的 WebSocket。票据有效期 30 秒、只能使用一次、绑定聊天和登录凭据。个人访问令牌、模型 Key 不放进 WebSocket URL；用户退出或设备会话被撤销后，连接会在后续校验中结束。

```text
POST /api/voice/sessions    {"conversation_id":"…"}
GET  /api/voice/realtime?ticket=一次性票据
```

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
| Go → 客户端 | `chat.event` | 原有消息、文字增量、工具结果、图片和完成事件 |
| Go → 客户端 | `audio.delta` / `audio.done` | 24 kHz 单声道 PCM 音频块／合成结束 |
| Go → 客户端 | `response.interrupted` / `response.done` | 回答中断／本轮结束 |
| Go → 客户端 | `warning` / `error` | 局部播报失败／通话失败 |

此表是本应用的客户端协议，不是宣称所有供应商都遵守同一套语音接口。Go 的 `ASRStream`、`SpeechStream` 与 `VoiceStreamProvider` 隔离供应商差异；当前包含火山 ASR、TTS 适配，接入其他协议时实现对应适配器。

Go 只在最终识别完成后提交用户轮次，按 item ID 去重；`conversation.item.done` 不当作识别定稿。每轮调用与 HTTP 聊天共用业务入口，包括记忆检索、工具执行、消息保存、语义即时记忆和周期提取。

临时字幕不入库、不触发工具或记忆。助手回复被打断时保留已有文字并标记 `interrupted`；上下文已有中断提示。原始音频只用于传输和播放，不保存到业务数据库。

## 播放与取消

聊天文字按短语／分句送入 TTS，同一轮使用 WebSocket 的 text + flush 批次，边返回音频边播放；每轮结束发送 close。打断时取消本轮上下文并关闭其 TTS 连接，新一轮使用新连接，不依赖供应商尚未明确保证的打断后连接复用行为。

Web 直接调度 PCM AudioBuffer 队列，避免逐块解码不完整的 MP3 文件。Android 在独立 Kotlin 工程中使用 AudioTrack；原 iOS/鸿蒙音频桥接已随 uni-app x 删除。

播放端消费后发送确认，Go 最多保留约一秒的未确认音频额度；系统硬件播放缓冲另计。Android 采用播放进度确认。音频不会无限积压；网络与播放错误会明确结束或提示失败。

本地语音检测优先清空播放缓存并请求打断，云端 ASR 仍持续识别后续话语。Go 同时取消旧聊天、合成和发送，所有音频与聊天增量带轮次标识，迟到的旧结果被丢弃。静音会关闭当前识别连接，恢复时新建连接，避免旧转写跨静音边界进入聊天。

## 验证范围

旧跨平台方案的历史验证：已通过模拟上游 WebSocket 和隔离 PostgreSQL 的测试：ASR 临时／定稿区别、定稿去重、TTS 协议与跨片段 PCM 拼接、生成期间播放、插话取消与消息保存、静音恢复、原登录凭据撤销、票据单次使用与过期、来源校验、音频发送额度。另通过完整 Go 竞态测试、41 项客户端测试、PC 与移动 Web 构建，以及三种原生源工程导出。

配置页面已在隔离浏览器检查：两个实时用途独立选择，流式模式／档位／时长可配置，缺少 Key 时拨打按钮禁用。未授予浏览器真实麦克风权限、未调用真实语音服务。当前 Android 签名安装包的真机收放音、回声与蓝牙路由仍需设备验收；iOS/鸿蒙旧工程已移除。

官方协议：[实时 ASR](https://docs.volcengine.com/docs/doubao-voice/real-time-speech-recognition?lang=en)、[TTS 3.0 WebSocket](https://docs.volcengine.com/docs/doubao-voice/seed-tts-3-0-websocket?lang=zh)。


## 播放状态与用量

音频窗口累计发送字节和有效消费确认，排空不会消耗下一轮播放额度。`response.playback` 单独报告 completed/interrupted/failed/unconfirmed，与文字生成结束分开；记录可通过会话 voice-playback 接口查询。设备消费确认不代表本人确实听到。上下文对未完整播放的回复加入提示，避免默认已经传达全文。

记录每轮首个文字、首个音频和完整处理耗时，用于定位识别之后的模型与播报延迟。临时ASR字幕不触发记忆或工具，最终文字共用原有会话流程；打断取消后续生成与音频，不撤销已经完成的工具写入。语音用量进入统一统计；供应商未返回Token时保持未知，实时识别同时记录上传PCM秒数，合成记录提交字符数。消息朗读可关联所属对话。

## 独立通话与开场

后端0.4.0新增`conversations.kind=chat|call`。普通历史API默认返回文字会话，`?kind=call`读取通话，`?kind=all`用于全量查看。旧客户端用文字会话申请实时会话时，后端会分配独立通话ID。旧的混合实录保留原样，不以关键词猜测迁移。

原生Android点击电话后显示拨号动画与本地提示音，收到`session.ready`后才开始计时。挂断、失败或退出会关闭音频与动画并结束记录。通话实录是文字，不代表已录制整段电话音频。

接通后首次静默5秒可触发一次开场。初期PCM活动与ASR speech/partial/final都会抑制这次开场，避免等待识别定稿时抢话。话题优先级为近期日程与提醒、合适的长期事实/事件/约定、允许跟进且尚未解决的生活事件；缺少这些时才把公开兴趣简化为检索词，通过已配置的搜索寻找有可信发布时间的近7天新闻。搜索关闭、失败或日期不明时使用自然闲聊，不编造热点。开场只保存助手消息，不伪造用户消息或用户记忆证据；真实用户发言继续沿用记忆与工具流程。


## 其他实时传输与会话

除现有 WebSocket/gRPC 外，后端也可选 `gemini.live` 和 `openai.realtime.webrtc` 的识别、音频输出或生成操作。客户端通话页面与 ASR → 聊天/记忆/工具 → TTS 流水线继续保留，每个位置独立选模型。新会话的模态、原生工具、ICE及恢复配置见[专项说明](live-tools-callbacks.md)。后端 WebRTC 不改变浏览器收音来源限制，不改变原移动网页已退役的状态。
