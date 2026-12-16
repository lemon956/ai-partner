import { cleanup } from '../core/Drafts'
import { notices, schedule } from '../core/Sync'
import { common } from '@kit.AbilityKit'
import { Api, Store, message } from '../core/Api'
import { Device } from '../core/Device'
import { Obj, obj, str, id } from '../core/Wire'
import { mapBase } from '../core/MapMath'
import { attachUI, Glyph, OptionRow, Action, confirm, failure, toast, ink, muted, accent, paper, canvas, tint } from './Kit'
import { Settings } from './Settings'
import { Records } from './Records'
import { Chat } from './Chat'

// Keep each symbol's trigger local. A newly mounted navigation bar stays still.
@Component
struct TabItem {
  icon: Resource=$r('sys.symbol.message')
  title: string=''
  @Prop selected: boolean=false
  @Prop wide: boolean=false
  select: ()=>boolean=()=>false
  @State pulse: number=-1
  build() {
    Column({space:4}) {
      Stack() {
        SymbolGlyph(this.icon).fontSize(23).fontColor([this.selected?accent:muted])
          .symbolEffect(new BounceSymbolEffect(EffectScope.WHOLE,EffectDirection.UP),this.pulse)
      }.width(28).height(26)
      Text(this.title).fontSize(12).fontColor(this.selected?accent:muted)
        .width('100%').textAlign(TextAlign.Center).maxLines(1)
        .fontWeight(this.selected?FontWeight.Bold:FontWeight.Regular)
    }.constraintSize({minHeight:60}).width(this.wide?72:'24%').alignItems(HorizontalAlign.Center).justifyContent(FlexAlign.Center)
    .backgroundColor(this.selected?tint:Color.Transparent).borderRadius(30)
    .onClick(()=>{if(this.select()) this.pulse++})
    .accessibilityGroup(true).accessibilityText(this.title+(this.selected?'，当前页':''))
  }
}

