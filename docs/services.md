# 外部服务与通用兼容配置

内置预设使用方法见[首次接入图解](admin-configuration.md)。需要记录费用时，先按[用量与预算](usage-budget.md)配置服务，再核对[计费平台与查询范围](design/model-pricing.md)。

如果你在用火山方舟，可以先[创建密钥并批量添加模型](ark-model-discovery.md)。要打电话，请另外[开通并绑定实时语音](realtime-voice.md#豆包语音控制台)。搜索服务见[联网与浏览器](web-search.md)。

## 管理后台配置

1. 使用内置兼容配置，或先在“接口协议”选择驱动建立自己的字段/路径映射。
2. 在“服务与密钥”维护实际根地址、鉴权方式和密钥引用；可以从预设生成草稿。
3. 在“模型库”声明具体能力、兼容配置、版本、调用方式及模型/资源参数，分别保存。
4. 在“功能模型”为对话、记忆、摘要、工具规划、图片、语音及检索选择模型操作。
5. 运行“模型调用测试”；完整响应、事件流和异步任务分别验证。静音探测只检查协议，真实能力和质量另用实际样本验收。

协议兼容配置和模型目录存 PostgreSQL，已保存配置供后续请求使用；在途异步任务保留提交快照。被引用的模型、连接或兼容声明需要先替换引用再删除。实际云端权限由运营商控制。


## 每种能力的通用协议

下表列出自建服务对接栖伴时常用的 HTTP 接口。地址由「服务与密钥」里的根地址和模型操作路径组成。请按实际服务选择兼容协议与鉴权方式，根地址已有 `/v1` 时，操作路径无需再加一遍。

| 场景 | 接口类别 | 默认接口 | 格式 |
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

图片理解、生成和编辑需要分别核对模型能力。可以在模型操作的「操作路径、扩展参数与执行策略」中覆盖默认路径。路径中不填域名、查询参数和密钥。

## 如何选协议

在「服务与密钥」中选择符合服务商文档的预设，检查根地址和鉴权。到「模型库」为各个操作选协议、填写模型 ID、资源 ID 或音色。预设只提供参数起点，账号权限和费用由服务商决定。

| 要核对的字段 | 参考 |
| --- | --- |
| 图片生成的尺寸及返回字段 | [硅基流动图片接口](https://api-docs.siliconflow.cn/docs/api/images-generations-post) |
| 转写支持的录音格式、时长及地区 | [Groq 转录](https://console.groq.com/docs/speech-to-text) · [Azure 短音频识别](https://learn.microsoft.com/en-us/azure/ai-services/speech-service/rest-speech-to-text-short) |
| 语音合成的声音标识和输出格式 | [Azure 合成](https://learn.microsoft.com/en-us/azure/ai-services/speech-service/rest-text-to-speech) · [ElevenLabs 合成](https://elevenlabs.io/docs/api-reference/text-to-speech/convert) |
| Chat Completions 兼容根地址 | [Gemini 兼容接口](https://ai.google.dev/gemini-api/docs/openai) |

## 使用配置文件

以下片段展示一个聊天用途的引用关系。把这些条目合并到已有配置，按服务商实际值替换地址与模型 ID。在后端设置 `PARTNER_MODEL_GENERATION_KEY`，不要把密钥值放进可公开分享的文件。

```yaml
settings:
  endpoints:
    - id: generation-api
      name: 对话服务
      adapter: explicit
      base_url: https://your-provider.example/v1
      enabled: true
      auth:
        type: bearer
        secret_ref: PARTNER_MODEL_GENERATION_KEY
  profiles:
    - id: conversation
      name: 日常聊天
      kind: generation
      endpoint_id: generation-api
      enabled: true
      operations:
        chat:
          capability: chat
          protocol_adapter: openai.chat_completions
          adapter_version: 1
          invocations: [server_stream]
          invocation: server_stream
          parameters:
            model_id: your-chat-model
  model_bindings:
    chat: {model_id: conversation, operation: chat, invocation: server_stream}
```

首次启动会初始化模型目录。已有部署请先导出当前配置并核对差异，再到「模型库 → 同步与文件导入 → 从 YAML 导入模型目录」导入完整目录。单独重启不会用文件替换已保存的模型。完整示例见[多能力模型配置](../config/protocols.example.yaml)和[自定义兼容映射](../config/protocol-compatibilities.example.yaml)。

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

在「服务与密钥」点击[一键接入火山方舟](ark-model-discovery.md)，输入方舟 API Key 即可保存服务连接、密钥和兼容模型。豆包语音的录音识别、实时识别和语音合成需要分别核对授权，详见[通话配置](realtime-voice.md)。
