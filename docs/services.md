# 外部服务与通用兼容配置

服务是整体框架的外部依赖，模型能力、调用方式、驱动、兼容配置、连接、操作与用途分别维护，见[框架概念](framework.md)。预设只生成可编辑草稿，不替换用途绑定、不自动发起外部请求，也不承诺账号权限或免费额度。

下文保留部分旧 `adapter` 配置作为兼容示例；新配置采用显式操作，见[协议指南](model-protocols.md)、[多能力 YAML](../config/protocols.example.yaml)与[可配置兼容 YAML](../config/protocol-compatibilities.example.yaml)。

## 管理后台配置

1. 使用内置兼容配置，或先在“协议兼容配置”选择驱动建立自己的字段/路径映射。
2. 在“服务连接与密钥”维护实际根地址、鉴权方式和密钥引用；可以从预设生成草稿。
3. 在“模型与操作”声明具体能力、兼容配置、版本、调用方式及模型/资源参数，分别保存。
4. 在“用途绑定”为对话、记忆、摘要、工具规划、图片、语音及检索选择模型操作。
5. 运行“模型调用测试”；完整响应、事件流和异步任务分别验证。静音探测只检查协议，真实能力和质量另用实际样本验收。

协议兼容配置和模型目录存 PostgreSQL，已保存配置供后续请求使用；在途异步任务保留提交快照。被引用的模型、连接或兼容声明需要先替换引用再删除。实际云端权限由运营商控制。


## 每种能力的通用协议

选择 `adapter: compatible` 可连接任意实现以下格式的服务或自建网关。根地址通常包含 `/v1`，下表路径会接在根地址后。`api_key_env` 非空且配置了密钥时使用 `Authorization: Bearer …`；无密钥的本地服务可留空。

| 场景 | 路径配置键 | 默认接口 | 格式 |
| --- | --- | --- | --- |
| 对话、记忆提取、摘要、工具规划 | `chat` | `POST /chat/completions` | OpenAI Chat Completions SSE，结束使用 `[DONE]` 或正常结束标记 |
| 图片理解 | `chat` | `POST /chat/completions` | 消息包含 `text`、`image_url` 内容项；图片使用 data URL |
| 图片生成 | `image` | `POST /images/generations` | JSON `model,prompt,n,size`；返回 `data[].b64_json` 或 `data[].url` |
| 图片编辑 | `image_edit` | `POST /images/edits` | multipart `model,prompt,n,size,image`；返回格式同图片生成 |
| 语音识别 | `stt` | `POST /audio/transcriptions` | multipart `model,file,response_format=json`，可选 `language`；返回 `{"text":"…"}` |
| 语音合成 | `tts` | `POST /audio/speech` | JSON `model,input,voice,response_format`；返回 MP3/WAV 二进制 |
| 记忆向量 | `embedding` | `POST /embeddings` | JSON `model,input,encoding_format=float`；返回 `data[].index,embedding` |
| 记忆重排 | `rerank` | `POST /rerank` | JSON `model,query,documents,top_n`；返回 `results[].index,relevance_score`，分数为 0–1 |

重排服务之间并无统一的 OpenAI 标准，上表是项目采用的兼容格式。其他字段格式可建立兼容映射，新的传输/编码仍需扩展驱动。

模型声明 `image` 且 `image_api: chat` 时，也支持通过 Chat Completions 请求文字与图片输出，图片使用 `image_url` 内容项或 `delta.images[].image_url.url`。图片理解、图片生成仍分别选择用途绑定。模型声明能力必须与实际服务一致。

每个模型操作都可以展开「操作路径、扩展参数与执行策略」覆盖默认路径，原有连接上的路径继续兼容。例如自己的网关可使用 `/inference/chat`、`/speech/transcribe`；留空则沿用默认值。路径不包含域名、查询参数或密钥。

## 可选服务预设与适配器

