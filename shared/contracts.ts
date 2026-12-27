// 机器人标识决定当前对话的人设。会话标识定位独立的聊天或通话记录，两者不能互换。
export type Companion = {id:string;name:string;description:string;conversation_id:string;last_message:string;updated_at:string;conversation_count:number;call_count:number;archived:boolean};
export type Conversation = {companion_id?:string;companion_name?:string; kind?:"chat"|"call";call_status?:string;duration_seconds?:number; id: string; title: string; created_at: string; updated_at: string };
export type ImageInput = { name: string; content_type: string; data: string };
export type Capability = 'audio_generation' | 'video' | 'video_understanding' | 'image' | 'chat' | 'vision' | 'stt' | 'tts' | 'embedding' | 'rerank' | 'stt_stream' | 'tts_stream';
export type DiagnosticAudio = { name: string; content_type: string; data: string };
export type ModelTestRequest = {videos?:ImageInput[]; text?: string; images?: ImageInput[]; audio?: DiagnosticAudio; inputs?: string[]; query?: string; documents?: string[] };
export type ModelJobInput={text?:string;messages?:{role:string;content:string;images?:ImageInput[]}[];images?:ImageInput[];audio?:string;audio_name?:string;audio_url?:string;inputs?:string[];query?:string;documents?:string[]};
export type ModelJobOutput={video_url?:string;text?:string;images?:ImageInput[];audio?:string;content_type?:string;vectors?:number[][];scores?:number[]};
// 异步任务包含执行阶段和后续查询信息，首次提交成功仅表示服务器已经接收。
export type ModelTask={invocation?:InvocationMode;job?:boolean;output?:ModelJobOutput;id:string;model_id:string;operation:string;state:'pending'|'submitting'|'submitted'|'succeeded'|'failed'|'canceled'|'timed_out';text?:string;error?:string;next_poll_ms:number;created_at:string;updated_at:string;expires_at:string};
export type ModelTestResult = {
 invocation?:InvocationMode;operation?:string;
 ok: boolean; capability: Capability; model_id: string; model: string; latency_ms: number;
 scope: 'sample' | 'silent_probe' | 'protocol_only'; stage: string; note?: string;
 text?: string; images?: ImageInput[]; audio?: DiagnosticAudio; dimensions?: number; vectors?: number[][];
 results?: { index: number; document: string; relevance_score: number }[];
};
export type ServiceAdapter = 'explicit' | 'compatible' | 'siliconflow' | 'azure_speech' | 'elevenlabs' | 'volcengine_ark' | 'volcengine_asr' | 'volcengine_tts' | 'volcengine_asr_stream' | 'volcengine_tts_stream';
export type ModelKind='audio_generation'|'video'|'generation'|'image'|'transcription'|'speech'|'embedding'|'rerank'|'composite';
export type InvocationMode='request_response'|'server_stream'|'duplex_stream'|'async_poll'|'async_callback';
export type HMACAuth={algorithm?:'sha256'|'sha1'|'sha512';encoding?:'base64'|'hex';canonical:string;value?:string;value_encoding?:'base64'|'none';target?:'header'|'query';date_header?:string;date_query?:string;date_format?:string};
export type EndpointAuth={type:'none'|'bearer'|'header_api_key'|'query_api_key'|'body_api_key'|'oauth2_client_credentials'|'aws_sigv4'|'hmac';name?:string;prefix?:string;header?:string;secret_ref?:string;access_key_ref?:string;session_token_ref?:string;client_id_ref?:string;token_url?:string;scopes?:string[];client_auth?:'basic'|'body';region?:string;service?:string;hmac?:HMACAuth};
// 一项模型操作把能力、协议和调用方式组合在一起，同一个模型可提供多种操作。
export type ModelOperation={invocations?:InvocationMode[];capability:Capability;protocol_adapter:string;adapter_version:number;invocation:InvocationMode;connection_ref?:string;paths?:Record<string,string>;parameters:{model_id?:string;resource_id?:string;extra?:Record<string,unknown>;generation?:{native_tools?:boolean;temperature?:number;max_output_tokens?:number;context_window?:number;thinking?:string;structured_output?:string};image?:{size?:string};transcription?:{language?:string};speech?:{voice_id?:string;language?:string;format?:string};embedding?:{dimensions?:number;index_version?:string};rerank?:{strategy?:string}};media?:{container?:string;input_source?:string;encoding?:string;sample_rate?:number;channels?:number;public_base_url?:string};execution?:{timeout_seconds?:number;poll_interval_ms?:number;max_poll_interval_ms?:number}};
export type ProtocolField={path:string;label:string;type:'text'|'number'|'select'|'boolean'|'json';required?:boolean;options?:string[];min?:number;max?:number;step?:number;capabilities?:Capability[]};
export type JSONTransform={only_mapped?:boolean;copy?:Record<string,string>;move?:Record<string,string>;set?:Record<string,unknown>;remove?:string[];values?:Record<string,Record<string,unknown>>};
export type WireCompatibility={grpc?:{descriptor_set:Record<string,unknown>;wait_ready?:boolean;finish_event?:boolean;outgoing_by_type?:Record<string,JSONTransform>;incoming_items?:string;generate_item_ids?:boolean};path?:string;method?:string;request?:JSONTransform;response?:JSONTransform;outgoing_events?:JSONTransform;incoming_events?:JSONTransform;headers?:Record<string,string>;query?:Record<string,string>;response_headers?:Record<string,string>;multipart_fields?:Record<string,string>;stream_format?:string;done_markers?:string[]};
export type ModelCallbackSpec={public_base_url:string;secret_ref:string;signature_header:string;timestamp_header:string;event_header?:string;algorithm?:'sha256'|'sha512';encoding?:'hex'|'base64';signature_prefix?:string;secret_encoding?:'base64';secret_prefix?:string;canonical:string;tolerance_seconds?:number;incoming?:JSONTransform};
export type TaskCompatibility={id_source?:'caller'|'server';submit?:WireCompatibility;query?:WireCompatibility;cancel?:WireCompatibility;callback?:ModelCallbackSpec};
export type ProtocolCompatibility={task?:TaskCompatibility;id:string;name:string;driver:string;version:number;capabilities?:Capability[];invocations?:InvocationMode[];capability_invocations?:Partial<Record<Capability,InvocationMode[]>>;paths?:Record<string,string>;model_field?:string;fields?:ProtocolField[];defaults?:Record<string,unknown>;wire?:WireCompatibility;description?:string;errors?:{code?:string;http_status?:number;message:string}[]};
export type ProtocolDefinition={task?:TaskCompatibility;native_tools?:boolean;driver?:string;defaults?:Record<string,unknown>;wire?:WireCompatibility;id:string;name:string;version:number;capabilities:Capability[];invocations:InvocationMode[];capability_invocations?:Partial<Record<Capability,InvocationMode[]>>;transport:string;framing:string;paths:Record<string,string>;model_field:string;input_sources?:string[];description:string;fields?:ProtocolField[]};
export type MessageAudio = {kind?:'sound';id:string;name:string;content_type:string;duration_ms:number;client_id:string;transcript_only?:boolean};
export type MessageAttachment={id:string;name:string;kind:string;content_type:string;size:number;text?:string;state?:string};
// 操作状态只携带前端展示所需的信息，工具参数和内部跟踪凭据由服务端维护。
export type OperationStatus = { title:string; phase:'approval'|'listening'|'running'; kind:string };
// 消息正文、媒体与后台操作进度可以分别更新，前端按消息标识合并同一轮的多个事件。
export type Message = {
 operation?:OperationStatus;
 activity?:OperationStatus;
 attachments?:MessageAttachment[];
 audio?:MessageAudio;
 images?: ImageInput[];
  id: string; conversation_id: string; role: 'user' | 'assistant'; content: string; memory_job_id?: string;
  status: 'streaming' | 'completed' | 'interrupted' | 'failed'; created_at: string;
};
export type MemoryKind = 'fact' | 'preference' | 'event' | 'agreement' | 'episode';
// 记忆对象既包含长期保存的事实和使用范围，也可包含某次检索得到的相关度与解释。
export type Memory = {
  scope?: 'personal' | 'relationship' | 'companion' | 'private';
  companion_id?: string; use_policy?: 'normal' | 'quiet'; sensitive?: boolean;
  episode?: {title:string;summary:string;location?:string;participants?:string[];user_expressed_feeling?:string;meaning?:string;related_ids?:string[]};
  id: string; content: string; kind: MemoryKind; status: 'pending' | 'active' | 'superseded' | 'archived';
  confidence: number; importance: number; stability_days: number; pinned: boolean; last_confirmed_at: string;
  semantic_key: string; occurred_at?: string; valid_from?: string; valid_to?: string;
  source_content?: string | null; source_conversation_id?: string | null; updated_at: string;
};
// 供应商级认证可以被多个模型复用，某项能力对应的计费商品由目标配置单独指定。
export type BillingSource = {provider:string; costs?:boolean; quota?:boolean; access_ref?:string; key_ref?:string};
export type BillingTarget = {disabled?:boolean; community?:boolean; listing?:string; region?:string; input_sku?:string; output_sku?:string};
export type ModelProfile = {
 billing_targets?:Record<string,BillingTarget>;
 kind?:ModelKind;operations?:Record<string,ModelOperation>;
 quality?:''|'strong'|'balanced'|'light'; quality_source?:string; capability_source?:string;structured_output?:boolean;
 stream_usage?:boolean;
 thinking?: ''|'disabled'|'enabled'; embedding_dimensions?:number;
 paths?: Record<string, string>;
 image_api?: 'images'|'chat'; image_size?:string;
  endpoint_id: string; enabled: boolean; context_window: number; embedding_version: string;
  id: string; name: string; adapter: ServiceAdapter; base_url: string; model: string;
  capabilities: Capability[]; voice: string; language: string; response_format: 'mp3' | 'wav';
  api_key_env: string; temperature: number; max_output_tokens: number;
};
// 机器人可以指向独立的档案，并覆盖个人资料中的默认称呼。
export type RobotProfile={id:string;user_name?:string;portrait_id?:string;portrait_frame?:string;name:string;enabled:boolean;biography_id:string;persona:string};
export type Settings = {robots?:RobotProfile[];protocol_compatibilities?:ProtocolCompatibility[];
	biographies?:import('./biography.ts').BiographyLibrary;
 usage?: import("./usage.ts").UsagePolicy;
 followup?: import("./usage.ts").FollowupPolicy;
 voice:{barge_in_mode?:'confirmed'|'adaptive'|'manual';barge_in_minimum_ms?:number;transport?:'streaming'|'vad_http';asr_delay?:'low'|'medium'|'high';session_minutes?:number;silence_ms:number;threshold:number;minimum_ms:number;maximum_ms:number;max_playback_characters:number;barge_in:boolean};
 model_bindings?:Partial<Record<ModelRole,ModelBinding>>;
  tools: ToolSettings;
  endpoints?: ModelEndpoint[]; summary_profile_id: string; rerank_profile_id: string;
  companion_name: string; user_name: string; persona: string;
  chat_profile_id: string; memory_profile_id: string;
 vision_profile_id: string; stt_profile_id: string; tts_profile_id: string; embedding_profile_id: string; profiles: ModelProfile[];
  key_status?: Record<string, boolean>;
  memory: { retrieval_strategy?:'unified'|'classic'|'expanded'|'contextual'|'adaptive';enhanced_vectors?:boolean;extra_vectors?:boolean;semantic_facets?:boolean;query_rewrite?:boolean;enabled: boolean; max_recalled: number; history_messages: number; context_characters: number;
    extraction_interval: number; summary_enabled: boolean; minimum_confidence: number; decay_beta: number;
    event_stability_days: number; recall_threshold: number; context_tokens: number };
};

