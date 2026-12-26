import { workScheduler } from '@kit.BackgroundTasksKit'
import { notificationManager } from '@kit.NotificationKit'
import { wantAgent } from '@kit.AbilityKit'
import { Api, Store } from './Api'
import { id, str } from './Wire'

// 注册系统后台作业，实际调度时间由系统结合设备状态决定。
export async function schedule(enabled: boolean, store: Store): Promise<void> {
  const work: workScheduler.WorkInfo={
    workId:42001,bundleName:store.bundleName,abilityName:'SyncAbility',
    isRepeat:true,repeatCycleTime:20*60*1000,networkType:workScheduler.NetworkType.NETWORK_TYPE_ANY
  }
  const tasks=await workScheduler.obtainAllWorks()
  const current=tasks.find(t=>t.workId===work.workId)
  if (enabled && !current) workScheduler.startWork(work)
  if (!enabled && current) workScheduler.stopWork(work,true)
}
let checking=false
// 同步服务端已有的通知记录，日历事件的到点提醒由本机系统日历负责。
export async function notices(api: Api, store: Store): Promise<void> {
  if (checking || !store.enabled('allow.notifications') || !notificationManager.isNotificationEnabledSync()) return
  checking=true
  try {
    const key='seen.'+api.base
    const seen=JSON.parse(store.get(key,'[]')) as string[]
    const list=await api.list('/notifications')
    const latest=list.filter(n=>str(n,'origin','user')!=='user' && !n['read'] && !seen.includes(id(n))
      && Date.parse(str(n,'created_at'))>Date.now()-86400000)
      .sort((a,b)=>str(b,'created_at').localeCompare(str(a,'created_at')))[0]
    if (latest) {
      const agent=await wantAgent.getWantAgent({
        wants:[{bundleName:store.bundleName,abilityName:'EntryAbility',parameters:{showNotices:true}}],
        operationType:wantAgent.OperationType.START_ABILITY,requestCode:42,wantAgentFlags:[wantAgent.WantAgentFlags.UPDATE_PRESENT_FLAG]
      })
      if (api.closed || !store.enabled('allow.notifications')) return
      await notificationManager.publish({id:42002,wantAgent:agent,content:{
        notificationContentType:notificationManager.ContentType.NOTIFICATION_CONTENT_BASIC_TEXT,
        normal:{title:str(latest,'title','栖伴'),text:str(latest,'body','有一条新消息')}
      }})
    }
    store.put(key,JSON.stringify(list.map(n=>id(n)).slice(0,1000)))
  } finally {checking=false}
}
