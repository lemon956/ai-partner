import {useEffect,useRef,useState} from 'react';
import {api} from './api';
import type {Notice} from '../../shared/agenda.ts';
export default function InAppNotifications({paused,open}:{paused:boolean;open:(conversation:string)=>void}){
 const [notice,setNotice]=useState<Notice|null>(null),[error,setError]=useState('');const seen=useRef(new Set<string>()),epoch=useRef(0);
 useEffect(()=>{const n=++epoch.current;let timer:ReturnType<typeof setTimeout>|undefined;
  // 定期刷新应用内通知记录，和系统级推送订阅的授权及送达状态分别处理。
  async function poll(){try{const items=await api<Notice[]>('/notifications');if(n!==epoch.current)return;setNotice(items.find(v=>v.origin&&v.origin!=='user'&&!v.read&&!seen.current.has(v.id))||null);}catch{}finally{if(n===epoch.current)timer=setTimeout(()=>void poll(),5000);}}
  void poll();return()=>{epoch.current++;if(timer)clearTimeout(timer);};
 },[]);
 if(!notice||paused)return null;
 async function read(){if(!notice)return;try{await api('/notifications/'+notice.id+'/read','POST');seen.current.add(notice.id);setNotice(null);setError('');}catch(e){setError((e as Error).message);}}
 return <div className="notice notification-banner" role="status"><div><strong>{notice.title}</strong><p>{notice.body}</p>{error&&<small>{error}</small>}</div><button className="text-button" type="button" onClick={()=>{open(notice.conversation_id||'');void read();}}>查看</button><button className="text-button" type="button" onClick={()=>void read()}>已读</button></div>;
}