@Entry
@Component
struct Index {
  private ctx=this.getUIContext().getHostContext() as common.UIAbilityContext
  private store: Store=new Store(this.ctx)
  private device: Device=new Device(this.ctx,this.store,this.store.restore())
  private lastNotice: number=0
  @StorageLink('showNotices') @Watch('showFeed') feed: boolean=false
  private timer: number=-1
  @State page: number=0
  private paths: NavPathStack=new NavPathStack()
  @State wide: boolean=false
  @State loaded: boolean=false
  @State error: string=''
  @State caps: Obj={}
  @State prefs: Obj={}
  @State bots: Obj[]=[]
  @State layer: string=''
  @State generation: number=0
  @StorageLink('activeApp') @Watch('foreground') active: boolean=true
  @StorageLink('inbox') @Watch('receive') inbox: string=''
  @StorageLink('expiredBase') @Watch('expired') expiredBase: string=''
  @StorageLink('font') font: number=16
  @StorageLink('mapIndex') mapIndex: number=0
  aboutToAppear(): void {
    attachUI(this.getUIContext())
    this.font=Number(this.store.get('font','16'))
    this.start()
    this.timer=setInterval(()=>this.sync(),4000)
  }
  aboutToDisappear(): void {
    clearInterval(this.timer)
    this.device.calendars.stop()
    this.device.api.close()
  }
  private showFeed(): void {
    if (this.loaded && this.feed && !this.layer) {this.paths.clear(false);this.page=2}
  }
  private sync(): void {
    if (this.active && this.loaded && Date.now()-this.lastNotice>=8000) {
      this.lastNotice=Date.now()
      notices(this.device.api,this.store).catch(()=>{})
    }
    if (this.active && this.loaded && this.device.allowed('calendar')) this.device.calendars.tick().catch((e:Error)=>{
      if (this.store.get('calError')!==message(e)) { this.store.put('calError',message(e));toast('日历同步 · '+message(e)) }
    })
  }
  private foreground(): void { if (this.active) this.sync() }
  private receive(): void {
    if (this.inbox && this.loaded && !this.layer) {this.paths.clear(false);this.page=0;this.layer='share'}
  }
  private expired(): void {
    if (this.expiredBase && this.expiredBase===this.device.api.base) {
      this.expiredBase=''
      this.store.protect('session','')
      this.change(new Api())
      toast('设备登录已过期，请重新连接')
    }
  }
  private async start(): Promise<void> {
    this.device.ctxPrompt=(title,text)=>confirm(title,text,'继续')
    AppStorage.setOrCreate('device',this.device)
    this.error=''
    if (this.device.api.scope) cleanup(this.ctx.cacheDir,this.device.api.scope).catch(()=>{})
    if (!this.device.api.base) {this.page=3;return}
    const api=this.device.api
    try {
      const settings=await api.get('/settings')
      const caps=await api.get('/capabilities?platform=native')
      const bots=await api.list('/companions')
      if (api!==this.device.api) return
      this.prefs=settings
      this.caps=caps
      this.bots=bots
      const index=Number(this.store.get('map','0'))
      const src=mapBase(index,obj(caps['maps']))
      this.mapIndex=src && src===this.store.get('mapBase')?index:0
      this.loaded=true
      schedule(true,this.store).catch(()=>{})
      this.showFeed()
      this.sync()
      this.receive()
    } catch (e) { if (api===this.device.api) this.error=message(e as Error) }
  }
  private change(api: Api): void {
    this.paths.clear(false)
    this.layer=''
    this.device.calendars.stop()
    this.device.api.close()
    this.device=new Device(this.ctx,this.store,api)
    this.generation++
    if (!api.base) { this.inbox='';schedule(false,this.store).catch(()=>{}) }
    this.page=0
    this.loaded=false
    this.caps={}
    this.bots=[]
    this.start()
  }
  private pushSettings(name: string): void {
    const routes=this.paths.getAllPathName()
    if (routes[routes.length-1]!==name) this.paths.pushPathByName(name,undefined,this.store.enabled('motion'))
  }
  private settingsBack(): void {
    if (this.paths.size()>0) this.paths.pop(this.store.enabled('motion'))
    else this.page=0
  }
  onBackPress(): boolean {
    if (this.paths.size()>0) { this.settingsBack();return true }
    if (this.layer) { AppStorage.setOrCreate('backCount',(AppStorage.get<number>('backCount')||0)+1);return true }
    if (!this.device.api.base) return false
    if (this.page===3) { this.settingsBack();return true }
    if (this.page!==0) { this.page=0;return true }
    return false
  }
  private nav(i: number): boolean {
    const feedback=this.page!==i && this.store.enabled('motion')
    this.paths.clear(false)
    this.page=i
    return feedback
  }
  @Builder
  tab(icon: Resource, title: string, index: number) {
    TabItem({icon:icon,title:title,selected:this.page===index,wide:this.wide,select:()=>this.nav(index)})
  }
  @Builder
  tabs() {
    this.tab($r('sys.symbol.message'),'聊天',0)
    this.tab($r('sys.symbol.leaf'),'记忆',1)
    this.tab($r('sys.symbol.calendar'),'日程',2)
    this.tab($r('sys.symbol.person'),'我的',3)
  }
  @Builder
  destination(name: string, param: object) {
    NavDestination() {
      Settings({device:this.device,route:name,maps:obj(this.caps['maps']),navigate:to=>this.pushSettings(to),
        changed:api=>this.change(api),back:()=>this.settingsBack()})
    }.hideTitleBar(true).backgroundColor(canvas)
    .onBackPressed(()=>{this.settingsBack();return true})
  }
  @Builder
  view() {
    if (this.loaded) {
      Chat({device:this.device,prefs:this.prefs,caps:this.caps,initialBots:this.bots,layer:$layer,inbox:$inbox,
        onChat:()=>this.page===0 && this.paths.size()===0 && !this.layer,
        settings:(route:string)=>this.pushSettings(route)})
        .visibility(this.page===0?Visibility.Visible:Visibility.None)
    }
    if (this.page===3) {
      Settings({device:this.device,route:this.loaded?'home':'connect',userName:str(this.prefs,'user_name'),maps:obj(this.caps['maps']),
        navigate:to=>this.pushSettings(to),changed:api=>this.change(api),back:()=>this.settingsBack()})
    } else if (!this.loaded) {
      Column({space:18}) {
        if (!this.error) {LoadingProgress().width(40).color(accent)}
        else {
          Text(this.error).fontColor(ink)
          Action({title:'重新连接',strong:true,press:()=>this.start()})
          Action({title:'修改服务地址',press:()=>{this.page=3}})
        }
      }.padding(28)
    } else if (this.page===1) { Records({device:this.device,memory:true}) }
    else if (this.page===2) { Records({device:this.device}) }
  }
  build() {
    Row() {
      if (this.loaded && this.wide && !this.layer) {
        Column({space:18}) { this.tabs() }.width(88).height('100%').justifyContent(FlexAlign.Center)
      }
      Column() {
        Stack() {
          ForEach([this.generation],(version:number)=>{
            Navigation(this.paths) {
              Stack() { this.view() }.width('100%').height('100%')
            }.mode(NavigationMode.Stack).hideTitleBar(true).hideToolBar(true)
            .navDestination(this.destination).width('100%').height('100%')
          },(version:number)=>String(version))
        }.width('100%').constraintSize({maxWidth:this.layer?5000:780}).layoutWeight(1)
        if (this.loaded && !this.wide && !this.layer) {
          Row() { this.tabs() }.width('100%').alignItems(VerticalAlign.Center).justifyContent(FlexAlign.SpaceBetween)
            .padding({left:12,right:12,top:6,bottom:8})
        }
      }.layoutWeight(1).height('100%')
    }.width('100%').height('100%').backgroundColor(canvas)
    .onAreaChange((_,area)=>this.wide=Number(area.width)>=600)
  }
}
