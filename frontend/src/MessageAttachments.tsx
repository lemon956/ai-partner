import {useEffect,useRef,useState} from 'react';
import {api,attachmentBlob,type Message,type MessageAttachment} from './api';
export default function MessageAttachments({message,updated}:{message:Message;updated:(message:Message)=>void}){
 return <>{message.attachments?.map(file=><Attachment key={file.id} file={file} message={message} updated={updated}/>)}</>;
}
// 根据附件类型选择展示方式，尚在生成的视频通过任务状态更新，已完成文件按需读取。
function Attachment({file,message,updated}:{file:MessageAttachment;message:Message;updated:(message:Message)=>void}){
 const [url,setURL]=useState(''),[error,setError]=useState(''),[busy,setBusy]=useState(false),[retry,setRetry]=useState(0);const update=useRef(updated),mounted=useRef(true),blobRequest=useRef<AbortController|null>(null);update.current=updated;
 useEffect(()=>{mounted.current=true;return()=>{mounted.current=false;blobRequest.current?.abort()}},[]);
 useEffect(()=>()=>{if(url)URL.revokeObjectURL(url)},[url]);
 useEffect(()=>{if(file.kind!=='video_job')return;const controller=new AbortController();let timer:ReturnType<typeof setTimeout>;
 // 只轮询当前生成任务，得到最终结果后交给父级刷新对应消息。
 async function poll(){try{const state=await api<{state:string;error:string}>(`/video-generations/${file.id}`,'GET',undefined,controller.signal);if(['succeeded','failed','canceled'].includes(state.state)){const items=await api<Message[]>(`/conversations/${message.conversation_id}/messages`,'GET',undefined,controller.signal);const fresh=items.find(m=>m.id===message.id);if(fresh)update.current(fresh);}else timer=setTimeout(()=>void poll(),3000);}catch(e){if(!controller.signal.aborted)setError((e as Error).message)}}
 void poll();return()=>{controller.abort();clearTimeout(timer)};
 },[file.id,file.kind,message.id,message.conversation_id,retry]);
 async function open(){setBusy(true);setError('');try{const controller=new AbortController();blobRequest.current=controller;const blob=await attachmentBlob(file.id,controller.signal);if(mounted.current)setURL(URL.createObjectURL(blob));}catch(e){if(mounted.current)setError((e as Error).message)}finally{if(mounted.current)setBusy(false)}}
 if(file.kind==='video_job')return <div className="message-file" role="status">视频生成中，完成后会保存在这里。{error&&<button className="text-button" onClick={()=>{setError('');setRetry(v=>v+1)}}>重新查询</button>}</div>;
 return <div className="message-file">{file.kind==='text'?<details><summary>{file.name}</summary><pre>{file.text}</pre></details>:url?<>{file.kind==='video'?<video controls preload="metadata" src={url} aria-label={file.name} style={{maxWidth:'100%',maxHeight:420}}/>:file.kind==='audio'?<audio controls src={url} aria-label={file.name}/>:<img src={url} alt={file.name} style={{maxWidth:'100%'}}/>}<a href={url} download={file.name}>保存文件</a></>:<button className="button secondary" disabled={busy} onClick={()=>void open()}>{busy?'正在读取…':`${file.kind==='video'?'▷ 视频':file.kind==='audio'?'▷ 音频':'附件'} · ${file.name}`}</button>}{error&&<p role="alert">{error}</p>}</div>;
}
