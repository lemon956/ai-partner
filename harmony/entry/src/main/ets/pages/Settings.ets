import { colorsFor } from './Theme'
import { Device, names } from '../core/Device'
import { Obj, rows, str, obj, id, cleanBase } from '../core/Wire'
import { Api, message } from '../core/Api'
import { Recorder, Speaker } from '../core/Audio'
import { copy, save, pick, read, jpegData } from '../core/Media'
import { mapBase, mapCredit, sources } from '../core/MapMath'
import { BackTitle, Action, OptionRow, Segments, toast, confirm, failure, danger } from './Kit'
import { hasPortrait } from '../core/Portrait'
import { PortraitEditor } from './Portrait'
import { Usage } from './Usage'
import { companionDayText } from '../core/ProfileSummary'
import { gutter, headerHeight, barPadding, panelStyle, choose } from './Kit'

const titles: Record<string,string>={'home':'个人主页','more':'更多','connect':'个人服务','privacy':'隐私设置','voice':'通话设置','portrait':'通话形象','app':'应用设置',
  'maps':'地图来源','calendar':'日历管理','diagnose':'功能状态','usage':'用量与费用','clock':'闹钟和倒计时'}
const statusNames: Record<string,string>={'disabled':'应用内已关闭','denied':'等待系统授权','granted':'已允许','unavailable':'暂不可用'}

