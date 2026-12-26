import {useEffect,useRef,useState} from 'react';
import {api} from './api';
import {lifeEventStates,type LifeEvent} from '../../shared/usage.ts';
import {displayTime} from '../../shared/agenda.ts';
// 展示持续跟进的生活事件，允许调整进展和下次跟进，不会直接向系统日历写入提醒。
export default function LifeEvents(){
 const [events,setEvents]=useState<LifeEvent[]>([]),[error,setError]=useState(''),[busy,setBusy]=useState(false);const active=useRef(true),version=useRef(0);
 async function load(){const n=++version.current;try{const v=await api<LifeEvent[]>('/life-events');if(active.current&&n===version.current)setEvents(v);}catch(e){if(active.current&&n===version.current)setError((e as Error).message);}}
 useEffect(()=>{active.current=true;void load();return()=>{active.current=false;version.current++;};},[]);
 async function update(v:LifeEvent,patch:Partial<LifeEvent>){setBusy(true);setError('');try{await api('/life-events/'+v.id,'PUT',{version:v.version,status:patch.status||v.status,followup_enabled:patch.followup_enabled??v.followup_enabled});await load();}catch(e){if(active.current)setError((e as Error).message);}finally{if(active.current)setBusy(false);}}
 return <><p className="agenda-caption">从有用户来源的事件记忆延续进展。自动关心在管理后台统一开启；明确要求的定时安排写入系统日历。时间不明确的事件不会猜测通知时间。</p>{error&&<p className="form-error" role="alert">{error}</p>}<button type="button" className="button secondary" disabled={busy} onClick={()=>void load()}>刷新生活事件</button>{events.map(v=><article className="agenda-notification" key={v.id}><div><h3>{v.content}</h3><small>{lifeEventStates[v.status]} · 事件时间：{v.occurred_at?displayTime(v.occurred_at):'尚未明确'}</small><p>{v.followup_enabled?'允许适时跟进':'已停止跟进'}{v.followup_sent_at?' · 已创建一次跟进通知':v.followup_at?' · 可跟进时间 '+displayTime(v.followup_at):''}</p>{v.conversation_id&&<a href={'/?conversation='+encodeURIComponent(v.conversation_id)}>回到相关对话</a>}</div><div className="agenda-row-actions">{v.status==='open'&&<button disabled={busy} onClick={()=>void update(v,{status:'resolved'})}>标记完成</button>}{v.status!=='cancelled'&&<button disabled={busy} onClick={()=>void update(v,{status:'cancelled'})}>事件已取消</button>}<button disabled={busy} onClick={()=>void update(v,{followup_enabled:!v.followup_enabled})}>{v.followup_enabled?'停止跟进':'允许跟进'}</button></div></article>)}{!events.length&&<p className="agenda-empty">还没有可跟进的生活事件。对话里的重要事件会随记忆整理进入这里。</p>}</>;
}
