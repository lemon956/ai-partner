import type {StreamEvent} from '../contracts.ts';
import {VoiceActivity} from './pcm.ts';

export type RealtimeSocket={send:(data:string|ArrayBuffer)=>void;close:()=>void};
export type PCMPlayer={write:(pcm:ArrayBuffer,rate:number)=>Promise<void>;clear:()=>void;stop:()=>void};
export type RealtimeServices={
 connect:(message:(raw:string)=>void,closed:(message?:string)=>void)=>Promise<RealtimeSocket>;
 player:PCMPlayer;decode:(data:string)=>ArrayBuffer;
 playback?:(value:{state:string;sent_bytes:number;acknowledged_bytes:number;first_text_ms:number;first_audio_ms:number})=>void;
 state:(phase:string)=>void;event:(event:StreamEvent)=>void;transcript:(text:string)=>void;error:(message:string)=>void;
};

// Audio transport only. Final ASR turns, tools, memory and chat generation are
// owned by Go; partial captions never become chat requests in this client.
// 维护实时电话的连接、输入就绪状态和当前回复轮次，平台相关的收音与播放通过接口注入。
export class RealtimeVoiceSession {
 readonly ready:Promise<void>;
 private socket:RealtimeSocket|null=null;private active=true;private connected=false;private inputReady=false;private muted=false;
 private turn=0;private responseDone=true;private audioDone=true;private queued=0;private pending=new Int16Array(0);
 private resolveReady:()=>void=()=>{};private rejectReady:(error:Error)=>void=()=>{};
 private timeout:ReturnType<typeof setTimeout>;private heartbeat:ReturnType<typeof setInterval>|null=null;
 private services:RealtimeServices;private options:{bargeInMode?:string;bargeInMinimumMS?:number;bargeIn?:boolean;threshold?:number};private closed:Promise<void>;private resolveClosed:()=>void=()=>{};
 private portraitSupported=false;
 private portraitView='';
 setPortrait(view:string){
  this.portraitView=view;
  if(this.portraitSupported && view)this.send({type:'session.portrait',view});
 }
 private vad:VoiceActivity;private interruptedLocally=false;
 constructor(services:RealtimeServices,options:{bargeInMode?:string;bargeInMinimumMS?:number;bargeIn?:boolean;threshold?:number}={}){
  this.services=services;this.options=options;this.closed=new Promise(resolve=>{this.resolveClosed=resolve;});
  this.vad=new VoiceActivity({onsetMS:options.bargeInMinimumMS??480,silenceMS:750,threshold:options.threshold??.015,minimumMS:250,maximumMS:30000},()=>{if(!this.interruptedLocally)this.interrupt();},()=>{},()=>{});
  this.ready=new Promise((resolve,reject)=>{this.resolveReady=resolve;this.rejectReady=reject;});
  this.timeout=setTimeout(()=>this.fail('实时语音连接超时，请重新拨打。'),20000);
  services.state('connecting');
  void services.connect(raw=>this.receive(raw),message=>{this.resolveClosed();if(this.active)this.fail(message||'语音连接已断开，请重新拨打。');}).then(socket=>{
   if(!this.active){socket.close();return;}this.socket=socket;this.setPortrait(this.portraitView);
   this.heartbeat=setInterval(()=>this.send({type:'ping'}),10000);
  },error=>this.fail((error as Error).message));
 }
 private send(value:unknown){if(this.active&&this.socket)try{this.socket.send(JSON.stringify(value));}catch(error){this.fail((error as Error).message);}}
 private fail(message:string){if(!this.active)return;this.rejectReady(new Error(message));this.services.error(message);this.stop();}
 // 回复生成、音频接收和实际播放都结束后再回到聆听状态。
 private idle(){if(this.active&&this.responseDone&&this.audioDone&&this.queued===0)this.services.state('listening');}
 private receive(raw:string){
  if(!this.active)return;
  try{
   if(raw.length>3*1024*1024)throw new Error('实时语音消息超过大小上限。');
   const event=JSON.parse(raw) as {type:string;turn_id?:number;data?:any};const data=event.data||{};
   if(event.type==='session.ready'){this.portraitSupported=data.portrait_update===true;this.setPortrait(this.portraitView);this.connected=true;this.inputReady=true;clearTimeout(this.timeout);this.resolveReady();this.services.state('listening');return;}
   if(event.type==='input.ready'){this.inputReady=true;this.idle();return;}
   if(event.type==='input.speech'){if(!this.muted&&this.inputReady)this.services.state('hearing');return;}
   if(event.type==='asr.partial'){if(!this.muted&&this.inputReady)this.services.transcript(String(data.text||''));return;}
   if(event.type==='asr.final'){if(!this.muted&&this.inputReady)this.services.transcript(String(data.text||''));return;}
   if(event.type==='response.interrupted'){
    if(data.turn_id===this.turn){this.services.player.clear();this.queued=0;this.responseDone=true;this.audioDone=true;this.turn=0;this.services.event({event:'done',data:{status:'interrupted',memory_queued:false}});this.idle();}return;
   }
   // 新轮次建立时重置本地播放统计，后续异步回调先核对轮次再发出确认。
   if(event.type==='response.start'){
    if(!Number.isSafeInteger(event.turn_id)||(event.turn_id??0)<=0)throw new Error('语音轮次标识无效。');
    this.turn=event.turn_id!;this.responseDone=false;this.audioDone=false;this.queued=0;this.interruptedLocally=false;this.vad.reset();this.services.player.clear();this.services.state('thinking');return;
   }
   if(event.type==='error'){this.fail(String(data.message||'实时语音服务失败。'));return;}
   if(event.type==='warning'){this.services.error(String(data.message||'语音播报未完成。'));return;}
   if(event.turn_id!==this.turn)return;
   if(event.type==='chat.event'){
    if(data.event==='avatar.actions' && (this.interruptedLocally || !this.turn))return;
    if(data.event==='start')this.services.transcript('');
    this.services.event(data as StreamEvent);return;
   }
   if(event.type==='audio.delta'){
    if(this.interruptedLocally)return;
    if(data.sample_rate!==24000||typeof data.audio!=='string')throw new Error('实时音频格式无效。');
    const pcm=this.services.decode(data.audio);if(!pcm.byteLength||pcm.byteLength%2||pcm.byteLength>7680)throw new Error('实时音频片段无效。');
    const current=this.turn;this.queued++;if(this.queued>64)throw new Error('音频播放跟不上，请重新拨打。');this.services.state('speaking');
    // 等播放器确认本段已消费后再回报字节数，使服务端根据实际播放进度控制发送窗口。
    void this.services.player.write(pcm,24000).then(()=>{
     if(!this.active||current!==this.turn)return;this.queued--;this.send({type:'audio.ack',turn_id:current,bytes:pcm.byteLength});this.idle();
    },error=>{if(this.active&&current===this.turn)this.fail((error as Error).message);});return;
   }
   if(event.type==='response.playback'){this.services.playback?.(data);return;}
   if(event.type==='audio.done'){this.audioDone=true;this.idle();return;}
   if(event.type==='response.done'){this.responseDone=true;this.idle();}
  }catch(error){this.fail((error as Error).message);}
 }
 // 按打断策略过滤麦克风输入，再将不等长采集结果整理为固定大小的 PCM 分片发送。
 push(frame:Int16Array){
  if(!this.active||!this.connected||!this.inputReady||!this.socket||this.muted)return;
  if(this.options.bargeInMode==='adaptive'&&this.options.bargeIn!==false&&this.turn>0&&(!this.responseDone||!this.audioDone||this.queued))this.vad.push(frame,this.queued>0);
  if((this.options.bargeIn===false||this.options.bargeInMode==='manual')&&(!this.responseDone||!this.audioDone||this.queued))frame=new Int16Array(frame.length);
  const joined=new Int16Array(this.pending.length+frame.length);joined.set(this.pending);joined.set(frame,this.pending.length);
  let at=0;
  try{for(;at+640<=joined.length;at+=640)this.socket.send(joined.slice(at,at+640).buffer);}catch(error){this.fail((error as Error).message);}
  this.pending=joined.slice(at);
 }
 setMuted(value:boolean){if(!this.active)return;this.muted=value;this.pending=new Int16Array(0);this.inputReady=false;this.services.transcript('');this.send({type:'input.mute',muted:value});if(!value)this.services.state('connecting');}
 interrupt(){if(!this.active)return;this.interruptedLocally=true;this.services.player.clear();this.send({type:'response.interrupt'});}
 stop(){
  if(!this.active)return;this.rejectReady(new Error('通话已结束。'));this.send({type:'session.stop'});this.active=false;
  if(this.turn>0&&(!this.responseDone||!this.audioDone||this.queued))this.services.event({event:'done',data:{status:'interrupted',memory_queued:false}});
  clearTimeout(this.timeout);if(!this.socket)this.resolveClosed();if(this.heartbeat)clearInterval(this.heartbeat);this.socket?.close();this.socket=null;this.services.player.stop();this.pending=new Int16Array(0);this.services.transcript('');this.services.state('stopped');
 }
 settled(){return this.closed;}
}