| 预设 | 协议 | 用途 | 关键配置 |
| --- | --- | --- | --- |
| 硅基流动 | `siliconflow` | SenseVoice STT、Kolors 生图、BGE 向量与重排 | 根地址 `https://api.siliconflow.cn/v1`；一个密钥可用于多模型 |
| Groq Whisper | `compatible` | STT | 根地址 `https://api.groq.com/openai/v1`；示例 `whisper-large-v3-turbo` |
| Azure Speech STT | `azure_speech` | STT | 根地址 `https://<region>.stt.speech.microsoft.com`；语言 `zh-CN`；模型字段用 `azure-speech` 作为本地标识，不发送给 Azure |
| Azure Speech TTS | `azure_speech` | TTS | 根地址 `https://<region>.tts.speech.microsoft.com`；音色如 `zh-CN-XiaoxiaoNeural`；可与 STT 共用 Key |
| ElevenLabs TTS | `elevenlabs` | TTS | 根地址 `https://api.elevenlabs.io/v1`；填写 `model_id` 与账户可用的 `voice_id` |
| Gemini 对话与看图 | `compatible` | 对话、图片理解 | 根地址 `https://generativelanguage.googleapis.com/v1beta/openai`；预设模型可自行替换 |

硅基流动的图片接口使用 `image_size` 请求字段和 `images[].url` 返回字段，后端会适配并保存图片；不能仅因路径相同就当成通用 Images API。编辑使用同一生成端点，参考图通过 JSON data URL 传入，实际图数量和编辑能力取决于模型，当前适配最多 3 张。

Azure 使用 `Ocp-Apim-Subscription-Key`，TTS 发送经过转义的 SSML。STT 当前接入短音频 REST：16 kHz、单声道、16 位 PCM WAV，每段最多 60 秒；连续语音录音已使用该格式。手动上传 WebM、M4A 等格式时请选择支持该格式的其他 STT。Azure 只返回最终识别结果，不提供中间结果。

ElevenLabs 使用 `xi-api-key`，TTS 路径会追加 `voice_id`；MP3 使用 `mp3_44100_128`，WAV 请求 `pcm_16000` 后在后端封装 WAV 文件头。自定义 TTS 路径配置填写前缀，不填写 voice_id。

预设不承诺免费额度或永久免费。配额、模型权限和价格由服务商控制，项目不会自动升级付费套餐。连续语音默认使用独立的双向流式 ASR 与增量 TTS 适配器；分段 HTTP 模式仍可选。添加服务预设不自动绑定用途，也不会在缺少有效凭据时发起通话。

