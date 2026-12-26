import { colorsFor } from './Theme'
import { cleanup } from '../core/Drafts'
import { notices, schedule } from '../core/Sync'
import { common } from '@kit.AbilityKit'
import { Api, Store, message } from '../core/Api'
import { Device } from '../core/Device'
import { Obj, obj, str } from '../core/Wire'
import { mapBase } from '../core/MapMath'
import { attachUI, Action, confirm, toast } from './Kit'
import { Settings } from './Settings'
import { Records } from './Records'
import { Chat } from './Chat'

@Entry
@Component
struct Index {
  @StorageLink('skyTheme') skyTheme: boolean=false
  @StorageLink('skyScenery') skyScenery: boolean=true
  private ctx=this.getUIContext().getHostContext() as common.UIAbilityContext
  private store: Store=new Store(this.ctx)
  private device: Device=new Device(this.ctx,this.store,this.store.restore())
  private lastNotice: number=0
  @StorageLink('showNotices') @Watch('showFeed') feed: boolean=false
  private timer: number=-1
  @State editingConnection: boolean=false
  private paths: NavPathStack=new NavPathStack()
  @State loaded: boolean=false
  @State error: string=''
  @State caps: Obj={}
  @State prefs: Obj={}
  @State identity: Obj={}
  @State bots: Obj[]=[]
  @State layer: string=''
  @State generation: number=0
  @StorageLink('activeApp') @Watch('foreground') active: boolean=true
  @StorageLink('inbox') @Watch('receive') inbox: string=''
  @StorageLink('expiredBase') @Watch('expired') expiredBase: string=''
  @StorageLink('font') font: number=16
  @StorageLink('mapIndex') mapIndex: number=0
  // 首页统一创建客户端依赖，恢复连接后再决定进入聊天还是服务配置。
  aboutToAppear(): void {
    attachUI(this.getUIContext())
    this.skyTheme=this.store.get('appearance.theme')==='sky'
    this.skyScenery=this.store.enabled('appearance.scenery')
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
    if (!this.loaded || !this.feed || this.layer) return
    const routes=this.paths.getAllPathName()
    if (routes[routes.length-1]!=='agenda') {
      this.paths.clear(false)
      this.openPage('agenda')
    }
  }
  // 前台同步集中更新设备侧数据，避免各个子页面重复启动同样的定时任务。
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
    if (this.inbox && this.loaded && !this.layer) {this.paths.clear(false);this.layer='share'}
  }
  private expired(): void {
    if (this.expiredBase && this.expiredBase===this.device.api.base) {
      this.expiredBase=''
      this.store.signOut()
      this.change(new Api())
      toast('设备登录已过期，请重新连接')
    }
  }
  // 按当前服务恢复会话和页面所需资料，异步加载过程中仍可能发生退出或切换连接。
  private async start(): Promise<void> {
    this.device.ctxPrompt=(title,text)=>confirm(title,text,'继续')
    AppStorage.setOrCreate('device',this.device)
    this.error=''
    if (this.device.api.scope) cleanup(this.ctx.cacheDir,this.store.savedScopes()).catch(()=>{})
    if (!this.device.api.base) {this.editingConnection=true;return}
    const api=this.device.api
    try {
      const settings=await api.get('/settings')
      const caps=await api.get('/capabilities?platform=native')
      const bots=await api.list('/companions')
      if (api!==this.device.api) return
      this.identity={user_name:str(settings,'user_name')}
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
  // 更换个人服务时同时切换客户端数据来源，避免旧页面继续引用前一套连接。
  private change(api: Api): void {
    this.paths.clear(false)
    this.layer=''
    this.device.calendars.stop()
    this.device.api.close()
    this.device=new Device(this.ctx,this.store,api)
    this.generation++
    if (!api.base) { this.inbox='';schedule(false,this.store).catch(()=>{}) }
    this.editingConnection=false
    this.loaded=false
    this.identity={}
    this.prefs={}
    this.caps={}
    this.bots=[]
    this.start()
  }
  private openPage(name: string): void {
    const routes=this.paths.getAllPathName()
    if (routes[routes.length-1]!==name) this.paths.pushPathByName(name,undefined,this.store.enabled('motion'))
  }
  private goBack(): void {
    if (this.paths.size()>0) this.paths.pop(this.store.enabled('motion'))
    else this.editingConnection=false
  }
  // 系统返回键与页面内返回共用导航状态，优先处理当前子页面或聊天内的临时界面。
  onBackPress(): boolean {
    if (this.paths.size()>0) { this.goBack();return true }
    if (this.layer) { AppStorage.setOrCreate('backCount',(AppStorage.get<number>('backCount')||0)+1);return true }
    if (!this.device.api.base) return false
    if (this.editingConnection) { this.goBack();return true }
    return false
  }
  @Builder
  scenery() {
    if (this.skyTheme && this.skyScenery && !this.layer) {
      Image($r('app.media.qiban_sky')).width('100%').height('30%').objectFit(ImageFit.Fill)
        .hitTestBehavior(HitTestMode.None).accessibilityLevel('no')
    }
  }
  @Builder
  destination(name: string, param: object) {
    NavDestination() {
      Stack({alignContent:Alignment.Top}) {
        this.scenery()
        if (name==='memory' || name==='agenda') {
          Records({device:this.device,memory:name==='memory',back:()=>this.goBack()})
        } else {
          Settings({device:this.device,route:name,identity:$identity,maps:obj(this.caps['maps']),
            navigate:to=>this.openPage(to),changed:api=>this.change(api),back:()=>this.goBack()})
        }
      }.width('100%').height('100%')
    }.hideTitleBar(true).backgroundColor(colorsFor(this.skyTheme).canvas)
    .onBackPressed(()=>{this.goBack();return true})
  }
  @Builder
  view() {
    if (this.loaded) {
      Chat({device:this.device,prefs:this.prefs,identity:$identity,caps:this.caps,initialBots:this.bots,layer:$layer,inbox:$inbox,
        onChat:()=>this.paths.size()===0 && !this.layer,settings:(route:string)=>this.openPage(route)})
    } else if (this.editingConnection) {
      Settings({device:this.device,route:'connect',identity:$identity,changed:api=>this.change(api),back:()=>this.goBack()})
    } else {
      Column({space:18}) {
        if (!this.error) {LoadingProgress().width(40).color(colorsFor(this.skyTheme).accent)}
        else {
          Text(this.error).fontColor(colorsFor(this.skyTheme).ink)
          Action({title:'重新连接',strong:true,press:()=>this.start()})
          Action({title:'修改服务地址',press:()=>{this.editingConnection=true}})
        }
      }.padding(28)
    }
  }
  build() {
    Stack() {
      ForEach([this.generation],(version:number)=>{
        Navigation(this.paths) {
          Stack({alignContent:Alignment.Top}) {
            this.scenery()
            this.view()
          }.width('100%').height('100%')
        }.mode(NavigationMode.Stack).hideTitleBar(true).hideToolBar(true)
        .navDestination(this.destination).width('100%').constraintSize({maxWidth:this.layer?5000:780}).height('100%')
      },(version:number)=>String(version))
    }.width('100%').height('100%').backgroundColor(colorsFor(this.skyTheme).canvas)
  }
}
