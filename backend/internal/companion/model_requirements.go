package companion

// 此表描述各业务用途对模型的要求。质量字段表示任务需求，不能用作某个模型已经通过测试的结论。
// This registry defines the manually assigned model roles and validation rules.
// Quality is a task requirement, never an assertion about an untested model.
type ModelRequirement struct {
	Role             string `json:"role"`
	Name             string `json:"name"`
	Capability       string `json:"capability"`
	Required         bool   `json:"required"`
	MinContext       int    `json:"min_context"`
	PreferredContext int    `json:"preferred_context"`
	OutputTokens     int    `json:"output_tokens"`
	Structured       bool   `json:"structured"`
	Quality          string `json:"quality"`
	Description      string `json:"description"`
}

var modelRequirements = []ModelRequirement{
	{"video_understanding", "视频内容理解", "video_understanding", false, 8192, 65536, 4096, false, "strong", "读取原始视频和会话上下文，输出文字分析；需接口明确支持视频输入"},
	{"video", "视频生成", "video", false, 0, 0, 0, false, "balanced", "异步生成视频、持久化任务、下载并保存结果"},
	{"chat", "日常对话", "chat", true, 8192, 32768, 2048, false, "balanced", "自然聊天、连续语境、遵守用户偏好；明确求助时再给建议"},
	{"information", "信息提取与意图判断", "chat", true, 8192, 16384, 2048, true, "balanced", "逐条忠实摘录原话，识别指代、否定和记忆维护意图，稳定输出 JSON"},
	{"memory", "长期记忆整理与更新", "chat", true, 16384, 65536, 4096, true, "strong", "强语义理解、严格JSON、真实来源、否定与指代、时间与事实更新，避免臆造"},
	{"summary", "会话摘要与状态整理", "chat", false, 16384, 32768, 2048, true, "strong", "保留事实、限制和未决事项，不能将临时要求变成长期事实"},
	{"tools", "工具调用规划", "chat", false, 16384, 32768, 4096, true, "strong", "可靠结构化参数、时间解析、缺失信息澄清和执行边界"},
	{"image", "图片生成与编辑", "image", false, 0, 0, 0, false, "balanced", "需要当前适配器支持的图片生成接口；图片理解不能替代图片生成"},
	{"vision", "对话中的图片理解", "vision", false, 8192, 32768, 2048, false, "strong", "读取图片细节并结合聊天上下文，不能仅具有图片输出能力"},
	{"stt", "录音消息转文字", "stt", false, 0, 0, 0, false, "balanced", "兼容当前录音上传与文字转写接口"},
	{"tts", "消息朗读", "tts", false, 0, 0, 0, false, "balanced", "朗读给定文字或播报口语回答，使用已配置的音色"},
	{"audio_generation", "音频生成", "audio_generation", false, 0, 0, 0, false, "balanced", "根据声音描述生成独立的音频文件，例如环境声、动物叫声、动作音效。无需朗读文本或音色 ID"},
	{"embedding", "记忆向量化", "embedding", false, 0, 0, 0, false, "balanced", "向量输出稳定、维度明确；选择后会隔离旧模型向量"},
	{"rerank", "记忆召回重排", "rerank", false, 0, 0, 2048, false, "balanced", "当前适配器的原生重排或已实现的LLM重排协议"},
	{"realtime_stt", "通话实时转文字", "stt_stream", false, 0, 0, 0, false, "balanced", "当前项目支持的WebSocket识别协议、中间字幕和定稿事件"},
	{"realtime_tts", "通话实时语音合成", "tts_stream", false, 0, 0, 0, false, "balanced", "当前项目支持的WebSocket合成协议、PCM流和可用音色"},
}
