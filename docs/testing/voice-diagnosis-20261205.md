# 语音能力不可用排查（2026-12-05）

后续状态：本报告记录修复前的诊断。协议、接口地址和密钥引用现已修正，最新实测为云端资源授权拒绝 `403 / 45000030`；详见 [配置与管理页面修复报告](model-settings-fix-20261205.md)。

本次检查正在运行的服务 `http://192.168.1.15:8000`，通过现有管理 API 实测四项语音能力。结论：**消息录音转写存在协议与接口配置错配，返回上游 HTTP 400；单条 TTS、流式 TTS 已返回音频；实时 ASR 完成协议验证，尚未验证真实语音定稿。**

## 实测结果

| 用途 | 配置模型 | 结果 | 验证范围 |
| --- | --- | --- | --- |
| 消息录音转写 `stt` | `volc.bigasr.auc_turbo` | 应用 HTTP 422，上游 HTTP 400 | 内置静音 WAV 请求失败 |
| 消息朗读 `tts` | `doubao-seed-tts-3.0` | HTTP 200，返回 13,293 字节 MP3 | 短句合成成功，未人工试听 |
| 通话识别 `realtime_stt` | `seed-asr-realtime-2.0` | HTTP 200，`protocol_only` | WebSocket 握手、会话初始化及发送 40ms 静音成功；未验证真实收音、最终文本和准确率 |
| 通话播报 `realtime_tts` | `doubao-seed-tts-3.0` | HTTP 200，返回 76,964 字节 WAV | 流式短句合成收到音频，未验证浏览器播放或插话打断 |

四项密钥状态均为已配置。密钥已保存不等于所有服务已授权；本轮结果不能证明失败的 STT 服务已开通，也不能证明账户有免费额度。

测试仅使用合成静音及“语音连接测试。”短句，没有读取用户录音。测试会正常更新能力诊断状态和用量记录；前后对比确认模型绑定、服务配置、密钥状态及语音设置未变化。没有修改模型配置或开通云服务。

## 根因一：消息转写配置错配

当前 `volc-asr` 的配置为：

```text
adapter: compatible
model: volc.bigasr.auc_turbo
base_url: https://openspeech.bytedance.com/api/v3
paths.stt: /auc/bigmodel/submit
```

这组配置存在以下不兼容：

1. `compatible` 走通用录音转写实现，发送 multipart 文件及 `Authorization: Bearer`。火山原生录音识别需要其对应的 JSON 请求与专用鉴权/资源请求头。
2. `/auc/bigmodel/submit` 是标准版异步任务提交入口，当前模型标识却是极速版资源 `volc.bigasr.auc_turbo`。
3. 通用实现期待一次请求直接返回 `text`；标准版需要提交任务后查询结果。项目目前没有对应的标准版异步录音适配器，单改地址或资源 ID 仍无法完成闭环。

上游确实返回 HTTP 400；当前应用错误未披露上游具体参数错误，因此不把某一个字段断言为上游唯一拒绝原因。上述协议错配本身已经可以通过现有代码确认。

代码依据：

- [通用鉴权与录音转写](../../backend/internal/companion/multimodal.go)：`authorize` 与 `Transcribe`。
- [适配器默认路径](../../backend/internal/companion/service_adapters.go)：原生极速录音默认使用 `/api/v3/auc/bigmodel/recognize/flash`。
- [原生极速请求](../../backend/internal/companion/volcengine.go)：`volcTranscribe`。

本轮配置与较早的 [极速版授权排查](volc-asr-permission-20261205.md) 不同。旧报告记录原生适配器下的授权问题；当前实际配置为 `compatible + submit`，不能把旧的 403 授权错误直接当作本轮 400 的结论。

## 根因二：网页入口限制收音

当前可访问的 LAN 地址是 `http://192.168.1.15:8000`。按项目现行策略，局域网 HTTP 禁用麦克风录音和拨号；这项限制独立于模型是否可用。

- 本机浏览器的安全回环地址允许录音，但目前服务只绑定 `192.168.1.15`，因此 `http://localhost:8000` 无法访问。要走本机回环入口，需要调整端口绑定并确保客户端与服务运行在同一台电脑。
- 局域网网页录音需要受信任的 HTTPS。本轮没有验证 HTTPS 证书是否已被设备信任。
- 移动端 Web 实时通话按此前产品要求禁用；模型测试成功不会解除该限制。
- 播放 TTS 不需要麦克风权限。服务端收到音频也不等于浏览器已播放成功，仍需单独检查输出设备、格式及播放策略。

策略代码：[recording-policy.ts](../../shared/voice/recording-policy.ts)。

## 修复路径

1. **已有极速版权限的账户**：整组恢复匹配的原生极速适配器、接口、资源及语音密钥，再检查该应用/项目对极速版资源的授权。不能只把下拉框中的模型名改掉。
2. **只有标准版录音识别权限的账户**：实现标准版异步适配器，包含任务提交、查询、超时和失败处理，再配置匹配的资源与密钥。当前通用适配器不能直接承担该流程。
3. **实时通话**：保留独立流式 ASR/TTS 绑定，先使用满足收音条件的入口，再验证“真实收音 → 识别定稿 → 聊天生成 → 连续播放 → 插话打断”。本轮尚未证明该端到端流程通过。
4. **配置校验**：后续应在保存或诊断时提示已知的协议、路径和资源不匹配，避免允许保存后只得到笼统的 HTTP 400。

官方目前说明极速版、闲时版已退出控制台自助入口，存量用户可继续使用，新用户需要联系技术支持。因此不应把“去控制台自行开通极速版”作为所有部署者都可执行的修复步骤。

官方依据：

- [录音文件识别接入说明与版本区别](https://docs.volcengine.com/docs/doubao-voice/access-must-read-1?lang=zh)。
- [标准版任务提交接口](https://docs.volcengine.com/docs/doubao-voice/task-submission-http-1?lang=zh)。
- [实时语音识别接口](https://docs.volcengine.com/docs/doubao-voice/real-time-speech-recognition?lang=zh)。
- [Seed TTS 3.0 HTTP 流式接口](https://docs.volcengine.com/docs/doubao-voice/seed-tts-3-0-http-streaming?lang=zh)。
- [Seed TTS 3.0 WebSocket 接口](https://docs.volcengine.com/docs/doubao-voice/seed-tts-3-0-websocket?lang=zh)。

## 脱敏证据

- [四项实际请求结果](evidence/voice-diagnosis-20261205/probes.json)。
- [配置错配与前后配置对比](evidence/voice-diagnosis-20261205/configuration-findings.json)。
- [测试后的能力状态](evidence/voice-diagnosis-20261205/statuses-after.json)。

证据未保存密钥值、访问令牌、用户录音或合成音频的 Base64 内容。
