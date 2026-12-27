import type {Capability,InvocationMode,ModelKind,ModelRole} from './contracts.ts';

// 管理后台和客户端共享能力名称与说明。字段标识属于协议的一部分，调整文案时需保持标识稳定。
// Display vocabulary shared by admin, clients and usage views. IDs remain API contracts.
export const capabilityDefinitions:Record<Capability,{name:string;description:string}>={
 video_understanding:{name:'视频理解',description:'读取视频与文字问题，输出文字分析。'},
 video:{name:'视频生成',description:'提交异步任务，根据文字或参考图片生成视频。'},
 chat:{name:'文字对话',description:'根据文字与会话上下文生成文字回复。'},
 vision:{name:'图片理解',description:'读取图片和文字问题，输出文字分析。'},
 image:{name:'图片生成与编辑',description:'根据文字描述或参考图片生成、编辑并返回图片。'},
 stt:{name:'录音转文字',description:'输入已有录音，返回最终转写文字；同步响应或异步任务由兼容配置决定。'},
 tts:{name:'文字转语音',description:'输入要说的文字，合成为语音。'},
 audio_generation:{name:'音频生成',description:'按声音描述生成音频，不朗读台词。'},
 embedding:{name:'文本向量化',description:'将文字转换为数值向量，用于语义检索。'},
 rerank:{name:'候选结果重排',description:'根据查询和候选文字计算相关度，用于调整候选顺序。'},
 stt_stream:{name:'实时语音转文字',description:'持续输入音频，增量返回临时字幕和最终文字。'},
 tts_stream:{name:'实时语音合成',description:'增量输入文字，持续输出音频。'},
};
export const capabilityNames=Object.fromEntries(Object.entries(capabilityDefinitions).map(([id,entry])=>[id,entry.name])) as Record<Capability,string>;
export const modelKindNames:Record<ModelKind,string>={audio_generation:'音频生成',video:'视频生成',generation:'对话与图片理解',image:'图片生成与编辑',transcription:'语音转文字',speech:'文字转语音',embedding:'文本向量化',rerank:'候选结果重排',composite:'跨类型组合'};
export const modelRoleOrder:ModelRole[]=['chat','tools','information','memory','summary','vision','image','video_understanding','video','stt','tts','audio_generation','realtime_stt','realtime_tts','embedding','rerank'];
export const modelRoleDefinitions:Record<ModelRole,{name:string;capability:Capability;description:string}>={
 video_understanding:{name:'视频内容理解',capability:'video_understanding',description:'分析聊天附件中的原始视频，结合文字问题回答。'},
 video:{name:'视频生成',capability:'video',description:'生成视频任务，保存结果并返回可播放的视频消息。'},
 chat:{name:'日常对话',capability:'chat',description:'生成日常聊天回复，结合当前会话、相关记忆和工具执行结果。'},
 tools:{name:'工具调用规划',capability:'chat',description:'理解当前请求，决定是否调用音频、图片、视频生成或已授权的其他工具。'},
 information:{name:'信息提取与意图判断',capability:'chat',description:'每轮提取原文片段并识别记忆意图。未单独指定时跟随长期记忆模型。'},
 memory:{name:'长期记忆整理与更新',capability:'chat',description:'决定哪些信息需要保存、合并、更新或忽略。明确指令立即处理，普通对话每 5 轮整理。'},
 summary:{name:'会话摘要与状态整理',capability:'chat',description:'整理会话摘要、当前话题、目标、限制和未解决问题。'},
 vision:{name:'对话中的图片理解',capability:'vision',description:'分析聊天中的图片并生成文字回复。'},
 image:{name:'图片生成与编辑',capability:'image',description:'生成图片，或结合用户提供的参考图片编辑并返回结果。'},
 stt:{name:'录音消息转文字',capability:'stt',description:'将录制或上传的音频转换为文字，保留消息框中的录音转写流程。'},
 tts:{name:'消息朗读',capability:'tts',description:'朗读文字消息或播报口语回答。'},
 audio_generation:{name:'音频生成',capability:'audio_generation',description:'根据描述模拟声音或创作音效。请选用音频生成模型，消息朗读单独配置。'},
 realtime_stt:{name:'通话实时转文字',capability:'stt_stream',description:'通话中持续接收音频，输出临时字幕和定稿。'},
 realtime_tts:{name:'通话实时语音合成',capability:'tts_stream',description:'通话中接收逐步生成的回复文字，持续合成并播放音频。'},
 embedding:{name:'记忆向量化',capability:'embedding',description:'为长期记忆和当前查询生成文字向量，支持语义召回。'},
 rerank:{name:'记忆召回重排',capability:'rerank',description:'按当前查询重新评估候选记忆相关度；不修改事实置信度。'},
};
// 调用方式描述输入输出如何交换。同样的业务能力可由单次响应、流或异步任务提供。
export const invocationDefinitions:Record<InvocationMode,{name:string;description:string}>={
 request_response:{name:'完整响应',description:'提交完整输入，在一次请求中获取完整结果。'},
 server_stream:{name:'流式响应',description:'提交完整输入，逐步接收服务端返回的文字、事件或音频。'},
 duplex_stream:{name:'双向流',description:'在同一会话中持续发送输入并接收输出。'},
 async_poll:{name:'异步任务',description:'提交任务，保存远端任务标识，查询状态并取得最终结果。'},
 async_callback:{name:'任务回调',description:'提交并持久化任务，验签服务方回调，去重并保存最终结果。'},
};
export const modelConfigPageNames={protocols:'接口协议',apis:'服务与密钥',models:'模型库',routers:'模型路由',bindings:'功能模型'} as const;
