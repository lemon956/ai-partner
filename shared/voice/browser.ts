import {Resampler,encodeWAV} from './pcm.ts';
import type {AudioPlayer} from './types.ts';
import type {PCMPlayer,RealtimeSocket} from './realtime.ts';
import {currentBrowserRecordingBlockReason} from './recording-policy.ts';
let context:AudioContext|null=null;
// Check before creating a voice session, so an unsupported page never opens ASR.
// 进入通话前检查当前浏览器上下文是否支持实时录音，系统授权仍需在打开麦克风时获取。
export function assertBrowserVoiceSupport():void{
 const restriction=currentBrowserRecordingBlockReason();
 if(restriction)throw new Error(restriction);
 if(!navigator.mediaDevices?.getUserMedia)throw new Error('当前浏览器未提供麦克风接口，请使用系统浏览器打开页面并检查麦克风权限。');
 if(typeof AudioContext==='undefined'||typeof AudioWorkletNode==='undefined'||!('audioWorklet' in AudioContext.prototype))throw new Error('当前浏览器不支持实时收音所需的 AudioWorklet，请更新系统浏览器后重试。');
}
export function decodePCM(data:string):ArrayBuffer{const bytes=atob(data),pcm=new Uint8Array(bytes.length);for(let i=0;i<bytes.length;i++)pcm[i]=bytes.charCodeAt(i);return pcm.buffer;}
export function browserSocket(url:string,message:(raw:string)=>void,closed:(message?:string)=>void):Promise<RealtimeSocket>{
 return new Promise((resolve,reject)=>{const socket=new WebSocket(url);let opened=false;
  socket.onopen=()=>{opened=true;resolve({send:data=>{if(socket.readyState!==WebSocket.OPEN||socket.bufferedAmount>64000)throw new Error('实时音频网络积压，请重新拨打。');socket.send(data);},close:()=>socket.close()});};
  socket.onmessage=event=>{if(typeof event.data==='string')message(event.data);else closed('语音服务返回了无效消息。');};
  socket.onerror=()=>{if(!opened)reject(new Error('无法建立实时语音连接。'));};socket.onclose=()=>{if(!opened)reject(new Error('实时语音握手失败。'));closed();};
 });
}
// Tap only assistant playback, never the microphone. The portrait samples on
// its own animation frames, so no per-frame audio data enters React state.
export type PlaybackMeter = {current:()=>number; position?:()=>number; elapsedMS?:number};
function playbackOutput(audio:AudioContext,meter?:PlaybackMeter):AudioNode {
 if (!meter || !audio.createAnalyser) return audio.destination;
 const analyser=audio.createAnalyser();analyser.fftSize=512;
 const wave=new Float32Array(analyser.fftSize);
 analyser.connect(audio.destination);
 meter.current=()=>{
  if(audio.state!=='running')return 0;
  analyser.getFloatTimeDomainData(wave);
  let power=0;
  for(const sample of wave)power+=sample*sample;
  return Math.min(1,Math.max(0,Math.sqrt(power/wave.length)-.006)*7);
 };
 return analyser;
}
// 将音频分片按时间顺序提交给浏览器播放，已排队的音频在打断时需要一并清除。
export function browserPCMPlayer(meter?:PlaybackMeter):PCMPlayer{
 assertBrowserVoiceSupport();
 const own=new AudioContext(),resumed=own.resume(),output=playbackOutput(own,meter);let next=0,epoch=0,closed=false;
 const pending=new Map<AudioBufferSourceNode,{resolve:()=>void;at:number;offset:number}>();
 let scheduled=0;
 if(meter)meter.position=()=>{
   // Sources can be queued far ahead of playback. Do not count the startup
   // buffer or the gap before a late packet as spoken time.
   const now=own.currentTime;
   for(const [source,{at,offset}] of pending){
     if(now<at)break;
     if(now<at+source.buffer!.duration)return (offset+now-at)*1000;
   }
   return -1;
 };
 const clear=()=>{epoch++;next=scheduled=0;for(const [source,{resolve}] of pending){source.onended=null;try{source.stop();}catch{}source.disconnect();resolve();}pending.clear();};
 return{
  write:async(data,rate)=>{const current=epoch;await resumed;if(closed||current!==epoch)return;if(own.state==='suspended')await own.resume();if(closed||current!==epoch)return;
   const view=new DataView(data),buffer=own.createBuffer(1,data.byteLength/2,rate),channel=buffer.getChannelData(0);for(let i=0;i<channel.length;i++)channel[i]=view.getInt16(i*2,true)/32768;
   if(next-own.currentTime>3)throw new Error('实时音频播放缓存过多。');
   const source=own.createBufferSource();source.buffer=buffer;source.connect(output);const at=Math.max(next,own.currentTime+.06);next=at+buffer.duration;
   await new Promise<void>((resolve,reject)=>{pending.set(source,{resolve,at,offset:scheduled});source.onended=()=>{pending.delete(source);source.disconnect();resolve();};try{source.start(at);scheduled+=buffer.duration;}catch(error){pending.delete(source);source.disconnect();reject(error);}});
  },clear,stop:()=>{if(closed)return;closed=true;clear();void own.close().catch(()=>{});}
 };
}
// Some speech services accept WAV but not the WebM/MP4 produced by MediaRecorder.
// Decode locally: the recording is never sent to a separate conversion service.
export async function recordingWAV(blob:Blob):Promise<Blob>{
 const decoder=new AudioContext();
 try{
  const audio=await decoder.decodeAudioData(await blob.arrayBuffer());
  if(!audio.length||audio.duration>121||audio.numberOfChannels<1||audio.numberOfChannels>8)throw new Error('录音为空或超过两分钟，请重新录制');
  const resampler=new Resampler(),pcm=new Int16Array(Math.ceil(audio.length*16000/audio.sampleRate)+2);
  const channels=Array.from({length:audio.numberOfChannels},(_,i)=>audio.getChannelData(i));let at=0;
  for(let start=0;start<audio.length;start+=4096){
   const mono=new Float32Array(Math.min(4096,audio.length-start));
   for(const channel of channels)for(let i=0;i<mono.length;i++)mono[i]+=channel[start+i]/channels.length;
   const frame=resampler.push(mono,audio.sampleRate);pcm.set(frame,at);at+=frame.length;
  }
  return new Blob([encodeWAV(pcm.subarray(0,at))],{type:'audio/wav'});
 }finally{await decoder.close().catch(()=>{});}
}
// 通过音频处理线程采集并转换麦克风分片，关闭会话时需释放音轨和音频上下文。
export function captureWeb(onPCM:(frame:Int16Array)=>void,onError:(error:Error)=>void,workletURL='/voice/pcm-worklet.js'){
 assertBrowserVoiceSupport();
 let closed=false,stream:MediaStream|null=null,node:AudioWorkletNode|null=null,source:MediaStreamAudioSourceNode|null=null,gain:GainNode|null=null;
 const resampler=new Resampler();
 // Resume during the Start button gesture, before the permission promise resolves.
 const own=new AudioContext();context=own;const resumed=own.resume();
 const hidden=()=>{if(document.hidden&&!closed)onError(new Error('语音对话已随页面隐藏而结束'));};document.addEventListener('visibilitychange',hidden);
 const stop=()=>{if(closed)return;closed=true;document.removeEventListener('visibilitychange',hidden);if(node)node.port.onmessage=null;node?.disconnect();source?.disconnect();gain?.disconnect();stream?.getTracks().forEach(t=>t.stop());if(context===own)context=null;void own.close().catch(()=>{});};
 const ready=(async()=>{try{
  await resumed;stream=await navigator.mediaDevices.getUserMedia({audio:{echoCancellation:true,noiseSuppression:true,autoGainControl:true,channelCount:1}});
  if(closed){stream.getTracks().forEach(t=>t.stop());return;}
  await own.audioWorklet.addModule(workletURL);if(closed)return;
  source=own.createMediaStreamSource(stream);node=new AudioWorkletNode(own,'partner-pcm');gain=own.createGain();gain.gain.value=0;
  node.port.onmessage=e=>{if(!closed)try{onPCM(resampler.push(e.data as Float32Array,own.sampleRate));}catch(error){onError(error as Error);}};
  source.connect(node);node.connect(gain);gain.connect(own.destination);
  for(const track of stream.getAudioTracks())track.onended=()=>{if(!closed)onError(new Error('麦克风连接已中断'));};
 }catch(error){stop();throw error;}})();return{ready,stop};
}
export async function voiceWebPlayer(data:ArrayBuffer,mime:string,ended:()=>void,failed:()=>void,meter?:PlaybackMeter):Promise<AudioPlayer>{
 const audio=context;if(!audio||audio.state==='closed')throw new Error('语音会话已经结束');
 const buffer=await audio.decodeAudioData(data.slice(0));const source=audio.createBufferSource();source.buffer=buffer;const output=playbackOutput(audio,meter);source.connect(output);let disposed=false;
 let started=-1;
 const offset=meter?.elapsedMS??0;
 const position=()=>started<0||disposed?-1:offset+Math.min(buffer.duration,audio.currentTime-started)*1000;
 source.onended=()=>{
   if(disposed)return;
   if(meter && meter.position===position)meter.elapsedMS=offset+buffer.duration*1000;
   ended();
 };
 return{play:async()=>{try{
   if(audio.state!=='running')await audio.resume();
   if(disposed)throw new Error('播放已取消');
   started=audio.currentTime;source.start();
   if(meter)meter.position=position;
 }catch(error){failed();throw error;}},dispose:()=>{
   if(disposed)return;
   disposed=true;
   if(meter && meter.position===position)delete meter.position;
   source.onended=null;try{source.stop();}catch{}source.disconnect();if(output!==audio.destination)output.disconnect();}};
}
