import {useEffect,useRef,useState} from 'react';
import {api,type DiagnosticAudio,type ModelTask,type InvocationMode} from './api';
import {invocationDefinitions} from '../../shared/model-framework.ts';
const terminal=(task:ModelTask)=>['succeeded','failed','canceled','timed_out'].includes(task.state);
export default function AsyncModelTaskTester({modelID,operation,invocation,audio,disabled,defaultFormat}:{modelID:string;operation:string;invocation?:InvocationMode;audio:DiagnosticAudio|null;disabled:boolean;defaultFormat:string}){
 const [format,setFormat]=useState(defaultFormat);
 const storageKey=`partner-model-task:${modelID}:${operation}:${invocation||'async_poll'}`;
 const [url,setURL]=useState(''),[task,setTask]=useState<ModelTask|null>(null),[taskID,setTaskID]=useState(()=>sessionStorage.getItem(storageKey)||''),[busy,setBusy]=useState(false),[error,setError]=useState('');
 const active=useRef(true),request=useRef<AbortController|null>(null);
 useEffect(()=>{active.current=true;return()=>{active.current=false;request.current?.abort();};},[]);
 const accept=(value:ModelTask)=>{if(!active.current)return;if(invocation&&value.invocation&&value.invocation!==invocation)throw new Error('此任务属于另一种调用方式，请在对应测试项查询。');setTask(value);setTaskID(value.id);sessionStorage.setItem(storageKey,value.id);};
 async function query(id:string){const abort=new AbortController();request.current=abort;try{accept(await api<ModelTask>(`/admin/model-tasks/${encodeURIComponent(id)}`,'GET',undefined,abort.signal));setError('');}catch(e){if(active.current&&!abort.signal.aborted)setError((e as Error).message);}}
 useEffect(()=>{if(!task||terminal(task)||error)return;const timer=setTimeout(()=>void query(task.id),Math.min(60000,Math.max(250,task.next_poll_ms)));return()=>clearTimeout(timer);},[task,error]);
 async function submit(){setBusy(true);setError('');const abort=new AbortController();request.current=abort;try{accept(await api<ModelTask>('/admin/model-tasks','POST',{model_id:modelID,operation,invocation,...(url.trim()?{audio_url:url.trim(),audio_format:format}:{audio})},abort.signal));}catch(e){if(active.current&&!abort.signal.aborted)setError((e as Error).message);}finally{if(active.current)setBusy(false);}}
 async function cancel(){if(!task)return;setBusy(true);try{await api(`/admin/model-tasks/${encodeURIComponent(task.id)}/cancel`,'POST',{});await query(task.id);}catch(e){setError((e as Error).message);}finally{setBusy(false);}}
 return <div className="operation-fields" aria-label={`异步识别测试 ${operation}`}><h4>异步识别测试 · {invocationDefinitions[invocation||'async_poll'].name} · {operation}</h4><p className="hint">填音频 URL 时使用 URL；留空时使用上方选定的测试文件。上传文件需要配置服务方可访问的 HTTP(S) 暂存地址。提交可能产生模型用量；关闭页面不会停止远端任务。</p><label>音频 URL<input type="url" disabled={disabled||busy} value={url} onChange={e=>setURL(e.target.value)} placeholder="https://media.example/recording.wav"/></label><label>URL 音频格式<input value={format} disabled={disabled||busy} onChange={e=>setFormat(e.target.value)} placeholder="按服务要求填写，如 wav、mp3、m4a"/></label><button type="button" className="button secondary" disabled={disabled||busy||(!url.trim()&&!audio)||(task!==null&&!terminal(task))} onClick={()=>void submit()}>{busy?'正在处理…':'提交识别任务'}</button>
 <label>继续查询任务 ID<input value={taskID} onChange={e=>setTaskID(e.target.value)} maxLength={32}/></label><div className="catalog-actions"><button type="button" className="text-button" disabled={!taskID||busy} onClick={()=>void query(taskID)}>查询任务</button>{task&&!terminal(task)&&<button type="button" className="text-button danger" disabled={busy} onClick={()=>void cancel()}>停止此任务</button>}</div>
 {task&&<div role="status"><p>任务：{task.id} · {({pending:'等待提交',submitting:'正在提交／恢复核对',submitted:'等待识别',succeeded:'已完成',failed:'失败',canceled:'已停止',timed_out:'超时'})[task.state]}</p>{task.text&&<pre className="diagnostic-text">{task.text}</pre>}{task.error&&<p>{task.error}</p>}</div>}{error&&<p className="form-error" role="alert">{error}</p>}
 </div>;
}
