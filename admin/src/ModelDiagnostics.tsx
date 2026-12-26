import { useEffect, useRef, useState } from 'react';
import { api, type Capability, type DiagnosticAudio, type ImageInput, type ModelEndpoint, type ModelProfile, type ModelTestRequest, type ModelTestResult } from './api';
import AsyncModelTaskTester from './AsyncModelTaskTester';
import AsyncJobTester from './AsyncJobTester';
import type {ProtocolDefinition,ModelJobInput,ModelOperation,InvocationMode} from './api';
import {declaredModes} from '../../shared/model-invocations.ts';
import {invocationDefinitions} from '../../shared/model-framework.ts';
import { ImagePicker, ImagePreviews } from '../../frontend/src/Multimodal';

type Check={operation:string;invocation:string;capability:Capability;ok:boolean;scope:string;checked_at:string};

// 单模型测试根据能力选择样例和调用方式，结果只代表本次接口测试，不替代业务用途验证。
export default function ModelDiagnostics({ model, disabled, names, endpoints,protocols=[] }: { model: ModelProfile; endpoints:ModelEndpoint[]; disabled: boolean; names: Record<Capability, string>;protocols?:ProtocolDefinition[] }) {
  const [text, setText] = useState(''), [query, setQuery] = useState('喜欢什么饮料');
  const [inputs, setInputs] = useState('用户喜欢茶\n用户偏爱茶饮\n用户使用 fish shell');
  const [documents, setDocuments] = useState('用户喜欢茶\n用户使用 fish');
  const [images, setImages] = useState<ImageInput[]>([]), [audio, setAudio] = useState<DiagnosticAudio | null>(null);
  const [video,setVideo]=useState<ImageInput|null>(null);
  const [reading, setReading] = useState(false), [testing, setTesting] = useState<string | null>(null);
  const [result, setResult] = useState<ModelTestResult | null>(null), [error, setError] = useState(''), [showVectors, setShowVectors] = useState(false);
  const controller = useRef<AbortController | null>(null), player = useRef<HTMLAudioElement>(null), active = useRef(true);
  useEffect(() => { active.current = true; return () => { active.current = false; controller.current?.abort(); player.current?.pause(); }; }, []);
  const [history,setHistory]=useState<Check[]>([]);
  const [historyFailed,setHistoryFailed]=useState(false);
  useEffect(()=>{
    if(disabled){setHistory([]);setHistoryFailed(false);return}
    if(testing)return;
    const request=new AbortController();
    setHistoryFailed(false);
    api<Check[]>('/admin/models/'+encodeURIComponent(model.id)+'/checks','GET',undefined,request.signal)
      .then(records=>{if(!request.signal.aborted)setHistory(records)})
      .catch(()=>{if(!request.signal.aborted)setHistoryFailed(true)});
    return ()=>request.abort();
  },[model.id,disabled,testing]);
  const has = (...values: Capability[]) => values.some(c => model.capabilities.includes(c));
  const lines = (value: string) => value.split(/\r?\n/).map(v => v.trim()).filter(Boolean);
  async function run(capability: Capability,operation:string,invocation:InvocationMode) {
    if (testing || reading || disabled) return;
    player.current?.pause(); setTesting(`${operation}:${invocation}`); setError(''); setResult(null); setShowVectors(false);
    const abort = new AbortController(); controller.current = abort;
    const request: ModelTestRequest = {};
    if (['chat', 'vision', 'video_understanding', 'video','image', 'tts', 'audio_generation', 'tts_stream'].includes(capability) && text.trim()) request.text = text;
    if (['vision', 'image'].includes(capability) && images.length) request.images = images;
    if(capability==='video_understanding'&&video)request.videos=[video];
    if (capability === 'stt' && audio) request.audio = audio;
    if (capability === 'embedding') request.inputs = lines(inputs);
    if (capability === 'rerank') { request.query = query; request.documents = lines(documents); }
    try {
      const value = await api<ModelTestResult>(`/admin/models/${encodeURIComponent(model.id)}/test?capability=${capability}&operation=${encodeURIComponent(operation)}&invocation=${invocation}`, 'POST', request, abort.signal);
      if (!value.ok || value.capability !== capability) throw new Error('测试结果与请求能力不一致，请更新后端后重试。');
      if (active.current) setResult(value);
    } catch (e) { if (active.current) setError(abort.signal.aborted ? '测试已取消。' : (e as Error).message); }
    finally { if (active.current) setTesting(null); if (controller.current === abort) controller.current = null; }
  }
  // 读取诊断用的录音样例，为文件转写和流式识别准备各自要求的输入。
  async function readAudio(file?: File) {
    if (!file) return;
    setError(''); setAudio(null); setReading(true);
    try {
      if (!file.size || file.size > 4 * 1024 * 1024) throw new Error('测试录音须非空且不超过4 MiB。');
      const ext = file.name.split('.').pop()?.toLowerCase();
      const contentType = ({ wav: 'audio/wav', mp3: 'audio/mpeg', ogg: 'audio/ogg', flac: 'audio/flac', webm: 'audio/webm', m4a: 'audio/mp4', mp4: 'audio/mp4' } as Record<string, string>)[ext || ''];
      if (!contentType) throw new Error('请选择 WAV、MP3、OGG、FLAC、WebM 或 M4A。');
      const data = await new Promise<string>((resolve, reject) => { const reader = new FileReader(); reader.onerror = () => reject(new Error('录音读取失败。')); reader.onload = () => resolve(String(reader.result).split(',')[1]); reader.readAsDataURL(file); });
      if (active.current) setAudio({ name: file.name.slice(0, 120), content_type: contentType, data });
    } catch (e) { if (active.current) setError((e as Error).message); }
    finally { if (active.current) setReading(false); }
  }
  const operations=(model.operations?Object.entries(model.operations):model.capabilities.map(cap=>[cap,{capability:cap,protocol_adapter:'',adapter_version:1,parameters:{},invocation:'request_response',connection_ref:model.endpoint_id}] as [string,ModelOperation])).flatMap(([id,op])=>declaredModes(op).map(invocation=>[id,{...op,invocation}] as const));
  const blocked = disabled || reading || testing !== null;
  const jobInput=(cap:Capability):ModelJobInput=>cap==='stt'?{audio:audio?.data,audio_name:audio?.name}:cap==='embedding'?{inputs:lines(inputs)}:cap==='rerank'?{query,documents:lines(documents)}:{text:text.trim()||'请回复协议检查通过',...(['vision','image','video'].includes(cap)?{images}:{})};
  return <section className="model-diagnostics" aria-label="模型调用测试">
    <h3>模型调用测试</h3><p className="hint">使用已保存的模型和密钥。测试样本不写入聊天或记忆；结果用于核对能力，准确率和音质需结合样本另行评估。</p>
    <details><summary>自选测试样本（可选）</summary>
      {has('chat', 'vision','video_understanding','video', 'image', 'tts', 'audio_generation', 'tts_stream') && <label>{has('audio_generation')?'声音描述或测试提示词':'测试文字或图片提示词'}<textarea maxLength={4000} value={text} disabled={blocked} placeholder="留空使用内置样本" onChange={e => setText(e.target.value)} /></label>}
      {has('vision', 'image','video') && <div><p className="hint">图片理解可上传图片；生图模型附图时测试图片编辑。最多4张、每张2 MiB。</p><ImagePicker images={images} changed={setImages} disabled={blocked} error={setError} busyChanged={setReading} /><ImagePreviews images={images} remove={blocked ? undefined : i => setImages(images.filter((_, index) => index !== i))} /></div>}
      {has('stt') && <label>语音识别测试录音（最多4 MiB）<input type="file" accept=".wav,.mp3,.ogg,.flac,.webm,.m4a,.mp4" disabled={blocked} onChange={e => { const file = e.target.files?.[0]; e.target.value = ''; void readAudio(file); }} /><span className="hint">{audio ? `已选择：${audio.name}` : '未选择录音时只用静音样本检查协议。'}</span>{audio && <button type="button" className="text-button" disabled={blocked} onClick={() => setAudio(null)}>清除测试录音</button>}</label>}
      {has('video_understanding')&&<label>测试视频（MP4/WebM，最多4MiB）<input type="file" accept="video/mp4,video/webm" disabled={blocked} onChange={async e=>{const f=e.target.files?.[0];setVideo(null);if(!f)return;if(f.size>4*1024*1024){setError('测试视频最多4MiB');return;}setReading(true);try{const data=await new Promise<string>((resolve,reject)=>{const r=new FileReader();r.onload=()=>resolve(String(r.result).split(',')[1]);r.onerror=reject;r.readAsDataURL(f)});setVideo({name:f.name,content_type:f.type,data});}catch{setError('视频读取失败')}finally{setReading(false)}}}/></label>}
      {has('embedding') && <label>向量测试输入（每行一条，最多8条）<textarea value={inputs} maxLength={16008} disabled={blocked} onChange={e => setInputs(e.target.value)} /></label>}
      {has('rerank') && <><label>重排查询<input maxLength={1000} value={query} disabled={blocked} onChange={e => setQuery(e.target.value)} /></label><label>重排候选（每行一条，最多16条）<textarea maxLength={32016} value={documents} disabled={blocked} onChange={e => setDocuments(e.target.value)} /></label></>}
    </details>
    <div className="admin-test-row">{operations.filter(([,op])=>!['async_poll','async_callback'].includes(op.invocation)).map(([id,op]) => <button key={`${id}:${op.invocation}`} type="button" className="button secondary" disabled={blocked||!endpoints.some(e=>e.id===(op.connection_ref||model.endpoint_id)&&e.enabled&&e.base_url)} onClick={() => void run(op.capability,id,op.invocation)}>{testing === `${id}:${op.invocation}` ? '正在测试' : '测试'}{names[op.capability]} · {invocationDefinitions[op.invocation].name} · {id}</button>)}{testing && <button type="button" className="button secondary" onClick={() => controller.current?.abort()}>取消测试</button>}</div>
    {operations.filter(([,op])=>['async_poll','async_callback'].includes(op.invocation)).map(([id,op])=>{const operation=model.operations?.[id];const protocol=protocols.find(p=>p.id===operation?.protocol_adapter);const generic=op.invocation==='async_callback'||op.capability!=='stt'||(protocol?.driver||protocol?.id)==='generic.http_job';const disabled=blocked||!endpoints.some(e=>e.id===(op.connection_ref||model.endpoint_id)&&e.enabled&&e.base_url);return generic?<AsyncJobTester key={`${id}:${op.invocation}`} invocation={op.invocation} modelID={model.id} operation={id} capability={op.capability} input={jobInput(op.capability)} disabled={disabled}/>:<AsyncModelTaskTester key={`${id}:${op.invocation}`} invocation={op.invocation} modelID={model.id} operation={id} audio={audio} defaultFormat={operation?.media?.container||'wav'} disabled={disabled}/>;})}
    {!disabled&&history.length>0&&<div className="diagnostic-history" aria-label="已保存的接口测试">
      {history.map(row=><div key={row.operation+':'+row.invocation}>
        <span>{names[row.capability]} · {invocationDefinitions[row.invocation as InvocationMode]?.name||row.invocation} · {row.operation}</span>
        <strong data-ok={row.ok}>{row.ok?row.scope==='sample'?'上次通过':'协议通过':'上次失败'}</strong>
        <time dateTime={row.checked_at}>{new Date(row.checked_at).toLocaleString()}</time>
      </div>)}
    </div>}
    {historyFailed&&!disabled&&<p className="hint">未能读取接口测试记录</p>}
    {disabled && <p className="hint">请先保存模型库与密钥，并启用模型及服务。</p>}
    {error && <p className="form-error" role="alert">{error}</p>}
    {result && <div className="diagnostic-result" aria-label="模型测试结果">
      <p role="status">{names[result.capability]}{result.scope !== 'sample' ? '协议检查通过' : '测试通过'} · {result.latency_ms} ms</p>
      <p className="hint">模型：{result.model}{result.invocation?` · ${invocationDefinitions[result.invocation]?.name||result.invocation}`:''} · {result.scope === 'protocol_only' ? '已完成握手和发送音频' : '已收到并校验模型输出'}</p>
      {result.note && <p className="hint">{result.note}</p>}
      {result.text && <pre className="diagnostic-text">{result.text}</pre>}
      {!!result.images?.length && <ImagePreviews images={result.images} />}
      {result.audio && <audio ref={player} controls preload="none" aria-label="播放模型测试音频" src={`data:${result.audio.content_type};base64,${result.audio.data}`} />}
      {result.vectors && <div><p>向量数量：{result.vectors.length} · 维度：{result.dimensions}</p><button type="button" className="text-button" onClick={() => setShowVectors(!showVectors)}>{showVectors ? '收起完整向量' : '查看完整向量'}</button>{showVectors && <pre className="diagnostic-text">{JSON.stringify(result.vectors, null, 2)}</pre>}</div>}
      {result.results && <ol>{[...result.results].sort((a, b) => b.relevance_score - a.relevance_score).map(row => <li key={row.index}>候选 {row.index + 1} · 分值 {row.relevance_score.toFixed(4)}：{row.document}</li>)}</ol>}
    </div>}
  </section>;
}
