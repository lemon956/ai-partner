# 配置实时通话

## 启用

1. 在「服务与密钥」填写语音供应商的地址和密钥。确认账号已开通流式识别和流式合成。
2. 在「模型库」分别保存识别、合成模型。在「功能模型 → 语音与音频」为「通话实时转文字」和「通话实时语音合成」选择对应操作，保存本页。
3. 打开「陪伴设置 → 通话设置」。按图选择 ①「流式对话（低延迟）」和 ②「平衡」。保存后重新发起通话。

![通话设置，① 通话模式，② 实时识别档位](images/setup/voice.png)

使用豆包语音时，先按[语音控制台截图](#豆包语音控制台)检查服务、密钥和音色。

## 试拨电话

使用 Android 0.8.10 客户端，可以先试用内置的小芽，也可以在后台[上传 3D 通话形象](call-avatar.md)并预览动作。

在「功能概览」验证实时电话。回到聊天页，点电话按钮并授权麦克风。说一句话，确认出现字幕并能听见回复。验证和实际通话都可能计费。

- PC 网页需使用可信 HTTPS 或本机 localhost、127.0.0.1。手机请使用[原生 Android](android-client.md) 或[原生鸿蒙](harmony-client.md)客户端。
- 反向代理需支持 WebSocket 升级。局域网证书设置见[局域网 HTTPS](lan-https.md)。
- 如果聊天语音条能播放但无法通话，请检查上面两个实时用途。录音消息转文字和消息朗读需要分别配置。

[查看通话流程和打断机制](voice-principles.md)

## 豆包语音控制台

以下是使用豆包语音时的准备步骤。只接入其他服务时，可直接查看[用途与协议](#配置与预设)。

1. 在控制台选择项目，从「概览」进入服务开通页。确认实时语音识别和语音合成均已开通。若还需转写聊天里的录音文件，单独核对录音识别资源。

![豆包语音概览的快速开始区域，核对项目和开通服务入口](images/setup/speech-activate.png)

截图来源为[火山引擎 · 豆包语音控制台](https://docs.volcengine.com/docs/doubao-voice/quick-start-new-console?lang=zh)。

2. 在该项目的「API Key 管理」中创建密钥。将它保存到栖伴「服务与密钥」的语音连接。方舟模型目录的密钥和栖伴登录令牌各有用途，请分开保存。

![豆包语音 API Key 管理中的创建窗口](images/setup/speech-key.png)

截图来源为[火山引擎 · 豆包语音控制台](https://docs.volcengine.com/docs/doubao-voice/quick-start-new-console?lang=zh)。

3. 在「音色库」里试听音色，用卡片的更多菜单复制音色 ID。在栖伴「模型库」对应的语音合成操作中填入该 ID。

![在音色库中打开音色卡片的更多选项，获取音色 ID](images/setup/speech-voice.png)

截图来源为[火山引擎 · 豆包语音控制台](https://docs.volcengine.com/docs/doubao-voice/quick-start-new-console?lang=zh)。

## 配置与预设

下表给出可选的火山语音示例。

| 用途 | 能力 | 可选预设模型示例 | 协议兼容配置示例 |
| --- | --- | --- | --- |
| `realtime_stt` | `stt_stream` | `seed-asr-realtime-2.0` | `volc.asr.realtime` |
| `realtime_tts` | `tts_stream` | `doubao-seed-tts-3.0` | `volc.tts.websocket` |
| `stt` | `stt` | 账号已开通的录音识别模型 | HTTP 录音转写 |
| `tts` | `tts` | 账号已开通的朗读模型 | HTTP 音频合成 |

火山语音的服务根地址填写 `https://openspeech.bytedance.com`。后端按所选流式协议建立 WSS 连接。路径在模型操作或兼容声明中维护。

首次部署预设：

```dotenv
PARTNER_INITIAL_MODEL_PRESET=volcengine-companion-streaming-v4
```

此预设用于部署初始化。已经手动配置的服务可以直接在后台添加两个实时用途。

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

`vad_http` 模式由客户端分段收音，通过 HTTP 转写并分句播放。切换通话模式不会改变聊天中的录音消息和单条朗读用途。
