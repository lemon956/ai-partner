import { AVCastPicker } from '@kit.AVSessionKit'
import { choose, toast, failure } from './Kit'
import { PortraitFiles, hasPortrait, copyPortraitPrompt } from '../core/Portrait'
import { PortraitSurface } from './Portrait'
import { Device, names, clockLabel } from '../core/Device'
import { Call } from '../core/Call'
import { Obj, obj, str, id } from '../core/Wire'
import { message } from '../core/Api'
import { VoiceMeter } from '../core/Signal'
import { feedback } from '../core/Haptics'
import { barPadding } from './Kit'

@Component
struct VoiceWave {
  meter: VoiceMeter=new VoiceMeter()
  private timer: number=-1
  private epoch: number=0
  private indices: number[]=[0,1,2,3,4]
  @State bars: number[]=new Array<number>(5).fill(0)
  aboutToAppear(): void {
    this.timer=setInterval(()=>{
      const value=this.meter.take()
      const reset=this.epoch!==this.meter.epoch
      if (!reset && !value && !this.bars.some((x:number)=>x>0)) return
      this.epoch=this.meter.epoch
      const next=reset?new Array<number>(4).fill(0):this.bars.slice(1)
      next.push(value)
      this.bars=next
    },80)
  }
  aboutToDisappear(): void { clearInterval(this.timer) }
  build() {
    Row({space:2}) {
      ForEach(this.indices,(i:number)=>{
        Column().width(2).height(3+this.bars[i]*12).borderRadius(2).backgroundColor('#CBD4DF')
          .animation({duration:80,curve:Curve.Linear})
      },(i:number)=>String(i))
    }.height(16).alignItems(VerticalAlign.Center).accessibilityLevel('no')
  }
}

