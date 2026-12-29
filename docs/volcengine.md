# 火山模型按任务配置

打开「管理后台 → 服务与密钥 → [一键接入火山方舟](ark-model-discovery.md)」，填写方舟 API Key 即可保存服务、密钥和兼容模型。再到「功能模型」分配用途。豆包语音需要单独配置。

下表以可选预设 `volcengine-companion-streaming-v4` 为例。实际可选模型以账号开通情况为准。

| 用途 | 模型 | 配置 |
| --- | --- | --- |
| 日常陪伴 | `doubao-seed-character-260628` | 关闭深度思考，temperature=0.1，2048 输出上限 |
| 长期记忆提取、纠错、意图判断 | `deepseek-v4-1-flash-261017` | 关闭深度思考，记忆整理 8192，逐轮信息提取与意图判断按输入长度动态分配，最多 3072 |
| 短期摘要与会话状态 | `deepseek-v4-1-flash-261017` | 4096 输出上限 |
| 记忆候选重排 | `deepseek-v4-1-flash-261017` | 结构化相关性评分，1536 输出上限 |
| 图片理解 | `deepseek-v4-1-flash-261017` | 与记忆、工具独立绑定，可分别替换 |
| 工具规划 | `deepseek-v4-1-flash-261017` | 关闭深度思考，4096 输出上限 |
| 图片生成、参考图编辑 | `doubao-seedream-5-5-261028` | `2048x2048`，原生 JSON 图片接口 |
| 记忆向量 | `doubao-embedding-vision-251215` | 2048 维，每条记忆分别生成向量 |
| 通话实时转文字 | `seed-asr-realtime-2.0` | 独立 realtime_stt，双向 WebSocket |
| 通话实时语音合成 | `doubao-seed-tts-3.0` | 独立 realtime_tts，24 kHz PCM |
| 录音消息转文字 | `volc.seedasr.sauc.duration` | 本地音频经二进制 WebSocket 分片发送，无需音频 URL；独立流式识别资源授权 |
| 消息朗读、分段兼容播报 | `doubao-seed-tts-3.0` | 默认中文团子 3.0 音色，可自行替换 |

重排由所选方舟聊天模型进行评分。VikingDB 重排服务需要独立鉴权。

模型与操作保留 Seed Pro、Seed Lite、Kimi K3.1 Pro、GLM 5.3 Flash 供各用途下拉选择。当前方舟 Kimi 版本只接受 `temperature=0.6`，预设已设置；后台任务会遵守所选模型和用途配置的温度，不再强制改成 0.1。

向量接口 `/embeddings/multimodal` 返回单个融合向量。适配器对独立记忆分别请求，不把多条记忆错误融合为一条；模型、版本和维度参与索引隔离。当前保存的是文本记忆，配置多模态向量模型不会自动让图片进入长期记忆。

## 生效与重启

项目 `.env` 中显式启用：

```dotenv
PARTNER_INITIAL_MODEL_PRESET=volcengine-companion-streaming-v4
```

Compose 将该变量传给 Go。重建并启动：

**Bash / Zsh · Fish**

```sh
docker compose up -d --build
```

新服务在启动时完成第 7 版数据库迁移，随后在单个事务中：

1. 备份当前模型库到 `model_preset_history.previous_catalog`。
2. 保留原有模型连接，添加火山模型及用途绑定。
3. 新配置按上表建立默认用途；已有火山方案则保留原有模型与参数，只补充缺失的实时用途。
4. 写入该方案已应用的记录。

同一方案只应用一次。当前任务方案与 v1 使用独立的历史记录：已经应用过 v1 的部署也能显式切换到当前方案，并先备份当时的模型库。以后重启会保留后台的手动修改；不会反复覆盖模型选择。方案未显式启用时，不改变现有模型库。原配置及模型库快照另存于本机 `.backups/volcengine-tasks-v2-*`，其中含凭据的文件使用仅用户可读的权限，不应上传。

需要检查首次应用前的模型库，可查询：

```sql
SELECT previous_catalog, applied_revision, applied_at
FROM model_preset_history
WHERE id = 'volcengine-companion-streaming-v4';
```