export type ToolSettings = {
 maps?: { tianditu_enabled: boolean; tianditu_attribution: string; xyz_base_url: string; xyz_attribution: string; xyz_max_zoom: number };
 enabled: boolean; timezone: string; max_calls: number; timeout_seconds: number; catch_up_seconds: number;
 search: {
  strategy?: 'auto'|'free_first'|'performance'|'browser_only'|'api_only';
  engine?: 'bing'|'baidu'|'duckduckgo'|'so360';
  read_mode?: 'auto'|'http'|'browser'; browser?: 'auto'|'local'|'docker'|'remote';
  cdp_url?:string; mcp_tool?:string; interactions?:boolean; disable_fallback?:boolean; skip_api?:boolean;
  enabled: boolean; provider: 'compatible' | 'searxng' | 'tavily'; base_url: string; api_key_env: string; max_results: number; path?: string };
 notifications: { webhook_url: string; webhook_key_env: string; push_public_key: string; push_private_key_env: string; push_subject: string; quiet_start: string; quiet_end: string };
 mcp: { id: string; url: string; api_key_env: string; enabled: boolean; allowed_tools: string[] }[];
 event_sources: { id: string; kind: 'json' | 'webhook'; url: string; api_key_env: string; interval_seconds: number }[];
};

// 模型端点负责公共连接参数，模型库和用途选择通过标识引用，避免重复保存同一份凭据。
export type ModelEndpoint = { billing?:BillingSource; id: string; name: string; adapter: ServiceAdapter; base_url: string; api_key_env: string; enabled: boolean; paths?: Record<string, string>;auth?:EndpointAuth;headers?:Record<string,string>;query?:Record<string,string> };
export type ServicePreset = { id: string; name: string; description: string; docs_url: string; endpoint: ModelEndpoint; models: ModelProfile[] };
export type ServiceOptions = {role_invocations?:Partial<Record<ModelRole,InvocationMode[]>>;drivers?:ProtocolDefinition[];
 adapters?:ProtocolDefinition[];invocations?:{id:InvocationMode;name:string;description:string}[];
 protocols: { id: ServiceAdapter; name: string; capabilities: Capability[]; paths: Record<string, string> }[];
 models: ServicePreset[];
 search: { id: string; name: string; description: string; settings: ToolSettings['search'] }[];
};
// 业务角色描述功能需要完成的任务，例如记忆提取与日常聊天都可能使用文字生成能力。
export type ModelRole = 'audio_generation' | 'video' | 'video_understanding' | 'image' | 'tools' | 'chat' | 'information' | 'memory' | 'summary' | 'vision' | 'stt' | 'tts' | 'embedding' | 'rerank' | 'realtime_stt' | 'realtime_tts';
export type RouterTarget={member:string;operation:string;weight?:number;cost?:number;quality?:number};
export type RouterRule={disabled?:boolean;role?:ModelRole;contains?:string;min_tokens?:number;label?:string;example?:string;member:string};
export type RouterOperation={
 id:string;name:string;capability:Capability;invocation:InvocationMode;purposes?:ModelRole[];
 targets:RouterTarget[];strategy:string;rules?:RouterRule[];classifier?:string;prompt?:string;threshold?:number;
 classifier_ms?:number;classifier_cost?:number;classifier_chars?:number;allowed?:string[];temperature?:number;max_output?:number;sticky?:boolean;
 validate_json?:boolean;max_cost?:number;attempts?:number;retry?:string[];retry_same?:number;backoff_ms?:number;timeout_ms?:number;attempt_ms?:number;
 concurrency?:number;queue_ms?:number;rpm?:number;failures?:number;cooldown?:number;log_days?:number;
};
export type RouterConfig={version?:number;members:ModelProfile[];operations:RouterOperation[]};
export type ModelRouter={id:string;name:string;enabled:boolean;description?:string;draft:RouterConfig;versions?:RouterConfig[];active?:number;publish?:boolean};
// 全局路由基于现有模型库选择候选，各用途可独立设置覆盖顺序、执行预算与降级规则。
export type GlobalRouting = {
 enabled:boolean; strategy?:string; weights?:number[]; allowed?:string[]; excluded?:string[]; orders?:Partial<Record<ModelRole,string[]>>; rules?:RouterRule[];
 classifier?:string; threshold?:number; classifier_ms?:number; classifier_chars?:number;
 attempts?:number; retry?:string[] | null; attempt_ms?:number; timeout_ms?:number; failures?:number; cooldown?:number;
 concurrency?:number; rpm?:number; log_days?:number;
};
export type ModelBinding = {mode?:'fixed'|'prefer'|'off'|'';strategy?:string; router_id?:string;invocation?:InvocationMode;model_id: string; operation?:string;temperature?: number; max_output_tokens?: number };
export type ModelCatalog = {global_routing?:GlobalRouting;router_member_ids?:Record<string,string>;routers?:ModelRouter[];protocol_compatibilities?:ProtocolCompatibility[]; revision: number; endpoints: ModelEndpoint[]; models: ModelProfile[]; bindings: Record<ModelRole, ModelBinding> };
export type MemoryJobStatus = { id: string; detail?: string; kind: 'intent' | 'explicit' | 'periodic' | 'legacy' | 'embedding' | 'summary'; state: 'pending' | 'running' | 'completed' | 'failed'; attempts: number; error: string;
 result: { changed?: number; outcome?: string } };

