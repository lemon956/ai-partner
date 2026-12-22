import { Device, names } from '../core/Device'
import { Obj, rows, str, obj, id, cleanBase } from '../core/Wire'
import { Api, message } from '../core/Api'
import { Recorder, Speaker } from '../core/Audio'
import { copy, save } from '../core/Media'
import { mapBase, mapCredit, sources } from '../core/MapMath'
import { BackTitle, Action, OptionRow, Segments, toast, confirm, failure, ink, muted, accent, tint, paper, danger } from './Kit'
import { hasPortrait } from '../core/Portrait'
import { PortraitEditor } from './Portrait'
import { Usage } from './Usage'
import { gutter, headerHeight, barPadding } from './Kit'

const titles: Record<string,string>={'home':'我的','connect':'连接个人服务','privacy':'隐私设置','voice':'通话设置','portrait':'通话形象','app':'应用设置',
  'maps':'地图来源','calendar':'日历管理','diagnose':'功能状态','usage':'用量与费用','clock':'闹钟和倒计时'}
const statusNames: Record<string,string>={'disabled':'应用内已关闭','denied':'等待系统授权','granted':'已允许','unavailable':'暂不可用'}

@Component
export struct Settings {
  device: Device=AppStorage.get<Device>('device')!
  maps: Obj={}
  route: string='home'
  userName: string=''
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
    this.address=this.device.api.base || this.device.store.get('address')
    this.mode=this.address.startsWith('https:')?1:0
    this.refresh()
    this.load()
  }
  aboutToDisappear(): void { this.abort() }
  private observeApp(): void { if (!this.active) this.abort(); else this.refresh() }
  private abort(): void { this.mic.stop();clearInterval(this.timer);this.recording=0 }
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
        try { this.profile=await this.device.api.get('/me') } catch (_) { /* Legacy servers provide only a name. */ }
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
      if (base.startsWith('http://') && !(await confirm('使用明文 HTTP 连接？','仅建议用于可信局域网。令牌、消息和语音会通过明文连接传输。\n'+base,'连接'))) return
      if (!this.token && base===this.device.api.base) { this.back();return }
      const api=await this.device.store.login(base,this.token.trim())
      this.token=''
      this.changed(api)
    } catch (e) { this.info=message(e as Error) }
    finally { this.busy=false }
  }
  private async logout(): Promise<void> {
    if (!await confirm('退出这台设备？','将撤销本机的登录，保留服务地址。','退出')) return
    try {
      await this.device.api.get('/auth/session','DELETE')
      this.device.store.protect('session','')
      this.changed(new Api())
    } catch(e) { failure(e as Error) }
  }
  private async permission(key: string, on: boolean): Promise<void> {
    if (this.requesting || this.permissions[key]==='unavailable') return
    this.requesting=key
    try { await this.device.grant(key,on) } catch (e) { failure(e as Error) }
    finally { this.refresh(); this.requesting='' }
  }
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
        Text(title).fontSize(17).fontColor(ink)
        if (privacy) {
          Text(this.requesting===name?'正在确认…':statusNames[str(this.permissions,name)]).fontColor(muted).fontSize(13)
        }
      }.layoutWeight(1).alignItems(HorizontalAlign.Start)
      // Give the native track its own colors. A background on Toggle paints its rectangular bounds.
      Stack() {
        if (privacy && this.requesting===name) {
          LoadingProgress().width(22).height(22).color(accent).accessibilityText(title+'，正在确认')
        } else {
          Toggle({type:ToggleType.Switch,isOn:privacy?this.permissions[name]==='granted':!!this.prefs[name]})
            .id('switch-'+name)
            .width(48).height(28).selectedColor(accent)
            .switchStyle({trackBorderRadius:14,pointRadius:11,pointColor:paper,unselectedColor:$r('app.color.switch_off')})
            .responseRegion({x:-4,y:-10,width:56,height:48})
            .enabled(!privacy || (!this.requesting && this.permissions[name]!=='unavailable'))
            .accessibilityText(title)
            .onChange(value=>{
              if (privacy) this.permission(name,value)
              else { this.device.store.put(name,value?'1':'0'); this.refresh() }
            })
        }
      }.width(56).height(48)
    }.width('100%').alignItems(VerticalAlign.Center).constraintSize({minHeight:56}).padding({top:4,bottom:4})
  }
  private displayName(): string { return str(this.profile,'user_name',this.userName).trim() || '栖伴用户' }
  private since(): string {
    const first=str(this.profile,'first_chat_at')
    if (!first) return '个人空间'
    const day=new Date(first)
    return '初次聊天  '+day.getFullYear()+'年'+(day.getMonth()+1)+'月'+day.getDate()+'日'
  }
  @Builder
  stat(title: string, key: string) {
    Column({space:4}) {
      Text(str(this.profile,key,'—')).fontColor(ink).fontWeight(FontWeight.Medium).fontSize(22)
        .maxLines(1).minFontSize(14).maxFontSize(22).textAlign(TextAlign.Center)
      Text(title).fontColor(muted).fontSize(13).textAlign(TextAlign.Center)
    }.layoutWeight(1).alignItems(HorizontalAlign.Center).accessibilityGroup(true)
  }
  @Builder
  groupName(title: string) {
    Text(title).fontSize(13).fontColor(muted).fontWeight(FontWeight.Medium).margin({top:14})
  }
  @Builder
  home() {
    Row({space:16}) {
      Stack() {
        if (str(this.profile,'user_name',this.userName).trim()) {
          Text(Array.from(this.displayName())[0]).fontSize(27).fontColor(accent).fontWeight(FontWeight.Medium)
        } else { SymbolGlyph($r('sys.symbol.person')).fontSize(28).fontColor([accent]) }
      }.width(64).height(64).borderRadius(32).backgroundColor(tint).accessibilityLevel('no')
      Column({space:6}) {
        Text(this.displayName()).fontSize(23).fontWeight(FontWeight.Bold).fontColor(ink)
          .maxLines(2).textOverflow({overflow:TextOverflow.Ellipsis})
        Text(this.since()).fontSize(14).fontColor(muted)
      }.layoutWeight(1).alignItems(HorizontalAlign.Start)
    }.width('100%').alignItems(VerticalAlign.Center).padding({top:12,bottom:10})
    if (this.profile['messages']!==undefined) {
      Row() {
        this.stat('发出消息','messages')
        this.stat('长期记忆','memories')
        this.stat('接通电话','calls')
      }.width('100%').alignItems(VerticalAlign.Top).padding({top:14,bottom:14}).borderRadius(24).backgroundColor(paper)
    }
    this.groupName('偏好与权限')
    OptionRow({title:'应用设置',detail:'聊天显示、地图与日历',press:()=>this.go('app')})
    OptionRow({title:'通话设置',detail:'声纹、插话与字幕',press:()=>this.go('voice')})
    OptionRow({title:'隐私设置',press:()=>this.go('privacy')})
    Divider().color($r('app.color.line'))
    this.groupName('服务与数据')
    OptionRow({title:'连接个人服务',press:()=>this.go('connect')})
    OptionRow({title:'用量与费用',press:()=>this.go('usage')})
    OptionRow({title:'功能状态',press:()=>this.go('diagnose')})
    OptionRow({title:'导出个人数据',press:async()=>{
      if (await confirm('导出个人数据？','文件包含私人对话和记忆，请妥善保存。')) {
        try { await save(this.device.ctx,'栖伴.json',await this.device.api.raw('/export')) } catch (e) { failure(e as Error) }
      }
    }})
    Text('栖伴  ·  HarmonyOS  0.8.6').fontSize(13).fontColor(muted).width('100%').textAlign(TextAlign.Center).margin({top:24})
  }
  @Builder
  connection() {
    Column({space:18}) {
      SymbolGlyph($r('sys.symbol.leaf')).fontSize(46).fontColor([accent])
      Text('栖伴').fontSize(26).fontColor(ink).fontWeight(FontWeight.Bold)
      Segments({labels:['局域网 / IP 与端口','HTTPS'],selected:this.mode,pick:i=>{this.mode=i;this.info=''}})
      TextInput({placeholder:this.mode?'https://example.com':'局域网地址:端口',text:this.address})
        .height(54).backgroundColor(paper).onChange(t=>{this.address=t;this.token=''})
      TextInput({placeholder:'个人访问令牌',text:this.token}).type(InputType.Password).height(54).backgroundColor(paper)
        .onChange(t=>this.token=t)
      Button('验证并连接').height(50).width('100%').backgroundColor(accent).fontColor(paper).onClick(()=>this.connect(false))
      Action({title:'测试网络连接',press:()=>this.connect(true)})
      if (this.device.api.base) {
        Action({title:'复制管理后台地址',press:()=>{copy(this.device.api.base+'/admin/');toast('已复制')}})
        Action({title:'退出这台设备',destructive:true,press:()=>this.logout()})
      }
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
    Text('本人声音校准').fontColor(ink).fontSize(20).fontWeight(FontWeight.Medium)
    Text('找一个安静的地方，连续说话 8 秒。特征只保存在这台设备，用来减少旁人打断回复。').fontColor(muted).fontSize(15)
    Action({title:this.recording?'取消录音 · 还剩 '+this.recording+' 秒':this.calibrated?'重新校准':'开始校准',strong:true,press:()=>this.enroll()})
    if (this.calibrated) {
      this.toggle('仅允许本人插话','verify')
      Text('匹配阈值 '+this.threshold.toFixed(2)).fontColor(muted)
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
          Text(str(c,'name')).fontColor(ink)
          if (c['default']) { Text('默认日历').fontSize(13).fontColor(accent) }
        }.layoutWeight(1).alignItems(HorizontalAlign.Start)
        if (!c['default']) { Action({title:'设为默认',press:()=>this.calendar(c,true).catch(failure)}) }
        Action({title:c['selected']?'断开':'连接',press:()=>this.calendar(c,false).catch(failure)})
      }
    })
    Text('已登记的设备').fontSize(14).fontColor(muted)
    ForEach(this.others,(dev:Obj)=>{
      Text(str(dev,'name')+' · '+rows(dev['calendars']).length+' 份日历').fontColor(ink)
    })
  }
  build() {
    Column() {
      if (this.route!=='home' && this.device.api.base) {
        BackTitle({title:titles[this.route],back:()=>{this.abort();this.info='';this.back()}})
      } else {
        Row() {
          Text(titles[this.route]).fontSize(26).fontColor(ink).fontWeight(FontWeight.Bold).layoutWeight(1)
        }.width('100%').alignItems(VerticalAlign.Center).constraintSize({minHeight:headerHeight})
      }
      Scroll() {
        Column({space:10}) {
          if (this.route==='connect') { this.connection() }
          else if (this.route==='home') { this.home() }
          else if (this.route==='usage') { Usage({device:this.device}) }
          else if (this.route==='portrait') { PortraitEditor({device:this.device,back:this.back}) }
          else if (this.route==='voice') { this.voice() }
          else if (this.route==='privacy') {
            Text('开关控制栖伴的使用范围。撤销系统授权请前往系统设置。').fontColor(muted).fontSize(14)
            if (this.calibrated) {this.toggle('允许使用本人声纹','verify')}
            ForEach(Object.keys(names),(key:string)=>{ this.toggle(names[key],key,true) })
            Action({title:'打开系统设置',press:()=>this.device.settings('app_permissions').catch(failure)})
          } else if (this.route==='app') {
            Text('聊天字号  '+this.font).fontColor(muted)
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
            Text('OpenMaps.fr 和 EOX 图层仅供符合其条款的非商业使用。').fontSize(13).fontColor(muted)
          } else if (this.route==='calendar') { this.calendarSettings() }
          else if (this.route==='clock') {
            if (!this.clocks.length) { Text('尚未设置系统代理闹钟或倒计时').fontColor(muted) }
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
              Text(str(r,'name')).fontColor(ink).fontWeight(FontWeight.Medium)
              Text(str(r,'summary')).fontColor(muted)
              ForEach((r['steps']||[]) as string[],(s:string)=>{Text(s).fontColor(muted).fontSize(14)})
              Divider()
            })
            Action({title:'打开管理后台',press:()=>this.device.ctx.openLink(this.device.api.base+'/admin/').catch(failure)})
          }
          if (this.busy && this.route!=='home') { LoadingProgress().width(36) }
          if (this.info) { Text(this.info).fontColor(ink).fontSize(15) }
        }.alignItems(HorizontalAlign.Start).width('100%').padding({bottom:32})
      }.layoutWeight(1).align(Alignment.TopStart)
    }.width('100%').height('100%').padding({left:gutter,right:gutter,top:barPadding})
  }
}
