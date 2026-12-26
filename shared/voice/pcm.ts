export function encodeWAV(samples:Int16Array,rate=16000):ArrayBuffer{
 const out=new ArrayBuffer(44+samples.length*2),v=new DataView(out);
 const text=(at:number,s:string)=>{for(let i=0;i<s.length;i++)v.setUint8(at+i,s.charCodeAt(i));};
 text(0,'RIFF');v.setUint32(4,out.byteLength-8,true);text(8,'WAVEfmt ');v.setUint32(16,16,true);v.setUint16(20,1,true);v.setUint16(22,1,true);v.setUint32(24,rate,true);v.setUint32(28,rate*2,true);v.setUint16(32,2,true);v.setUint16(34,16,true);text(36,'data');v.setUint32(40,samples.length*2,true);for(let i=0;i<samples.length;i++)v.setInt16(44+i*2,samples[i],true);return out;
}
// 连续重采样到语音服务所需的 16 kHz。保留插值所需的边界样本及小数偏移，避免逐块取整导致漂移。
export class Resampler{
 private pending:number[]=[];private offset=0;private rate=0;
 push(input:Float32Array,rate:number):Int16Array{
  if(rate<8000||rate>192000)throw new Error('设备采样率不受支持');
  if(this.rate!==rate){this.pending=[];this.offset=0;this.rate=rate;}
  const source=this.pending.concat(Array.from(input)),step=rate/16000,result:number[]=[];
  while(this.offset+1<source.length){const at=Math.floor(this.offset),fraction=this.offset-at;const value=source[at]*(1-fraction)+source[at+1]*fraction;result.push(Math.round(Math.max(-1,Math.min(1,value))*32767));this.offset+=step;}
  const used=Math.min(Math.floor(this.offset),Math.max(0,source.length-1));this.pending=source.slice(used);this.offset-=used;return Int16Array.from(result);
 }
}
export type VADOptions={onsetMS?:number;silenceMS:number;threshold:number;minimumMS:number;maximumMS:number};
// 依据音量、持续时间和尾部静音划分发言，既保留开头也限制单段最大长度。
export class VoiceActivity{
 private speaking=false;private voicedMS=0;private quietMS=0;private frames:Int16Array[]=[];private length=0;private pre:Int16Array[]=[];private preLength=0;private onsetMS=0;private noise=.003;
 private options:VADOptions;private start:()=>void;private utterance:(pcm:Int16Array)=>void;private end:()=>void;
 constructor(options:VADOptions,start:()=>void,utterance:(pcm:Int16Array)=>void,end:()=>void){this.options=options;this.start=start;this.utterance=utterance;this.end=end;}
 push(frame:Int16Array,playback=false){
  if(!frame.length)return;const ms=frame.length/16;let energy=0;for(const sample of frame)energy+=(sample/32768)**2;const rms=Math.sqrt(energy/frame.length);
  const voiced=rms>Math.max(this.options.threshold,this.noise*3)*(playback?2:1);
  if(!this.speaking&&!voiced)this.noise=this.noise*.98+Math.min(rms,.02)*.02;
  if(!this.speaking){
   this.pre.push(frame.slice());this.preLength+=frame.length;while(this.preLength>4000&&this.pre.length>1)this.preLength-=this.pre.shift()!.length;
   this.onsetMS=voiced?this.onsetMS+ms:0;if(this.onsetMS<(this.options.onsetMS??100))return;
   this.speaking=true;this.voicedMS=this.onsetMS;this.quietMS=0;this.frames=this.pre;this.length=this.preLength;this.pre=[];this.preLength=0;this.start();return;
  }
  this.frames.push(frame.slice());this.length+=frame.length;
  if(voiced){this.voicedMS+=ms;this.quietMS=0;}else this.quietMS+=ms;
  if(this.quietMS>=this.options.silenceMS||this.length/16>=this.options.maximumMS){
   const frames=this.frames,length=this.length,valid=this.voicedMS>=this.options.minimumMS;this.reset();this.end();
   if(valid){const joined=new Int16Array(length);let at=0;for(const part of frames){joined.set(part,at);at+=part.length;}this.utterance(joined);}
  }
 }
 reset(){this.speaking=false;this.voicedMS=0;this.quietMS=0;this.frames=[];this.length=0;this.pre=[];this.preLength=0;this.onsetMS=0;}
}
// 将分散到达的文字合并成适合朗读的句段，回复结束时需要取出未遇到标点的尾句。
export class SentenceBuffer{
 private text='';
 push(delta:string,finish=false):string[]{
  this.text+=delta;const result:string[]=[];
  while(this.text.length){const match=/[。！？!?；;\n]/.exec(this.text);let cut=match&&match.index<140?match.index+1:0;if(!cut&&this.text.length>=140)cut=120;if(!cut&&finish)cut=this.text.length;if(!cut)break;if(cut<this.text.length){const last=this.text.charCodeAt(cut-1);if(last>=0xd800&&last<=0xdbff)cut--;}
   const sentence=this.text.slice(0,cut).replace(/\[([^\]]+)\]\([^)]*\)/g,'$1').replace(/https?:\/\/\S+/g,'').replace(/[`*#>]/g,'').trim();this.text=this.text.slice(cut);if(sentence)result.push(sentence);
  }return result;
 }
}
