# 配置实时通话

## 启用

1. 在「服务与密钥」填写语音供应商的地址和密钥。确认账号已开通流式识别和流式合成。
2. 在「模型库」分别保存识别、合成模型。在「功能模型 → 语音与音频」为「通话实时转文字」和「通话实时语音合成」选择对应操作，保存本页。
3. 打开「陪伴设置 → 通话设置」。按图选择 ①「流式对话（低延迟）」和 ②「平衡」。保存后重新发起通话。

![通话设置，① 通话模式，② 实时识别档位](images/setup/voice.png)

## 试拨电话

在「功能概览」验证实时电话。回到聊天页，点电话按钮并授权麦克风。说一句话，确认出现字幕并能听见回复。验证和实际通话都可能计费。

- PC 网页需使用可信 HTTPS 或本机 localhost、127.0.0.1。手机请使用[原生 Android](android-client.md) 或[原生鸿蒙](harmony-client.md)客户端。
- 反向代理需支持 WebSocket 升级。局域网证书设置见[局域网 HTTPS](lan-https.md)。
- 如果聊天语音条能播放但无法通话，请检查上面两个实时用途。录音消息转文字和消息朗读需要分别配置。

[查看通话流程和打断机制](voice-principles.md)

## 配置与预设

下表给出可选的火山语音示例。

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
