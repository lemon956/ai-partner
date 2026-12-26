import { audio } from '@kit.AudioKit'
import { common } from '@kit.AbilityKit'
import { SpeakerEmbeddingExtractor, SpeakerEmbeddingExtractorConfig } from 'sherpa_onnx'
import { Store, b64 } from './Api'
import { join, wav } from './Wire'

import { level } from './Signal'
export class Speaker {
  private engine?: SpeakerEmbeddingExtractor
  private ctx: common.UIAbilityContext
  private store: Store
  private reference?: Float32Array
  constructor(ctx: common.UIAbilityContext, store: Store) { this.ctx=ctx; this.store=store }
  // 将足够长度和音量的 PCM 转换为声纹向量，首次使用时再初始化离线模型。
  private extract(pcm: Uint8Array): Float32Array {
    if (pcm.length<32000 || level(pcm)<0.004) throw new Error('声音太轻或太短，请在安静处重试')
    if (!this.engine) {
      const config=new SpeakerEmbeddingExtractorConfig()
      config.model='campplus.onnx'
      config.numThreads=2
      this.engine=new SpeakerEmbeddingExtractor(config,this.ctx.resourceManager)
    }
    const stream=this.engine.createStream()
    const samples=new Float32Array(pcm.length/2)
    const raw=new Int16Array(pcm.buffer,pcm.byteOffset,samples.length)
    for(let i=0;i<samples.length;i++) samples[i]=raw[i]/32768
    stream.acceptWaveform({samples:samples,sampleRate:16000})
    stream.inputFinished()
    samples.fill(0)
    if (!this.engine.isReady(stream)) throw new Error('请连续说一段话')
    return this.engine.compute(stream,false)
  }
  enroll(pcm: Uint8Array): void {
    const vector=this.extract(pcm)
    if (vector.length<64 || !vector.every(v=>Number.isFinite(v))) throw new Error('校准未完成')
    this.store.protect('campplus-v1',b64.encodeToStringSync(new Uint8Array(vector.buffer)))
    this.store.put('verify','1')
    vector.fill(0)
  }
  // 用校准向量与当前声音比较，给播报期间的插话判断提供附加条件。
  matches(pcm: Uint8Array): boolean {
    if (!this.reference) this.reference=new Float32Array(b64.decodeSync(this.store.secret('campplus-v1')).buffer)
    const v=this.extract(pcm), r=this.reference
    if (v.length!==r.length) return false
    let dot=0,x=0,y=0
    for (let i=0;i<v.length;i++) { dot+=v[i]*r[i]; x+=v[i]*v[i]; y+=r[i]*r[i] }
    v.fill(0)
    return dot/Math.sqrt(x*y)>=Number(this.store.get('similarity','0.60'))
  }
  clear(): void { this.reference?.fill(0); this.engine=undefined }
}
// 录音器把系统不定长回调整理成连续分片，用代次区分刚停止的录音和新录音。
export class Recorder {
  private recorder?: audio.AudioCapturer
  private generation: number=0
  private chunks: Uint8Array[]=[]
  private pending: Uint8Array=new Uint8Array(0)
  private timer: number=-1
  async start(frame: (buf:Uint8Array)=>void, end: (reason:string)=>void, seconds: number=0): Promise<void> {
    this.stop()
    const rev=this.generation
    const input=await audio.createAudioCapturer({
      streamInfo:{samplingRate:audio.AudioSamplingRate.SAMPLE_RATE_16000,channels:audio.AudioChannel.CHANNEL_1,
        sampleFormat:audio.AudioSampleFormat.SAMPLE_FORMAT_S16LE,encodingType:audio.AudioEncodingType.ENCODING_TYPE_RAW},
      capturerInfo:{source:audio.SourceType.SOURCE_TYPE_VOICE_COMMUNICATION,capturerFlags:0}
    })
    if (rev!==this.generation) { await input.release(); return }
    this.recorder=input
    input.on('readData',(data:ArrayBuffer)=>{
      if (rev!==this.generation) return
      this.pending=join([this.pending,new Uint8Array(data)])
      while (this.pending.length>=1280 && rev===this.generation) {
        const packet=this.pending.slice(0,1280)
        this.pending=this.pending.slice(1280)
        if (seconds) {
          this.chunks.push(packet)
          if (this.chunks.length>=seconds*25) { end(''); return }
        }
        frame(packet)
      }
    })
    input.on('audioInterrupt',e=>{
      if (rev===this.generation && (e.hintType===audio.InterruptHint.INTERRUPT_HINT_STOP ||
        e.hintType===audio.InterruptHint.INTERRUPT_HINT_PAUSE)) end('麦克风被其他应用占用')
    })
    try {
      await input.start()
      if (seconds && rev===this.generation) this.timer=setTimeout(()=>end(''),seconds*1000)
    } catch (e) { if (rev===this.generation) this.stop(); throw e as Error }
  }
  // 先让旧回调失效，再异步释放底层音频资源，防止停止后仍然提交音频。
  stop(): Uint8Array {
    this.generation++
    clearTimeout(this.timer)
    const input=this.recorder
    this.recorder=undefined
    if (input) input.stop().catch(()=>{}).finally(()=>input.release().catch(()=>{}))
    const bytes=join(this.chunks)
    this.chunks=[]
    this.pending=new Uint8Array(0)
    return bytes
  }
}
export function chime(): ArrayBuffer {
  const pcm=new Int16Array(7200)
  for(let i=0;i<pcm.length;i++) {
    const t=i/16000
    pcm[i]=Math.round(3200*Math.sin(Math.PI*t/0.45)*(Math.sin(t*2*Math.PI*440)+Math.sin(t*2*Math.PI*660)))
  }
  return wav(new Uint8Array(pcm.buffer))
}