协议参考：[Groq 转录](https://console.groq.com/docs/speech-to-text)、[硅基流动图片](https://api-docs.siliconflow.cn/docs/api/images-generations-post)、[Azure STT](https://learn.microsoft.com/en-us/azure/ai-services/speech-service/rest-speech-to-text-short)、[Azure TTS](https://learn.microsoft.com/en-us/azure/ai-services/speech-service/rest-text-to-speech)、[ElevenLabs TTS](https://elevenlabs.io/docs/api-reference/text-to-speech/convert)、[Gemini 兼容接口](https://ai.google.dev/gemini-api/docs/openai)。

## 使用配置文件

在实际 `partner.yaml` 的对应位置维护 API、模型和用途绑定。下面是各部分的示例，合并到现有 `settings`，保留其他角色、记忆和系统配置：

```yaml
settings:
  endpoints:
    - id: my-gateway
      name: 我的通用兼容服务
      adapter: compatible
      base_url: https://gateway.example/v1
      api_key_env: PARTNER_MODEL_API_KEY
      enabled: true
      paths: # 可选，只写需要覆盖的接口
        chat: /chat/completions
        stt: /audio/transcriptions
        tts: /audio/speech
    - id: siliconflow
      name: 硅基流动
      adapter: siliconflow
      base_url: https://api.siliconflow.cn/v1
      api_key_env: PARTNER_MODEL_SILICONFLOW_KEY
      enabled: true
    - id: azure-tts
      name: Azure TTS
      adapter: azure_speech
      base_url: https://eastasia.tts.speech.microsoft.com
      api_key_env: PARTNER_MODEL_AZURE_SPEECH_KEY
      enabled: true
  profiles:
    - id: chat
      endpoint_id: my-gateway
      name: 对话与看图
      model: 填写自己的模型标识
      capabilities: [chat, vision]
    - id: sensevoice
      endpoint_id: siliconflow
      name: 中文语音识别
      model: FunAudioLLM/SenseVoiceSmall
      capabilities: [stt]
    - id: kolors
      endpoint_id: siliconflow
      name: 图片生成
      model: Kwai-Kolors/Kolors
      capabilities: [image]
      image_api: images
      image_size: 1024x1024
    - id: tts
      endpoint_id: azure-tts
      name: 中文播报
      model: azure-speech
      capabilities: [tts]
      language: zh-CN
      voice: zh-CN-XiaoxiaoNeural
      response_format: mp3
    - id: embedding
      endpoint_id: siliconflow
      name: 记忆向量
      model: BAAI/bge-m3
      capabilities: [embedding]
      embedding_version: "1"
    - id: rerank
      endpoint_id: siliconflow
      name: 记忆重排
      model: BAAI/bge-reranker-v2-m3
      capabilities: [rerank]
  model_bindings:
    chat: {model_id: chat}
    memory: {model_id: chat, temperature: 0.1}
    summary: {model_id: chat, temperature: 0.1}
    tools: {model_id: chat, temperature: 0.1}
    vision: {model_id: chat}
    image: {model_id: kolors}
    stt: {model_id: sensevoice}
    tts: {model_id: tts}
    embedding: {model_id: embedding}
    rerank: {model_id: rerank}
```

密钥可以通过后台填写，或在文件顶层的 `secrets` 中维护，例如：

```yaml
secrets:
  PARTNER_MODEL_API_KEY: 填写自己的Key
  PARTNER_MODEL_SILICONFLOW_KEY: 填写自己的Key
  PARTNER_MODEL_AZURE_SPEECH_KEY: 填写自己的Key
```

也可使用同名进程环境变量，非空环境值优先。后台不回显密钥，YAML 导出会去除密钥；实际配置文件中的密钥以明文保存，后台写入时文件权限为 `0600`。Compose 已转发上述预设的可选密钥变量，在项目 `.env` 中配置对应名称即可；自定义变量名还需在 Compose 的 `environment` 中转发。

文件修改后，模型连接、模型与用途绑定需要在目录页点击「从 YAML 导入模型目录」；角色、工具、密钥和语音参数使用「从文件重载」。首次启动自动导入模型，之后重启不会覆盖 PostgreSQL 中已有的模型库。也可以先在后台选预设，导出脱敏 YAML 作为配置模板。

## 搜索与其他工具

「工具与通知 → 联网与浏览器」支持[无需 API Key 的浏览器搜索和正文提取](web-search.md)。可选用通用 JSON 搜索、Tavily、SearXNG 或已授权的 MCP 搜索工具。

通用搜索请求：

```http
POST /search
Authorization: Bearer <可选的服务密钥>
Content-Type: application/json

{"query":"搜索内容","max_results":5}
```

响应：

```json
{"results":[{"title":"页面标题","url":"https://example.org/page","content":"结果摘要"}]}
```

以下为 `settings.tools.search` 中仅使用接口的示例。

```yaml
enabled: true
strategy: api_only
provider: compatible # compatible / tavily / searxng
base_url: https://search.example
path: /search # 可选
api_key_env: PARTNER_TOOL_SEARCH_KEY
max_results: 5
```

Tavily 使用 `provider: tavily`、`base_url: https://api.tavily.com`。SearXNG 使用 `provider: searxng` 并启用服务端 JSON 输出。通知 Webhook、MCP 和事件来源继续使用独立的 URL、密钥与开关配置，见 [工具与提醒](tools-and-reminders.md)。时间查询与后端提醒调度由本机服务完成，不依赖外部时钟 API。

## 火山方舟与豆包语音

已增加火山方舟、豆包录音转文字同步接口、TTS 3.0 原生协议及可编辑预设；模型支持配置思考开关和向量维度。当前按任务方案选择 Character 陪伴、DeepSeek V4.1 Flash 记忆/摘要/工具/看图/重排、Seedream 生图与独立向量，保留其他候选模型。筛选证据见 [模型评测](model-evaluation.md)，密钥和一次性应用说明见 [火山模型配置](volcengine.md)。

双向流式通话新增独立的 realtime_stt / realtime_tts 用途与服务适配器，详细协议、配置和验证范围见 [流式语音](realtime-voice.md)。HTTP 通用兼容协议不自动等同于任意供应商的 WebSocket 协议。
