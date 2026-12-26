import calendar from '@ohos.calendarManager'
import { common } from '@kit.AbilityKit'
import { Api, Store, message } from './Api'
import { Obj, obj, str, id, num } from './Wire'

function snapshot(event: calendar.Event): Obj {
  const notes = event.description || ''
  const marker = notes.match(/\[(partner:[\w-]+)\]/)
  const item: Obj = {
    external_id: String(event.id), marker: marker ? marker[1] : '', title: (event.title || '未命名').slice(0,200),
    description: notes.replace(/\n?\[partner:[\w-]+\]/g,'').slice(0,4000),
    starts_at: new Date(event.startTime).toISOString(), ends_at: new Date(event.endTime).toISOString(),
    timezone: event.timeZone || 'UTC', location: (event.location?.location || '').slice(0,300)
  }
  return item
}

export class Calendars {
  private store: Store
  private api: Api
  private manager: calendar.CalendarManager
  private allowed: () => boolean
  private selected: calendar.Calendar[] = []
  private last: number = 0
  private busy: boolean = false
  private revision: number = 0
  private active: boolean = true
  private key: string
  constructor(ctx: common.Context, store: Store, api: Api, allowed: () => boolean) {
    this.store = store
    this.api = api
    this.manager = calendar.getCalendarManager(ctx)
    this.allowed = allowed
    this.key = 'calendars.'+api.base
  }
  get device(): string { return this.selected.length && this.allowed() ? this.store.device : '' }
  get target(): string { return this.device ? 'device:'+this.device+'/'+this.selected[0].id : '' }
  // 获取本机系统日历可用账户，后续按允许的同步范围登记，避免误操作其他账户。
  async accounts(): Promise<Obj[]> {
    if (!this.allowed()) throw new Error('请先允许访问系统日历')
    const lists = await this.manager.getAllCalendars()
    return lists.map((c: calendar.Calendar): Obj => {
      return { id:String(c.id), name:c.getAccount().displayName || c.getAccount().name,
        selected:this.selected.some(x=>x.id===c.id), default:this.selected[0]?.id===c.id }
    })
  }
  private async register(items: calendar.Calendar[]): Promise<void> {
    const data = items.map((c: calendar.Calendar,i: number): Obj => {
      return { id:String(c.id), name:c.getAccount().displayName || c.getAccount().name, account_type:'local',
        writable:true, supports_reminders:true, default:i===0 }
    })
    const capabilities = items.length ? ['calendar.read','calendar.write','calendar.reminders','calendar.verified_write'] : []
    await this.api.get('/devices','POST',{ id:this.store.device,name:'鸿蒙 · 本机日历',platform:'harmonyos',capabilities:capabilities,calendars:data })
  }
  // 首次配置优先选择本机默认日历，用户后续可在设置中管理其他允许的目标。
  async configure(ids?: string[]): Promise<void> {
    if (!this.allowed()) return
    const rev = ++this.revision
    const choices = ids || JSON.parse(this.store.get(this.key,'[]')) as string[]
    const available = await this.manager.getAllCalendars()
    const items: calendar.Calendar[] = []
    if (choices.length) {
      for (const key of choices) {
        const cal = available.find(c=>String(c.id)===key)
        if (!cal) throw new Error('已授权的日历不可用，请重新选择')
        items.push(cal)
      }
    } else {
      let preferred: calendar.Calendar | undefined = undefined
      try { preferred = await this.manager.getCalendar() } catch (_) { preferred = available[0] }
      if (!preferred) {
        preferred = await this.manager.createCalendar({ name:'partner',type:calendar.CalendarType.LOCAL,displayName:'栖伴' })
        await preferred.setConfig({enableReminder:true})
      }
      items.push(preferred)
    }
    if (rev!==this.revision || !this.allowed()) return
    for (const cal of items) {
      if (cal.getConfig().enableReminder===false) throw new Error('请在系统日历开启这份日历的提醒')
    }
    await this.register(items)
    if (rev!==this.revision || !this.allowed()) return
    this.store.put(this.key,JSON.stringify(items.map(c=>String(c.id))))
    this.selected = items
    this.last = 0
  }
  async disconnect(): Promise<void> {
    this.revision++
    this.selected = []
    this.store.put(this.key,'[]')
    await this.register([])
  }
  stop(): void { this.active=false; this.revision++ }
  private ensure(rev: number): void {
    if (!this.active || rev!==this.revision || !this.allowed() || this.api.closed) throw new Error('日历授权或连接已变化')
  }
  // 按服务端命令更新原生日历，处理期间用版本号检测连接是否已被切换。
  private async execute(action: string, args: Obj, rev: number): Promise<string> {
    const cal = this.selected.find(c=>String(c.id)===str(args,'calendar_id'))
    const input = obj(args['event'])
    const marker = str(args,'marker')
    if (!cal || !/^partner:[\w-]+$/.test(marker) || !['upsert','delete'].includes(action)) throw new Error('日历操作无效')
    const tag = '['+marker+']'
    const ext = str(input,'external_id')
    const events = await cal.getEvents()
    const previous = events.find(e=>(e.description||'').includes(tag)) || events.find(e=>ext!=='' && String(e.id)===ext)
    if (previous?.recurrenceRule) throw new Error('重复日程请在系统日历中修改')
    let key = previous?.id
    this.ensure(rev)
    if (action==='delete') {
      if (key!==undefined) {
        await cal.deleteEvent(key)
        if ((await cal.getEvents(calendar.EventFilter.filterById([key]))).length) throw new Error('日程未从系统日历删除')
      }
      return key===undefined ? ext : String(key)
    }
    const minutes = num(input,'remind_before_minutes',-1)
    if (minutes<0 || minutes>10080 || cal.getConfig().enableReminder===false) throw new Error('日历提醒不可用')
    const item: calendar.Event = {
      type:calendar.EventType.NORMAL, title:str(input,'title'), description:str(input,'description')+'\n'+tag,
      startTime:Date.parse(str(input,'starts_at')),endTime:Date.parse(str(input,'ends_at')),
      timeZone:str(input,'timezone'),location:{location:str(input,'location')},reminderTime:[minutes]
    }
    if (key!==undefined) { item.id=key; await cal.updateEvent(item) }
    else key=await cal.addEvent(item)
    const result = (await cal.getEvents(calendar.EventFilter.filterById([key])))[0]
    if (!result || !result.reminderTime?.includes(minutes) || result.startTime!==item.startTime ||
      result.endTime!==item.endTime || result.title!==item.title || !result.description?.includes(tag)) {
      throw new Error('系统日历未能回读确认日程和提醒，请打开系统日历检查')
    }
    return String(key)
  }
  // 每轮限制处理的命令数量，避免长时间占用后台同步机会或阻塞界面刷新。
  async tick(force: boolean = false): Promise<boolean> {
    if (!this.active || !this.allowed() || this.busy || !this.api.base) return false
    this.busy=true
    let changed=false
    try {
      if (!this.device) await this.configure()
      const rev=this.revision
      const base='/devices/'+this.store.device
      for (let i=0;i<8;i++) {
        this.ensure(rev)
        const job=await this.api.get(base+'/commands/claim','POST')
        if (!id(job)) break
        // 回执携带本次领取的租约，只有系统操作成功后才改写成功标志并填入外部标识。
        const ack: Obj={lease_token:str(job,'lease_token'),success:false,error:'',external_id:''}
        try {
          this.ensure(rev)
          ack['external_id']=await this.execute(str(job,'action'),obj(job['arguments']),rev)
          ack['success']=true
        } catch (e) { ack['error']=message(e as Error).slice(0,300) }
        await this.api.get(base+'/commands/'+id(job)+'/ack','POST',ack)
        changed=true
      }
      // 主动刷新、刚执行变更或到达刷新间隔时，才重新读取并提交系统日历快照。
      if (force || changed || Date.now()-this.last>=90000) {
        const from=Date.now()-30*86400000, to=Date.now()+90*86400000
        for (const cal of this.selected) {
          this.ensure(rev)
          const captured=new Date().toISOString()
          const events=await cal.getEvents(calendar.EventFilter.filterByTime(from,to))
          if (events.length>2000) throw new Error('日历同步范围超过 2000 条')
          const data=events.filter(e=>!e.recurrenceRule && e.id!==undefined && e.endTime>from && e.startTime<to).map(snapshot)
          this.ensure(rev)
          await this.api.get(base+'/calendar/snapshot','POST',{calendar_id:String(cal.id),from:new Date(from).toISOString(),
            to:new Date(to).toISOString(),captured_at:captured,complete:true,events:data})
        }
        this.last=Date.now()
      }
      return changed
    } finally { this.busy=false }
  }
}
