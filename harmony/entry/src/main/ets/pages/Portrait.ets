import { colorsFor } from './Theme'
import { webview } from '@kit.ArkWeb'
import { deviceInfo } from '@kit.BasicServicesKit'
import hidebug from '@ohos.hidebug'
import { Device } from '../core/Device'
import { PortraitFiles, copyPortraitPrompt } from '../core/Portrait'
import { VoiceMeter } from '../core/Signal'
import { Action, OptionRow, failure, toast } from './Kit'

@Component
export struct PortraitSurface {
  files?: PortraitFiles
  mode: string='builtin'
  @Prop phase: string='ready'
  @Prop shot: string=''
  @Prop angle: number=0
  @Prop zoom: number=1
  @Prop demo: number=0
  playback?: VoiceMeter
  actions: ()=>string=()=>''
  positionMS: ()=>number=()=>-1
  motion: boolean=true
  ram: number=0
  advice: (value:string)=>void=()=>{}
  textureLimit: (value:number)=>void=()=>{}
  scope: (value:string)=>void=()=>{}
  result: (value:string)=>void=()=>{}
  private controller: webview.WebviewController=new webview.WebviewController()
  private port?: webview.WebMessagePort
  private entry: string='portrait/index.html'
  private timer: number=-1
  private deadline: number=-1
  private closed: boolean=false
  private last: string=''
  private sent: boolean=false
  private loaded: boolean=false
  aboutToAppear(): void {
    this.deadline=setTimeout(()=>this.fail(),15000)
  }
  aboutToDisappear(): void { this.dispose() }
  // 页面销毁后解除与渲染器的关联，防止定时器继续向已释放的页面发送姿态。
  private dispose(): void {
    this.closed=true
    clearInterval(this.timer)
    clearTimeout(this.deadline)
    try { this.port?.close() } catch (_) {}
    this.port=undefined
  }
  private fail(reason:string='failed'): void {
    if(this.closed)return
    this.dispose()
    this.result(reason)
  }
  // 定期把通话阶段、音量和动作进度送给形象渲染器，减少逐音频分片触发的界面更新。
  private tick(): void {
    if(this.closed)return
    const age=Date.now()-this.demo
    const preview=this.demo>0 && age>=0 && age<6400
    const phase=preview?(age<1300?'hearing':age<2450?'thinking':'speaking'):this.phase
    const sample=this.playback?.take() || 0
    const volume=preview?0.42+0.38*Math.sin(age*0.019):phase==='speaking'?sample:0
    const live=!preview && phase==='speaking' && this.motion
    const value=JSON.stringify({shot:this.shot,phase:phase,level:volume,angle:this.angle,zoom:this.zoom,still:!this.motion,
      actions:live?this.actions():'',playedMS:live?this.positionMS():-1})
    if(value===this.last && volume===0)return
    this.last=value
    try {this.port?.postMessageEvent(value)} catch (_) {this.fail()}
  }
  private async receive(value: webview.WebMessage): Promise<void> {
    if(this.closed)return
    if(value==='ready' && !this.sent) {
      this.sent=true
      if(this.shot)this.port?.postMessageEvent(JSON.stringify({shot:this.shot}))
      if(this.ram>=512)this.port?.postMessageEvent(JSON.stringify({ram:this.ram}))
      const bytes=await this.files!.model(this.mode)
      if(!this.closed)this.port?.postMessageEvent(bytes)
    } else if ((value==='animated' || value==='articulated' || value==='static') && !this.loaded && this.sent) {
      this.loaded=true
      clearTimeout(this.deadline)
      this.result(value)
      this.tick()
      if(!this.closed)this.timer=setInterval(()=>this.tick(),60)
    } else if(typeof value==='string' && value.startsWith('scope:'))this.scope(value.slice(6))
    else if(typeof value==='string' && value.startsWith('limit:'))this.textureLimit(Number(value.slice(6)))
    else if(typeof value==='string' && value.startsWith('advice:'))this.advice(value.slice(7))
    else if(typeof value==='string' && value.startsWith('error:'))this.fail(value)
    else if(value==='failed')this.fail()
  }
  // 将本机可用模型关联到渲染页，在页面和模型都准备就绪后再更新使用状态。
  private attach(): void {
    if(this.closed || this.port)return
    try {
      const ports=this.controller.createWebMessagePorts()
      this.port=ports[0]
      this.port.onMessageEvent((value:webview.WebMessage)=>{this.receive(value).catch(()=>this.fail())})
      // The bundled rawfile has an opaque origin. Network, file access, navigation
      // and scripts outside the generated CSP hash are disabled.
      this.controller.postMessage(this.mode==='custom'?this.files!.frame():'builtin',[ports[1]],'*')
    } catch (_) {this.fail()}
  }
  build() {
    Web({src:$rawfile(this.entry),controller:this.controller})
      .width('100%').height('100%').backgroundColor(Color.Transparent)
      .javaScriptAccess(true).fileAccess(false).domStorageAccess(false).blockNetwork(true)
      .zoomAccess(false).multiWindowAccess(false)
      .onLoadIntercept((event)=>{
        const url=event.data.getRequestUrl()
        return !url.endsWith('/portrait/index.html') || !(url.startsWith('resource:') || url.startsWith('file:'))
      })
      .onPageEnd(()=>this.attach()).onRenderExited(()=>this.fail())
      .accessibilityText(this.mode==='builtin'?'轻点小芽，眨眼挥手打招呼':'通话形象')
  }
}