class Packet {
  data: Uint8Array
  offset: number=0
  ack: ()=>void
  constructor(bytes: Uint8Array, done: ()=>void) { this.data=bytes; this.ack=done }
}
// 播放器维护音频队列和真实播放进度，供通话回执、口型和动作同步使用。
export class SpeakerOutput {
  private renderer?: audio.AudioRenderer
  private queue: Packet[]=[]
  private rendered: number=0
  private rendering: boolean=false
  get positionMS(): number { return this.rendering?Math.floor(this.rendered/48):-1 }
  private epoch: number=0
  get empty(): boolean { return this.queue.length===0 }
  async start(meter?: (value:number)=>void): Promise<void> {
    const rev=this.epoch
    const out=await audio.createAudioRenderer({
      streamInfo:{samplingRate:audio.AudioSamplingRate.SAMPLE_RATE_24000,channels:audio.AudioChannel.CHANNEL_1,
        sampleFormat:audio.AudioSampleFormat.SAMPLE_FORMAT_S16LE,encodingType:audio.AudioEncodingType.ENCODING_TYPE_RAW},
      rendererInfo:{usage:audio.StreamUsage.STREAM_USAGE_VOICE_COMMUNICATION,rendererFlags:0}
    })
    if (rev!==this.epoch) { await out.release(); return }
    this.renderer=out
    out.on('writeData',(data:ArrayBuffer)=>{
      const target=new Uint8Array(data)
      target.fill(0)
      let at=0
      while (at<target.length && this.queue.length && rev===this.epoch) {
        const packet=this.queue[0]
        const take=Math.min(packet.data.length-packet.offset,target.length-at)
        target.set(packet.data.subarray(packet.offset,packet.offset+take),at)
        at+=take
        packet.offset+=take
        // 缓冲不足时填入的静音只用于维持输出，不能把这些字节算作已播放的助手语音。
        // Count only rendered 24 kHz PCM16, never the underrun zero fill.
        this.rendered+=take
        if (packet.offset===packet.data.length) { this.queue.shift(); packet.ack() }
      }
      this.rendering=at>0
      if (meter && at>0) meter(level(target))
    })
    await out.start()
  }
  enqueue(bytes: Uint8Array, ack: ()=>void): void {
    if (!bytes.length || bytes.length>7680 || bytes.length%2!==0 || this.queue.length>=64) throw new Error('通话音频格式或播放队列异常')
    this.queue.push(new Packet(bytes,ack))
  }
  clear(): void { this.queue=[];this.rendered=0;this.rendering=false }
  stop(): void {
    this.clear()
    this.epoch++
    const out=this.renderer
    this.renderer=undefined
    if (out) out.stop().catch(()=>{}).finally(()=>out.release().catch(()=>{}))
  }
}
