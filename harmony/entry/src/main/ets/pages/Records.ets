import { colorsFor } from './Theme'
import { Device } from '../core/Device'
import { Obj, obj, str, id, num, dateText } from '../core/Wire'
import { uuid, message } from '../core/Api'
import { Glyph, Action, OptionRow, Segments, toast, confirm, failure } from './Kit'
import { i18n } from '@kit.LocalizationKit'
import { gutter, barPadding, headerHeight, panelStyle } from './Kit'

const scopes=['personal','relationship','companion','private']
const scopeNames=['个人共享','双方关系','机器人设定','私密']
const kinds=['fact','preference','event','agreement']
const kindNames=['事实','偏好','事件','约定']
const states: Record<string,string>={'pending':'等待同步','active':'当前','synced':'系统已同步','failed':'同步失败','cancelled':'已取消','resolved':'已完成','open':'进行中','superseded':'已更新','forgotten':'已遗忘'}
function stateLabel(item: Obj): string {
  const key=str(item,'status')==='cancelled'?'cancelled':str(item,'sync_state',str(item,'status'))
  return states[key] || key
}

@Component
export struct Records {
  @StorageProp('skyTheme') skyTheme: boolean=false
  device: Device=AppStorage.get<Device>("device")!
  memory: boolean=false
  back: ()=>void=()=>{}
  @StorageLink('showNotices') @Watch('openNotices') feed: boolean=false
  private openNotices(): void {
    if (!this.memory && this.feed) { this.tab=1;this.feed=false;this.load() }
  }
  @State tab: number=0
  @State search: string=''
  @State items: Obj[]=[]
  @State error: string=''
  @State loading: boolean=false
  @State refreshing: boolean=false
  @State sheet: boolean=false
  @State mode: string=''
  @State item: Obj={}
  @State text: string=''
  @State kind: number=0
  @State scopeIndex: number=0
  @State owner: string=''
  @State bots: Obj[]=[]
  @State priority: number=0
  @State stability: string=''
  @State source: Obj[]=[]
  @State data: Obj={}
  @State target: string=''
  @State choices: Obj[]=[]
  @State start: Date=new Date()
  @State end: Date=new Date()
  @State description: string=''
  @State location: string=''
  @State zone: string=''
  @State minutes: string=''
  @State saving: boolean=false
  @State syncing: string=''
  private revision: number=0
  private request: string=''
  private timer: number=-1
  aboutToAppear(): void {
    if (!this.memory && this.feed) this.openNotices();else this.load()
    if (!this.memory) this.timer=setInterval(()=>{
      if (!this.sheet && this.tab===0 && this.items.some(x=>str(x,'sync_state')==='pending')) this.load(true)
    },6000)
  }
  aboutToDisappear(): void { this.revision++; clearInterval(this.timer) }
  // 页面分类决定读取的资源路径和编辑动作，记忆、事件跟进和日程分别保存。
  private path(): string {
    return this.memory?'/memories':['/calendar/events','/notifications','/life-events'][this.tab]
  }
  private async load(quiet: boolean=false): Promise<void> {
    const rev=++this.revision
    this.error=''
    if (!quiet) this.loading=true
    try {
      const query=this.memory?'?status='+['active','all','pending'][this.tab]+'&q='+encodeURIComponent(this.search):''
      const data=await this.device.api.list(this.path()+query)
      if (rev===this.revision) this.items=this.memory?data.sort((a,b)=>Number(b['pinned']===true)-Number(a['pinned']===true)):data
    } catch (e) { if (rev===this.revision) this.error=message(e as Error) }
    finally { if (rev===this.revision) { this.loading=false;this.refreshing=false } }
  }
  // 从页面进入连接流程时先检查本机系统日历权限，再刷新可用账户。
  private async connect(): Promise<void> {
    this.syncing='正在同步…'
    try {
      if (!this.device.allowed('calendar')) await this.device.grant('calendar')
      await this.device.calendars.tick(true)
      this.syncing=this.device.calendars.device?'已连接本机日历 · 刷新':'重试同步'
      await this.load()
    } catch (e) { this.syncing='重新连接系统日历'; failure(e as Error) }
  }
  private async open(item: Obj, mode: string='detail'): Promise<void> {
    this.item=item
    this.text=str(item,this.memory?'content':'title')
    if (this.memory) {
      this.scopeIndex=Math.max(0,scopes.indexOf(str(item,'scope')))
      this.owner=str(item,'companion_id')
      if (mode==='edit'||mode==='detail') {
        this.bots=await this.device.api.list('/companions').then((bots:Obj[])=>bots.filter((b:Obj)=>!b['archived'])).catch(():Obj[]=>[])
      }
    }
    this.kind=Math.max(0,kinds.indexOf(str(item,'kind')))
    this.priority=num(item,'importance',0.5)
    this.stability=String(num(item,'stability_days',30))
    this.request=uuid()
    this.mode=mode
    this.source=[]
    this.data={}
    if (!this.memory && this.tab===0) {
      const start=Math.ceil((Date.now()+30*60000)/60000)*60000
      this.start=new Date(str(item,'starts_at') || start)
      this.end=new Date(str(item,'ends_at') || start+3600000)
      this.zone=str(item,'timezone',i18n.getTimeZone().getID())
      this.location=str(item,'location')
      this.description=str(item,'description')
      this.minutes=String(num(item,'remind_before_minutes',0))
      this.target=str(item,'target') || this.device.calendars.target
      this.choices=[]
      if (mode==='edit' && !this.target && !id(item)) {
        await this.connect()
        this.target=this.device.calendars.target
      }
      if (mode==='edit') {
        const devices=await this.device.api.list('/devices')
        const entries: Obj[]=[]
        for (const dev of devices) {
          const calendars=(dev['calendars'] || []) as Obj[]
          for (const c of calendars) {
            if (c['writable'] && c['supports_reminders']!==false)
              entries.push({name:str(dev,'name')+' · '+str(c,'name'),id:'device:'+id(dev)+'/'+id(c)})
          }
        }
        this.choices=entries
      }
    }
    if (mode==='jobs') this.data=await this.device.api.get('/memory-jobs')
    if (mode==='source') this.source=await this.device.api.list('/memories/'+id(item)+'/recalls')
    this.sheet=true
  }
  // 根据当前条目类型执行更新，提交完成后重新读取服务端确认的状态。
  private async update(method: string, payload: Obj={}, suffix: string='', path: string=''): Promise<void> {
    if (this.saving) return
    this.saving=true
    try {
      if (method==='DELETE' && !(await confirm(this.memory?'遗忘这条记忆？':'从系统日历取消？',this.text,'确认'))) return
      await this.device.api.get(path || this.path()+(id(this.item)?'/'+id(this.item):'')+suffix,method,payload)
      this.sheet=false
      if (!this.memory && this.tab===0) {
        toast('已提交，等待系统日历确认')
        await this.device.calendars.tick()
      }
      await this.load()
    } catch (e) { failure(e as Error) } finally { this.saving=false }
  }
  private async purge(): Promise<void> {
    const impact=await this.device.api.get('/memories/'+id(this.item)+'/purge')
    const detail='永久删除 '+num(impact,'memory_count')+' 条记忆和 '+num(impact,'message_count')+' 条消息，包括关联版本、回复及附件。无法撤销。'
    if (await confirm('彻底删除记忆与原文？',detail,'永久删除')) {
      await this.update('POST',{confirmation:str(impact,'confirmation')},'/purge')
    }
  }
  // 单独提交记忆使用范围，避免编辑可见性时意外覆盖原有事实内容。
  private saveScope(): void {
    if (this.scopeIndex>0&&!this.owner) {toast('请选择机器人');return}
    this.update('PATCH',{scope:scopes[this.scopeIndex],companion_id:this.scopeIndex?this.owner:''},'/visibility')
  }
  private ownerLabel(): string {
    const key=str(this.item,'companion_id')
    const bot=this.bots.find((b:Obj)=>id(b)===key)
    return [scopeNames[scopes.indexOf(str(this.item,'scope','personal'))],bot?str(bot,'name'):key,
      this.item['sensitive']?'敏感':'',str(this.item,'use_policy')==='quiet'?'不主动提':''].filter((v:string)=>!!v).join(' · ')
  }
  private episodeText(): string {
    const e=obj(this.item['episode'])
    const names=e['participants'] as string[]
    return [str(e,'title'),names?names.join('、'):'',str(e,'location'),str(e,'summary'),str(e,'user_expressed_feeling'),str(e,'meaning')].filter((v:string)=>!!v).join('\n')
  }
  // 按当前记录类型整理编辑字段，日期时间和日历目标仅在相应场景中使用。
  private async save(): Promise<void> {
    if (!this.text.trim()) { toast('请先填写内容'); return }
    const method=id(this.item)?'PUT':'POST'
    if (this.memory) {
      const payload:Obj={kind:str(this.item,'kind')==='episode'?'episode':kinds[this.kind],content:this.text.trim()}
      if (method==='POST') {
        if (this.scopeIndex>0&&!this.owner) {toast('请选择机器人');return}
        payload['scope']=scopes[this.scopeIndex]
        payload['companion_id']=this.scopeIndex?this.owner:''
      }
      await this.update(method,payload)
      return
    }
    if (!this.target.startsWith('device:')) { toast('请先连接系统日历'); return }
    if (!/^\d+$/.test(this.minutes) || Number(this.minutes)>10080 || this.end<=this.start) { toast('请检查开始、结束和提醒时间'); return }
    await this.update(method,{title:this.text,description:this.description,location:this.location,timezone:this.zone,
      starts_at:this.start.toISOString(),ends_at:this.end.toISOString(),target:this.target,version:num(this.item,'version'),
      idempotency_key:this.request,remind_before_minutes:Number(this.minutes)})
  }
  private policy(pinned: boolean): void {
    if (!(Number(this.stability)>=1 && Number(this.stability)<=36500)) { toast('稳定周期为 1 至 36500 天'); return }
    this.update('PATCH',{pinned:pinned,importance:this.priority,stability_days:Number(this.stability)},'/policy')
  }
  private when(date: Date, isStart: boolean, time: boolean): void {
    const value=new Date(date.getTime())
    const set=():void=>{ if (isStart) this.start=value; else this.end=value }
    if (time) {
      this.getUIContext().showTimePickerDialog({selected:value,useMilitaryTime:true,onAccept:v=>{value.setHours(v.hour,v.minute,0,0);set()}})
    } else {
      this.getUIContext().showDatePickerDialog({selected:value,onAccept:v=>{value.setFullYear(v.year,v.month,v.day);set()}})
    }
  }
  private life(status: string, follow: boolean): void {
    this.update('PUT',{version:num(this.item,'version'),status:status,followup_enabled:follow})
  }
  @Builder
  dateFields(label: string, date: Date, start: boolean) {
    Row() {
      Text(label).fontColor(colorsFor(this.skyTheme).muted).layoutWeight(1)
      Action({title:date.getFullYear()+'年'+dateText(date.toISOString()).split(' ')[0],press:()=>this.when(date,start,false)})
      Action({title:dateText(date.toISOString()).split(' ')[1],press:()=>this.when(date,start,true)})
    }.width('100%')
  }
  @Builder
  scopeOptions() {
    Text('谁可以使用').fontColor(colorsFor(this.skyTheme).muted)
    ForEach(scopeNames,(label:string,i:number)=>{
      OptionRow({title:(this.scopeIndex===i?'✓  ':'')+label,press:()=>{this.scopeIndex=i}})
    })
    if (this.scopeIndex>0) {
      Text('指定机器人').fontColor(colorsFor(this.skyTheme).muted)
      ForEach(this.bots,(bot:Obj)=>{
        OptionRow({title:(this.owner===id(bot)?'✓  ':'')+str(bot,'name'),press:()=>{this.owner=id(bot)}})
      })
    }
    Text('私密内容仅在直接问到时使用。范围调整会影响历史版本和关联经历。').fontColor(colorsFor(this.skyTheme).muted).fontSize(14)
  }
  @Builder
  editor() {
    if (this.memory) {
      if (str(this.item,'kind')==='episode') {
        Text('修正后以新内容为准，旧的情景描述和感受将移除。').fontColor(colorsFor(this.skyTheme).muted)
      } else { Segments({labels:kindNames,selected:this.kind,pick:i=>this.kind=i}) }
      if (!id(this.item)) { this.scopeOptions() }
      TextArea({placeholder:'希望记住什么？',text:this.text}).height(144).maxLength(2000).onChange(t=>this.text=t)
    } else {
      TextInput({placeholder:'日程标题',text:this.text}).onChange(t=>this.text=t)
      this.dateFields('开始',this.start,true)
      this.dateFields('结束',this.end,false)
      Text('时区 · '+this.zone).fontColor(colorsFor(this.skyTheme).muted).fontSize(14)
      TextInput({placeholder:'地点',text:this.location}).onChange(t=>this.location=t)
      TextArea({placeholder:'备注',text:this.description}).onChange(t=>this.description=t)
      Row() {
        Text('提前提醒（分钟，0 为准时）').fontColor(colorsFor(this.skyTheme).muted).layoutWeight(1)
        TextInput({text:this.minutes}).width(100).type(InputType.Number).onChange(t=>this.minutes=t)
      }
      if (this.choices.length>1) {
        ForEach(this.choices,(c:Obj)=>{
          Action({title:(id(c)===this.target?'✓  ':'')+str(c,'name'),press:()=>this.target=id(c)})
        })
      } else { Text(this.target?'使用系统日历提醒':'请先连接日历').fontColor(colorsFor(this.skyTheme).muted) }
    }
    Action({title:'保存',strong:true,press:()=>this.save()})
  }
  @Builder
  detail() {
    Text(str(this.item,'content') || str(this.item,'title')).fontColor(colorsFor(this.skyTheme).ink).fontSize(21).copyOption(CopyOptions.LocalDevice)
    if (this.memory) {
      if (this.item['episode']) { Text(this.episodeText()).fontColor(colorsFor(this.skyTheme).muted) }
      OptionRow({title:'记忆使用范围',detail:this.ownerLabel(),press:()=>this.mode='scope'})
      OptionRow({title:str(this.item,'use_policy')==='quiet'?'恢复主动提及':'别主动提',press:()=>this.update('PATCH',{use_policy:str(this.item,'use_policy')==='quiet'?'normal':'quiet'},'/visibility')})
      OptionRow({title:this.item['sensitive']?'取消敏感标记':'标为敏感',press:()=>this.update('PATCH',{sensitive:!this.item['sensitive']},'/visibility')})
      OptionRow({title:'修正内容',press:()=>this.mode='edit'})
      OptionRow({title:this.item['pinned']?'取消核心记忆':'设为核心记忆',press:()=>this.policy(!this.item['pinned'])})
      OptionRow({title:'来源与召回依据',press:()=>this.open(this.item,'source').catch(failure)})
      OptionRow({title:'调整召回优先级',press:()=>this.mode='priority'})
      if (str(this.item,'status')==='pending') { Action({title:'确认记忆',press:()=>this.update('POST',{},'/approve')}) }
      Action({title:'遗忘并保留聊天记录',destructive:true,press:()=>this.update('DELETE')})
      OptionRow({title:'预览彻底删除范围',press:()=>this.purge().catch(failure)})
    } else if (this.tab===0) {
      Text(dateText(str(this.item,'starts_at'))+' — '+dateText(str(this.item,'ends_at'))).fontColor(colorsFor(this.skyTheme).ink)
      Text([str(this.item,'location'),str(this.item,'description'),stateLabel(this.item),str(this.item,'sync_error')].filter((s:string)=>s.length>0).join('\n')).fontColor(colorsFor(this.skyTheme).muted)
      if (str(this.item,'sync_state')==='failed') { Action({title:'重试同步',press:()=>this.update('POST',{},'/retry')}) }
      if (str(this.item,'status')!=='cancelled') {
        Action({title:'修改日程',press:()=>this.open(this.item,'edit').catch(failure)})
        Action({title:'从系统日历取消',destructive:true,press:()=>this.update('DELETE',{version:num(this.item,'version')})})
      }
    } else if (this.tab===1) {
      Text(str(this.item,'body')).fontColor(colorsFor(this.skyTheme).ink)
      if (!this.item['read']) { Action({title:'标记已读',press:()=>this.update('POST',{},'/read')}) }
      if (str(this.item,'origin')!=='user') { Action({title:'重试失败投递',press:()=>this.update('POST',{},'/retry')}) }
    } else {
      if (str(this.item,'status')==='open') { Action({title:'标记完成',press:()=>this.life('resolved',!!this.item['followup_enabled'])}) }
      Action({title:this.item['followup_enabled']?'停止跟进':'允许跟进',press:()=>this.life(str(this.item,'status'),!this.item['followup_enabled'])})
      Action({title:'取消事件',destructive:true,press:async()=>{if(await confirm('取消事件？',str(this.item,'content'))) this.life('cancelled',false)}})
    }
  }
  @Builder
  panel() {
    Scroll() {
      Column({space:12}) {
        Row() {
          Text(this.memory?'我们的记忆':['系统日历','通知记录','生活事件'][this.tab]).fontSize(17).fontColor(colorsFor(this.skyTheme).muted).layoutWeight(1)
          Glyph({icon:$r('sys.symbol.xmark'),label:'关闭',press:()=>this.sheet=false})
        }.width('100%').alignItems(VerticalAlign.Center)
        if (this.mode==='edit') { this.editor() }
        else if (this.mode==='scope') {
          this.scopeOptions()
          Action({title:'保存范围',press:()=>this.saveScope()})
        } else if (this.mode==='jobs') {
          Text('已整理 '+num(this.data,'completed')+' 条　失败 '+num(this.data,'failed')+' 条').fontColor(colorsFor(this.skyTheme).ink)
          Action({title:'重试失败任务',press:()=>this.update('POST',{},'','/memory-jobs/retry')})
        } else if (this.mode==='source') {
          Text(str(this.item,'source_content','尚无来源记录')).fontColor(colorsFor(this.skyTheme).ink)
          Text('置信度 '+num(this.item,'confidence').toFixed(2)+' · 稳定周期 '+this.stability+' 天').fontColor(colorsFor(this.skyTheme).muted)
          if (!this.source.length) { Text('暂无召回记录').fontColor(colorsFor(this.skyTheme).muted) }
          ForEach(this.source,(s:Obj)=>{
            Text(dateText(str(s,'created_at'))+'  匹配 '+num(s,'relevance').toFixed(2)+'  衰减 '+num(s,'decay').toFixed(2)+'  得分 '+num(s,'score').toFixed(2)).fontColor(colorsFor(this.skyTheme).ink)
          })
        } else if (this.mode==='priority') {
          Text('重要性 '+this.priority.toFixed(2)).fontColor(colorsFor(this.skyTheme).ink)
          Slider({value:this.priority,min:0,max:1,step:0.01}).onChange(v=>this.priority=v)
          Text('稳定周期（天）').fontColor(colorsFor(this.skyTheme).muted)
          TextInput({text:this.stability}).type(InputType.Number).onChange(t=>this.stability=t)
          Action({title:'保存优先级',press:()=>this.policy(!!this.item['pinned'])})
        } else { this.detail() }
        if (this.saving) { LoadingProgress().width(32) }
      }.width('100%').alignItems(HorizontalAlign.Start)
        .padding({left:gutter,right:gutter,top:barPadding,bottom:24}).enabled(!this.saving)
    }
  }
  private sub(item: Obj): string {
    if (this.memory) return (item['pinned']?'核心 · ':'')+(str(item,'kind')==='episode'?'共同经历':kindNames[kinds.indexOf(str(item,'kind'))]||'记忆')+' · '+dateText(str(item,'updated_at'))+' '+stateLabel(item)
    if (this.tab===1) return dateText(str(item,'created_at'))+(item['read']?'  已读':'  未读')
    return dateText(str(item,this.tab===0?'starts_at':'occurred_at'))+'  '+stateLabel(item)+'  '+
      (this.tab===0?str(item,'location'):item['followup_enabled']?'跟进中':'已停止跟进')
  }
  build() {
    Column({space:10}) {
      Row({space:4}) {
        Glyph({icon:$r('sys.symbol.chevron_left'),label:'返回',press:this.back})
        Text(this.memory?'记忆':'日程').fontColor(colorsFor(this.skyTheme).ink).fontSize(21).fontWeight(FontWeight.Medium)
          .maxLines(1).textOverflow({overflow:TextOverflow.Ellipsis}).layoutWeight(1)
        if (this.memory) { Glyph({icon:$r('sys.symbol.clock'),label:'记忆整理',press:()=>this.open({},'jobs').catch(failure)}) }
        if (this.memory || this.tab===0) { Glyph({label:'新建',press:()=>this.open({},'edit').catch(failure)}) }
      }.width('100%').constraintSize({minHeight:headerHeight}).alignItems(VerticalAlign.Center)
      if (this.memory) {
        Search({value:this.search,placeholder:'搜索记忆'}).backgroundColor(colorsFor(this.skyTheme).controlSurface).height(48)
          .onChange(t=>{this.search=t;if (!t) this.load()}).onSubmit(()=>this.load())
      }
      Segments({labels:this.memory?['当前记忆','全部','待确认']:['日历','通知记录','生活事件'],selected:this.tab,pick:i=>{this.tab=i;this.load()}})
      if (!this.memory && this.tab===0) {
        Action({title:this.syncing || (this.device.calendars.device?'同步本机日历':'连接本机日历'),press:()=>this.connect()})
      }
      if (this.error) {
        OptionRow({title:'重新加载',detail:this.error,press:()=>this.load()})
      } else if (this.loading) { LoadingProgress().width(36) }
      else if (!this.items.length) { Text(this.memory?'这里还没有记忆':'这里还没有记录').fontColor(colorsFor(this.skyTheme).muted).margin({top:72}) }
      else {
        Refresh({refreshing:$$this.refreshing}) {
          List({space:6}) {
            ForEach(this.items,(item:Obj)=>{
              ListItem() {
                OptionRow({title:str(item,this.memory||this.tab===2?'content':'title'),detail:this.sub(item),
                  marked:!!item['pinned'],press:()=>this.open(item).catch(failure)})
              }
            })
          }.width('100%').height('100%')
        }.layoutWeight(1).onRefreshing(()=>this.load(true))
      }
    }.width('100%').height('100%').padding({left:gutter,right:gutter,top:barPadding})
    .bindSheet($$this.sheet,this.panel(),panelStyle())
  }
}
