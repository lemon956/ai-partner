import { webSocket } from '@kit.NetworkKit'
import { deviceInfo, BusinessError } from '@kit.BasicServicesKit'
import { audio } from '@kit.AudioKit'
import { Obj, obj, str, num, id, join, wav, Emit, VoiceEndpoint } from './Wire'
import { message, b64, decode } from './Api'
import { Recorder, Speaker, SpeakerOutput, chime } from './Audio'
import { VoiceMeter, level } from './Signal'
import { Player } from './Media'
import { Device } from './Device'

// 不同版本的鸿蒙 SDK 提供的连接选项不同，新增的可选字段集中在此兼容。
// API 26 adds this optional WebSocket field. Keep the project buildable with SDK 18.
interface VoiceSocketOptions extends webSocket.WebSocketRequestOptions {
  supportOriginPort?: boolean
}

// 一次通话持有独立的采集、识别、回复和播放状态。实时与分段两条路径共用界面事件。
export class Call {
  private device: Device
  private options: Obj
  private emit: Emit
  private meter?: VoiceMeter
  private playback?: VoiceMeter
  private mic: Recorder=new Recorder()
  private out: SpeakerOutput=new SpeakerOutput()
  private player: Player=new Player()
  private verify: Speaker
  private socket?: webSocket.WebSocket
  private heartbeat: number=-1
  private timeout: number=-1
  private opening: number=-1
  private turn: number=0
  private connected: boolean=false
  private stage: string='创建通话'
  private contextUpdates: boolean=false
  private lastContext: string=''
  private ready: boolean=false
  private muted: boolean=false
  private speaking: boolean=false
  private plan: string=''
  private portraitUpdates: boolean=false
  private view: string='off'
  setPortrait(value:string): void {
    this.view=value
    if(this.portraitUpdates)this.send({type:'session.portrait',view:value})
  }
  get portraitActions(): string { return this.active && this.speaking?this.plan:'' }
  get portraitPositionMS(): number {
    if(!this.portraitActions)return -1
    return this.socket?this.out.positionMS:this.player.positionMS
  }
  private chatEvent(type:string,data:Obj): void {
    if(type!=='avatar.actions'){this.emit(type,data);return}
    const items=data['actions']
    const raw=Array.isArray(items) && items.length<=4?JSON.stringify(items):''
    this.plan=raw.length<=512?raw:''
  }
  private responseDone: boolean=true
  private audioDone: boolean=true
  private fragment: Uint8Array[]=[]
  private silent: number=0
  private speech: number=0
  private noise: number=0.004
  private checked: boolean=false
  private heard: boolean=false
  private sent: number=0
  private previousRoute: boolean=false
  active: boolean=true
  conversation: string=''
  constructor(device: Device, options: Obj, emit: Emit, meter?: VoiceMeter, playback?: VoiceMeter) {
    this.meter=meter
    this.playback=playback
    this.device=device
    this.options=options
    this.emit=emit
    this.verify=new Speaker(device.ctx,device.store)
    this.previousRoute=audio.getAudioManager().getRoutingManager().isCommunicationDeviceActiveSync(audio.CommunicationDeviceType.SPEAKER)
  }
  private phase(text: string, pose: string='ready'): void {
    if (this.active) this.emit('phase',{text:text,pose:pose})
  }
  private resetMeters(): void {
    this.meter?.reset()
    this.playback?.reset()
  }
  private outputLevel(value: number): void {
    this.meter?.push(value)
    this.playback?.push(value)
  }
  private fail(text: string): void {
    if (!this.active) return
    this.emit('failed',{text:text})
    this.stop()
  }
  // 根据当前语音配置选择模式。实时连接先申请会话，再使用服务端下发的票据。
  async start(bot: string): Promise<void> {
    const api=this.device.api
    if (this.device.store.enabled('tones')) this.player.play(this.device.ctx,chime()).catch(()=>{})
    this.timeout=setTimeout(()=>{if (!this.connected) this.fail(this.stage+'超时，请重新拨打')},25000)
    const record=await api.get('/conversations','POST',{kind:'call',companion_id:bot})
    this.conversation=id(record)
    if (!this.active) { this.closeRecord(); return }
    if (str(this.options,'transport')==='vad_http') {
      await api.get('/conversations/'+this.conversation+'/call-state','POST',{status:'connected'})
      await this.listen()
      this.opening=setTimeout(()=>{if (this.active && !this.heard && !this.muted) this.segment()},5000)
      return
    }
    this.stage='获取语音凭据'
    const initial=this.device.snapshot()
    this.lastContext=JSON.stringify(initial)
    const result=await api.get('/voice/sessions','POST',{conversation_id:this.conversation,client_context:initial})
    if (!this.active) return
    const endpoint=new VoiceEndpoint(api.base,str(result,'ticket'),result['native_ticket_header']===true)
    const options: VoiceSocketOptions={header:endpoint.headers}
    if (deviceInfo.sdkApiVersion>=26) options.supportOriginPort=true
    this.stage='WebSocket 握手'
    this.phase('正在连接语音服务')
    const ws=webSocket.createWebSocket()
    this.socket=ws
    ws.on('open',error=>{
      if (!this.active) return
      if (error && error.code) {this.socketFailure(error.code);return}
      this.stage='启动语音识别'
      this.phase('正在接通')
      this.heartbeat=setInterval(()=>{
        this.send({type:'ping'})
        if (this.connected) this.refreshContext()
      },10000)
    })
    ws.on('message',(error,value)=>{
      if (!this.active) return
      if (error && error.code) { this.socketFailure(error.code); return }
      try { this.receive(obj(JSON.parse(typeof value==='string'?value:decode(value)))) }
      catch (_) { this.fail('通话数据格式异常，请检查服务版本') }
    })
    ws.on('error',e=>this.socketFailure(e.code))
    ws.on('close',(err,info)=>this.fail(this.stage+'期间连接已断开（'+(info?.code || err?.code || 0)+'）'))
    try {
      if (!await ws.connect(endpoint.url,options)) this.socketFailure(0)
    } catch (e) { this.socketFailure((e as BusinessError).code) }
  }
  private socketFailure(code: number): void {
    const hint=code===2302002?'请检查 HTTPS 证书':code===2302998?'请检查联网权限和域名限制':
      this.stage==='WebSocket 握手'?'请核对后端版本及网关 WebSocket 转发':'请检查网络并重新拨打'
    this.fail(this.stage+'失败'+(code?'（'+code+'）':'')+'，'+hint)
  }
  // 采集麦克风输入的同时，根据播放端实际消耗的样本更新进度和人物口型。
  private async listen(): Promise<void> {
    if (!this.active || this.connected) return
    this.player.stop()
    this.stage='启动扬声器'
    if (this.socket) await this.out.start((this.playback || this.meter)?(v:number)=>{
      if (this.active && this.speaking) this.outputLevel(v)
    }:undefined)
    if (!this.active) return
    this.stage='启动麦克风'
    await this.mic.start(buf=>this.capture(buf),e=>this.fail(e))
    if (!this.active) return
    this.connected=true
    clearTimeout(this.timeout)
    this.stage='通话'
    this.ready=true
    this.emit('connected',{})
    if (this.muted) this.mute(true)
    this.idle()
  }
  private send(value: Obj): void {
    if (this.active && this.socket) this.socket.send(JSON.stringify(value)).catch(()=>this.fail('通话连接中断'))
  }
  refreshContext(): void {
    if (!this.active || !this.socket) return
    const snapshot=this.device.snapshot()
    const raw=JSON.stringify(snapshot)
    if (raw===this.lastContext) return
    this.lastContext=raw
    if (this.contextUpdates) this.send({type:'session.context',client_context:snapshot})
    else this.emit('warning',{message:'当前后端不支持通话中更新权限，请重新拨打或更新后端'})
  }
  // 等待模型回复和本机播放都结束后再恢复聆听状态，避免最后一段语音尚未播完就切换阶段。
  private idle(): void {
    if (this.responseDone && this.audioDone && this.out.empty) {
      if (this.speaking) {this.reset();this.resetMeters()}
      this.speaking=false
      this.plan=''
      this.phase(this.muted?'已静音':'正在听你说')
    }
  }
  // 按实时协议事件分派识别、回复、形象动作和设备请求，区分本轮与已中断的旧轮次。
  private receive(value: Obj): void {
    const type=str(value,'type'),data=obj(value['data'])
    switch (type) {
      case 'session.ready':
        this.contextUpdates=data['context_update']===true
        this.portraitUpdates=data['portrait_update']===true
        this.setPortrait(this.view)
        this.refreshContext()
        this.listen().catch((e:Error)=>this.fail(this.stage+'失败，'+message(e)))
        return
      case 'session.context.updated': return
      case 'session.context.rejected': this.emit('warning',data); return
      case 'input.ready': this.ready=true; this.idle(); return
      case 'input.speech': if (!this.speaking) this.phase('正在听','hearing'); return
      case 'asr.partial':
      case 'asr.final': if (!this.muted && this.ready) this.emit('caption',data); return
      case 'error': this.fail(str(data,'message','通话异常')); return
      case 'warning': this.emit('warning',data); return
      case 'response.start':
        this.resetMeters()
        this.turn=num(value,'turn_id')
        this.reset()
        this.plan=''
        this.speaking=true
        this.audioDone=false
        this.responseDone=false
        this.out.clear()
        this.phase('正在想','thinking')
        this.emit('reply',{})
        return
      case 'response.interrupted':
        if (num(data,'turn_id')===this.turn) this.clearReply()
        return
    }
    if (this.turn<=0 || this.turn!==num(value,'turn_id')) return
    if (type==='chat.event') this.chatEvent(str(data,'event'),obj(data['data']))
    if (type==='audio.delta') {
      if (num(data,'sample_rate')!==24000) throw new Error('音频采样率不兼容')
      const pcm=b64.decodeSync(str(data,'audio'))
      const turn=this.turn
      this.phase('正在说','speaking')
      this.out.enqueue(pcm,()=>{
        if (turn===this.turn) { this.send({type:'audio.ack',turn_id:turn,bytes:pcm.length}); this.idle() }
      })
    }
    if (type==='audio.done') this.audioDone=true
    if (type==='response.done') this.responseDone=true
    this.idle()
  }
  private reset(): void {
    this.silent=0
    this.speech=0
    this.fragment=[]
    this.checked=false
  }
  // 采集分片按当前播放状态选择直传或进行声纹校验，分段模式还需本地判断静音边界。
  private capture(buf: Uint8Array): void {
    if (!this.ready || !this.active || this.muted) return
    try {
      const loudness=level(buf)
      if (!this.speaking) this.meter?.push(loudness)
      const loud=loudness>Math.max(num(this.options,'threshold',0.015),this.noise*2.5)
      if (!loud) this.noise=this.noise*0.98+loudness*0.02
      if (this.speaking && (!this.device.store.enabled('barge') || this.options['barge_in']===false ||
        str(this.options,'barge_in_mode')==='manual')) { this.wire(new Uint8Array(1280)); return }
      const gated=this.speaking && this.device.store.enabled('verify',false)
      if (gated && this.checked && this.socket) { this.wire(buf); return }
      if (this.socket && !gated) {
        if (this.speaking && str(this.options,'barge_in_mode')==='adaptive') {
          this.speech=loud ? this.speech+40 : Math.max(0,this.speech-80)
          if (this.speech>=num(this.options,'barge_in_minimum_ms',480)) this.interrupt()
        }
        this.wire(buf)
        return
      }
      this.fragment.push(buf)
      if (loud) { this.speech+=40; this.silent=0 } else this.silent+=40
      if (this.speech===160 && !this.socket && !this.speaking) this.phase('正在听','hearing')
      if (this.speech>=160) this.heard=true
      if (this.speech<120 && this.fragment.length>7) {
        this.fragment.shift()
        if (this.silent>=160) this.speech=0
      }
      if (this.speaking) {
        if (this.silent>320) { this.reset(); this.wire(new Uint8Array(1280)); return }
        if (this.speech<(gated?1000:num(this.options,'barge_in_minimum_ms',480))) {
          this.wire(new Uint8Array(1280)); return
        }
        if (gated && !this.verify.matches(join(this.fragment))) { this.reset(); this.wire(new Uint8Array(1280)); return }
        if (this.socket) {
          this.checked=true
          for (const frame of this.fragment) this.wire(frame)
          this.fragment=[]
          return
        }
        const start=this.fragment
        this.interrupt()
        this.fragment=start
        this.speech=start.length*40
      }
      if (!this.socket && (this.silent>=num(this.options,'silence_ms',750) || this.fragment.length*40>=num(this.options,'maximum_ms',30000))) {
        const speech=this.speech
        const data=join(this.fragment)
        this.reset()
        if (speech>=num(this.options,'minimum_ms',250)) this.segment(data)
        else this.idle()
      }
    } catch (e) { this.fail(message(e as Error)) }
  }
  private wire(frame: Uint8Array): void {
    if (!this.socket) return
    if (this.sent>200) { this.fail('网络积压，请重新拨打'); return }
    this.sent++
    this.socket.send(frame.buffer).then(()=>{this.sent--}).catch(()=>this.fail('语音发送失败'))
  }
  // 分段模式将一句录音转写后送入聊天流程，收到回复后再调用语音合成。
  private async segment(bytes?: Uint8Array): Promise<void> {
    this.resetMeters()
    const turn=++this.turn
    const valid=():boolean=>this.active && turn===this.turn
    this.plan=''
    this.speaking=true
    this.phase('正在想','thinking')
    this.emit('reply',{})
    try {
      let content=''
      if (bytes) {
        const result=await this.device.api.upload('/voice/transcriptions','call.wav','audio/wav',wav(bytes))
        content=str(result,'text')
        if (!valid() || !content) return
        this.emit('caption',{text:content})
      }
      let reply=''
      let detail=''
      const body: Obj=bytes?{content:content,client_context:this.device.snapshot()}:{}
      await this.device.api.stream('/conversations/'+this.conversation+(bytes?'/messages':'/call-opening')+'?avatar_view='+this.view,body,(type,data)=>{
        if (!valid()) return
        this.chatEvent(type,data)
        if (type==='delta') reply+=str(data,'text')
        if (type==='error') detail=str(data,'message')
      })
      if (detail) throw new Error(detail)
      if (!valid() || !reply) return
      const voice=await this.device.api.raw('/voice/speech','POST',{conversation_id:this.conversation,text:reply.slice(0,4000)})
      if (valid()) {
        this.phase('正在说','speaking')
        await this.player.play(this.device.ctx,voice,(this.playback || this.meter)?(v:number)=>{
          if (valid()) this.outputLevel(v)
        }:undefined)
      }
    } catch (e) { if (valid()) this.emit('warning',{message:message(e as Error)}) }
    finally { if (valid()) this.idle() }
  }
  private clearReply(): void {
    this.out.clear()
    this.audioDone=true
    this.responseDone=true
    this.turn=this.socket?0:this.turn+1
    this.player.stop()
    this.idle()
  }
  mute(value: boolean): void {
    this.resetMeters()
    this.muted=value
    this.reset()
    if (this.socket && this.connected) { this.ready=false; this.send({type:'input.mute',muted:value}) }
    if (!this.speaking)this.phase(value?'已静音':'正在听你说')
  }
  // 主动打断需要停止本地播放，同时让服务端取消尚未完成的回答。
  interrupt(): void {
    if (this.socket) this.send({type:'response.interrupt'})
    else this.device.api.stop()
    this.clearReply()
  }
  speaker(value: boolean): Promise<void> {
    return audio.getAudioManager().getRoutingManager().setCommunicationDevice(audio.CommunicationDeviceType.SPEAKER,value)
  }
  private closeRecord(): void {
    if (this.conversation) this.device.api.get('/conversations/'+this.conversation+'/call-state','POST',{status:'ended'}).catch(()=>{})
  }
  // 挂断时清理录音、网络连接、计时器和正在播放的音频，防止影响下一次通话。
  stop(): void {
    if (!this.active) return
    this.send({type:'session.stop'})
    this.active=false
    this.resetMeters()
    clearInterval(this.heartbeat)
    clearTimeout(this.timeout)
    clearTimeout(this.opening)
    if (this.socket) this.socket.close().catch(()=>{})
    else this.device.api.stop()
    this.mic.stop()
    this.out.stop()
    this.verify.clear()
    this.player.stop()
    this.speaker(this.previousRoute).catch(()=>{})
    this.closeRecord()
  }
}
