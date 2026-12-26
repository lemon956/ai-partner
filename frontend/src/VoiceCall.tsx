import {useEffect,useRef,useState} from 'react';
import {Mic,MicOff,Phone,Square,X,MessageSquareText,Scan,LockKeyhole,Move} from 'lucide-react';
import {VoiceSession,type VoiceTurn} from '../../shared/voice/session.ts';
import {RealtimeVoiceSession} from '../../shared/voice/realtime.ts';
import {captureWeb,voiceWebPlayer,browserPCMPlayer,browserSocket,decodePCM,assertBrowserVoiceSupport} from '../../shared/voice/browser.ts';
import {api,synthesizeAudio,transcribeAudio,type Settings,type StreamEvent,type Message} from './api';
import AccessSetupNotice from './AccessSetupNotice';
import {currentBrowserRecordingBlockReason} from '../../shared/voice/recording-policy.ts';

import type {PlaybackMeter} from '../../shared/voice/browser.ts';
import {availableShots,readPlan,samplePlan,shotLabels,isCameraChoice} from './avatar/director';
import {usePortrait} from './avatar/Portrait';

export default function VoiceCall({previewOnly=false,companionId,name,options,available,send,captions=true,event,close,messages,prepare}:{previewOnly?:boolean;companionId:string;captions?:boolean;messages:Message[];name:string;options:Settings['voice'];available:boolean;prepare:()=>Promise<string>;send:(text:string,event:(e:StreamEvent)=>void,view:string)=>VoiceTurn;event:(e:StreamEvent)=>void;close:()=>void}) {
 const preview=import.meta.env.DEV && previewOnly;
 const recordingRestriction=currentBrowserRecordingBlockReason();
 const [playback,setPlayback]=useState('');
 const [phase,setPhase]=useState('ready'),[muted,setMuted]=useState(false),[seconds,setSeconds]=useState(0),[error,setError]=useState(''),[partial,setPartial]=useState('');
 const meter=useRef<PlaybackMeter>({current:()=>0}).current;
 const actions=useRef(readPlan([]));
 const portrait=usePortrait(companionId,name,phase,()=>meter.current(),preview,
   ()=>samplePlan(actions.current,meter.position?.()??-1));
 const own=useRef<VoiceSession|RealtimeVoiceSession|null>(null),capture=useRef<ReturnType<typeof captureWeb>|null>(null),timer=useRef<ReturnType<typeof setInterval>|null>(null),epoch=useRef(0),dialog=useRef<HTMLDialogElement>(null);
 const view=portrait.cameraView;
 const callbacks=useRef({send,event,prepare,view});callbacks.current={send,event,prepare,view};
 // 仅在实时会话中同步渲染器报告的可用景别，供服务端约束后续形象动作。
 useEffect(()=>{if(own.current instanceof RealtimeVoiceSession)own.current.setPortrait(view)},[view]);
 const resetPlan=()=>{actions.current=readPlan([]);meter.elapsedMS=0;};
 const stop=()=>{epoch.current++;resetPlan();meter.current=()=>0;own.current?.stop();own.current=null;capture.current?.stop();capture.current=null;if(timer.current)clearInterval(timer.current);timer.current=null;};
 useEffect(()=>{dialog.current?.showModal();return()=>stop();},[]);
 const hangup=()=>{stop();close();};
 // 启动前检查浏览器收音能力，按配置建立双向流或分段语音会话。
 const start=async()=>{
  if(preview||!available||own.current)return;
  const current=++epoch.current;setError('');setPhase('connecting');setMuted(false);setSeconds(0);
  try {
   assertBrowserVoiceSupport();
   const streaming=(options.transport||'streaming')==='streaming';
   // 回调先核对本次通话代次。动作计划交给渲染器，不拼进聊天正文和字幕。
   const onEvent=(e:StreamEvent)=>{
    if(current!==epoch.current)return;
    if(e.event==='start')resetPlan();
    if(e.event==='avatar.actions'){actions.current=readPlan(e.data.actions);return;}
    callbacks.current.event(e);
   };
   // 实时路径以实际播放的 PCM 驱动嘴型和播放回执，网站收到音频时用户可能还没有听到。
   const voice=streaming?new RealtimeVoiceSession({
    player:browserPCMPlayer(meter),decode:decodePCM,
    playback:v=>{if(current===epoch.current)setPlayback(({completed:'上一轮播放完成',interrupted:'上一轮播报已停止',failed:'上一轮播报未完成',unconfirmed:'上一轮播放进度未确认'} as Record<string,string>)[v.state]||'');},
    connect:async(message,closed)=>{const conversation=await callbacks.current.prepare();if(current!==epoch.current)throw new Error('通话已取消');const result=await api<{ticket:string}>('/voice/sessions','POST',{conversation_id:conversation});if(current!==epoch.current)throw new Error('通话已取消');const url=new URL('/api/voice/realtime',location.origin);url.protocol=location.protocol==='https:'?'wss:':'ws:';url.searchParams.set('ticket',result.ticket);return browserSocket(url.toString(),message,closed);},
    state:value=>{if(current!==epoch.current)return;if(value==='stopped'){stop();setPhase('ended');}else setPhase(value);},event:onEvent,transcript:setPartial,error:setError,
   },{bargeInMode:options.barge_in_mode,bargeInMinimumMS:options.barge_in_minimum_ms,bargeIn:options.barge_in,threshold:options.threshold}):new VoiceSession({
    file:async data=>{const path=URL.createObjectURL(new Blob([data],{type:'audio/wav'}));return{path,name:'voice.wav',size:data.byteLength,release:()=>URL.revokeObjectURL(path)};},
    transcribe:audio=>{const controller=new AbortController();return{done:fetch(audio.path,{signal:controller.signal}).then(r=>r.blob()).then(blob=>transcribeAudio(blob,controller.signal)),abort:()=>controller.abort()};},
    speech:text=>{const controller=new AbortController();return{done:synthesizeAudio(text,controller.signal).then(async blob=>({data:await blob.arrayBuffer(),mime:blob.type})),abort:()=>controller.abort()};},
    player:(data,mime,ended,failed)=>voiceWebPlayer(data,mime,ended,failed,meter),send:(text,emit)=>callbacks.current.send(text,emit,callbacks.current.view),event:onEvent,
    state:value=>{if(current===epoch.current&&value!=='stopped')setPhase(value);},error:message=>{if(current===epoch.current)setError(message);},
   },{bargeInMode:options.barge_in_mode,bargeInMinimumMS:options.barge_in_minimum_ms,silenceMS:options.silence_ms,threshold:options.threshold,minimumMS:options.minimum_ms,maximumMS:options.maximum_ms,bargeIn:options.barge_in,maxPlaybackCharacters:options.max_playback_characters});
   own.current=voice;
   if(voice instanceof RealtimeVoiceSession)voice.setPortrait(callbacks.current.view);
   capture.current=captureWeb(frame=>voice.push(frame),error=>{if(current===epoch.current){setError(error.message);stop();setPhase('ended');}});
   setPhase('connecting');await Promise.all([capture.current.ready,...(voice instanceof RealtimeVoiceSession?[voice.ready]:[])]);
   if(current!==epoch.current)return;setPhase('listening');timer.current=setInterval(()=>setSeconds(value=>value+1),1000);
  }catch(e){if(current===epoch.current){setError((e as Error).message);stop();setPhase('ended');}}
 };
 const [history,setHistory]=useState(false);
 const transcript=useRef<HTMLDivElement>(null);
 const liveCaption=useRef<HTMLDivElement>(null);
 const latest=messages.at(-1);
 const line=captions&&(!preview && phase!=='ready')?(partial && ['hearing','transcribing'].includes(phase)?partial:
   latest?.content||partial):'';
 useEffect(()=>{const el=liveCaption.current;if(el)el.scrollTop=el.scrollHeight},[line,history,portrait.editing]);
 useEffect(()=>{const el=transcript.current?.parentElement;if(el)el.scrollTop=el.scrollHeight;},[messages,history,portrait.editing]);
 const labels:Record<string,string>={ready:'准备通话',connecting:'正在连接麦克风…',listening:'正在聆听',hearing:'正在听你说',transcribing:'正在识别你的话',thinking:'正在想怎么回应',speaking:'正在和你说话',ended:'通话已结束'};
 const active=phase!=='ready'&&phase!=='ended';
 const showHistory=history && !portrait.editing;
 const cameraName=portrait.shot==='auto'?'智能镜头':portrait.shot==='manual'?'手动镜头':'固定镜头 · '+shotLabels[portrait.shot];
 const displayStatus=muted&&active?'麦克风已静音':preview?'本地预览':labels[phase];
 return <dialog ref={dialog} className={'voice-call has-portrait'+(portrait.editing?' is-customizing':'')+(showHistory?' has-history':'')+(recordingRestriction?' needs-access':'')}
   onCancel={e=>{e.preventDefault();if(portrait.editing)portrait.cancel();else if(history)setHistory(false);else hangup();}} aria-label={`与${name}语音通话`}>
  <div className="desktop-call-workspace">
   <section className="desktop-call-phone">
    {portrait.view}
    <header className="call-top">
      <div className="call-identity">
        <h2 data-live={active && phase!=='connecting'} title={name}>{name}</h2>
        <p role="status">{!preview&&phase!=='ready'&&phase!=='connecting'&&<time>{String(Math.floor(seconds/60)).padStart(2,'0')}:{String(seconds%60).padStart(2,'0')}</time>}{displayStatus}</p>
      </div>
      <div className="call-tools">
      {!portrait.editing&&portrait.visible&&portrait.scope!=='head'&&<label className="call-icon call-camera" title={cameraName}>
        {portrait.shot==='auto'?<Scan size={21}/>:portrait.shot==='manual'?<Move size={21}/>:<LockKeyhole size={21}/>}
        <span>{cameraName}</span>
        <select aria-label="通话镜头" value={portrait.shot} onChange={e=>{
          if(isCameraChoice(e.currentTarget.value))portrait.setShot(e.currentTarget.value);
        }}>
          <option value="auto">智能镜头</option>
          <optgroup label="固定镜头">{availableShots(portrait.scope).map(shot=>
            <option key={shot} value={shot}>固定 · {shotLabels[shot]}</option>)}</optgroup>
          <option value="manual">手动镜头 · 拖动或缩放</option>
        </select>
      </label>}
      {!portrait.editing&&!preview&&<button className="call-icon" aria-label={history?'收起通话记录':'展开通话记录'} title="本次通话"
        aria-expanded={history} onClick={()=>setHistory(!history)}><MessageSquareText size={21}/></button>}
      {portrait.toggle}
      </div>
      <button className="call-icon" aria-label="关闭通话界面" title="关闭通话界面" onClick={hangup}><X size={22}/></button>
    </header>
    {!preview&&<div className="call-bottom">
      <div className="call-detail">
        {line&&!portrait.editing&&<div ref={liveCaption} aria-live="polite" className="call-live-caption">{line}</div>}
        {playback&&playback!=='上一轮播放完成'&&<p role="status">{playback}</p>}
        {error?<p className="call-error" role="alert">{error}</p>:!available?<p>请先在管理后台配置通话模型和语音服务密钥。</p>:null}
        <AccessSetupNotice/>
      </div>
      <div className="call-controls" role="group" aria-label="通话操作">{active?<><div><button className={`call-control ${muted?'selected':''}`} disabled={phase==='connecting'} aria-label={muted?'取消静音':'静音麦克风'} aria-pressed={muted} onClick={()=>{own.current?.setMuted(!muted);setMuted(!muted);}}>{muted?<MicOff/>:<Mic/>}</button><span>{muted?'取消静音':'静音'}</span></div><div><button className="call-control" aria-label="打断助手回复" onClick={()=>own.current?.interrupt()}><Square size={18} strokeWidth={2.5}/></button><span>打断回复</span></div><div><button className="call-control hangup" aria-label="挂断通话" onClick={hangup}><Phone style={{transform:"rotate(135deg)"}} fill="currentColor" size={21}/></button><span>挂断</span></div></>:<><div><button className="call-control" aria-label="返回聊天" onClick={hangup}><X/></button><span>返回聊天</span></div><div><button className="call-control dial" aria-label="开始语音通话" disabled={!available||!!recordingRestriction} onClick={()=>void start()}><Phone fill="currentColor" size={21}/></button><span>{phase==='ended'?'重新拨打':'开始通话'}</span></div></>}</div>
    </div>}
   </section>
   {portrait.editing?portrait.settings:showHistory?<aside className="desktop-call-transcript" aria-label="通话转写记录"><h3>本次通话</h3><p className="call-transcript-caption">通话记录独立保存，不写入文字对话</p><div className="call-transcript-scroll">{messages.length?messages.map(message=><article className={message.role} key={message.id}><span>{message.role==='user'?'你':name}</span><p>{message.content||(message.status==='streaming'?'正在回应…':'')}</p>{message.images?.map((image,i)=><img key={i} src={`data:${image.content_type};base64,${image.data}`} alt={image.name}/>)}</article>):<p className="call-transcript-caption">开始通话后，在这里查看识别文字与回复。</p>}<div ref={transcript}/></div></aside>:null}
  </div>
 </dialog>;
}