@Component
export struct Settings {
  @StorageLink('skyTheme') skyTheme: boolean=false
  @StorageLink('skyScenery') skyScenery: boolean=true
  device: Device=AppStorage.get<Device>('device')!
  maps: Obj={}
  route: string='home'
  @Link identity: Obj
  @State editingName: boolean=false
  @State serviceEditor: boolean=false
  @State services: Obj[]=[]
  @State serviceLabel: string=''
  @State originalBase: string=''
  private mounted: boolean=false
  @State nameDraft: string=''
  @State pendingAvatar: string=''
  @State profile: Obj={}
  navigate: (page:string)=>void=()=>{}
  @StorageLink('activeApp') @Watch('observeApp') active: boolean=true
  @StorageLink('mapIndex') mapIndex: number=0
  @StorageLink('font') font: number=16
  changed: (api:Api)=>void=()=>{}
  back: ()=>void=()=>{}
  @State address: string=''
  @State token: string=''
  @State mode: number=0
  @State busy: boolean=false
  @State info: string=''
  @State permissions: Obj={}
  @State requesting: string=''
  @State prefs: Obj={}
  @State accounts: Obj[]=[]
  @State others: Obj[]=[]
  @State clocks: Obj[]=[]
  @State reports: Obj[]=[]
  @State recording: number=0
  @State calibrated: boolean=false
  @State threshold: number=0.6
  private mic: Recorder=new Recorder()
  private timer: number=-1
  aboutToAppear(): void {
    this.mounted=true
    if (this.route==='connect') this.services=this.device.store.services()
    this.address=''
    this.mode=this.address.startsWith('https:')?1:0
    this.refresh()
    this.load()
  }
  aboutToDisappear(): void { this.mounted=false;this.abort() }
  private observeApp(): void { if (!this.active) this.abort(); else this.refresh() }
  private abort(): void { this.mic.stop();clearInterval(this.timer);this.recording=0 }
  // 重新加载服务状态与资料，页面已经离开或连接改变时避免继续写入原视图。
  private refresh(): void {
    const state: Obj={}
    for (const key of Object.keys(names)) state[key]=this.device.state(key)
    this.permissions=state
    const prefs: Obj={}
    for (const k of ['autoScroll','tones','captions','barge','motion','haptics','verify']) prefs[k]=this.device.store.enabled(k,k!=='verify')
    this.prefs=prefs
    this.calibrated=!!this.device.store.secret('campplus-v1')
    this.threshold=Number(this.device.store.get('similarity','0.60'))
    this.clocks=this.device.clocks()
  }
  private async load(): Promise<void> {
    this.info=''
    this.busy=true
    try {
      if (this.route==='home') {
        this.profile=await this.device.api.get('/me')
        this.identity={user_name:str(this.profile,'user_name'),user_avatar:str(this.profile,'user_avatar')}
      }
      if (this.route==='diagnose') this.reports=rows((await this.device.api.get('/capabilities/diagnose','POST',{platform:'native'}))['reports'])
      if (this.route==='calendar') {
        if (this.device.allowed('calendar')) this.accounts=await this.device.calendars.accounts()
        this.others=await this.device.api.list('/devices')
      }
    } catch (e) { this.info=message(e as Error) }
    finally { this.busy=false }
  }
  private go(page: string): void { this.navigate(page) }
  private editService(item: Obj): void {
    this.address=str(item,'base')
    this.originalBase=this.address
    this.serviceLabel=str(item,'label')
    this.mode=this.address.startsWith('https:')?1:0
    this.info=''
    this.token=''
    this.serviceEditor=true
  }
  // 切换已保存的服务前先核对认证状态，成功后通知上层重新装载该服务的个人数据。
  private async useService(item: Obj): Promise<void> {
    if (this.busy) return
    this.busy=true
    this.info=''
    try {
      const api=await this.device.store.select(str(item,'base'),()=>this.mounted)
      if (!this.mounted) return
      if (api) this.changed(api)
      else {this.editService(item);this.info='请重新验证此服务'}
    } catch(e) {this.info='未切换服务。'+message(e as Error)}
    finally {this.busy=false}
  }
  private async serviceMenu(item: Obj): Promise<void> {
    const base=str(item,'base')
    const active=base===this.device.api.base
    const actions=['编辑服务','复制管理后台地址',active?'退出登录':'移除本机配置']
    if (!active) actions.unshift('切换到此服务')
    const selection=await choose(base,actions)
    if (selection<0 || !this.mounted) return
    const action=actions[selection]
    if (action==='编辑服务') this.editService(item)
    else if (action==='切换到此服务') this.useService(item)
    else if (action==='退出登录') this.logout()
    else if (action==='复制管理后台地址') {copy(base+'/admin/');toast('已复制')}
    else if (await confirm('移除这项服务？','只删除本机保存的地址和登录信息。服务器上的数据会保留。','移除')) {
      try {
        this.device.store.forget(base)
        this.services=this.device.store.services()
        this.address='';this.serviceLabel='';this.token='';this.originalBase='';this.info=''
      } catch (e) {failure(e as Error)}
    }
  }
  private async connect(test: boolean): Promise<void> {
    if (this.busy) return
    this.busy=true
    this.info=''
    try {
      const base=cleanBase(this.address)
      if (this.mode===1 && !base.startsWith('https://')) throw new Error('请填写完整的 HTTPS 地址')
      if (test) {
        const temp=new Api(base)
        try { await temp.get('/health'); this.info='网络可达，可以连接' }
        finally { temp.close() }
        return
      }
      if (!this.token.trim() && base===this.originalBase) {
        this.device.store.renameService(base,this.serviceLabel)
        this.services=this.device.store.services()
        this.serviceEditor=false
        return
      }
      if (base.startsWith('http://') && !(await confirm('使用明文 HTTP 连接？','仅建议用于可信局域网。令牌、消息和语音会通过明文连接传输。\n'+base,'连接'))) return
      const editor=this.serviceEditor
      const api=await this.device.store.login(base,this.token.trim(),this.serviceLabel,()=>this.mounted && this.serviceEditor===editor)
      this.token=''
      this.serviceEditor=false
      this.changed(api)
    } catch (e) { this.info=message(e as Error) }
    finally { this.busy=false }
  }
  private async logout(): Promise<void> {
    if (!await confirm('退出这台设备？','将撤销本机的登录，保留服务地址。','退出')) return
    try {
      await this.device.api.get('/auth/session','DELETE')
      this.device.store.signOut()
      this.changed(new Api())
    } catch(e) { failure(e as Error) }
  }
  // 通过统一设备权限模块处理授权，返回时重新读取系统实际状态。
  private async permission(key: string, on: boolean): Promise<void> {
    if (this.requesting || this.permissions[key]==='unavailable') return
    this.requesting=key
    try { await this.device.grant(key,on) } catch (e) { failure(e as Error) }
    finally { this.refresh(); this.requesting='' }
  }
  // 校准本人声音时独占本轮录音，成功后保存本机特征，取消或离开时释放录音资源。
  private async enroll(): Promise<void> {
    if (this.recording) { this.abort(); return }
    try {
      if (!this.device.allowed('microphone')) await this.device.grant('microphone')
      if (!this.active) return
      this.recording=8
      await this.mic.start(()=>{},reason=>{
        const pcm=this.mic.stop()
        this.abort()
        if (reason) { toast(reason);return }
        const voice=new Speaker(this.device.ctx,this.device.store)
        try { voice.enroll(pcm);this.refresh();toast('已保存本机声纹') }
        catch (e) { failure(e as Error) }
        finally { pcm.fill(0);voice.clear() }
      },8)
      if (this.recording) this.timer=setInterval(()=>this.recording=Math.max(1,this.recording-1),1000)
    } catch(e) { this.abort();failure(e as Error) }
  }
  private async calendar(c: Obj, makeDefault: boolean): Promise<void> {
    let chosen=this.accounts.filter(o=>o['selected'] && id(o)!==id(c)).sort((a,b)=>Number(!!b['default'])-Number(!!a['default'])).map(o=>id(o))
    if (makeDefault) chosen.unshift(id(c))
    else if (!c['selected']) chosen.push(id(c))
    if (!chosen.length) { toast('关闭全部日历请在隐私设置操作');return }
    if (!c['selected'] && !await confirm('同步这份日历？','所选日历的日程将同步至当前个人后端。')) return
    await this.device.calendars.configure(chosen)
    await this.load()
    await this.device.calendars.tick(true)
  }
  @Builder
  toggle(title: string, name: string, privacy: boolean=false) {
    Row({space:16}) {
      Column({space:4}) {
        Text(title).fontSize(17).fontColor(colorsFor(this.skyTheme).ink)
        if (privacy) {
          Text(this.requesting===name?'正在确认…':statusNames[str(this.permissions,name)]).fontColor(colorsFor(this.skyTheme).muted).fontSize(13)
        }
      }.layoutWeight(1).alignItems(HorizontalAlign.Start)
      // Give the native track its own colors. A background on Toggle paints its rectangular bounds.
      Stack() {
        if (privacy && this.requesting===name) {
          LoadingProgress().width(22).height(22).color(colorsFor(this.skyTheme).accent).accessibilityText(title+'，正在确认')
        } else {
          Toggle({type:ToggleType.Switch,isOn:privacy?this.permissions[name]==='granted':(name==='appearance.scenery'?this.skyScenery:!!this.prefs[name])})
            .id('switch-'+name)
            .width(48).height(28).selectedColor(colorsFor(this.skyTheme).accent)
            .switchStyle({trackBorderRadius:14,pointRadius:11,pointColor:colorsFor(this.skyTheme).paper,unselectedColor:$r('app.color.switch_off')})
            .responseRegion({x:-4,y:-10,width:56,height:48})
            .enabled(!privacy || (!this.requesting && this.permissions[name]!=='unavailable'))
            .accessibilityText(title)
            .onChange(value=>{
              if (privacy) this.permission(name,value)
              else if (name==='appearance.scenery') {
                this.device.store.put(name,value?'1':'0')
                this.skyScenery=value
              } else { this.device.store.put(name,value?'1':'0'); this.refresh() }
            })
        }
      }.width(56).height(48)
    }.width('100%').alignItems(VerticalAlign.Center).constraintSize({minHeight:56}).padding({top:4,bottom:4})
  }
  // 选择头像后先准备适合上传的图片，再提交到后端，后台与其他设备通过个人资料读取。
  private async chooseAvatar(): Promise<void> {
    if (this.busy) return
    if (!this.device.allowed('photos')) {
      if (await confirm('照片与视频已关闭','请在隐私设置中允许选取照片。','打开隐私设置')) this.go('privacy')
      return
    }
    this.busy=true
    try {
      const uris=await pick(this.device.ctx,'avatar')
      if (!uris.length || !this.device.allowed('photos')) return
      this.pendingAvatar=await jpegData(await read(uris[0],24*1024*1024),true)
    } catch (e) { failure(e as Error) }
    finally { this.busy=false }
  }
  // 名称和头像共用资料更新入口，返回后同步当前显示和本机缓存。
  private async saveProfile(patch: Obj): Promise<void> {
    if (this.busy) return
    if (patch['user_avatar'] && !this.device.allowed('photos')) {
      this.pendingAvatar=''
      toast('请先在隐私设置中允许选取照片')
      return
    }
    this.busy=true
    try {
      this.identity=await this.device.api.get('/me/profile','PATCH',patch)
      this.editingName=false
      this.pendingAvatar=''
      this.info=''
      toast('个人资料已更新')
    } catch (e) {
      failure(e as Error)
      try { this.identity=await this.device.api.get('/me/profile') } catch (_) { /* retain edits */ }
    } finally { this.busy=false }
  }
  private rename(): void {
    const name=this.nameDraft.trim()
    if (!name || Array.from(name).length>48) { toast('请输入 1 到 48 个字符');return }
    if (name===str(this.identity,'user_name')) { this.editingName=false;return }
    this.saveProfile({user_name:name,previous_name:str(this.identity,'user_name')})
  }
  private displayName(): string { return str(this.identity,'user_name').trim() || '栖伴用户' }
  private since(): string {
    return companionDayText(str(this.profile,'first_chat_at'))
  }
  @Builder
  stat(title: string, key: string) {
    Column({space:4}) {
      Text(str(this.profile,key,'—')).fontColor(colorsFor(this.skyTheme).ink).fontWeight(FontWeight.Medium).fontSize(22)
        .maxLines(1).minFontSize(14).maxFontSize(22).textAlign(TextAlign.Center)
      Text(title).fontColor(colorsFor(this.skyTheme).muted).fontSize(13).textAlign(TextAlign.Center)
    }.layoutWeight(1).alignItems(HorizontalAlign.Center).accessibilityGroup(true)
  }
  @Builder
  groupName(title: string) {
    Text(title).fontSize(13).fontColor(colorsFor(this.skyTheme).muted).fontWeight(FontWeight.Medium).margin({top:14})
  }
  @Builder
  profileAction(symbol: Resource, title: string, description: string, action: ()=>void) {
    Button({type:ButtonType.Normal}) {
      Column({space:7}) {
        Stack() {
          SymbolGlyph(symbol).fontSize(21).fontColor([colorsFor(this.skyTheme).ink])
        }.width(46).height(46).borderRadius(18).backgroundColor(colorsFor(this.skyTheme).controlSurface)
        Text(title).fontSize(13).fontColor(colorsFor(this.skyTheme).ink).textAlign(TextAlign.Center)
      }.width('100%')
    }.layoutWeight(1).padding({top:8,bottom:8}).borderRadius(18).backgroundColor(Color.Transparent)
      .accessibilityText(description).onClick(action)
  }
  @Builder
  nameEditor() {
    Column({space:16}) {
      Text('修改名称').fontSize(19).fontWeight(FontWeight.Medium).fontColor(colorsFor(this.skyTheme).ink)
      TextInput({text:this.nameDraft,placeholder:'默认称呼'}).defaultFocus(true)
        .onChange(value=>{this.nameDraft=value}).height(52).fontColor(colorsFor(this.skyTheme).ink)
        .backgroundColor(colorsFor(this.skyTheme).controlSurface).onSubmit(()=>this.rename())
      Text('最多 48 个字符。未设置专属称呼的机器人将使用这个名称。').fontSize(13).fontColor(colorsFor(this.skyTheme).muted)
      Row({space:12}) {
        Action({title:'取消',press:()=>{this.editingName=false}})
        Action({title:'保存名称',strong:true,press:()=>this.rename()})
      }.enabled(!this.busy)
    }.width('100%').padding(24).backgroundColor(colorsFor(this.skyTheme).paper)
  }
  private async restoreAvatar(): Promise<void> {
    if (str(this.identity,'user_avatar') && !this.busy && await confirm('恢复默认头像？','将移除照片，使用名称首字作为头像。')) {
      this.saveProfile({user_avatar:''})
    }
  }
  private async exportData(): Promise<void> {
    if (await confirm('导出个人数据？','文件包含私人对话和记忆，请妥善保存。')) {
      try { await save(this.device.ctx,'栖伴.json',await this.device.api.raw('/export')) } catch (e) { failure(e as Error) }
    }
  }
  @Builder
  home() {
    Row({space:12}) {
      // 相机只提示头像可修改，手势统一由外层处理，长按头像仍能恢复默认。
      Stack({alignContent:Alignment.BottomEnd}) {
        Stack() {
          if (str(this.identity,'user_avatar')) {
            Image('data:image/jpeg;base64,'+str(this.identity,'user_avatar')).width(64).height(64).objectFit(ImageFit.Cover).borderRadius(32)
          } else if (str(this.identity,'user_name').trim()) {
            Text(Array.from(this.displayName())[0]).fontSize(27).fontColor(colorsFor(this.skyTheme).accent).fontWeight(FontWeight.Medium)
          } else { SymbolGlyph($r('sys.symbol.person')).fontSize(28).fontColor([colorsFor(this.skyTheme).accent]) }
        }.width(64).height(64).borderRadius(32).backgroundColor(colorsFor(this.skyTheme).tint)
          .margin({bottom:4,right:4})
        Stack() {
          SymbolGlyph($r('sys.symbol.camera')).fontSize(14).fontColor([colorsFor(this.skyTheme).canvas])
        }.width(26).height(26).borderRadius(13).backgroundColor(colorsFor(this.skyTheme).primaryAction)
          .border({width:2,color:colorsFor(this.skyTheme).canvas}).hitTestBehavior(HitTestMode.None).accessibilityLevel('no-hide-descendants')
      }.width(68).height(68).accessibilityGroup(true)
        .accessibilityText(str(this.identity,'user_avatar')?'更换头像，长按恢复默认头像':'更换头像')
        .gesture(GestureGroup(GestureMode.Exclusive,
          LongPressGesture().onAction(()=>this.restoreAvatar()),
          TapGesture().onAction(()=>this.chooseAvatar())))
      Column({space:6}) {
        Flex({alignItems:ItemAlign.Center}) {
          Text(this.displayName()).fontSize(23).fontWeight(FontWeight.Bold).fontColor(colorsFor(this.skyTheme).ink)
            .maxLines(2).textOverflow({overflow:TextOverflow.Ellipsis}).flexShrink(1)
          SymbolGlyph($r('sys.symbol.pencil_line')).fontSize(17).fontColor([colorsFor(this.skyTheme).muted])
            .margin({left:8}).flexShrink(0).accessibilityLevel('no')
        }.width('100%').height('auto')
        if (this.since()) {
          Text(this.since()).fontSize(14).fontColor(colorsFor(this.skyTheme).muted)
        }
      }.layoutWeight(1).constraintSize({minHeight:56}).alignItems(HorizontalAlign.Start).justifyContent(FlexAlign.Center)
        .accessibilityGroup(true).accessibilityText('修改名称，'+this.displayName()+(this.since()?'，'+this.since():''))
        .onClick(()=>{if(!this.busy && !this.pendingAvatar){this.nameDraft=str(this.identity,'user_name');this.editingName=true}})
        .bindSheet($$this.editingName,this.nameEditor(),panelStyle())
    }.width('100%').alignItems(VerticalAlign.Center).padding({top:12,bottom:10})
    if (this.profile['messages']!==undefined) {
      Row() {
        this.stat('发出消息','messages')
        this.stat('长期记忆','memories')
        this.stat('接通电话','calls')
      }.width('100%').alignItems(VerticalAlign.Top).padding({top:14,bottom:14}).borderRadius(24).backgroundColor(colorsFor(this.skyTheme).paper)
    }
    if (this.busy) {
      LoadingProgress().width(36)
    } else if (this.pendingAvatar) {
      Image('data:image/jpeg;base64,'+this.pendingAvatar).width(144).height(144).objectFit(ImageFit.Cover).borderRadius(72)
      Row({space:12}) {
        Action({title:'取消',press:()=>{this.pendingAvatar=''}})
        Action({title:'使用这张头像',strong:true,press:()=>this.saveProfile({user_avatar:this.pendingAvatar})})
      }
    }
    if (this.info) {
      Action({title:'重新读取个人资料',press:()=>this.load()})
    }
    Row({space:8}) {
      this.profileAction($r('sys.symbol.externaldrive'),'个人服务','连接个人服务',()=>this.go('connect'))
      this.profileAction($r('sys.symbol.checkmark_circle'),'功能状态','功能状态',()=>this.go('diagnose'))
      this.profileAction($r('sys.symbol.square_and_arrow_down'),'导出数据','导出个人数据',()=>this.exportData())
    }.width('100%').alignItems(VerticalAlign.Top)
    Divider().color(colorsFor(this.skyTheme).line).margin({top:6,bottom:10})
    Text('用量与费用').fontSize(19).fontWeight(FontWeight.Bold).fontColor(colorsFor(this.skyTheme).ink)
    Usage({device:this.device})
  }
  @Builder
  more() {
    OptionRow({title:'记忆',press:()=>this.go('memory')})
    OptionRow({title:'日程',press:()=>this.go('agenda')})
    Divider().color(colorsFor(this.skyTheme).line)
    this.groupName('偏好与权限')
    OptionRow({title:'应用设置',detail:'外观、聊天显示、地图与日历',press:()=>this.go('app')})
    OptionRow({title:'通话设置',detail:'声纹、插话与字幕',press:()=>this.go('voice')})
    OptionRow({title:'隐私设置',press:()=>this.go('privacy')})
    Text('栖伴  ·  HarmonyOS  0.8.12').fontSize(13).fontColor(colorsFor(this.skyTheme).muted).width('100%').textAlign(TextAlign.Center).margin({top:24})
  }
  @Builder
  servicesList() {
    if (this.device.api.base) {
      this.groupName('当前使用')
      ForEach(this.services.filter(item=>str(item,'base')===this.device.api.base),(item:Obj)=>{
        OptionRow({title:str(item,'label')||str(item,'base'),detail:str(item,'label')?str(item,'base'):'已连接',
          marked:true,press:()=>this.serviceMenu(item)})
      })
    }
    if (this.services.some(item=>str(item,'base')!==this.device.api.base)) {
      this.groupName('已保存的服务')
      ForEach(this.services.filter(item=>str(item,'base')!==this.device.api.base),(item:Obj)=>{
        OptionRow({title:str(item,'label')||str(item,'base'),detail:str(item,'label')?str(item,'base'):'',
          press:()=>this.serviceMenu(item)})
        Divider().color(colorsFor(this.skyTheme).line)
      })
    }
    Button('添加服务').height(50).width('100%').fontColor(colorsFor(this.skyTheme).paper).enabled(!this.busy)
      .backgroundColor(colorsFor(this.skyTheme).primaryAction).onClick(()=>this.editService({}))
      .bindSheet($$this.serviceEditor,this.serviceForm(),panelStyle())
  }
  @Builder
  serviceForm() {
    Scroll() {
      Column({space:14}) {
        this.connection()
        if (this.info) {Text(this.info).fontColor(colorsFor(this.skyTheme).ink)}
        Action({title:'取消',press:()=>{this.serviceEditor=false;this.token='';this.info=''}})
      }.width('100%').padding(22)
    }.backgroundColor(colorsFor(this.skyTheme).paper)
  }
  @Builder
  connection() {
    Column({space:16}) {
      Text(this.originalBase?'编辑服务':'添加服务').fontSize(22).fontColor(colorsFor(this.skyTheme).ink).fontWeight(FontWeight.Bold)
      TextInput({placeholder:'服务名称（选填）',text:this.serviceLabel})
        .height(52).backgroundColor(colorsFor(this.skyTheme).controlSurface).onChange(t=>this.serviceLabel=t)
      Segments({labels:['局域网 / IP 与端口','HTTPS'],selected:this.mode,pick:i=>{this.mode=i;this.info=''}})
      TextInput({placeholder:this.mode?'https://example.com':'局域网地址:端口',text:this.address})
        .height(54).backgroundColor(colorsFor(this.skyTheme).controlSurface).onChange(t=>{this.address=t;this.token=''})
      TextInput({placeholder:this.originalBase?'重新验证时填写个人访问令牌':'个人访问令牌',text:this.token}).type(InputType.Password).height(54).backgroundColor(colorsFor(this.skyTheme).controlSurface)
        .onChange(t=>this.token=t)
      if (this.originalBase && this.address!==this.originalBase) {
        Text('修改地址会另存为新服务，需要重新验证。').fontSize(13).fontColor(colorsFor(this.skyTheme).muted)
      }
      Button(this.originalBase && this.address===this.originalBase && !this.token?'保存名称':'验证并连接').height(50).width('100%').backgroundColor(colorsFor(this.skyTheme).primaryAction).fontColor(colorsFor(this.skyTheme).paper).onClick(()=>this.connect(false))
      Action({title:'测试网络连接',press:()=>this.connect(true)})
    }.width('100%').enabled(!this.busy).padding({top:24})
  }
  @Builder
  voice() {
    if(hasPortrait(this.device)) {
      OptionRow({title:'通话形象',detail:'半身预览与本机适配建议',press:()=>this.go('portrait')})
    }
    this.toggle('接通提示音','tones')
    this.toggle('实时字幕','captions')
    this.toggle('允许插话','barge')
    Divider()
    Text('本人声音校准').fontColor(colorsFor(this.skyTheme).ink).fontSize(20).fontWeight(FontWeight.Medium)
    Text('找一个安静的地方，连续说话 8 秒。特征只保存在这台设备，用来减少旁人打断回复。').fontColor(colorsFor(this.skyTheme).muted).fontSize(15)
    Action({title:this.recording?'取消录音 · 还剩 '+this.recording+' 秒':this.calibrated?'重新校准':'开始校准',strong:true,press:()=>this.enroll()})
    if (this.calibrated) {
      this.toggle('仅允许本人插话','verify')
      Text('匹配阈值 '+this.threshold.toFixed(2)).fontColor(colorsFor(this.skyTheme).muted)
      Slider({value:this.threshold,min:0.4,max:0.85,step:0.01}).onChange((v,m)=>{
        this.threshold=v
        if (m===SliderChangeMode.End || m===SliderChangeMode.Click) this.device.store.put('similarity',String(v))
      })
      Action({title:'删除本机声纹',destructive:true,press:async()=>{
        if (await confirm('删除声纹？','删除后会关闭本人插话验证。','删除')) {
          this.device.store.protect('campplus-v1','')
          this.device.store.put('verify','0')
          this.refresh()
        }
      }})
    }
  }
  @Builder
  calendarSettings() {
    if (!this.device.allowed('calendar')) {
      Action({title:'连接本机日历',press:async()=>{await this.permission('calendar',true);this.load()}})
    }
    ForEach(this.accounts,(c:Obj)=>{
      Row() {
        Column() {
          Text(str(c,'name')).fontColor(colorsFor(this.skyTheme).ink)
          if (c['default']) { Text('默认日历').fontSize(13).fontColor(colorsFor(this.skyTheme).accent) }
        }.layoutWeight(1).alignItems(HorizontalAlign.Start)
        if (!c['default']) { Action({title:'设为默认',press:()=>this.calendar(c,true).catch(failure)}) }
        Action({title:c['selected']?'断开':'连接',press:()=>this.calendar(c,false).catch(failure)})
      }
    })
    Text('已登记的设备').fontSize(14).fontColor(colorsFor(this.skyTheme).muted)
    ForEach(this.others,(dev:Obj)=>{
      Text(str(dev,'name')+' · '+rows(dev['calendars']).length+' 份日历').fontColor(colorsFor(this.skyTheme).ink)
    })
  }
  build() {
    Column() {
      if (this.device.api.base) {
        BackTitle({title:titles[this.route],label:(this.route==='home'||this.route==='more')?'返回聊天':'返回',back:()=>{this.abort();this.info='';this.back()}})
      } else {
        Row() {
          Text(titles[this.route]).fontSize(26).fontColor(colorsFor(this.skyTheme).ink).fontWeight(FontWeight.Bold).layoutWeight(1)
        }.width('100%').alignItems(VerticalAlign.Center).constraintSize({minHeight:headerHeight})
      }
      Scroll() {
        Column({space:10}) {
          if (this.route==='connect') {
            if (this.services.length) { this.servicesList() } else { this.connection() }
          }
          else if (this.route==='home') { this.home() }
          else if (this.route==='more') { this.more() }
          else if (this.route==='usage') { Usage({device:this.device}) }
          else if (this.route==='portrait') { PortraitEditor({device:this.device,back:this.back}) }
          else if (this.route==='voice') { this.voice() }
          else if (this.route==='privacy') {
            Text('开关控制栖伴的使用范围。撤销系统授权请前往系统设置。').fontColor(colorsFor(this.skyTheme).muted).fontSize(14)
            if (this.calibrated) {this.toggle('允许使用本人声纹','verify')}
            ForEach(Object.keys(names),(key:string)=>{ this.toggle(names[key],key,true) })
            Action({title:'打开系统设置',press:()=>this.device.settings('app_permissions').catch(failure)})
          } else if (this.route==='app') {
            Text('外观 · 仅本机').fontColor(colorsFor(this.skyTheme).muted)
            Segments({labels:['炭黑','晴空与草地'],selected:this.skyTheme?1:0,pick:i=>{
              this.device.store.put('appearance.theme',i===1?'sky':'charcoal')
              this.skyTheme=i===1
            }})
            if (this.skyTheme) { this.toggle('云景与草地背景','appearance.scenery') }
            Text('聊天字号  '+this.font).fontColor(colorsFor(this.skyTheme).muted)
            Slider({value:this.font,min:14,max:24,step:2}).onChange(v=>{this.font=v;this.device.store.put('font',String(v))})
            this.toggle('自动跟随回复','autoScroll')
            this.toggle('界面动画','motion')
            this.toggle('触感反馈','haptics')
            OptionRow({title:'地图来源',detail:sources[this.mapIndex],press:()=>this.go('maps')})
            OptionRow({title:'日历管理',press:()=>this.go('calendar')})
            OptionRow({title:'闹钟和倒计时',press:()=>this.go('clock')})
          } else if (this.route==='maps') {
            ForEach(sources,(name:string,i:number)=>{
              OptionRow({title:(i===this.mapIndex?'✓   ':'')+name,detail:mapBase(i,this.maps)?mapCredit(i,this.maps):'请先在管理后台配置',
                press:()=>{
                  if (mapBase(i,this.maps)) { this.mapIndex=i;this.device.store.put('map',String(i));this.device.store.put('mapBase',mapBase(i,this.maps));this.back() }
                  else toast('此图源未配置')
                }})
            })
            Text('OpenMaps.fr 和 EOX 图层仅供符合其条款的非商业使用。').fontSize(13).fontColor(colorsFor(this.skyTheme).muted)
          } else if (this.route==='calendar') { this.calendarSettings() }
          else if (this.route==='clock') {
            if (!this.clocks.length) { Text('尚未设置系统代理闹钟或倒计时').fontColor(colorsFor(this.skyTheme).muted) }
            ForEach(this.clocks,(item:Obj)=>{
              OptionRow({title:str(item,'title'),detail:str(item,'detail')+' · 点击取消',press:async()=>{
                if(await confirm('取消这项计时？',str(item,'title'))) {
                  try { await this.device.cancelClock(id(item));this.refresh() } catch(e) {failure(e as Error)}
                }
              }})
            })
          } else if (this.route==='diagnose') {
            OptionRow({title:'本机权限',press:()=>this.go('privacy')})
            ForEach(this.reports,(r:Obj)=>{
              Text(str(r,'name')).fontColor(colorsFor(this.skyTheme).ink).fontWeight(FontWeight.Medium)
              Text(str(r,'summary')).fontColor(colorsFor(this.skyTheme).muted)
              ForEach((r['steps']||[]) as string[],(s:string)=>{Text(s).fontColor(colorsFor(this.skyTheme).muted).fontSize(14)})
              Divider()
            })
            Action({title:'打开管理后台',press:()=>this.device.ctx.openLink(this.device.api.base+'/admin/').catch(failure)})
          }
          if (this.busy && this.route!=='home') { LoadingProgress().width(36) }
          if (this.info) { Text(this.info).fontColor(colorsFor(this.skyTheme).ink).fontSize(15) }
        }.alignItems(HorizontalAlign.Start).width('100%').padding({bottom:32})
      }.layoutWeight(1).align(Alignment.TopStart)
    }.width('100%').height('100%').padding({left:gutter,right:gutter,top:barPadding})
  }
}
