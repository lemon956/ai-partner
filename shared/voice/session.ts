import {VoiceActivity,SentenceBuffer,encodeWAV,type VADOptions} from './pcm.ts';
import type {MediaTask,AudioPlayer,LocalAudio} from './types.ts';
import type {StreamEvent} from '../contracts.ts';
export type VoicePhase='listening'|'hearing'|'transcribing'|'thinking'|'speaking'|'stopped';
export type VoiceTurn={done:Promise<void>;cancel:()=>Promise<void>};
export type VoiceServices={file:(wav:ArrayBuffer)=>Promise<LocalAudio>;transcribe:(audio:LocalAudio)=>MediaTask<string>;speech:(text:string)=>MediaTask<{data:ArrayBuffer;mime:string}>;player:(data:ArrayBuffer,mime:string,ended:()=>void,failed:()=>void)=>Promise<AudioPlayer>;send:(text:string,event:(value:StreamEvent)=>void)=>VoiceTurn;state:(phase:VoicePhase)=>void;event:(value:StreamEvent)=>void;error:(message:string)=>void};
export type VoiceOptions=Partial<VADOptions>&{bargeInMode?:string;bargeInMinimumMS?:number;bargeIn?:boolean;maxPlaybackCharacters?:number};
// 分段语音会话将录音、识别、聊天、合成与播放串联，每一步都可能被用户打断。
export class VoiceSession{
 private muted=false;private inputEpoch=0;
 private active=true;private epoch=0;private hearing=false;private processing=false;private clips:Int16Array[]=[];private words:string[]=[];private transcript:MediaTask<string>|null=null;private turn:VoiceTurn|null=null;private fence=Promise.resolve();
 private sentences=new SentenceBuffer();private texts:string[]=[];private audio:{data:ArrayBuffer;mime:string}[]=[];private synthesizing=false;private preparing=false;private synthesis:MediaTask<{data:ArrayBuffer;mime:string}>|null=null;private player:AudioPlayer|null=null;private responseDone=true;private characters=0;private receivedImage=false;private audioDisabled=false;private vad:VoiceActivity;
 private services:VoiceServices;private options:VoiceOptions;
 constructor(services:VoiceServices,options:VoiceOptions={}){
  this.services=services;this.options=options;
  this.vad=new VoiceActivity({onsetMS:options.bargeInMinimumMS??480,silenceMS:options.silenceMS??750,threshold:options.threshold??.015,minimumMS:options.minimumMS??250,maximumMS:options.maximumMS??30000},()=>{this.hearing=true;if(this.options.bargeInMode==='adaptive')this.interrupt();this.phase('hearing');},clip=>{if(this.clips.length>=2){this.services.error('语音处理暂时跟不上，请稍候再说');return;}this.clips.push(clip);void this.drain();},()=>{this.hearing=false;this.idle();if(this.words.length&&!this.processing)void this.drain();});
  this.phase('listening');
 }
 private phase(phase:VoicePhase){if(this.active)this.services.state(phase);}
 setMuted(value:boolean){this.muted=value;this.inputEpoch++;this.vad.reset();this.hearing=false;this.clips=[];this.words=[];if(value)this.transcript?.abort();this.idle();}
 push(frame:Int16Array){if(this.muted)return;if((this.options.bargeIn===false||this.options.bargeInMode==='manual')&&(!this.responseDone||this.player||this.synthesizing||this.texts.length||this.audio.length))return;if(this.active)this.vad.push(frame,this.player!==null);}
 // 打断时同时取消生成与待播放内容，旧回调不能再推动新轮次的状态。
 interrupt(){
  this.epoch++;const previous=this.turn;this.turn=null;
  if(previous)this.fence=Promise.all([this.fence,previous.cancel().catch(()=>{}),previous.done.catch(()=>{})]).then(()=>{});
  this.synthesis?.abort();this.synthesis=null;this.synthesizing=false;this.audioDisabled=true;this.preparing=false;this.player?.dispose();this.player=null;this.texts=[];this.audio=[];this.sentences=new SentenceBuffer();this.responseDone=true;this.characters=0;this.receivedImage=false;this.audioDisabled=false;this.idle();
 }
 settled():Promise<void>{return this.fence;}
 stop(){if(!this.active)return;this.interrupt();this.active=false;this.transcript?.abort();this.transcript=null;this.clips=[];this.words=[];this.vad.reset();this.services.state('stopped');}
 private idle(){if(!this.hearing&&!this.processing&&this.responseDone&&!this.player&&!this.preparing&&!this.synthesizing&&!this.texts.length&&!this.audio.length)this.phase('listening');}
 // 串行消费待处理的语音输入，确保较早发言的识别结果不会排在较晚发言之后。
 private async drain(){
  if(this.processing||!this.active)return;this.processing=true;
  try{
   while(this.clips.length&&this.active){const input=this.inputEpoch,clip=this.clips.shift()!;this.phase('transcribing');const audio=await this.services.file(encodeWAV(clip));try{if(!this.active)return;if(input!==this.inputEpoch)continue;this.transcript=this.services.transcribe(audio);const text=await this.transcript.done;if(this.active&&input===this.inputEpoch&&text.trim()&&(this.responseDone&&!this.player||[...text].filter(c=>/[\p{L}\p{N}]/u.test(c)).length>=2||text.trim()==='停'))this.words.push(text.trim());}finally{audio.release();this.transcript=null;}}
   if(this.words.length&&(!this.responseDone||this.player||this.synthesizing)){this.interrupt();}
   await this.fence;
   if(!this.active||this.hearing||this.clips.length||!this.words.length)return;
   const text=this.words.join('，');this.words=[];this.reply(text);
  }catch(error){if(this.active&&!this.muted)this.services.error((error as Error).message);}
  finally{this.processing=false;if(this.active&&this.clips.length)void this.drain();this.idle();}
 }
 private enqueue(delta:string,finish=false){
  if(this.audioDisabled)return;
  for(const text of this.sentences.push(delta,finish)){if(this.characters+text.length>(this.options.maxPlaybackCharacters||8000)||this.texts.length>=64)continue;this.characters+=text.length;this.texts.push(text);}void this.synthesize();
 }
 private reply(text:string){
  const current=this.epoch;this.responseDone=false;this.phase('thinking');
  this.turn=this.services.send(text,event=>{if(!this.active||current!==this.epoch)return;this.services.event(event);if(event.event==='image')this.receivedImage=true;if(event.event==='delta')this.enqueue(event.data.text);});
  void this.turn.done.then(()=>{if(this.active&&current===this.epoch){this.responseDone=true;this.turn=null;this.enqueue('',true);if(this.receivedImage&&this.characters===0)this.enqueue('图片已准备好，请查看对话记录。',true);this.idle();}},error=>{if(this.active&&current===this.epoch){this.responseDone=true;this.turn=null;this.texts=[];this.services.error((error as Error).message);this.idle();}});
 }
 // 连续生成的多个句段分开合成，合成结束与播放器消费完成分别跟踪。
 private async synthesize(){
  if(this.synthesizing||!this.active)return;const current=this.epoch;this.synthesizing=true;
  try{while(this.active&&current===this.epoch&&this.texts.length&&this.audio.length<2){this.synthesis=this.services.speech(this.texts.shift()!);const audio=await this.synthesis.done;if(!this.active||current!==this.epoch)return;this.audio.push(audio);void this.play();}}
  catch(error){if(this.active&&current===this.epoch){this.audioDisabled=true;this.texts=[];this.services.error('语音播报未完成：'+(error as Error).message);}}
  finally{if(current===this.epoch){this.synthesis=null;this.synthesizing=false;this.idle();}}
 }
 private async play(){
  if(!this.active||this.player||this.preparing||!this.audio.length)return;const current=this.epoch,packet=this.audio.shift()!;this.preparing=true;void this.synthesize();
  try{
   let own:AudioPlayer|null=null;
   const finished=()=>{if(!this.active||current!==this.epoch)return;own?.dispose();if(this.player===own)this.player=null;this.preparing=false;void this.play();void this.synthesize();this.idle();};
   const failed=()=>{if(current===this.epoch){this.audioDisabled=true;this.services.error('音频播放中断，请重新开始语音对话');this.audio=[];this.texts=[];finished();}};
   own=await this.services.player(packet.data,packet.mime,finished,failed);
   if(!this.active||current!==this.epoch){own.dispose();return;}this.player=own;this.preparing=false;this.phase('speaking');await own.play();
  }catch(error){if(this.active&&current===this.epoch){this.audioDisabled=true;this.preparing=false;this.player?.dispose();this.player=null;this.audio=[];this.texts=[];this.services.error((error as Error).message);this.idle();}}
 }
}