恢复时应把备份作为模型库草稿，并使用当前版本号通过管理 API 保存；不要直接写业务表或删除应用记录。

开发环境可生成不含密钥值的模型方案：

**Bash / Zsh · Fish**

```sh
cd backend
go run ./cmd/partner-model-plan
```

要合并已有模型库导出，在同一目录执行以下命令。

**Bash / Zsh · Fish**

```sh
go run ./cmd/partner-model-plan -input /绝对路径/catalog.json
```

## 密钥与语音权限

方舟连接可复用绑定到 `ark.cn-beijing.volces.com` 的密钥引用。语音服务单独配置 `PARTNER_MODEL_VOLCENGINE_SPEECH_KEY`。识别与合成使用不同密钥时，在管理后台分别填写对应连接。

- 录音消息使用分片直传时，选择 `volc.asr.upload`。使用 URL 输入的异步协议时，音频地址需能被服务商访问。
- 在「功能概览」分别测试录音转写、实时识别、消息朗读和实时合成。各项授权由服务商独立管理。
- 通话链路与麦克风权限见[实时通话配置](realtime-voice.md)。

## 官方接口依据

- [方舟模型目录](https://docs.volcengine.com/docs/ark/model-list?lang=zh)
- [深度思考开关](https://docs.volcengine.com/docs/ark/deep-thinking?lang=zh)
- [多模态向量 API](https://docs.volcengine.com/docs/ark/multimodal-vectorization-api?lang=zh)
- [图片生成与参考图编辑](https://ark.volcengine.com/region:cn-beijing/docs/image-generation-api)
- [录音转文字同步接口](https://docs.volcengine.com/docs/doubao-voice/large-model-recording-file-lite-recognition-api?lang=zh)
- [TTS 3.0 HTTP JSONL](https://docs.volcengine.com/docs/doubao-voice/seed-tts-3-0-http-streaming?lang=zh)

## 录音识别报 HTTP 403 / 45000030

这类错误应先核对语音凭据所属应用/项目对**实际请求资源**的授权。Key已经保存、流式识别已开通，都不能代替录音文件识别资源授权。

当前消息录音/语音气泡使用`stt`用途，与电话的`realtime_stt`分别配置。录音转文字同步适配器目前请求：

```text
协议：volcengine_asr
POST https://openspeech.bytedance.com/api/v3/auc/bigmodel/recognize/flash
X-Api-Resource-Id: volc.bigasr.auc_turbo
X-Api-Key: 后端读取的语音专用Key
```

该接口与资源标识已按[官方录音转文字同步接口文档](https://docs.volcengine.com/docs/doubao-voice/large-model-recording-file-lite-recognition-api?lang=zh)核对。文档当前归入历史接口。控制台“录音文件识别2.0”和该历史接口的资源不能仅凭名称相近视为兼容；开通时需确认权限包含实际请求的`volc.bigasr.auc_turbo`。如果账户仅能开通其他版本，应按其官方文档配套适配接口与资源，不要只修改模型ID。

排查入口：

1. [豆包语音 → 开发者 → 开通管理](https://console.volcengine.com/speech/new/setting/activate?projectName=default)：核对录音文件识别及对应录音资源。流式识别、端到端语音、TTS等分别授权。
2. 同一应用/项目的API Key管理：确认使用语音专用Key，且具有对应资源范围。
3. 项目后台“服务连接与密钥”核对语音连接；“模型与操作”查看实际资源ID和协议；“用途绑定 → 语音”确认语音识别STT绑定。
4. 授权完成后，在模型与操作运行STT能力测试，再发送一条短语音。配置未变化时，不需要仅为云端授权变化重建应用。

代码现在区分资源拒绝、空/静音音频、格式错误、参数错误、服务繁忙和普通鉴权错误，避免每种错误都提示更换Key。403/45000030会显示实际配置的资源与具体入口，若供应商返回格式有效的日志ID也会提供，以便向供应商排查。不会回显任意响应消息/响应体或密钥，不自动切换模型、重试购买或开通服务。配置诊断会补充录音与流式授权区别。
