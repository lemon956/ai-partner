import {useEffect,useRef,useState} from 'react';
import {Mic,MicOff,Phone,PhoneOff,Square,X} from 'lucide-react';
import {VoiceSession,type VoiceTurn} from '../../shared/voice/session.ts';
import {RealtimeVoiceSession} from '../../shared/voice/realtime.ts';
import {captureWeb,voiceWebPlayer,browserPCMPlayer,browserSocket,decodePCM,assertBrowserVoiceSupport} from '../../shared/voice/browser.ts';
import {api,synthesizeAudio,transcribeAudio,type Settings,type StreamEvent,type Message} from './api';
import AccessSetupNotice from './AccessSetupNotice';
import {currentBrowserRecordingBlockReason} from '../../shared/voice/recording-policy.ts';

export default function VoiceCall({name,options,available,send,captions=true,event,close,messages,prepare}:{captions?:boolean;messages:Message[];name:string;options:Settings['voice'];available:boolean;prepare:()=>Promise<string>;send:(text:string,event:(e:StreamEvent)=>void)=>VoiceTurn;event:(e:StreamEvent)=>void;close:()=>void}) {
 const recordingRestriction=currentBrowserRecordingBlockReason();
 const [playback,setPlayback]=useState('');
 const [phase,setPhase]=useState('ready'),[muted,setMuted]=useState(false),[seconds,setSeconds]=useState(0),[error,setError]=useState(''),[partial,setPartial]=useState('');
 const own=useRef<VoiceSession|RealtimeVoiceSession|null>(null),capture=useRef<ReturnType<typeof captureWeb>|null>(null),timer=useRef<ReturnType<typeof setInterval>|null>(null),epoch=useRef(0),dialog=useRef<HTMLDialogElement>(null);
 const callbacks=useRef({send,event,prepare});callbacks.current={send,event,prepare};
 const stop=()=>{epoch.current++;own.current?.stop();own.current=null;capture.current?.stop();capture.current=null;if(timer.current)clearInterval(timer.current);timer.current=null;};
 useEffect(()=>{dialog.current?.showModal();return()=>stop();},[]);
 const hangup=()=>{stop();close();};
 const start=async()=>{
  if(!available||own.current)return;
  const current=++epoch.current;setError('');setPhase('connecting');setMuted(false);setSeconds(0);
  try {
   assertBrowserVoiceSupport();
   const streaming=(options.transport||'streaming')==='streaming';
   const voice=streaming?new RealtimeVoiceSession({
    player:browserPCMPlayer(),decode:decodePCM,
    playback:v=>{if(current===epoch.current)setPlayback(({completed:'上一轮播放完成',interrupted:'上一轮播报已停止',failed:'上一轮播报未完成',unconfirmed:'上一轮播放进度未确认'} as Record<string,string>)[v.state]||'');},
    connect:async(message,closed)=>{const conversation=await callbacks.current.prepare();if(current!==epoch.current)throw new Error('通话已取消');const result=await api<{ticket:string}>('/voice/sessions','POST',{conversation_id:conversation});if(current!==epoch.current)throw new Error('通话已取消');const url=new URL('/api/voice/realtime',location.origin);url.protocol=location.protocol==='https:'?'wss:':'ws:';url.searchParams.set('ticket',result.ticket);return browserSocket(url.toString(),message,closed);},
    state:value=>{if(current!==epoch.current)return;if(value==='stopped'){stop();setPhase('ended');}else setPhase(value);},event:e=>callbacks.current.event(e),transcript:setPartial,error:setError,
   },{bargeInMode:options.barge_in_mode,bargeInMinimumMS:options.barge_in_minimum_ms,bargeIn:options.barge_in,threshold:options.threshold}):new VoiceSession({
    file:async data=>{const path=URL.createObjectURL(new Blob([data],{type:'audio/wav'}));return{path,name:'voice.wav',size:data.byteLength,release:()=>URL.revokeObjectURL(path)};},
    transcribe:audio=>{const controller=new AbortController();return{done:fetch(audio.path,{signal:controller.signal}).then(r=>r.blob()).then(blob=>transcribeAudio(blob,controller.signal)),abort:()=>controller.abort()};},
    speech:text=>{const controller=new AbortController();return{done:synthesizeAudio(text,controller.signal).then(async blob=>({data:await blob.arrayBuffer(),mime:blob.type})),abort:()=>controller.abort()};},
    player:voiceWebPlayer,send:(text,emit)=>callbacks.current.send(text,emit),event:e=>callbacks.current.event(e),
    state:value=>{if(current===epoch.current&&value!=='stopped')setPhase(value);},error:message=>{if(current===epoch.current)setError(message);},
   },{bargeInMode:options.barge_in_mode,bargeInMinimumMS:options.barge_in_minimum_ms,silenceMS:options.silence_ms,threshold:options.threshold,minimumMS:options.minimum_ms,maximumMS:options.maximum_ms,bargeIn:options.barge_in,maxPlaybackCharacters:options.max_playback_characters});
   own.current=voice;
   capture.current=captureWeb(frame=>voice.push(frame),error=>{if(current===epoch.current){setError(error.message);stop();setPhase('ended');}});
   setPhase('connecting');await Promise.all([capture.current.ready,...(voice instanceof RealtimeVoiceSession?[voice.ready]:[])]);
   if(current!==epoch.current)return;setPhase('listening');timer.current=setInterval(()=>setSeconds(value=>value+1),1000);
  }catch(e){if(current===epoch.current){setError((e as Error).message);stop();setPhase('ended');}}
 };
 const transcript=useRef<HTMLDivElement>(null);
 useEffect(()=>{transcript.current?.scrollIntoView({block:'end'});},[messages]);
 const labels:Record<string,string>={ready:'准备好后，开始通话',connecting:'正在连接麦克风…',listening:'我在听，你可以说话',hearing:'正在听你说',transcribing:'正在识别你的话',thinking:'正在想怎么回应',speaking:'正在和你说话',ended:'通话已结束'};
 const active=phase!=='ready'&&phase!=='ended';
 return <dialog ref={dialog} className={"voice-call"+(recordingRestriction?" needs-access":"")} onCancel={e=>{e.preventDefault();hangup();}} aria-label={`与${name}语音通话`}>
  <div className="call-top"><span>语音通话</span><button className="call-icon" aria-label="关闭通话界面" onClick={hangup}><X size={22}/></button></div>
  <div className="desktop-call-workspace"><section className="desktop-call-phone"><div className="call-identity"><div className={`call-orbit ${phase==='speaking'||phase==='hearing'?'is-talking':''}`}><div className="call-avatar">{name.slice(0,1)}</div></div><h2>{name}</h2><p role="status">{muted&&active?'麦克风已静音':labels[phase]}</p><time>{String(Math.floor(seconds/60)).padStart(2,'0')}:{String(seconds%60).padStart(2,'0')}</time></div>
  <div className="call-detail">{playback&&<p role="status">{playback}</p>}{captions&&partial&&<p aria-live="polite" className="call-live-caption">你：{partial}</p>}{error?<p className="call-error" role="alert">{error}</p>:!available?<p>请先在独立管理后台分配通话模型，并配置语音服务密钥。</p>:<p>说完后稍作停顿。内容会单独保存为通话记录。</p>}<AccessSetupNotice/></div>
  <div className="call-controls">{active?<><div><button className={`call-control ${muted?'selected':''}`} disabled={phase==='connecting'} aria-label={muted?'取消静音':'静音麦克风'} aria-pressed={muted} onClick={()=>{own.current?.setMuted(!muted);setMuted(!muted);}}>{muted?<MicOff/>:<Mic/>}</button><span>{muted?'取消静音':'静音'}</span></div><div><button className="call-control hangup" aria-label="挂断通话" onClick={hangup}><PhoneOff/></button><span>挂断</span></div><div><button className="call-control" aria-label="打断助手回复" onClick={()=>own.current?.interrupt()}><Square/></button><span>打断回复</span></div></>:<><div><button className="call-control" aria-label="返回聊天" onClick={hangup}><X/></button><span>返回聊天</span></div><div><button className="call-control dial" aria-label="开始语音通话" disabled={!available||!!recordingRestriction} onClick={()=>void start()}><Phone/></button><span>{phase==='ended'?'重新拨打':'开始通话'}</span></div></>}</div>
  </section><aside className="desktop-call-transcript" aria-label="通话转写记录"><h3>本次通话</h3><p className="call-transcript-caption">通话记录独立保存，不写入文字对话</p><div className="call-transcript-scroll">{messages.length?messages.map(message=><article className={message.role} key={message.id}><span>{message.role==='user'?'你':name}</span><p>{message.content||(message.status==='streaming'?'正在回应…':'')}</p>{message.images?.map((image,i)=><img key={i} src={`data:${image.content_type};base64,${image.data}`} alt={image.name}/>)}</article>):<p className="call-transcript-caption">开始通话后，在这里查看识别文字与回复。</p>}<div ref={transcript}/></div></aside></div>
 </dialog>;
}
