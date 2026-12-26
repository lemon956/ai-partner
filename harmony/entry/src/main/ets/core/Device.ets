import { abilityAccessCtrl, common, Permissions } from '@kit.AbilityKit'
import { notificationManager } from '@kit.NotificationKit'
import reminder from '@ohos.reminderAgentManager'
import contact from '@ohos.contact'
import call from '@ohos.telephony.call'
import { geoLocationManager } from '@kit.LocationKit'
import { Api, Store, message } from './Api'
import { Calendars } from './Calendar'
import { Obj, obj, str, num, livePermission, matchesClaim } from './Wire'

export const names: Record<string,string> = {
  'microphone':'麦克风','calendar':'系统日历','location':'当前位置','camera':'系统拍照','photos':'照片与视频',
  'files':'所选文件','contacts':'选择联系人','dialer':'拨号器','maps':'地图','clock':'闹钟和倒计时',
  'system_settings':'系统设置','share':'接收分享','bluetooth':'系统音频路由','notifications':'系统通知'
}
const runtime: Record<string, Permissions[]> = {
  'microphone':['ohos.permission.MICROPHONE'],
  'calendar':['ohos.permission.READ_CALENDAR','ohos.permission.WRITE_CALENDAR'],
  'location':['ohos.permission.APPROXIMATELY_LOCATION','ohos.permission.LOCATION']
}
const shortcuts: Record<string,string> = {
  'internet':'network_and_internet','wifi':'wifi_entry','bluetooth':'bluetooth_entry','nfc':'nfc_settings',
  'sound':'sound_settings','display':'display_settings','language':'language_settings','keyboard':'input_method',
  'accessibility':'accessibility','notifications':'notification_settings','app_notifications':'notification_settings',
  'app_permissions':'permission_manager','apps':'application_settings','default_apps':'default_application',
  'battery':'battery','location':'location_manager','date_time':'date_time_settings','storage':'storage',
  'security':'security','privacy':'privacy','accounts':'account','device_info':'about_device'
}

