import {useEffect,useRef,useState} from 'react';
import {api,type Capability,type ModelJobInput,type ModelTask,type InvocationMode} from './api';
import {invocationDefinitions} from '../../shared/model-framework.ts';
import {ImagePreviews} from '../../frontend/src/Multimodal';
const terminal=(task:ModelTask)=>['succeeded','failed','canceled','timed_out'].includes(task.state);
export default function AsyncJobTester({modelID,operation,invocation,capability,input,disabled}:{modelID:string;operation:string;invocation?:InvocationMode;capability:Capability;input:ModelJobInput;disabled:boolean}){
 const key=`partner-model-job:${modelID}:${operation}:${invocation||'async_poll'}`;
 const [task,setTask]=useState<ModelTask|null>(null),[id,setID]=useState(()=>sessionStorage.getItem(key)||''),[url,setURL]=useState(''),[busy,setBusy]=useState(false),[error,setError]=useState('');
 const active=useRef(true),request=useRef<AbortController|null>(null);
 useEffect(()=>{active.current=true;return()=>{active.current=false;request.current?.abort();};},[]);
 const accept=(value:ModelTask)=>{if(!active.current)return;if(invocation&&value.invocation&&value.invocation!==invocation)throw new Error('此任务属于另一种调用方式，请在对应测试项查询。');setTask(value);setID(value.id);sessionStorage.setItem(key,value.id);};
 async function query(taskID:string){const abort=new AbortController();request.current=abort;try{accept(await api<ModelTask>(`/admin/model-tasks/${encodeURIComponent(taskID)}`,'GET',undefined,abort.signal));if(active.current)setError('');}catch(e){if(active.current&&!abort.signal.aborted)setError((e as Error).message);}}
 useEffect(()=>{if(!task||terminal(task)||error)return;const timer=setTimeout(()=>void query(task.id),Math.min(60000,Math.max(250,task.next_poll_ms)));return()=>clearTimeout(timer);},[task,error]);
 async function submit(){setBusy(true);setError('');const abort=new AbortController();request.current=abort;try{accept(await api<ModelTask>('/admin/model-jobs','POST',{model_id:modelID,operation,invocation,input:capability==='stt'&&url.trim()?{audio_url:url.trim()}:input},abort.signal));}catch(e){if(active.current&&!abort.signal.aborted)setError((e as Error).message);}finally{if(active.current)setBusy(false);}}
 async function cancel(){if(!task)return;setBusy(true);try{await api(`/admin/model-tasks/${encodeURIComponent(task.id)}/cancel`,'POST',{});await query(task.id);}catch(e){if(active.current)setError((e as Error).message);}finally{if(active.current)setBusy(false);}}
 const output=task?.output;
 return <section className="operation-fields" aria-label={`异步模型测试 ${operation}`}><h4>任务测试 · {invocationDefinitions[invocation||'async_poll'].name} · {operation}</h4><p className="hint">使用上方测试样本。任务与结果保存在服务端；关闭页面后可按 ID 恢复。回调模式等待服务方签名通知，不以浏览器轮询代替服务方回调。提交可能产生模型用量。</p>
 {capability==='stt'&&<label>音频 URL（留空使用已选录音）<input type="url" value={url} disabled={busy||disabled} onChange={e=>setURL(e.target.value)}/></label>}
 <button type="button" className="button secondary" disabled={busy||disabled||Boolean(task&&!terminal(task))||(capability==='stt'&&!url.trim()&&!input.audio)} onClick={()=>void submit()}>提交测试任务</button>
 <label>继续查询任务 ID<input maxLength={32} value={id} onChange={e=>setID(e.target.value)}/></label><div className="catalog-actions"><button type="button" className="text-button" disabled={!id||busy} onClick={()=>void query(id)}>查询任务</button>{task&&!terminal(task)&&<button type="button" className="text-button danger" disabled={busy} onClick={()=>void cancel()}>停止任务</button>}</div>
 {task&&<div role="status"><p>任务：{task.id} · {task.state}</p>{task.error&&<p>{task.error}</p>}{output?.text&&<pre className="diagnostic-text">{output.text}</pre>}{!!output?.images?.length&&<ImagePreviews images={output.images}/>} {output?.video_url&&<a href={output.video_url} target="_blank" rel="noreferrer">打开生成的视频（服务方链接可能过期）</a>}{output?.audio&&<audio controls preload="none" aria-label="异步模型测试音频" src={`data:${output.content_type};base64,${output.audio}`}/>} {(output?.vectors||output?.scores)&&<details><summary>查看数值结果</summary><pre className="diagnostic-text">{JSON.stringify({vectors:output.vectors,scores:output.scores},null,2)}</pre></details>}</div>}{error&&<p className="form-error" role="alert">{error}</p>}
 </section>;
}