@Component
export struct PortraitEditor {
  @StorageProp('skyTheme') skyTheme: boolean=false
  device: Device=AppStorage.get<Device>('device')!
  back: ()=>void=()=>{}
  private files?: PortraitFiles
  private alive: boolean=true
  @State mode: string='builtin'
  @State name: string=''
  @State saved: boolean=false
  @State version: number=0
  @State state: string='loading'
  @State errorText: string=''
  @State busy: boolean=false
  @State angle: number=0
  @State zoom: number=1
  @State demo: number=0
  @State ram: number=0
  @State textureLimit: number=0
  @State advice: string=''
  private modelName: string=deviceInfo.marketName || deviceInfo.productModel
  private async shareProfile(): Promise<void> {
    const api=this.device.api
    try {
      await api.get('/portrait-devices','POST',{platform:'HarmonyOS',model:this.modelName,ram_mib:this.ram,max_texture:this.textureLimit})
      if(this.alive && api===this.device.api)toast('已同步，可在管理后台刷新手机配置')
    } catch (_) { if(this.alive)toast('同步失败，请检查连接和后端版本') }
  }
  aboutToAppear(): void {
    try { this.ram=Math.floor(Number(hidebug.getSystemMemInfo().totalMem)/1024) } catch (_) { this.ram=0 }
    const bot=this.device.store.get('recent.'+this.device.api.base)
    if(!bot)return
    this.files=new PortraitFiles(this.device,bot)
    this.saved=this.files.exists()
    this.name=AppStorage.get<string>('portraitBotName') || '当前机器人'
    this.show(this.files.mode())
    this.busy=true
    this.files.sync().then((changed:boolean)=>{
      if(!this.alive || !changed)return
      this.saved=this.files!.exists()
      this.show(this.files!.mode())
    }).catch(()=>{if(this.alive)toast('同步失败，暂用缓存或小芽')}).finally(()=>{if(this.alive)this.busy=false})
  }
  aboutToDisappear(): void { this.alive=false }
  private show(mode:string): void {
    this.errorText=''
    this.advice=''
    this.textureLimit=0
    this.mode=mode
    this.angle=mode==='custom' ? this.files!.angle() : 0
    this.zoom=mode==='custom' ? this.files!.zoom() : 1
    this.state=mode==='off'?'off':'loading'
    this.demo=0
    this.version++
  }
  // 保存用户调整的展示参数，和后台管理的原始模型资源分开维护。
  private async save(): Promise<void> {
    if(this.busy || this.state==='failed' || this.state==='loading')return
    this.busy=true
    try {
      await this.files!.apply(this.mode,this.angle,this.zoom)
      if(this.alive){toast('已保存到本机');this.back()}
    } catch(e){ if(this.alive)failure(e as Error) }
    finally { if(this.alive)this.busy=false }
  }
  private hint(): string {
    if(this.state==='failed')return this.errorText || '无法显示，请检查模型格式与系统 WebGL 支持'
    if(this.state==='off')return '通话时仅显示叶片'
    if(this.state==='loading')return '正在读取模型…'
    if(this.state==='articulated')return '支持通话动作，未检测到口型'
    if(this.state==='static')return '无匹配口型，可正常显示和通话'
    if(this.mode==='builtin' && this.device.store.enabled('motion'))return '轻点小芽，她会眨眼挥手'
    return '支持说话口型'
  }
  build() {
    if(!this.files) {
      Text('请先在聊天页选择机器人').fontColor(colorsFor(this.skyTheme).muted)
    } else {
      Column({space:8}) {
        Text(this.busy?'正在同步…':'「'+this.name+'」的形象由管理后台分配').fontColor(colorsFor(this.skyTheme).muted).fontSize(14)
        Stack() {
          if(this.mode==='off' || this.state==='failed') {
            SymbolGlyph($r('sys.symbol.leaf')).fontColor(['#CCF3D7']).fontSize(46)
          } else {
            ForEach([this.version],(v:number)=>{
              PortraitSurface({files:this.files!,mode:this.mode,motion:this.device.store.enabled('motion'),
                ram:this.ram,advice:(text:string)=>{if(v===this.version)this.advice=text},
                textureLimit:(n:number)=>{if(v===this.version)this.textureLimit=n},
                angle:this.angle,zoom:this.zoom,demo:this.demo,result:(value:string)=>{if(v===this.version){
                  this.errorText=value.startsWith('error:')?value.slice(6):''
                  this.state=this.errorText?'failed':value
                }}})
            },(v:number)=>String(v))
          }
        }.height(300).width('100%').borderRadius(24).clip(true).backgroundColor('#1C3B34')
        Text(this.hint()).fontSize(14).fontColor(colorsFor(this.skyTheme).muted)
        if(this.ram>=512) {
          if(this.advice) { Text(this.advice).fontSize(14).fontColor(colorsFor(this.skyTheme).accent) }
          Text('HarmonyOS · '+this.modelName+' · '+this.ram+' MiB'+(this.textureLimit>0?' · 贴图上限 '+this.textureLimit+' px':'')).fontSize(13).fontColor(colorsFor(this.skyTheme).muted)
          if(this.state!=='loading') { Action({title:'同步本机配置到管理后台',press:()=>this.shareProfile()}) }
        }
        if(this.mode==='custom' && (this.state==='animated' || this.state==='articulated' || this.state==='static')) {
          Row() {
            Action({title:'转向',press:()=>this.angle=(this.angle+45)%360})
            Action({title:'放大',press:()=>this.zoom=Math.min(2.4,this.zoom+0.2)})
            Action({title:'缩小',press:()=>this.zoom=Math.max(0.8,this.zoom-0.2)})
            Action({title:'复位',press:()=>{this.angle=0;this.zoom=1}})
          }.width('100%').justifyContent(FlexAlign.SpaceEvenly)
        }
        if(this.state==='animated'||this.state==='articulated'){Action({title:'预览通话动作',press:()=>this.demo=Date.now()})}
        Button('保存显示设置').width('100%').height(48).backgroundColor(colorsFor(this.skyTheme).primaryAction).fontColor(colorsFor(this.skyTheme).paper)
          .enabled(this.state!=='loading' && this.state!=='failed').onClick(()=>this.save())
        OptionRow({title:'显示 · '+this.files!.label(),marked:this.mode!=='off',press:()=>this.show(this.saved?'custom':'builtin')})
        OptionRow({title:'只显示叶片',marked:this.mode==='off',press:()=>this.show('off')})
        Action({title:'复制小芽生成提示词',press:()=>copyPortraitPrompt(this.device).then(()=>toast('提示词已复制')).catch(failure)})
      }.width('100%').enabled(!this.busy)
    }
  }
}