export class Device {
  ctx: common.UIAbilityContext
  store: Store
  api: Api
  calendars: Calendars
  private manager = abilityAccessCtrl.createAtManager()
  private operating: boolean = false
  private prompting: boolean=false
  private lastPrompt: string=''
  constructor(context: common.UIAbilityContext, store: Store, api: Api) {
    this.ctx=context
    this.store=store
    this.api=api
    this.calendars=new Calendars(context,store,api,()=>this.allowed('calendar'))
  }
  private key(k: string): string { return 'allow.'+k+(k==='calendar' ? '.'+this.api.base : '') }
  // 合并应用内开关和系统授权，区分用户已停用、仍需弹窗与可以直接使用的能力。
  state(k: string): string {
    if (!names[k] || (['contacts','dialer'].includes(k) && !canIUse('SystemCapability.Applications.Contacts'))) return 'unavailable'
    if (!this.store.enabled(this.key(k),k!=='calendar')) return 'disabled'
    if (k==='bluetooth' && !canIUse('SystemCapability.Multimedia.AVSession.AVCast')) return 'unavailable'
    if (k==='notifications') return notificationManager.isNotificationEnabledSync() ? 'granted' : 'denied'
    const perms=runtime[k]
    if (perms) {
      const token=this.ctx.applicationInfo.accessTokenId
      const granted=perms.map(p=>this.manager.checkAccessTokenSync(token,p)===0)
      if (k==='location' ? !granted[0] : granted.includes(false)) return 'denied'
    }
    return 'granted'
  }
  allowed(k: string): boolean { return this.state(k)==='granted' }
  async promptTool(tool: Obj, conversation: string, source: string): Promise<boolean> {
    const key=livePermission(tool,this.store.device,conversation,source)
    if (!key || (!runtime[key] && key!=='notifications') || this.prompting || this.lastPrompt===source ||
      this.store.get(this.key(key))==='0' || this.allowed(key) || this.state(key)==='unavailable') return false
    this.prompting=true
    this.lastPrompt=source
    try {
      await this.grant(key)
      return true
    } finally { this.prompting=false }
  }
  // 请求授权后重新读取实际权限，调用者根据最终状态决定是否继续原操作。
  async grant(k: string, enabled: boolean = true): Promise<void> {
    if (!names[k]) throw new Error('本机不支持此项权限')
    if (!enabled) {
      this.store.put(this.key(k),'0')
      if (k==='calendar') await this.calendars.disconnect()
      return
    }
    const connectCalendar=k==='calendar' && !this.allowed(k)
    if (runtime[k] && !this.allowed(k)) {
      await this.manager.requestPermissionsFromUser(this.ctx,runtime[k])
      const token=this.ctx.applicationInfo.accessTokenId
      const required=k==='location'?runtime[k].slice(0,1):runtime[k]
      if (required.some(p=>this.manager.checkAccessTokenSync(token,p)!==0)) throw new Error('尚未授权，可在隐私设置中重试')
    }
    if (connectCalendar) {
      const reply=await this.ctxPrompt('连接本机日历','将所选日历过去 30 天至未来 90 天的日程同步到 '+this.api.base+'，并允许在本机写入、修改或取消日程和提醒。')
      if (!reply) throw new Error('未连接日历')
    }
    if (k==='notifications' && !notificationManager.isNotificationEnabledSync()) await notificationManager.requestEnableNotification(this.ctx)
    this.store.put(this.key(k),'1')
    if (!this.allowed(k)) throw new Error('系统未授权，请在系统设置中允许'+names[k])
    if (k==='calendar') { await this.calendars.configure(); await this.calendars.tick(true) }
  }
  ctxPrompt: (title: string,text: string)=>Promise<boolean> = async (_title:string,_text:string): Promise<boolean> => false
  // 生成当前设备可提供的能力快照，让聊天和实时电话使用一致的授权信息。
  snapshot(): Obj {
    const perms: Obj={}
    for (const k of Object.keys(names)) {
      const p: Obj={state:this.state(k),kind:runtime[k] || k==='notifications' ? 'runtime':'selection'}
      perms[k]=p
    }
    const actions: Obj={}
    for (const k of ['create_alarm','start_timer','open_map','open_dialer','pick_contact','get_location','open_settings']) actions['device.'+k]=true
    if (!canIUse('SystemCapability.Applications.Contacts')) {
      actions['device.open_dialer']=false
      actions['device.pick_contact']=false
    }
    return {platform:'harmonyos',device_id:this.store.device,calendar_device_id:this.calendars.device,permissions:perms,actions:actions}
  }
  async settings(section: string): Promise<boolean> {
    const route=shortcuts[section]
    if (route) {
      try { await this.ctx.startAbility({action:'ohos.settings.'+route}); return false } catch (_) {}
    }
    await this.ctx.startAbility({bundleName:'com.huawei.hmos.settings',abilityName:'com.huawei.hmos.settings.MainAbility'})
    return section!=='main' && section!=='home'
  }
  async dial(number: string): Promise<void> {
    if (!this.allowed('dialer') || !/^\+?[0-9][0-9 ()-]{1,39}$/.test(number)) throw new Error('请检查号码与拨号器权限')
    if (canIUse('SystemCapability.Applications.Contacts')) await call.makeCall(this.ctx,number)
    else throw new Error('此设备没有拨号器')
  }
  // 通过系统代理提醒创建计时任务，保留系统返回的标识供后续查看和取消。
  async clock(params: Obj, timer: boolean): Promise<void> {
    const title=str(params,'label') || (timer?'倒计时':'闹钟')
    if (!this.allowed('notifications')) throw new Error('需要允许系统通知才能设置闹钟和倒计时')
    let key=0
    if (timer) {
      const request: reminder.ReminderRequestTimer={reminderType:reminder.ReminderType.REMINDER_TYPE_TIMER,
        triggerTimeInSeconds:num(params,'seconds'),title:title,content:'计时结束',ringDuration:30}
      key=await reminder.publishReminder(request)
    } else {
      const days=(params['weekdays']||[]) as number[]
      const alarm: reminder.ReminderRequestAlarm={reminderType:reminder.ReminderType.REMINDER_TYPE_ALARM,
        hour:num(params,'hour'),minute:num(params,'minute'),title:title,content:'到了设定的时间',ringDuration:60}
      if (days.length) alarm.daysOfWeek=days.map(day=>day===1?7:day-1)
      key=await reminder.publishReminder(alarm)
    }
    if (!Number.isInteger(key) || key<0) throw new Error('系统没有返回有效的定时任务编号')
    const list=this.clocks()
    list.push({id:String(key),title:title,detail:clockLabel(params)})
    this.store.put('clocks',JSON.stringify(list))
  }
  clocks(): Obj[] { return JSON.parse(this.store.get('clocks','[]')) as Obj[] }
  async cancelClock(key: string): Promise<void> {
    await reminder.cancelReminder(Number(key))
    this.store.put('clocks',JSON.stringify(this.clocks().filter(c=>str(c,'id')!==key)))
  }
  // 核对动作归属及状态，领取后交给对应系统接口，最终以可验证的回执更新服务端。
  async action(a: Obj, cancel: boolean, choose: (name:string,number:string)=>void,
    current?: ()=>boolean): Promise<Obj> {
    if (this.operating || str(a,'device_id')!==this.store.device || str(a,'status')!=='pending') throw new Error('操作不可用或正在处理')
    const path='/conversations/'+str(a,'conversation_id')+'/device-actions/'+str(a,'action_id')
    if (cancel) return this.api.get(path+'/receipt','POST',{client_context:this.snapshot(),status:'cancelled'})
    this.operating=true
    try {
      const permission=str(a,'permission')
      if (permission==='clock') {
        const p=obj(a['parameters'])
        const details=(str(p,'label')+' '+clockLabel(p)).trim()
        if (!await this.ctxPrompt('交给鸿蒙系统计时？',details+'。使用系统代理提醒，可在应用设置中取消。')) throw new Error('已取消本次操作')
        // A denied notification grant must not consume the single-use claim.
        if (!this.allowed('notifications')) await this.grant('notifications')
      }
      if (current && !current()) throw new Error('本次操作已失效')
      if (!this.allowed(permission)) await this.grant(permission)
      if (current && !current()) throw new Error('本次操作已失效')
      const claim=await this.api.get(path+'/claim','POST',{client_context:this.snapshot()})
      const act=obj(claim['action'])
      const params=obj(act['parameters'])
      const result: Obj={status:'opened',claim_token:str(claim,'claim_token')}
      let error=''
      try {
        if (!this.allowed(permission)) throw new Error('本机权限已关闭，请在隐私设置中检查')
        if (!str(claim,'claim_token') || !matchesClaim(a,act)) throw new Error('操作内容变化，请重新请求')
        switch (str(act,'action')) {
          case 'device.get_location': {
            if (current && !current()) throw new Error('本次定位已取消')
            const fix=await geoLocationManager.getCurrentLocation({priority:geoLocationManager.LocationRequestPriority.FIRST_FIX})
            if (current && !current()) throw new Error('本次定位已取消')
            if (Date.now()-fix.timeStamp>120000 || !this.allowed('location')) throw new Error('当前定位无效，请重新获取')
            const place: Obj={latitude:fix.latitude,longitude:fix.longitude,accuracy_meters:fix.accuracy,measured_at:new Date(fix.timeStamp).toISOString()}
            result['location']=place
            result['status']='located'
            break
          }
          case 'device.pick_contact': {
            if (canIUse('SystemCapability.Applications.Contacts')) {
              const picked=await contact.selectContacts({isMultiSelect:false})
              const phone=picked[0]?.phoneNumbers?.[0]?.phoneNumber || ''
              if (phone && this.allowed('contacts')) { result['status']='selected'; choose(picked[0].name?.fullName || '',phone) }
              else result['status']='cancelled'
            } else throw new Error('本机没有联系人选择器')
            break
          }
          case 'device.open_dialer': await this.dial(str(params,'phone')); break
          case 'device.open_settings': result['fallback']=await this.settings(str(params,'section')); break
          case 'device.open_map': break
          case 'device.create_alarm':
          case 'device.start_timer':
            await this.clock(params,str(act,'action')==='device.start_timer')
            if (claim['scheduled_receipt']===true) result['status']='scheduled'
            break
          default: throw new Error('未知手机操作')
        }
      } catch (e) { result['status']='failed'; error=message(e as Error) }
      result['client_context']=this.snapshot()
      let reply: Obj
      try { reply=await this.api.get(path+'/receipt','POST',result) }
      catch (e) {
        if (permission==='clock' && !error) throw new Error('系统已接收定时任务，回执同步失败。请在应用设置中查看，勿重复创建')
        throw e as Error
      }
      if (error) reply['local_error']=error
      return reply
    } finally { this.operating=false }
  }
}
export function clockLabel(p: Obj): string {
  if (p['seconds']) return str(p,'seconds')+' 秒'
  if (p['hour']!==undefined) return str(p,'hour').padStart(2,'0')+':'+str(p,'minute').padStart(2,'0')+
    (p['weekdays'] ? ' · 每周'+(p['weekdays'] as number[]).map(n=>'日一二三四五六'.charAt(n-1)).join('、'):'')
  return str(p,'phone') || str(p,'query') || str(p,'section')
}
