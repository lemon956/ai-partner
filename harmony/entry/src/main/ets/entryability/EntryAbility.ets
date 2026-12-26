import { UIAbility, Want } from '@kit.AbilityKit'
import { window } from '@kit.ArkUI'
import { systemShare } from '@kit.ShareKit'
import { Store, uuid } from '../core/Api'
import { Obj, safeSharedURI } from '../core/Wire'

export default class EntryAbility extends UIAbility {
  onCreate(want: Want): void { this.receive(want) }
  onNewWant(want: Want): void { this.receive(want) }
  // 冷启动和应用运行中收到的新分享共用此入口，整理系统传入的数据后交给页面选择目标对话。
  private async receive(want: Want): Promise<void> {
    if (want.parameters?.['showNotices']===true) AppStorage.setOrCreate('showNotices',true)
    if (want.action !== 'ohos.want.action.sendData') return
    const store=new Store(this.context)
    if (!store.enabled('allow.share')) {
      AppStorage.setOrCreate('inbox',JSON.stringify({error:'请先在隐私设置开启接收分享'}))
      return
    }
    try {
      const data=await systemShare.getSharedData(want)
      const files: string[]=[]
      const texts: string[]=[]
      for (const entry of data.getRecords()) {
        if (entry.uri && safeSharedURI(entry.uri,store.bundleName)) files.push(entry.uri)
        if (entry.content) texts.push(entry.content)
      }
      if (files.length>4 || texts.join('\n').length>12000 || !files.length && !texts.length) throw new Error('分享最多 4 个文件或 12000 字')
      const payload: Obj={id:uuid(),text:texts.join('\n'),files:files}
      AppStorage.setOrCreate('inbox',JSON.stringify(payload))
    } catch (_) { AppStorage.setOrCreate('inbox',JSON.stringify({error:'没有可读的分享内容，请重新选择文件'})) }
  }
  // 创建窗口后装载首页，前后台变化继续通过应用状态通知活跃页面。
  onWindowStageCreate(stage: window.WindowStage): void { stage.loadContent('pages/Index') }
  onForeground(): void { AppStorage.setOrCreate('activeApp',true) }
  onBackground(): void { AppStorage.setOrCreate('activeApp',false) }
}
