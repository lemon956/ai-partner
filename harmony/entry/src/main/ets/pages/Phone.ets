import { AVCastPicker } from '@kit.AVSessionKit'
import { ink, paper, toast, confirm, failure, accent, muted } from './Kit'
import { Device, names, clockLabel } from '../core/Device'
import { Call } from '../core/Call'
import { Obj, obj, str, id } from '../core/Wire'
import { message } from '../core/Api'
import { copy } from '../core/Media'
import { VoiceMeter } from '../core/Signal'
import { feedback } from '../core/Haptics'
import { gutter, barPadding } from './Kit'

@Component
struct VoiceWave {
  meter: VoiceMeter=new VoiceMeter()
  private timer: number=-1
  private epoch: number=0
  private indices: number[]=[0,1,2,3,4,5,6,7,8,9,10,11,12,13,14,15,16]
  @State bars: number[]=new Array<number>(17).fill(0)
  aboutToAppear(): void {
    this.timer=setInterval(()=>{
      const value=this.meter.take()
      const reset=this.epoch!==this.meter.epoch
      if (!reset && !value && !this.bars.some((x:number)=>x>0)) return
      this.epoch=this.meter.epoch
      const next=reset?new Array<number>(16).fill(0):this.bars.slice(1)
      next.push(value)
      this.bars=next
    },80)
  }
  aboutToDisappear(): void { clearInterval(this.timer) }
  build() {
    Row({space:4}) {
      ForEach(this.indices,(i:number)=>{
        Column().width(4).height(4+this.bars[i]*24).borderRadius(2).backgroundColor('#ACE9D0')
          .animation({duration:80,curve:Curve.Linear})
      },(i:number)=>String(i))
    }.height(32).alignItems(VerticalAlign.Center).accessibilityLevel('no')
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
  private motion: boolean=true
  private call?: Call
  private source: string=''
  private timer: number=-1
  private captionScroll: Scroller=new Scroller()
  aboutToAppear(): void {
    this.captions=this.device.store.enabled('captions')
    this.motion=this.device.store.enabled('motion')
    this.call=new Call(this.device,this.options,(type,data)=>this.event(type,data),this.motion?this.meter:undefined)
    this.call.start(this.bot).catch((e:Error)=>{
      if (this.call?.active) { this.event('failed',{text:message(e)});this.call.stop() }
    })
  }
  aboutToDisappear(): void { clearInterval(this.timer);this.call?.stop() }
  private event(type: string,data: Obj): void {
    if (type==='failed') {this.failed=true;this.phase=str(data,'text');clearInterval(this.timer)}
    if (type==='phase') this.phase=str(data,'text')
    if (type==='connected') {
      feedback(this.device.store)
      const from=Date.now()
      this.elapsed=0
      this.timer=setInterval(()=>this.elapsed=Math.floor((Date.now()-from)/1000),1000)
    }
    if (type==='reply') {this.reply='';this.action={};this.source=''}
    if (type==='start') this.source=id(obj(data['user']))
    if (type==='caption') this.user=str(data,'text')
    if (type==='delta') {
      this.reply+=str(data,'text')
      setTimeout(():void=>{this.captionScroll.scrollEdge(Edge.Bottom)},30)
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
  control(icon: Resource,label: string,active: boolean,click: ()=>void,end: boolean=false) {
    Column({space:8}) {
      Button({type:ButtonType.Circle}) {
        SymbolGlyph(icon).fontColor([active?'#17362E':Color.White]).fontSize(24)
      }.width(56).height(56).backgroundColor(end?'#CD464B':active?'#DEF9E9':'#36564D').accessibilityText(label).onClick(click)
      Text(label).fontColor(Color.White).fontSize(13).textAlign(TextAlign.Center).width('100%')
    }.layoutWeight(1).alignItems(HorizontalAlign.Center)
  }
  build() {
    Column({space:this.compact?6:14}) {
      Row() {
        Row() {
          Button(this.captions?'隐藏字幕':'显示字幕').fontColor(Color.White).fontSize(14).height(48)
            .padding({left:12,right:12}).backgroundColor('#25453C').onClick(()=>this.captions=!this.captions)
        }.layoutWeight(1).justifyContent(FlexAlign.Start)
        Text(this.elapsed>=0?this.time():'').fontColor('#D2E7E0').fontSize(17).textAlign(TextAlign.Center)
        Row() {
          if (this.device.allowed('bluetooth') && canIUse('SystemCapability.Multimedia.AVSession.AVCast')) {
            AVCastPicker({normalColor:Color.White,activeColor:'#A3E8CC'}).width(48).height(48).accessibilityText('系统音频设备')
          }
        }.layoutWeight(1).justifyContent(FlexAlign.End)
      }.width('100%').alignItems(VerticalAlign.Center)
      if (!this.compact) {
        Blank().layoutWeight(0.2)
        Stack() {
          Circle().width(124).height(124).fill('#244B40')
          Circle().width(96).height(96).fill('#396D5B')
          SymbolGlyph($r('sys.symbol.leaf')).fontColor(['#CCF3D7']).fontSize(50)
          if (this.elapsed<0 && !this.failed) { LoadingProgress().color('#D4F3E1').width(124).height(124) }
        }.scale({x:this.arrival,y:this.arrival})
          .onAppear(()=>this.getUIContext().animateTo({duration:this.motion?450:0,curve:Curve.EaseOut},()=>this.arrival=1))
      }
      Text(this.title).fontColor(Color.White).fontSize(this.compact?20:26).fontWeight(FontWeight.Medium)
        .maxLines(1).textOverflow({overflow:TextOverflow.Ellipsis})
      Text(this.phase).fontSize(16).fontColor('#DAEEE4').textAlign(TextAlign.Center)
      if (this.motion && !this.failed && this.elapsed>=0) { VoiceWave({meter:this.meter}) }
      Scroll(this.captionScroll) {
        Column({space:12}) {
          if (this.captions && this.user) { Text(this.user).fontColor('#ADCBC0').fontSize(16) }
          if (this.captions && this.reply) { Text(this.reply).fontColor(Color.White).fontSize(19).lineHeight(30) }
          if (this.action['permission']) {
            Button((str(this.action,'title') || '允许'+names[str(this.action,'permission')])+' '+clockLabel(obj(this.action['parameters'])))
              .onClick(async()=>{
                const current=this.action
                try {
                  await this.tool(current)
                  if (current===this.action) this.action={}
                } catch(e) { failure(e as Error) }
                finally { this.call?.refreshContext() }
              })
          }
        }.alignItems(HorizontalAlign.Start).width('100%')
      }.layoutWeight(1)
      if (!this.failed && this.elapsed>=0) {
        Button('打断回复').backgroundColor('#25453C').fontColor(Color.White).height(48).onClick(()=>this.call?.interrupt())
      }
      Row() {
        this.control(this.muted?$r('sys.symbol.mic_slash'):$r('sys.symbol.mic'),this.muted?'取消静音':'静音',this.muted,
          ()=>{this.muted=!this.muted;this.call?.mute(this.muted)})
        this.control($r('sys.symbol.phone_down_fill'),this.failed?'返回':'挂断',false,this.hang,true)
        this.control($r('sys.symbol.speaker_wave_3'),'免提',this.speaker,()=>{
          this.call?.speaker(!this.speaker).then(()=>this.speaker=!this.speaker).catch(failure)
        })
      }.width('100%').alignItems(VerticalAlign.Top)
    }.alignItems(HorizontalAlign.Center).padding({left:gutter,right:gutter,top:barPadding,bottom:this.compact?8:24})
    .width('100%').height('100%').onAreaChange((_,area)=>this.compact=Number(area.height)<610)
    .linearGradient({angle:160,colors:[['#203D35',0],['#0D211C',1]]})
  }
}
