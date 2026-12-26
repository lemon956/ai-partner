import { WorkSchedulerExtensionAbility, workScheduler } from '@kit.BackgroundTasksKit'
import { abilityAccessCtrl } from '@kit.AbilityKit'
import { Api, Store } from '../core/Api'
import { Calendars } from '../core/Calendar'
import { notices } from '../core/Sync'

// Opportunistic refresh only. Timed event alarms belong to Calendar Kit.
export default class SyncAbility extends WorkSchedulerExtensionAbility {
  private api?: Api
  private calendars?: Calendars
  onWorkStart(work: workScheduler.WorkInfo): void {
    if (work.workId===42001 && !this.api) this.runOnce().catch(()=>{}).finally(()=>this.release())
  }
  onWorkStop(work: workScheduler.WorkInfo): void { this.release() }
  // 在系统分配的后台执行窗口中进行一次同步，结束或中止时都要释放当前任务占用的连接。
  private async runOnce(): Promise<void> {
    const store=new Store(this.context)
    const api=store.restore()
    this.api=api
    if (!api.base) return
    await notices(api,store).catch(()=>{})
    const mgr=abilityAccessCtrl.createAtManager()
    const token: number=this.context.applicationInfo.accessTokenId
    const allowed=():boolean=>store.enabled('allow.calendar.'+api.base,false) &&
      !!store.get('calendars.'+api.base) && mgr.checkAccessTokenSync(token,'ohos.permission.READ_CALENDAR')===0 &&
      mgr.checkAccessTokenSync(token,'ohos.permission.WRITE_CALENDAR')===0
    if (allowed() && !api.closed) {
      this.calendars=new Calendars(this.context,store,api,allowed)
      await this.calendars.tick()
    }
  }
  private release(): void {
    this.calendars?.stop()
    this.calendars=undefined
    this.api?.close()
    this.api=undefined
  }
}