export type RuntimeSettings = {
  server: { address: string; frontend_dir: string; admin_dir?: string; allowed_origins: string[]; access?: AccessOptions; gateway?:GatewayOptions };
  database: { url: string; password_env: string };
  security: { access_token_env: string };
};
export type AccessOptions = {mode:'auto'|'local_ca'|'public_https'|'disabled';https_url:string;certificate_url:string};
export type GatewayOptions={mode:'http'|'local_ca'|'public_https';host:string;upstream:string;http_port:number;https_port:number;redirect_http:boolean};
export type AccessSetup = {mode:string;status:string;reason?:string;message:string;https_url?:string;setup_url:string;certificate_url?:string;ios_profile_url?:string;certificate?:{sha256:string;subject:string;expires_at:string};qr:Record<string,string>};
// 管理后台编辑的是带版本的配置快照，敏感字段的已配置状态与新输入的值分开传输。
export type AdminConfig = {
  settings: Settings;
  runtime: RuntimeSettings;
  active_runtime: { access?:AccessOptions; address: string; frontend_dir: string; admin_dir?: string; database_url: string; access_token_configured: boolean };
  overrides: Record<string, string>;
  pending_restart: string[];
  secrets: { name: string; configured: boolean; source: 'unset' | 'file' | 'environment' }[];
  key_status: Record<string, boolean>;
  revision: string;
  file_path: string;
  external_changes: boolean;
};


// 服务端发送的事件以类型区分载荷，新增事件时需同时核对网页和原生客户端的处理分支。
export type StreamEvent =
  | {event:'activity'; data:OperationStatus}
  | {event:'operation';data:{assistant_id:string;operation:OperationStatus}}
  | {event:'avatar.actions'; data:{assistant_id:string;actions:unknown}}
 | {event:'attachment';data:{attachment:MessageAttachment;assistant_id:string}}
  | {event:'image';data:{image:ImageInput;assistant_id:string}}
  | {event:'audio';data:{audio:MessageAudio;assistant_id:string;transcript?:string}} 
  | { event: 'capability_diagnosis'; data: {assistant_id:string;reports:unknown[]} }
  | { event: 'tool'; data: {id?:string;name:string;state:string;result?:unknown;error?:string} }
  | { event: 'start'; data: { user: Message | null; assistant: Message; memory_ids: string[] } }
  | { event: 'delta'; data: { text: string } }
  | { event: 'error'; data: { message: string } }
  | { event: 'done'; data: { status: Message['status']; memory_queued: boolean } };

