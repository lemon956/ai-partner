# 火山模型按任务配置

此方案使用已经保存的方舟密钥引用，保持 API、模型、用途三层配置。模型及参数可继续在 PC 管理后台或移动端设置中修改。

当前默认方案为 `volcengine-companion-streaming-v4`，在按任务选型上补充独立的实时识别与流式播报。它替代之前偏向 Seed 的 v1 默认绑定，依据六个候选模型的虚构任务样例筛选；详细结果与边界见 [模型评测记录](model-evaluation.md)。这是当前任务和已接通服务下的默认选择，不代表所有场景的通用排名。

| 用途 | 模型 | 配置 |
| --- | --- | --- |
| 日常陪伴 | `doubao-seed-character-260628` | 关闭深度思考，temperature=0.1，2048 输出上限 |
| 长期记忆提取、纠错、意图判断 | `deepseek-v4-1-flash-261017` | 关闭深度思考；提取 8192，意图判断 256 |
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

重排当前使用所选方舟聊天模型的 LLM 评分能力，不是 VikingDB 的 `doubao-seed-rerank` 服务。后者需要独立鉴权，目前没有可用凭据。DeepSeek 在本次 40 条候选样例中返回完整 40 项，约 1.75 秒，低于系统 4 秒重排预算；这只是本机一次测量，不是延迟保证。重排只参与语义相关性评分，不改变事实置信度。原有时间衰减、证据、修正和遗忘规则继续由 Go 与 PostgreSQL 管理。

模型与操作保留 Seed Pro、Seed Lite、Kimi K3.1 Pro、GLM 5.3 Flash 供各用途下拉选择。当前方舟 Kimi 版本只接受 `temperature=0.6`，预设已设置；后台任务会遵守所选模型和用途配置的温度，不再强制改成 0.1。

向量接口 `/embeddings/multimodal` 返回单个融合向量。适配器对独立记忆分别请求，不把多条记忆错误融合为一条；模型、版本和维度参与索引隔离。当前保存的是文本记忆，配置多模态向量模型不会自动让图片进入长期记忆。

## 生效与重启

项目 `.env` 中显式启用：

```dotenv
PARTNER_INITIAL_MODEL_PRESET=volcengine-companion-streaming-v4
```

Compose 将该变量传给 Go。重建并启动：

```fish
sudo docker compose up -d --build
```

新服务在启动时完成第 7 版数据库迁移，随后在单个事务中：

1. 备份当前模型库到 `model_preset_history.previous_catalog`。
2. 保留原有模型连接，添加火山模型及用途绑定。
3. 新配置按上表建立默认用途；已有火山方案则保留原有模型与参数，只补充缺失的实时用途。
4. 写入该方案已应用的记录。

同一方案只应用一次。当前任务方案与 v1 使用独立的历史记录：已经应用过 v1 的部署也能显式切换到当前方案，并先备份当时的模型库。以后重启会保留后台的手动修改；不会反复覆盖模型选择。方案未显式启用时，不改变现有模型库。原配置及模型库快照另存于本机 `.backups/volcengine-tasks-v2-*`，其中含凭据的文件使用仅用户可读的权限，不应上传。

本机 2026-11-30 的验证进程曾误读项目 `.env`，提前对正式数据库完成了第 7 版迁移和 v2 方案应用。模型库已通过管理 API 恢复到验证前的内容，设置接口恢复正常；只读核查在迁移后的 5 秒窗口内没有任务更新。新增历史表和迁移记录保留，未执行删表回滚。后续方案使用独立标识（当前为 streaming-v4），重建后会正常应用，不受 v2 记录影响。旧镜像不兼容第 7 版数据库，下一次启动需要执行上面的重建命令。

需要检查首次应用前的模型库，可查询：

```sql
SELECT previous_catalog, applied_revision, applied_at
FROM model_preset_history
WHERE id = 'volcengine-companion-streaming-v4';
```

恢复时应把备份作为模型库草稿，并使用当前版本号通过管理 API 保存；不要直接写业务表或删除应用记录。

开发环境可生成不含密钥值的模型方案：

```fish
cd backend
go run ./cmd/partner-model-plan
# 合并已有模型库导出：
go run ./cmd/partner-model-plan -input /绝对路径/catalog.json
```

## 密钥与语音状态

2026-12-09 更新：为解决局域网上传无法满足 URL 输入的问题，新增可选的 `volc.asr.upload` 音频分片直传驱动，首次火山方案的录音用途默认绑定该模型。后台仍可显式选择 URL 异步任务或已有授权的同步接口；已应用过预设的部署不自动更换绑定。直传的语音资源授权与 12 月 7 日已验证的文件任务授权不同，不能用历史 URL 测试代替直传真正调用。配置和验证范围见 [音频上传修复报告](testing/asr-upload-20261209.md)。

2026-12-07 更新：当前语音专用密钥已通过录音文件识别 2.0 的真实公开样本测试。原 `volc.bigasr.auc_turbo` 同步接口返回 403 / 45000030，已将本机录音模型改为配套异步协议与 `volc.seedasr.auc`。旧接口保留供存量授权账号选择，不再作为新部署火山方案的录音用途绑定。本机暂未配置云端可访问的媒体暂存入口，URL 识别成功不表示局域网上传成功。详见 [定位与修复报告](testing/asr-resource-repair-20261207.md)。下文较早的 401 记录属于使用方舟 Key 的历史结果。

方舟连接会复用已绑定到官方 `ark.cn-beijing.volces.com` 的密钥引用。语音连接使用独立的 `PARTNER_MODEL_VOLCENGINE_SPEECH_KEY`；若识别和合成使用不同 Key，可分别修改其引用。

Seedream 5.0 Flash 在当前账户返回 ModelNotOpen，因此此方案选择已实测可用的 Seedream 5.5。

已保存的方舟 Key 成功调用 DeepSeek、Character、Seed Pro、Seed Lite、Kimi、GLM、2048 维向量与 Seedream 5.5 生图；前次使用同一 Key 调用豆包 ASR、TTS 返回 401。因此语音模型与适配已准备，但必须填写具有语音服务权限的 Key 才能使用。可在「服务连接与密钥 → 录音转文字 / 文字转语音」填写，不需要把 Key 发到聊天中。

缺少语音 Key 时，能力接口及客户端会禁用对应语音入口；凭据已填写不等于平台服务一定已开通，需要再点击能力测试确认。

默认连续通话已实现双向流式 ASR、增量 TTS 与跨端 PCM 播放；旧端侧 VAD + HTTP 模式仍可选。部署与验证边界见 [流式语音说明](realtime-voice.md)。真实语音服务还需要独立凭据和开通权限，不能把模拟协议测试当作真机语音验收。手动录音转写和单条朗读保留；使用火山录音转文字同步接口时，网页麦克风录音会在本机转为 WAV，上传文件仍需 WAV / MP3 / OGG。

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
