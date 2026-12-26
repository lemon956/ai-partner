import {useEffect,useRef,useState} from 'react';
import {Activity,ArrowRight,AudioLines,Brain,Check,ChevronRight,CircleDashed,Clock3,Image,KeyRound,Link2,MessageCircle,Minus,RefreshCw,Settings2,ShieldCheck,TriangleAlert,Wrench,X} from 'lucide-react';
import {api} from './api';
import {capabilityStateNames,usagePurposeNames,type PurposeCheckResult} from '../../shared/usage.ts';
import {overviewGroups,overviewIssues,overviewTarget,type OverviewTarget} from './overview';
import './overview.css';
import {runFunctionChecks,overviewStatus,storedRows,type CheckReport,type SavedBatch,type FunctionCheck,type FunctionCheckRow} from './functionChecks';
import {ImagePreviews} from '../../frontend/src/Multimodal';
const groupIcons:Record<string,typeof Activity>={chat:MessageCircle,memory:Brain,voice:AudioLines,image:Image,tools:Wrench};
const shortStates:Record<string,string>={available:'已验证',unverified:'待验证',failed:'验证失败',needs_key:'缺少密钥',unconfigured:'未分配',unsupported:'能力不符',disabled:'已关闭'};
const scopeNames:Record<string,string>={purpose_sample:'用途业务样例'};
function StateShape({state}:{state:string}){const Icon=state==='available'?Check:state==='unverified'?Clock3:state==='failed'?X:state==='disabled'?Minus:state==='needs_key'||state==='unsupported'?TriangleAlert:CircleDashed;return <span className={'status-shape '+state}><Icon size={14}/></span>;}
// 概览以功能用途为单位展示配置与验证状态，同一个模型承担多个用途时分别记录结果。
export default function CapabilityPanel({configure,active:visible=true}:{active?:boolean;configure:(page:OverviewTarget|'access')=>void}){
 const [report,setReport]=useState<CheckReport|null>(null),[error,setError]=useState(''),[loading,setLoading]=useState(false),[selected,setSelected]=useState('chat');
 const revision=useRef(0),checkRequest=useRef<AbortController|null>(null);
 const [checking,setChecking]=useState(''),[results,setResults]=useState<Record<string,{key?:string;value:PurposeCheckResult}>>({}),[sample,setSample]=useState<{name:string;content_type:string;data:string}|null>(null),[videoSample,setVideoSample]=useState<{name:string;content_type:string;data:string}|null>(null);
 const [batch,setBatch]=useState<FunctionCheckRow[]>([]);
 const [batchTime,setBatchTime]=useState('');
 const liveBatch=checking==='__all__';
 async function verify(role:string){if(checking)return;const current=statuses[role];if(!current?.configured)return;const abort=new AbortController();checkRequest.current=abort;setChecking(role);setError('');try{const value=await api<PurposeCheckResult>(`/admin/purposes/${encodeURIComponent(role)}/verify`,'POST',{verification_key:current.verification_key,...(sample?{audio:sample}:{}),...(videoSample?{videos:[videoSample]}:{})},abort.signal);if(!abort.signal.aborted){setResults(v=>({...v,[role]:{key:current.verification_key,value}}));await load();if(value.stale)setError(value.detail);}}catch(e){if(!abort.signal.aborted)setError((e as Error).message);}finally{checkRequest.current=null;if(!abort.signal.aborted)setChecking('');}}
 async function readSample(file?:File,kind:'audio'|'video'='audio'){setError('');if(kind==='audio')setSample(null);else setVideoSample(null);if(!file)return;if(!file.size||file.size>4*1024*1024){setError('测试样本须非空且不超过4MiB');return;}const ext=file.name.split('.').pop()?.toLowerCase();const type=(kind==='video'?({mp4:'video/mp4',webm:'video/webm'} as Record<string,string>):({wav:'audio/wav',mp3:'audio/mpeg',ogg:'audio/ogg',flac:'audio/flac',webm:'audio/webm',m4a:'audio/mp4'} as Record<string,string>))[ext||''];if(!type){setError(kind==='video'?'请选择MP4或WebM':'请选择WAV、MP3、OGG、FLAC、WebM或M4A');return;}try{const data=await new Promise<string>((resolve,reject)=>{const reader=new FileReader();reader.onerror=()=>reject(new Error('无法读取测试样本'));reader.onload=()=>resolve(String(reader.result).split(',')[1]);reader.readAsDataURL(file);});if(kind==='audio')setSample({name:file.name,content_type:type,data});else setVideoSample({name:file.name,content_type:type,data});}catch(e){setError((e as Error).message);}}

 // 创建一批验证任务并逐项更新原有卡片，取消后仍保留已经完成的检测结果。
 async function verifyAll(){
  if(checking||checkRequest.current)return;
  const abort=new AbortController();checkRequest.current=abort;setChecking('__all__');setError('');
  const plan:FunctionCheck[]=items.map(({role,status})=>({role,name:usagePurposeNames[role]||role,state:status.configured&&!['disabled','unsupported','needs_key'].includes(status.state)?'pending':'unconfigured',detail:status.reason,verification_key:status.verification_key,sample:['stt','realtime_stt','realtime'].includes(role)?'audio':role==='video_understanding'?'video':undefined}));
  try{
   const started=await api<SavedBatch>('/admin/purpose-checks','POST',{
    keys:Object.fromEntries(plan.map(item=>[item.role,item.verification_key||''])),
    audio:!!sample,video:!!videoSample
   },abort.signal);
   setBatch(plan);setBatchTime(started.started_at);setResults({});
   await runFunctionChecks(plan,api,{audio:sample||undefined,video:videoSample||undefined},abort.signal,row=>{
    setBatch(v=>v.map(x=>x.role===row.role?row:x));
    if(row.result)setResults(v=>({...v,[row.role]:{key:row.verification_key,value:row.result!}}));
   },started.id);
   await load(started.id);
  }catch(e){if(!abort.signal.aborted)setError((e as Error).message)}
  finally{checkRequest.current=null;setChecking('');}
 }

 // 恢复后台保存的最近检查记录，页面刷新后仍能看到各用途最后一次验证状态。
 async function load(finishedBatch?:string){
  const n=++revision.current;setLoading(true);setError('');
  try{
   const v=await api<CheckReport>('/admin/purpose-checks');
   if(n!==revision.current)return;
   setReport(v);
   const rows=v.batch?storedRows(v.batch):[];
   // A request rejected before validation has no verdict in the database.
   // Keep its local explanation next to the unfinished item until refresh.
   setBatch(previous=>finishedBatch&&finishedBatch===v.batch?.id?rows.map(row=>{
    const prior=previous.find(item=>item.role===row.role);
    return row.state==='unfinished'&&prior?.state==='failed'?{...row,detail:prior.detail}:row;
   }):rows);
   setBatchTime(v.batch?.started_at||'');
  }catch(e){if(n===revision.current)setError((e as Error).message)}
  finally{if(n===revision.current)setLoading(false)}
 }
 useEffect(()=>{if(visible&&!checkRequest.current)void load();},[visible]);
 useEffect(()=>()=>{revision.current++;checkRequest.current?.abort();},[]);
 const statuses=report?overviewStatus(report):{},known=new Set<string>(overviewGroups.flatMap(g=>[...g.roles]));
 const other=Object.keys(statuses).filter(r=>!known.has(r)&&r!=='model_planner');
 const groups=[...overviewGroups,...(other.length?[{id:'other',name:'其他功能',roles:other,description:''}]:[])];
 const items=groups.flatMap(g=>g.roles.flatMap(role=>statuses[role]?[{role,status:statuses[role]}]:[]));
 const issues=overviewIssues(statuses),active=statuses[selected]||items[0]?.status,activeRole=statuses[selected]?selected:items[0]?.role||'chat';
 const batchDone=batch.filter(r=>!['pending','running','unfinished','cancelled'].includes(r.state)).length;
 const batchValidation=batch.find(r=>r.role===activeRole);
 const last=report?.history[activeRole],local=results[activeRole];
 const validation=local?.key===active?.verification_key&&local?.value.checked_at===last?.checked_at?local?.value:last;
 const needsAudio=['stt','realtime_stt','realtime'].includes(activeRole);
 const segments=[{id:'available',label:'验证通过',color:'#749b83',count:items.filter(i=>i.status.state==='available').length},{id:'unverified',label:'待验证',color:'#d4b576',count:items.filter(i=>i.status.state==='unverified').length},{id:'failed',label:'需处理',color:'#c98e81',count:items.filter(i=>['failed','needs_key','unsupported'].includes(i.status.state)).length},{id:'unconfigured',label:'未分配',color:'#c5cfc7',count:items.filter(i=>i.status.state==='unconfigured').length},{id:'disabled',label:'已关闭',color:'#e0e5df',count:items.filter(i=>i.status.state==='disabled').length}];
 let offset=0;
 return <div className="visual-overview"><div className="admin-section-heading"><h2>功能概览</h2><div className="overview-test-actions"><button type="button" className="button primary" disabled={loading||!!checking||!report} onClick={()=>void verifyAll()}>{checking==='__all__'?'正在测试功能配置…':'一键测试功能配置'}</button><button type="button" className="button secondary" disabled={loading||!!checking} onClick={()=>void load()}><RefreshCw size={15}/>{loading?'检查中':'刷新'}</button></div></div>
  {batch.length>0&&<div className="overview-batch-progress" role="status"><span>{liveBatch?'测试中':'上次一键测试 · '+new Date(batchTime).toLocaleString()} · {batchDone}/{batch.length}</span>{!liveBatch&&batchDone<batch.length&&<span>未完成 {batch.length-batchDone}</span>}<span>通过 {batch.filter(r=>r.state==='passed').length}</span><span>失败 {batch.filter(r=>r.state==='failed').length}</span><span>跳过 {batch.filter(r=>['unconfigured','needs_sample'].includes(r.state)).length}</span>{checking==='__all__'&&<button type="button" className="text-button" onClick={()=>checkRequest.current?.abort()}>停止测试</button>}{liveBatch&&<small>缺少录音或视频时跳过对应项目。</small>}</div>}
  {error&&<p className="form-error" role="alert">{error}</p>}
  {!report?<div className="overview-empty" role="status">{loading?'正在读取状态…':'尚未取得状态'}</div>:<>
   <div className="overview-status-band"><div className="overview-orbit" role="img" aria-label={segments.map(s=>s.label+s.count+'项').join('，')}><svg viewBox="0 0 100 100" aria-hidden="true"><circle cx="50" cy="50" r="41" fill="none" stroke="#e9eee7" strokeWidth="7"/>{segments.map(s=>{const length=items.length?s.count/items.length*257.61:0;const start=offset;offset+=length;return <circle key={s.id} cx="50" cy="50" r="41" fill="none" stroke={s.color} strokeWidth="7" strokeDasharray={`${Math.max(0,length-2)} ${257.61-Math.max(0,length-2)}`} strokeDashoffset={-start} transform="rotate(-90 50 50)"/>;})}</svg><div><strong>{items.length}</strong><small>项功能配置</small></div></div><div className="overview-counters">{segments.map(s=><div key={s.id}><StateShape state={s.id}/><strong>{s.count}</strong><span>{s.label}</span></div>)}</div></div>
   <div className="overview-layout"><section className="capability-matrix" aria-label="全部功能配置状态">{groups.map(g=>{const Icon=groupIcons[g.id]||Activity;return <section className={'matrix-group group-'+g.id} key={g.id}><div className="matrix-group-heading"><span><Icon size={19}/></span><h3>{g.name}</h3><small>{g.roles.filter(r=>statuses[r]?.configured).length}/{g.roles.length} 配置</small></div><div className="matrix-tiles">{g.roles.map(role=>{const s=statuses[role];
     const old=report.history[role],wasExpired=s&&report.statuses[role]?.state==='unverified'&&s.state!=='unverified'&&old&&!old.stale;
     const row=batch.find(r=>r.role===role);
     return s?<button type="button" className={'capability-tile '+(selected===role?'selected':'')} key={role} aria-pressed={selected===role} onClick={()=>setSelected(role)}><span className="tile-line"><strong>{role==='realtime'?'实时电话':usagePurposeNames[role]||role}</strong><StateShape state={s.state}/></span><span className="tile-state">{wasExpired?(old.ok?'上次通过 · 建议复测':'上次失败 · 建议复测'):shortStates[s.state]||capabilityStateNames[s.state]||s.state}</span>
      <small title={s.model_id}>{s.model_name||s.model_id||'—'}</small>
      {old?.stale&&<small>配置已变更</small>}
      {row&&(liveBatch||['unfinished','needs_sample'].includes(row.state))&&row.verification_key===s.verification_key&&
       <small className="tile-check-note" data-state={row.state}>{liveBatch?'本次':'上轮'} · {({pending:'待测',running:'正在测试',passed:'通过',failed:'失败',stale:'配置已变化',cancelled:'已停止',unconfigured:'跳过',needs_sample:'缺少样本',unfinished:'未完成'} as Record<string,string>)[row.state]}</small>}</button>:<div className="capability-tile empty" key={role}><strong>{usagePurposeNames[role]||role}</strong><small>未取得状态</small></div>;})}</div></section>;})}</section>
   <aside className="overview-sidebar">{active&&<section className="capability-inspector" aria-label="选中能力详情"><div className="inspector-title"><StateShape state={active.state}/><h3>{activeRole==='realtime'?'实时电话':usagePurposeNames[activeRole]||activeRole}</h3></div><span className="inspector-state">{capabilityStateNames[active.state]||active.state}</span><dl><div><dt>模型</dt><dd>{active.model_name||active.model_id||'未分配'}</dd></div><div><dt>检查时间</dt><dd>{active.checked_at?new Date(active.checked_at).toLocaleString():last?'旧配置 · '+new Date(last.checked_at).toLocaleString():'尚无记录'}</dd></div>{active.scope&&<div><dt>验证范围</dt><dd>{scopeNames[active.scope]||active.scope}</dd></div>}</dl><p className="inspector-reason">{active.reason}</p>{active.action&&<p className="inspector-action">{active.action}</p>}
 <div className="purpose-verification"><p className="hint">验证当前已保存的功能模型与业务样例，独立于模型接口测试。样例不会写入真实聊天或记忆，调用可能产生模型用量。</p>
 {needsAudio&&<label>人声测试录音<input type="file" accept=".wav,.mp3,.ogg,.flac,.webm,.m4a" disabled={!!checking} onChange={e=>{const file=e.target.files?.[0];e.target.value='';void readSample(file);}}/><small>{sample?.name||'请选择含人声的录音；实时链路需16kHz单声道PCM WAV。'}</small></label>}
 {activeRole==='video_understanding'&&<label>测试视频<input type="file" accept=".mp4,.webm" disabled={!!checking} onChange={e=>{const file=e.target.files?.[0];e.target.value='';void readSample(file,'video');}}/><small>{videoSample?.name||'MP4 / WebM，最多4MiB。'}</small></label>}
 <button type="button" className="button primary" disabled={!!checking||!active.configured||active.state==='disabled'||(needsAudio&&!sample)||(activeRole==='video_understanding'&&!videoSample)} onClick={()=>void verify(activeRole)}>{checking===activeRole?'正在验证用途…':'验证此用途'}</button>
 {checking===activeRole&&<button type="button" className="text-button" onClick={()=>{checkRequest.current?.abort();setChecking('');}}>停止等待</button>}
 {batchValidation?.detail&&!batchValidation.result&&['failed','needs_sample','unconfigured','cancelled','unfinished'].includes(batchValidation.state)&&<p className="hint" role="status">本次测试：{batchValidation.detail}</p>}
 {validation&&<div className="purpose-result" role="status"><strong>{(validation.stale?'旧配置':'上次验证')+(validation.ok?'通过':'未通过')}</strong>{validation.detail!==active.reason&&<p>{validation.detail}</p>}<ol>{validation.steps.map((step,i)=><li key={i}>{step}</li>)}</ol>{validation.text&&<details><summary>查看样例结果</summary><pre>{validation.text}</pre></details>}{!!validation.images?.length&&<ImagePreviews images={validation.images}/>} {validation.audio&&<audio controls preload="none" aria-label="试听用途验证音频" src={`data:${validation.audio.content_type};base64,${validation.audio.data}`}/>}</div>}
 </div><button type="button" className="button secondary" onClick={()=>configure(overviewTarget(activeRole,active))}>打开配置<ArrowRight size={15}/></button></section>}
    <section className="overview-issues"><h3><TriangleAlert size={15}/>待处理<span>{issues.length}</span></h3>{issues.length?issues.map(({role,status})=><button type="button" key={role} onClick={()=>setSelected(role)}><StateShape state={status.state}/><span>{usagePurposeNames[role]||role}</span><ChevronRight size={14}/></button>):<div className="overview-clear"><ShieldCheck size={20}/><span>暂无配置缺项</span></div>}</section>
   </aside></div>
  </>}
  <nav className="overview-path" aria-label="配置路径"><button type="button" onClick={()=>configure('apis')}><KeyRound size={17}/><span>服务连接</span></button><ChevronRight size={16}/><button type="button" onClick={()=>configure('models')}><Settings2 size={17}/><span>模型库</span></button><ChevronRight size={16}/><button type="button" onClick={()=>configure('bindings')}><Link2 size={17}/><span>功能模型</span></button><span className="overview-path-spacer"/><button type="button" onClick={()=>configure('access')}><ShieldCheck size={17}/><span>访问与网关</span></button></nav>
 </div>;
}