@Component
export struct Phone {
  device: Device=AppStorage.get<Device>('device')!
  bot: string=''
  title: string=''
  options: Obj={}
  hang: ()=>void=()=>{}
  tool: (item:Obj)=>Promise<void>=async (_item:Obj)=>{}
  @State phase: string='正在连接'
  @State elapsed: number=-1
  @State captions: boolean=true
  @State muted: boolean=false
  @State speaker: boolean=false
  @State user: string=''
  @State reply: string=''
  @State failed: boolean=false
  @State action: Obj={}
  @State arrival: number=0.85
  @State compact: boolean=false
  private meter: VoiceMeter=new VoiceMeter()
  private playback: VoiceMeter=new VoiceMeter()
  private files?: PortraitFiles
  @State portraitVersion:number=0
  @State avatar: string='off'
  @State broken: boolean=false
  @State sceneHeight: number=720
  @State sceneWidth: number=390
  @State shot: string='auto'
  @State pose: string='ready'
  @State scope: string='off'
  // 将渲染器实际支持的景别反馈给通话控制器，模型加载失败时也需更新能力。
  private reportPortrait(value:string): void {
    this.scope=value
    if(value==='head'||(this.shot==='whole' && value!=='whole' && value!=='off'))this.shot='auto'
    const locked=this.shot!=='auto' || !this.motion
    this.call?.setPortrait(value==='off'||value==='head'||!locked?value:'locked')
  }
  private async chooseCamera(): Promise<void> {
    const previous=this.scope
    const shots=['auto','close','near','bust']
    const labels=['智能镜头','固定 · 特写','固定 · 近景','固定 · 半身']
    if(previous==='whole'){shots.push('whole');labels.push('固定 · 全身')}
    shots.push('manual')
    labels.push('手动镜头')
    const current=shots.indexOf(this.shot)
    if(current<0 || (previous!=='whole' && previous!=='bust'))return
    labels[current]='✓  '+labels[current]
    const selected=await choose('通话镜头',labels)
    if(selected<0 || previous!==this.scope || !this.files)return
    this.shot=shots[selected]
    this.reportPortrait(this.scope)
    if(this.shot==='manual')toast('拖动移位，双指缩放，点右侧按钮复位')
  }
  private async switchPortrait(): Promise<void> {
    if(!this.files)return
    const choices=['显示 · '+this.files.label(),'只显示叶片','复制小芽生成提示词']
    const modes=[this.files.exists()?'custom':'builtin','off']
    const i=await choose('通话形象',choices)
    if(i<0 || !this.files)return
    if(i===choices.length-1) {copyPortraitPrompt(this.device).then(()=>toast('提示词已复制')).catch(failure);return}
    const mode=modes[i]
    this.files.select(mode)
    if(this.avatar!==mode || this.broken)this.reportPortrait('off')
    if(this.broken)this.portraitVersion++
    this.broken=false
    this.avatar=mode
  }
  private motion: boolean=true
  private call?: Call
  private source: string=''
  private timer: number=-1
  private captionScroll: Scroller=new Scroller()
  // 打开通话界面时建立本轮状态并开始监听事件，离开时一并停止音频与计时。
  aboutToAppear(): void {
    this.captions=this.device.store.enabled('captions')
    this.motion=this.device.store.enabled('motion')
    if(hasPortrait(this.device)){
      this.files=new PortraitFiles(this.device,this.bot)
      this.avatar=this.files.mode()
      const files=this.files
      files.sync().then((changed:boolean)=>{
        if(!changed || this.files!==files)return
        this.reportPortrait('off')
        this.avatar=files.mode()
        this.broken=false
        this.portraitVersion++
      }).catch(()=>{if(this.files===files)toast('形象未同步，暂用缓存或小芽')})
    }
    this.call=new Call(this.device,this.options,(type,data)=>this.event(type,data),this.motion?this.meter:undefined,
      this.files?this.playback:undefined)
    this.call.start(this.bot).catch((e:Error)=>{
      if (this.call?.active) { this.event('failed',{text:message(e)});this.call.stop() }
    })
  }
  aboutToDisappear(): void { this.files=undefined;clearInterval(this.timer);this.call?.stop() }
  // 将识别、回复和控制事件转换为字幕、状态提示及形象动作，视图无需直接读取网络帧。
  private event(type: string,data: Obj): void {
    if (type==='failed') {this.failed=true;this.pose='ready';this.phase=str(data,'text');clearInterval(this.timer)}
    if (type==='phase') {
      this.phase=str(data,'text')
      this.pose=str(data,'pose','ready')
      if(this.pose==='hearing' && this.reply){this.user='';this.reply=''}
    }
    if (type==='connected') {
      feedback(this.device.store)
      const from=Date.now()
      this.elapsed=0
      this.timer=setInterval(()=>this.elapsed=Math.floor((Date.now()-from)/1000),1000)
    }
    if (type==='reply') {this.reply='';this.action={};this.source=''}
    if (type==='start') this.source=id(obj(data['user']))
    if (type==='caption') {
      this.user=str(data,'text')
      if(this.captions)setTimeout(():void=>{this.captionScroll.scrollEdge(Edge.Bottom)},30)
    }
    if (type==='delta') {
      this.reply+=str(data,'text')
      if(this.captions)setTimeout(():void=>{this.captionScroll.scrollEdge(Edge.Bottom)},30)
    }
    if (type==='tool') {
      const result=obj(data['result'])
      if (str(result,'device_id')===this.device.store.device && ['pending','permission_required'].includes(str(result,'status'))) {
        if (str(result,'status')==='permission_required' && this.device.allowed(str(result,'permission'))) {
          this.call?.refreshContext()
          return
        }
        this.action=result
        const source=this.source
        if (this.call?.active) this.device.promptTool(data,this.call.conversation,source).then(granted=>{
          if (!granted || source!==this.source) return
          if (str(result,'status')==='permission_required') {
            this.action={}
            toast('已允许，可继续刚才的请求')
          }
          else if (str(result,'action')==='device.get_location') {
            const action: Obj=JSON.parse(JSON.stringify(result))
            action['title']='分享本次位置'
            this.action=action
          }
        }).catch(failure).finally(()=>this.call?.refreshContext())
      }
    }
    if (type==='warning' || type==='error') toast(str(data,'message','通话未完成'))
  }
  private time(): string { return String(Math.floor(this.elapsed/60)).padStart(2,'0')+':'+String(this.elapsed%60).padStart(2,'0') }
  @Builder
  control(icon: Resource|null,label: string,active: boolean,click: ()=>void,end: boolean=false,available: boolean=true) {
    Column({space:5}) {
      Button({type:ButtonType.Circle}) {
        if(icon!==null) {
          SymbolGlyph(icon).fontColor([active?'#12151A':Color.White]).fontSize(23)
        } else {
          Rect().width(17).height(17).radius(4).fill(Color.Transparent).stroke(Color.White).strokeWidth(2)
        }
      }.width(this.compact||this.sceneWidth<360?48:50).height(this.compact||this.sceneWidth<360?48:50)
        .backgroundColor(end?'#FA5866':active?'#E7ECF3':'#20D3E7EF')
        .accessibilityText(label).enabled(available).onClick(click)
      if(!this.compact) {
        Text(label).fontColor('#EEF7F9').fontSize(12).textAlign(TextAlign.Center).width('100%')
      }
    }.layoutWeight(1).alignItems(HorizontalAlign.Center)
  }
  @Builder
  identity() {
    Row({space:8}) {
      Column({space:3}) {
        Text(this.title).fontColor(Color.White).fontSize(this.compact?18:22).fontWeight(FontWeight.Medium)
          .maxLines(1).textOverflow({overflow:TextOverflow.Ellipsis})
        Row({space:8}) {
          if(this.sceneWidth>=360){
            Circle().width(7).height(7).fill(this.failed?'#FF786E':this.elapsed<0?'#FFCF88':'#9CF8CD')
          }
          if(this.elapsed>=0){Text(this.time()).fontSize(13).fontColor('#E7ECF3')}
          if(this.motion && !this.failed && this.elapsed>=0 && !this.muted && this.sceneWidth>399) {
            VoiceWave({meter:this.meter})
          }
          Text(this.failed?'通话未能继续':this.phase).fontSize(this.sceneWidth<360?12:13).fontColor('#E7ECF3')
            .maxLines(2).textOverflow({overflow:TextOverflow.Ellipsis}).layoutWeight(1)
        }.width('100%')
      }.layoutWeight(1).alignItems(HorizontalAlign.Start)
      Row() {
        if(this.scope==='whole'||this.scope==='bust'){
          Button({type:ButtonType.Circle}){
            Stack(){
              Path().commands('M3 8V5Q3 3 5 3H8 M16 3H19Q21 3 21 5V8 M3 16V19Q3 21 5 21H8 M16 21H19Q21 21 21 19V16')
                .width(24).height(24).stroke('#E7ECF3').strokeWidth(1.8).fill(Color.Transparent)
              Circle().width(7).height(7).stroke('#E7ECF3').strokeWidth(1.8).fill(Color.Transparent)
            }
          }.width(48).height(48).backgroundColor(this.shot==='auto'?Color.Transparent:'#3397ADC8')
            .accessibilityText('通话镜头').onClick(()=>this.chooseCamera().catch(failure))
        }
        Button({type:ButtonType.Circle}) {
          SymbolGlyph($r('sys.symbol.message')).fontColor([this.captions?'#FFFFFF':Color.White]).fontSize(21)
        }.width(48).height(48).backgroundColor(this.captions?'#488FA4BE':Color.Transparent)
          .accessibilityText(this.captions?'隐藏字幕':'显示字幕').onClick(()=>{
            this.captions=!this.captions
            if(this.captions)setTimeout(():void=>{this.captionScroll.scrollEdge(Edge.Bottom)},30)
          })
        if(this.files){
          Button({type:ButtonType.Circle}) {
            SymbolGlyph($r('sys.symbol.person')).fontColor([Color.White]).fontSize(21)
          }.width(48).height(48).backgroundColor(Color.Transparent).accessibilityText('切换通话形象').onClick(()=>this.switchPortrait())
        }
        if(this.device.allowed('bluetooth') && canIUse('SystemCapability.Multimedia.AVSession.AVCast')) {
          AVCastPicker({normalColor:Color.White,activeColor:'#CBD4DF'}).width(48).height(48).accessibilityText('系统音频设备')
        }
      }.padding(3).borderRadius(29).backgroundColor('#AF1A1F26').border({width:1,color:'#24FFFFFF'})
    }.width('100%').alignItems(VerticalAlign.Center).padding({left:20,right:16,top:this.compact?4:barPadding+4})
  }
  @Builder
  controls() {
    Column() {
      if(this.failed || (this.captions && (this.user || this.reply))) {
        Scroll(this.captionScroll) {
          Column({space:7}) {
            if(this.failed) {
              Text(this.phase).fontSize(16).fontColor(Color.White).textAlign(TextAlign.Center)
            } else {
              if(this.user){Text(this.user).fontColor('#C2C9D2').fontSize(14).textAlign(TextAlign.Center)
                .textShadow({radius:6,color:Color.Black,offsetY:1})}
              if(this.reply){Text(this.reply).fontColor(Color.White).fontSize(18).fontWeight(FontWeight.Medium)
                .textAlign(TextAlign.Center).textShadow({radius:6,color:Color.Black,offsetY:1})}
            }
          }.width('100%').padding({left:8,right:8})
        }.constraintSize({maxHeight:Math.min(144,this.sceneHeight*0.18)}).width('100%').scrollBar(BarState.Off)
      }
      if(this.action['permission']){
        Button((str(this.action,'title') || '允许'+names[str(this.action,'permission')])+' '+clockLabel(obj(this.action['parameters'])))
          .height(48).margin({top:8}).onClick(async()=>{
            const current=this.action
            try {
              await this.tool(current)
              if(current===this.action)this.action={}
            } catch(e) { failure(e as Error) }
            finally { this.call?.refreshContext() }
          })
      }
      Row() {
        this.control(this.muted?$r('sys.symbol.mic_slash'):$r('sys.symbol.mic'),this.muted?'取消静音':'静音',this.muted,
          ()=>{this.muted=!this.muted;this.call?.mute(this.muted)},false,!this.failed)
        this.control($r('sys.symbol.speaker_wave_3'),this.speaker?'关闭免提':'免提',this.speaker,()=>{
          this.call?.speaker(!this.speaker).then(()=>this.speaker=!this.speaker).catch(failure)
        },false,!this.failed && this.elapsed>=0)
        this.control(null,'打断',false,()=>this.call?.interrupt(),false,!this.failed && this.elapsed>=0)
        this.control($r('sys.symbol.phone_down_fill'),this.failed?'返回':'挂断',false,this.hang,true)
      }.width('100%').constraintSize({maxWidth:378}).alignItems(VerticalAlign.Top)
        .margin({top:this.compact?6:20}).padding({left:8,right:8,top:this.compact?5:12,bottom:this.compact?5:12})
        .linearGradient({angle:145,colors:[['#25DBFCFF',0],['#10B5DFFF',1]]})
        .border({width:1,color:'#24FFFFFF'}).borderRadius(this.compact?30:40)
    }.width('100%').constraintSize({maxWidth:580}).padding({left:12,right:12,bottom:this.compact?6:22})
  }
  build() {
    Stack() {
      if (this.files && !this.broken && this.avatar!=='off') {
        ForEach([this.avatar+this.portraitVersion.toString()],(key:string)=>{
          PortraitSurface({files:this.files!,mode:this.avatar,phase:this.pose,shot:this.shot,motion:this.motion,playback:this.playback,
            scope:(value:string)=>{
              if(this.avatar+this.portraitVersion.toString()===key)this.reportPortrait(value)
            },
            actions:()=>this.call?.portraitActions??'',positionMS:()=>this.call?.portraitPositionMS??-1,
            angle:this.avatar==='custom'?this.files!.angle():0,zoom:this.avatar==='custom'?this.files!.zoom():1,
            result:(value:string)=>{
              if((value==='failed' || value.startsWith('error:')) && this.avatar+this.portraitVersion.toString()===key) {
                this.reportPortrait('off')
                this.broken=true
                toast('形象加载失败，已切回叶片，语音通话不受影响')
              }
            }})
        },(mode:string)=>mode)
      } else {
        Stack() {
          Circle().width(this.compact?82:124).height(this.compact?82:124).fill('#373F4A')
          SymbolGlyph($r('sys.symbol.leaf')).fontColor(['#E7ECF3']).fontSize(this.compact?36:50)
          if (this.elapsed<0 && !this.failed) { LoadingProgress().color('#F1F4F8').width(124).height(124) }
        }.scale({x:this.arrival,y:this.arrival}).translate({y:this.compact?-18:-48})
          .onAppear(()=>this.getUIContext().animateTo({duration:this.motion?450:0,curve:Curve.EaseOut},()=>this.arrival=1))
      }
      Column() {
        this.identity()
      }.width('100%').position({x:0,y:0})
      Column() {
        this.controls()
      }.width('100%').position({x:0,y:'100%'}).markAnchor({y:'100%'})
    }.width('100%').height('100%').onAreaChange((_,area)=>{
      this.sceneHeight=Number(area.height);this.sceneWidth=Number(area.width);this.compact=this.sceneHeight<500
    }).linearGradient({angle:160,colors:[['#2D333C',0],['#12151A',1]]})
  }
}
