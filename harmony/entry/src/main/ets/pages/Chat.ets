import { colorsFor } from './Theme'
import { DraftCache } from '../core/Drafts'
import { curves } from '@kit.ArkUI'
import { closeAfterDrag, revealFraction } from './DrawerMotion'
import { Device, names, clockLabel } from '../core/Device'
import { Obj, str, id, num, obj, rows, dateText, wav, applyMessage, applyReceipts, hasMessageAudio, showMessageText, replyActions, livePermission } from '../core/Wire'
import { message, uuid, b64 } from '../core/Api'
import { Recorder } from '../core/Audio'
import { Player, VoiceClips, copy, attachment, fileName, imageURL, pick, save, cache, mediaBytes, share, mimeOf } from '../core/Media'
import { VoiceBar } from './VoiceBar'
import { Phone } from './Phone'
import { Preview } from './Preview'
import { Place } from './Place'
import { Point } from '../core/MapMath'
import { feedback } from '../core/Haptics'
import { BackTitle, panelStyle, barPadding, gutter, headerHeight } from './Kit'
import { Glyph, Action, Segments, OptionRow, toast, failure, confirm, choose, danger } from './Kit'

// 一份草稿保存文字、附件、录音和本次发送标识。切换对话后能够恢复未发送内容。
class Draft {
  text: string=''
  items: Obj[]=[]
  voice: Obj={}
  mode: string='chat'
  client: string=uuid()
}
@Component
export struct Chat {
  @StorageProp('skyTheme') skyTheme: boolean=false
  @StorageProp('skyScenery') skyScenery: boolean=true
  device: Device=AppStorage.get<Device>('device')!
  prefs: Obj={}
  @Link identity: Obj
  caps: Obj={}
  initialBots: Obj[]=[]
  settings: (route:string)=>void=()=>{}
  onChat: ()=>boolean=()=>false
  @Link layer: string
  @Link inbox: string
  @StorageLink('activeApp') @Watch('appState') active: boolean=true
  @StorageLink('backCount') @Watch('back') backCount: number=0
  @StorageLink('font') font: number=16
  @State bots: Obj[]=[]
  @State bot: Obj={}
  @State conversation: string=''
  @State messages: Obj[]=[]
  @State tools: Obj[]=[]
  @State draft: string=''
  @State items: Obj[]=[]
  @State voice: Obj={}
  @State mode: string='chat'
  @State audioMode: boolean=false
  @State recording: boolean=false
  @State cancelling: boolean=false
  @State seconds: number=0
  @State busy: boolean=false
  @State adding: boolean=false
  private lastShared: string=''
  @State loading: boolean=false
  @State error: string=''
  @State following: boolean=true
  @State disconnected: boolean=false
  @State receiptID: string=''
  private denied: string[]=[]
  private frame: number=-1
  private forceBottom: boolean=false
  @State expanded: string[]=[]
  @State playing: string=''
  @State showSheet: boolean=false
  @State sheet: string=''
  @State query: string=''
  @State results: Obj[]=[]
  @State info: string=''
  @State drawerTab: number=0
  @State drawerSearch: string=''
  @State history: Obj[]=[]
  @State historyError: string=''
  @State selected: Obj={}
  @State place: Obj={}
  @State transcript: Obj[]=[]
  @State callInfo: Obj={}
  @State reveal: number=0
  private drawerWidth: number=360
  private closing: boolean=false
  @State acting: boolean=false
  @State held: boolean=false
  private cached?: DraftCache
  private drafts: Map<string,Draft>=new Map()
  private client: string=uuid()
  private generation: number=0
  private historyRevision: number=0
  private videoTimer: number=-1
  private mic: Recorder=new Recorder()
  private clock: number=-1
  private finger: number=0
  private player: Player=new Player()
  private clips: VoiceClips=new VoiceClips()
  private promptedSource: string=''
  @State locating: string=''
  private scroll: Scroller=new Scroller()
  private polling: boolean=false
  private previous: string=''
  private sharedKey: string=''
  private focusPoint?: Point
  private alive: boolean=true
  // 进入聊天时优先恢复最近使用的机器人，失效后再按可用机器人列表选择。
  aboutToAppear(): void {
    this.cached=new DraftCache(this.device.ctx.cacheDir,this.device.api.scope)
    this.bots=this.initialBots
    const choices=this.bots.filter(b=>!b['archived'])
    const last=this.device.store.get('recent.'+this.device.api.base)
    const initial=choices.find(b=>id(b)===last)||choices.sort((a,b)=>str(b,'updated_at').localeCompare(str(a,'updated_at')))[0]
    if (initial) {
      this.switchTo(initial)
    }
    else this.error='请在管理后台启用机器人'
    this.videoTimer=setInterval(()=>this.poll(),2000)
  }
  // 页面离开后使在途回调失效，停止录音、播放和定时更新，避免在隐藏页面继续刷新。
  aboutToDisappear(): void {
    this.persistDraft()
    this.alive=false
    this.generation++
    this.cancelHold()
    this.player.stop()
    clearInterval(this.videoTimer)
    clearTimeout(this.frame)
  }
  private appState(): void {
    if (!this.active) {
      this.persistDraft()
      this.cancelHold()
      this.player.stop()
      this.playing=''
      if (this.layer==='call') this.layer=''
    } else if (this.layer==='' && this.inbox) this.layer='share'
  }
  private back(): void {
    if (this.layer==='drawer') this.dismissDrawer()
    else if (this.layer==='preview') this.mediaLayer(this.previous,this.sharedKey)
    else if (this.layer==='map') this.mediaLayer('',this.sharedKey)
    else if (this.layer==='share') {this.inbox='';this.layer=''}
    else if (this.layer==='record') this.openDrawer(1)
    else this.layer=''
  }
  private draftKey(): string {return id(this.bot)}
  // 在当前服务和聊天范围内保存草稿，临时切换机器人后仍能找到原输入。
  private persistDraft(): void {
    if (this.device.api.closed || !id(this.bot)) return
    const data: Obj={text:this.draft,client:this.client,conversation:this.conversation,mode:this.mode}
    if (this.items.length) data['items']=this.items
    if (this.voice['data']) data['voice']=this.voice
    try { this.cached?.save(id(this.bot),data) } catch (e) { failure(e as Error) }
  }
  private stash(): void {
    this.persistDraft()
    const draft=new Draft()
    draft.text=this.draft
    draft.items=this.items
    draft.voice=this.voice
    draft.client=this.client
    draft.mode=this.mode
    this.drafts.set(this.draftKey(),draft)
  }
  private restore(): void {
    const draft=this.drafts.get(this.draftKey())
    const value=draft || new Draft()
    if (!draft) {
      const saved=this.cached?.restore(id(this.bot)) || {}
      if (Object.keys(saved).length) {
        value.text=str(saved,'text')
        value.mode=str(saved,'mode','chat')
        value.client=str(saved,'client',uuid())
        value.items=rows(saved['items'])
        value.voice=obj(saved['voice'])
      }
    }
    this.draft=value.text
    this.items=value.items
    this.voice=value.voice
    this.mode=value.mode
    this.client=value.client
    this.audioMode=false
  }
  // 切换机器人前保存原会话状态，新对话的消息和工具数据不能复用旧列表。
  private async switchTo(bot: Obj): Promise<void> {
    if (this.busy || this.recording) {toast('请先结束当前发送');return}
    this.stash()
    this.playing=''
    this.player.stop()
    this.clips=new VoiceClips()
    this.locating=''
    this.bot=bot
    this.conversation=str(bot,'conversation_id')
    if (!bot['archived']) {
      this.device.store.put('recent.'+this.device.api.base,id(bot))
      AppStorage.setOrCreate('portraitBotName',str(bot,'name'))
    }
    this.messages=[]
    this.tools=[]
    this.denied=[]
    this.receiptID=''
    this.disconnected=false
    this.expanded=[]
    this.following=true
    this.restore()
    if (this.layer==='drawer') this.dismissDrawer()
    await this.load()
  }
  // 消息和工具记录分别加载，只有请求代次仍然一致时才把结果交给当前页面。
  private async load(): Promise<void> {
    const rev=++this.generation
    this.error=''
    this.loading=false
    if (!this.conversation) return
    this.loading=true
    try {
      const path='/conversations/'+this.conversation
      const items=await this.device.api.list(path+'/messages')
      const tools=await this.device.api.list(path+'/tool-runs')
      if (rev===this.generation) {
        this.messages=items
        this.tools=tools
        this.bottom(this.following)
      }
    } catch(e) { if (rev===this.generation) this.error=message(e as Error) }
    finally { if (rev===this.generation) this.loading=false }
  }
  // 同一帧内的多次增量更新合并滚动。主动发送时强制跟随，用户查看历史时保留阅读位置。
  private bottom(force: boolean=false): void {
    if (force) {this.following=true;this.forceBottom=true}
    if (this.frame!==-1 || !this.following || !this.forceBottom && !this.device.store.enabled('autoScroll')) return
    this.frame=setTimeout(()=>{
      this.frame=-1
      if (this.alive && this.following && this.messages.length) {
        this.scroll.scrollToIndex(this.messages.length-1+(this.voice['data'] && this.busy?1:0),false,ScrollAlign.END)
      }
      this.forceBottom=false
    },0)
  }
  // 仅在页面活跃且没有其他检查进行时轮询，兼顾系统操作回执和异步视频任务。
  private async poll(): Promise<void> {
    if (!this.alive || !this.active || this.loading || this.polling || this.layer) return
    const rev=this.generation
    const fresh=this.tools.filter(t=>{
      const a=obj(t['result'])
      return !a['action_id'] || str(a,'status')!=='pending' || Date.parse(str(a,'expires_at'))>Date.now()
    })
    if (fresh.length!==this.tools.length) this.tools=fresh
    const jobs: string[]=[]
    for (const msg of this.messages) {
      for (const file of rows(msg['attachments'])) if (str(file,'kind')==='video_job' && !['succeeded','failed','canceled'].includes(str(file,'state'))) jobs.push(id(file))
    }
    this.polling=true
    try {
      // 仍在流式接收的消息由原请求更新。这里按批次查询已转入后台跟踪的消息。
      const pending=this.messages.filter(m=>!!m['operation'] && str(m,'status')!=='streaming').slice(0,32)
      if (pending.length) {
        const denied=this.denied.slice()
        const answer=await this.device.api.get('/conversations/'+this.conversation+'/operations','POST',
          {ids:pending.map(m=>id(m)),client_context:this.device.snapshot(),denied:denied})
        if (rev!==this.generation || !this.alive) return
        this.denied=this.denied.filter(k=>!denied.includes(k))
        this.disconnected=false
        const updates=rows(answer['updates'])
        for (const update of updates) {
          if (update['operation']) continue
          const index=this.messages.findIndex(m=>id(m)===id(update))
          // 结果对应的气泡可能已经在视口外，保留跳转标识，避免直接打断用户查看历史。
          if (index<0) continue
          if (index!==this.messages.length-1 || !this.following) this.receiptID=id(update)
          if (index>0) {
            const source=id(this.messages[index-1])
            this.tools=this.tools.filter(t=>str(t,'name')!=='device.request_permission' ||
              str(obj(t['result']),'source_message_id')!==source)
          }
        }
        this.messages=applyReceipts(this.messages,updates)
        this.bottom()
      }
      if (this.busy) return
      for (const job of jobs) {
        const result=await this.device.api.get('/video-generations/'+job)
        if (rev!==this.generation || this.busy) return
        if (['succeeded','failed','canceled'].includes(str(result,'state'))) {await this.load();break}
      }
    } catch (_) {if (rev===this.generation) this.disconnected=true} finally {this.polling=false}
  }
  private async refreshBots(): Promise<void> {
    const bots=await this.device.api.list('/companions')
    this.bots=bots
    this.bot=bots.find(b=>id(b)===id(this.bot)) || this.bot
  }
  private async refreshIdentity(revision: number): Promise<void> {
    try {
      const data=await this.device.api.get('/me/profile')
      if (this.alive && revision===this.historyRevision && this.layer==='drawer') this.identity=data
    } catch (_) { /* Keep the last known profile when offline. */ }
  }
  // 加载抽屉使用的机器人与历史信息，显示与收起动画独立于数据请求。
  private async openDrawer(index: number=0): Promise<void> {
    if (this.recording || this.busy || this.closing) return
    const rev=++this.historyRevision
    this.refreshIdentity(rev)
    this.drawerTab=index
    this.drawerSearch=''
    this.history=[]
    this.historyError=''
    if (this.layer!=='drawer') {
      this.reveal=this.device.store.enabled('motion')?0:1
      this.layer='drawer'
    }
    try {
      if (!index) await this.refreshBots()
      else {
        const records=await this.device.api.list('/conversations?kind=call')
        if (rev===this.historyRevision) this.history=records
      }
    } catch (e) { if (rev===this.historyRevision) this.historyError=message(e as Error) }
  }
  private revealDrawer(dragged: boolean): void {
    if (this.closing || this.layer!=='drawer' || this.reveal===1) return
    if (!this.device.store.enabled('motion')) { this.reveal=1;return }
    const spring=dragged?curves.springMotion(0.25,0.94):curves.springMotion(0.32,1)
    this.getUIContext().animateTo({curve:spring},()=>{this.reveal=1})
  }
  private dismissDrawer(destination: string=''): void {
    if (this.closing || this.layer!=='drawer') return
    this.historyRevision++
    this.closing=true
    const finish=():void=>{
      this.closing=false
      if (!this.alive || this.layer!=='drawer') return
      this.layer=''
      if (destination) this.settings(destination)
    }
    if (!this.device.store.enabled('motion') || this.reveal===0) { finish();return }
    this.getUIContext().animateTo({duration:185,curve:Curve.EaseIn,onFinish:finish},()=>{this.reveal=0})
  }
  private async historyAction(item: Obj): Promise<void> {
    if (this.drawerTab===0) {this.switchTo(item);return}
    this.callInfo=item
    this.transcript=await this.device.api.list('/conversations/'+id(item)+'/messages')
    this.layer='record'
  }
  private async erase(item: Obj): Promise<void> {
    if (this.busy || !await confirm('删除通话记录？','会同时删除本次通话的字幕。','删除')) return
    await this.device.api.get('/conversations/'+id(item),'DELETE')
    this.history=this.history.filter(row=>id(row)!==id(item))
    this.refreshBots().catch(failure)
  }
  private async attach(kind: string): Promise<void> {
    this.showSheet=false
    if (this.busy) return
    this.busy=true
    this.adding=true
    try {
      if (!this.device.allowed(kind)) await this.device.grant(kind)
      const uris=await pick(this.device.ctx,kind)
      if (uris.length+this.items.length>4) throw new Error('每轮最多 4 个附件')
      for (const uri of uris) this.items=this.items.concat([await attachment(this.device.api,uri)])
      this.client=uuid()
    } catch (e) { failure(e as Error) }
    finally {this.busy=false;this.adding=false}
  }
  // 只有在确实需要发送消息时才创建缺失的会话，避免仅浏览机器人就产生空记录。
  private async ensureChat(): Promise<string> {
    if (this.conversation) return this.conversation
    const current=await this.device.api.get('/conversations','POST',{title:'新对话',companion_id:id(this.bot),kind:'chat'})
    this.drafts.delete(this.draftKey())
    this.conversation=id(current)
    this.bot['conversation_id']=id(current)
    return this.conversation
  }
  // 将普通输入与系统分享统一到一条发送路径，组装请求前先固定输入和当前对话代次。
  private async send(shared?: Obj): Promise<void> {
    if (this.busy || this.loading || this.recording) return
    if (!id(this.bot) || this.bot['archived']) { toast('请先选择已开启的机器人');return }
    const audio=!shared && !!this.voice['data']
    const content=shared?str(shared,'text'):audio?'':this.draft.trim()
    let files=shared||audio?[] as Obj[]:this.items
    const client=shared?id(shared):audio?id(this.voice):this.client
    const mode=shared||audio?'chat':this.mode
    if (!audio && !shared && !files.length && !content) {toast('请输入文字或添加附件');return}
    if (content.length>12000) {toast('每条消息最多 12000 字');return}
    this.busy=true
    this.error=''
    const rev=++this.generation
    let accepted=false
    let done=false
    const api=this.device.api
    try {
      const key=await this.ensureChat()
      const base='/conversations/'+key
      if (rev!==this.generation) return
      if (shared) {
        if (this.lastShared===client) {
          // 重试同一份分享时先核对服务端回执，已经接收的内容只需重新加载历史。
          try {
            const receipt=await api.get(base+'/message-receipts/'+client)
            if (receipt['accepted']) { this.inbox='';await this.load();return }
          } catch (_) {}
        }
        this.lastShared=client
        const uris=(shared['files']||[]) as string[]
        for (const uri of uris) files.push(await attachment(api,uri))
      }
      // 图片可以随本轮直接提交，其他文件通过上传后取得的附件标识引用。
      const images=files.filter(f=>!!f['data'])
      const ids=files.filter(f=>!f['data']).map(f=>id(f))
      const configured=obj(this.caps['configured'])
      if ((mode==='video' || mode==='image') && configured[mode]===false) throw new Error('请先在管理后台配置'+(mode==='image'?'图片':'视频')+'生成模型')
      if (mode==='chat' && images.length && configured['vision']===false) throw new Error('请先在管理后台配置图片理解模型')
      if (rev!==this.generation) return
      if (mode==='video') {
        if (ids.length || !content) throw new Error('请填写视频描述，参考素材仅支持图片')
        await api.get(base+'/videos','POST',{prompt:content,images:images,client_id:client})
        this.resetDraft()
        toast('视频任务已提交')
        await this.load()
        return
      }
      // 本轮携带设备权限快照与客户端消息标识，分别用于工具决策和断线后的接收确认。
      const payload: Obj={client_context:this.device.snapshot(),content:content,mode:mode,client_message_id:client,images:images,attachments:ids}
      if (audio) {
        const input: Obj={name:'voice.wav',content_type:'audio/wav',data:str(this.voice,'data')}
        payload['audio']=input
      }
      let detail=''
      this.following=true
      let source=''
      await api.stream(base+'/messages',payload,(type,data)=>{
        if (rev!==this.generation) return
        if (type==='start') {
          source=id(obj(data['user']))
          accepted=true
          if (shared) this.inbox=''
          else if (audio) {this.voice={};this.persistDraft()}
          else this.resetDraft()
        }
        if (type==='tool') {
          this.tools=this.tools.filter(t=>id(t)!==id(data)).concat([data])
          if (this.alive && this.active && this.onChat() && !this.showSheet) {
            this.handlePrompt(data,key,source,rev).catch(failure)
          }
          if (str(data,'name').startsWith('calendar.')) this.device.calendars.tick().catch(failure)
        } else if (type==='error') detail=str(data,'message','回复未完成')
        else this.messages=applyMessage(this.messages,type,data)
        if (type==='done') done=true
        this.bottom(type==='start')
      })
      if (detail || !done) throw new Error(detail || '回复连接中断，请刷新记录')
    } catch(e) {
      if (rev!==this.generation) return
      this.error=message(e as Error)
      if (this.conversation && !accepted && mode!=='video') {
        try {
          const path='/conversations/'+this.conversation
          const recorded=audio?(await api.list(path+'/messages')).some(m=>str(obj(m['audio']),'client_id')===client):
            !!(await api.get(path+'/message-receipts/'+client))['accepted']
          if (recorded) {
            if (shared) this.inbox=''
            else if (audio) {this.voice={};this.persistDraft()}
            else this.resetDraft()
            await this.load()
          }
        } catch (_) {}
      }
    } finally {this.busy=false}
  }
  private resetDraft(): void {
    this.items=[]
    this.mode='chat'
    this.draft=''
    this.client=uuid()
    this.persistDraft()
  }
  private async cancel(): Promise<void> {
    this.generation++
    this.device.api.stop()
    if (this.conversation) await this.device.api.get('/conversations/'+this.conversation+'/cancel','POST')
    await this.load()
  }
  private async shareTo(bot: Obj): Promise<void> {
    if (this.busy || this.recording || !this.inbox || !this.device.allowed('share')) return
    const shared=obj(JSON.parse(this.inbox))
    if (this.loading) return
    await this.switchTo(bot)
    if (this.layer!=='share' || id(this.bot)!==id(bot)) return
    if (this.error) {toast(this.error);return}
    this.layer=''
    await this.send(shared)
  }
  private cancelHold(): void {
    this.held=false
    this.mic.stop()
    this.recording=false
    clearInterval(this.clock)
  }
  // 录音结束时区分上滑取消和正常发送，超时自动结束也要经过同一套清理逻辑。
  private finish(cancel: boolean): void {
    this.held=false
    if (!this.recording) return
    const pcm=this.mic.stop()
    this.recording=false
    clearInterval(this.clock)
    if (cancel) {
      if (this.cancelling) feedback(this.device.store,true)
      return
    }
    if (pcm.length<16000) { toast('说话时间太短');return }
    this.voice={id:uuid(),data:b64.encodeToStringSync(new Uint8Array(wav(pcm))),duration_ms:pcm.length/32}
    this.send()
  }
  private async hold(y: number): Promise<void> {
    if (this.busy || this.recording || this.loading || this.voice['data']) return
    if (!this.device.allowed('microphone')) {
      try { await this.device.grant('microphone');toast('已允许，请重新按住说话') } catch(e) {failure(e as Error)}
      return
    }
    this.player.stop()
    this.finger=y
    this.cancelling=false
    this.recording=true
    this.held=true
    this.seconds=0
    try {
      await this.mic.start(()=>{},reason=>{if(reason) toast(reason);this.finish(!!reason||this.cancelling)},60)
      if (this.recording && this.held) {
        feedback(this.device.store)
        this.clock=setInterval(()=>this.seconds++,1000)
      }
    } catch(e) {this.cancelHold();failure(e as Error)}
  }
  private async dial(): Promise<void> {
    if (this.busy || this.recording || this.bot['archived'] || !id(this.bot)) return
    if (!this.device.allowed('microphone')) await this.device.grant('microphone')
    this.player.stop()
    this.layer='call'
  }
  // 只处理与当前消息有关的权限请求或设备动作，避免切换机器人后触发上一段对话的授权。
  private async handlePrompt(tool: Obj,conversation: string,source: string,rev: number): Promise<void> {
    const permission=livePermission(tool,this.device.store.device,conversation,source)
    if (!permission || this.promptedSource===source || this.acting) return
    const a=obj(tool['result'])
    if (str(tool,'name')==='device.get_location') {
      if (this.device.state('location')==='disabled' || this.device.state('location')==='unavailable' ||
        !this.device.allowed('maps')) return
      this.promptedSource=source
      this.locating=str(a,'action_id')
      try {
        const ok=await confirm('在聊天中显示当前位置？',
          '仅获取一次位置，将坐标和精度发送到你的栖伴服务，并在当前对话显示地图。','分享一次')
        if (this.currentLocation(a,rev)) await this.execute(a,!ok)
      } finally {
        if (this.locating===str(a,'action_id')) this.locating=''
      }
      return
    }
    this.promptedSource=source
    try {
      if (await this.device.promptTool(tool,conversation,source) && rev===this.generation && this.alive) this.clearPermission(a)
    } catch(e) {
      if (rev===this.generation) { this.denied.push(id(tool));this.clearPermission(a) }
      throw e as Error
    }
  }
  private currentLocation(a: Obj,rev: number): boolean {
    return this.alive && this.active && this.onChat() && rev===this.generation && this.device.allowed('maps') &&
      str(a,'conversation_id')===this.conversation && Date.parse(str(a,'expires_at'))>Date.now()
  }
  private clearPermission(a: Obj): void {
    this.tools=this.tools.filter(t=>{
      const r=obj(t['result'])
      return str(r,'status')!=='permission_required' || str(r,'permission')!==str(a,'permission') ||
        str(r,'source_message_id')!==str(a,'source_message_id')
    })
  }
  // 系统操作串行执行。应用内已禁用时引导至隐私设置，系统拒绝时记录对应请求供下一轮回报。
  private async execute(a: Obj,cancel: boolean=false): Promise<void> {
    if (this.acting) return
    this.acting=true
    try {
      const permission=str(a,'permission')
      if (!cancel && (this.device.state(permission)==='disabled' || permission==='location' && !this.device.allowed('maps'))) {
        this.settings('privacy')
        return
      }
      if (str(a,'status')==='permission_required') {
        const tool=this.tools.find(t=>str(t,'name')==='device.request_permission' &&
          str(obj(t['result']),'source_message_id')===str(a,'source_message_id'))
        try {
          if (!cancel) await this.device.grant(permission)
        } finally {
          if (tool && (cancel || !this.device.allowed(permission))) this.denied.push(id(tool))
          this.clearPermission(a)
        }
        return
      }
      const rev=this.generation
      const valid=permission==='location' && this.layer!=='call'?():boolean=>this.currentLocation(a,rev):undefined
      const result=await this.device.action(a,cancel,(name,phone)=>this.contactChoice(name,phone),valid)
      if (result['local_error']) toast(str(result,'local_error'))
      this.clearPermission(a)
      this.tools=this.tools.map(t=>{
        if (str(obj(t['result']),'action_id')===str(a,'action_id')) t['result']=result
        return t
      })
      if (result['fallback']) toast('该分类无法直达，已打开系统设置')
      if (['located','opened'].includes(str(result,'status')) && ['location','maps'].includes(permission) &&
        str(a,'conversation_id')===this.conversation) this.bottom()
      if (str(result,'permission')==='clock' && str(result,'status')==='scheduled') toast('系统已接收定时任务，可在应用设置中取消')
    } finally {this.acting=false;this.poll()}
  }
  private async contactChoice(name: string,number: string): Promise<void> {
    const index=await choose(name+' '+number,['打开拨号器','添加到草稿'])
    if (index===0) this.device.dial(number).catch(failure)
    if (index===1) { this.draft+=name+' '+number;this.audioMode=false;this.client=uuid() }
  }
  private mediaLayer(next: string,key: string): void {
    this.sharedKey=this.device.store.enabled('motion')?key:''
    if (!this.sharedKey) { this.layer=next;return }
    const closing=next===''
    this.getUIContext().animateTo({duration:closing?210:270,curve:Curve.EaseOut},()=>{this.layer=next})
  }
  private map(action: Obj,key: string='',point?: Point): void {
    this.place=action
    this.focusPoint=point
    this.mediaLayer('map',key)
  }
  private actions(index: number): Obj[] {
    return replyActions(this.messages,index,this.tools,this.device.store.device,Date.now()).filter(a=>
      str(a,'status')!=='permission_required' || !this.device.allowed(str(a,'permission')))
  }
  private showPreview(file: Obj,key: string=''): void {
    this.player.stop()
    this.previous=this.layer
    this.selected=file
    this.mediaLayer('preview',key)
  }
  // 播放语音条时以消息标识关联播放器，切换目标或结束播放需要同步重置动画。
  private async play(msg: Obj,tts: boolean=false): Promise<void> {
    const previous=this.playing
    this.player.stop()
    this.playing=''
    if (previous===id(msg)) return
    const key=id(msg)
    this.playing=key
    try {
      const bytes=tts?await this.device.api.raw('/voice/speech','POST',{text:str(msg,'content').slice(0,4000),conversation_id:this.conversation}):
        await this.clips.read(this.device.api,key)
      if (this.playing===key && this.active) await this.player.play(this.device.ctx,bytes)
    } finally { if (this.playing===key) this.playing='' }
  }
  private async fileMenu(file: Obj): Promise<void> {
    const name=str(file,'name','文件')
    if (str(file,'kind')==='video_job') {
      const v=await choose('视频创作',['检查状态','停止生成'])
      if (v===1 && !await confirm('停止视频生成？','服务方可能已产生费用。')) return
      if (v>=0) {
        const result=await this.device.api.get('/video-generations/'+id(file),v===1?'DELETE':'GET')
        toast(str(result,'state','已提交'))
        this.load()
      }
      return
    }
    const i=await choose(name,file['text']?['预览','保存','分享','查看文字']:['预览','保存','分享'])
    if (i===0) this.showPreview(file)
    if (i===3) this.detail(str(file,'text'))
    if (i===1 || i===2) {
      const data=await mediaBytes(this.device.api,file)
      if (i===1) await save(this.device.ctx,name,data)
      else await share(this.device.ctx,await cache(this.device.ctx,data,name),name)
    }
  }
  private async menu(msg: Obj): Promise<void> {
    const audio=obj(msg['audio'])
    const key=id(msg)
    const options=['复制文字','朗读内容','检查功能配置','会话记忆']
    if (msg['memory_job_id']) options.push('记忆整理状态')
    const choice=await choose('消息选项',hasMessageAudio(msg)?['播放 / 停止',this.expanded.includes(key)?'收起文字':'转文字','复制文字','保存音频','分享音频','检查功能配置']:options)
    if (choice<0) return
    if (hasMessageAudio(msg)) {
      if (choice===0) await this.play(msg)
      if (choice===1) this.expanded=this.expanded.includes(key)?this.expanded.filter(k=>k!==key):this.expanded.concat([key])
      if (choice===2) copy(str(msg,'content'))
      if (choice===3 || choice===4) {
        const data=await this.clips.read(this.device.api,key)
        const name=str(audio,'name','语音.wav')
        if (choice===3) await save(this.device.ctx,name,data)
        else await share(this.device.ctx,await cache(this.device.ctx,data,name),name)
      }
      if (choice===5) this.settings('diagnose')
    } else {
      if (choice===0) copy(str(msg,'content'))
      if (choice===1) await this.play(msg,true)
      if (choice===2) this.settings('diagnose')
      if (choice===3 || choice===4) {
        const data=await this.device.api.get(choice===3?'/conversations/'+this.conversation+'/memory-state':'/memory-jobs/'+str(msg,'memory_job_id'))
        const unclear = choice===4 && str(obj(data['result']),'outcome')==='needs_clarification'
        const statusText = str(data,'detail') || (unclear ? '还没确定是哪条记忆，请补充具体的人或事。' : '暂时没有整理详情')
        this.detail(choice===4 ? statusText : JSON.stringify(data,null,2))
      }
    }
  }
  private detail(text: string): void {this.info=text;this.sheet='info';this.showSheet=true}
  private async search(): Promise<void> {
    if (!this.query.trim()) return
    const args: Obj={query:this.query}
    const run=await this.device.api.get('/tools/execute','POST',{name:'search.web',arguments:args,idempotency_key:uuid()})
    if (str(run,'state')!=='succeeded') throw new Error(str(run,'error','搜索暂不可用'))
    this.results=rows(obj(run['result'])['results'])
    if (!this.results.length) toast('暂无搜索结果')
  }

  private list(): Obj[] {
    return (this.drawerTab===0?this.bots:this.history).filter(item=>
      (str(item,'name')+str(item,'title')+str(item,'companion_name')).toLowerCase().includes(this.drawerSearch.toLowerCase()))
  }
  private callSummary(item: Obj): string {
    const states: Record<string,string>={'connecting':'未接通','connected':'通话中','ended':'已结束','failed':'未接通'}
    const seconds=num(item,'duration_seconds')
    return (states[str(item,'call_status')] || '通话记录')+'  '+Math.floor(seconds/60)+' 分 '+seconds%60+' 秒'
  }
  private drawerLabel(item: Obj): string {
    if (this.drawerTab===0) return (item['archived']?'已停用 · ':'')+(str(item,'last_message') || str(item,'description') || '开始聊天')
    return dateText(str(item,'created_at'))+'  '+this.callSummary(item)
  }
  private shared(): Obj {return obj(JSON.parse(this.inbox||'{}'))}
  private sharedFiles(): string[] {return (this.shared()['files']||[]) as string[]}
  private localFile(uri: string): Obj {return {uri:uri,name:fileName(uri),content_type:mimeOf(fileName(uri))}}
  @Builder
  drawerFooter() {
    Column({space:10}) {
      Divider().color(colorsFor(this.skyTheme).line)
      Row({space:8}) {
        Button({type:ButtonType.Normal}) {
          Row({space:10}) {
            Stack() {
              if (str(this.identity,'user_avatar')) {
                Image('data:image/jpeg;base64,'+str(this.identity,'user_avatar')).width(40).height(40).objectFit(ImageFit.Cover).borderRadius(20)
              } else if (str(this.identity,'user_name').trim()) {
                Text(Array.from(str(this.identity,'user_name').trim())[0]).fontSize(18)
                  .fontColor(colorsFor(this.skyTheme).accent).fontWeight(FontWeight.Medium)
              } else {
                SymbolGlyph($r('sys.symbol.person')).fontSize(20).fontColor([colorsFor(this.skyTheme).accent])
              }
            }.width(40).height(40).borderRadius(20).backgroundColor(colorsFor(this.skyTheme).tint)
            Text(str(this.identity,'user_name').trim() || '栖伴用户').fontSize(16).fontWeight(FontWeight.Medium)
              .fontColor(colorsFor(this.skyTheme).ink).maxLines(1).textOverflow({overflow:TextOverflow.Ellipsis}).layoutWeight(1)
          }.width('100%').alignItems(VerticalAlign.Center)
        }.layoutWeight(1).constraintSize({minHeight:56}).padding({left:4,right:4}).backgroundColor(Color.Transparent).borderRadius(24)
          .accessibilityText('个人主页，'+(str(this.identity,'user_name').trim() || '栖伴用户')).onClick(()=>this.dismissDrawer('home'))
        Button({type:ButtonType.Normal}) {
          Row({space:7}) {
            SymbolGlyph($r('sys.symbol.square_grid_2x2')).fontSize(18).fontColor([colorsFor(this.skyTheme).ink])
            Text('更多').fontSize(15).fontColor(colorsFor(this.skyTheme).ink).fontWeight(FontWeight.Medium)
          }.alignItems(VerticalAlign.Center)
        }.constraintSize({minHeight:48}).padding({left:14,right:14}).borderRadius(24)
          .backgroundColor(colorsFor(this.skyTheme).controlSurface).accessibilityText('更多').onClick(()=>this.dismissDrawer('more'))
      }.width('100%').alignItems(VerticalAlign.Center)
    }.width('100%')
  }
  @Builder
  drawer() {
    Stack({alignContent:Alignment.Start}) {
      Column().width('100%').height('100%').backgroundColor('#510A1B15').opacity(this.reveal)
        .onClick(()=>this.dismissDrawer()).accessibilityText('关闭侧栏')
      Column({space:12}) {
        Row() {
          Text('最近联系').fontSize(23).fontWeight(FontWeight.Bold)
            .fontColor(colorsFor(this.skyTheme).ink).layoutWeight(1).maxLines(1).textOverflow({overflow:TextOverflow.Ellipsis})
          Glyph({icon:$r('sys.symbol.xmark'),label:'关闭',press:()=>this.dismissDrawer()})
        }.width('100%').alignItems(VerticalAlign.Center).constraintSize({minHeight:headerHeight})
        Segments({labels:['机器人','通话记录'],selected:this.drawerTab,pick:i=>this.openDrawer(i)})
        Search({value:this.drawerSearch,placeholder:'搜索'}).onChange(v=>this.drawerSearch=v).height(48)
        List() {
          if (this.historyError) {
            ListItem() { Text(this.historyError).fontColor(danger) }
          } else if (!this.list().length) {
            ListItem() { Text('暂无记录').fontColor(colorsFor(this.skyTheme).muted).padding(20) }
          }
          ForEach(this.list(),(item:Obj)=>{
            ListItem() {
              Row({space:10}) {
                Column({space:5}) {
                  Text(this.drawerTab===0?str(item,'name'):str(item,'companion_name','通话'))
                    .fontSize(18).fontWeight(FontWeight.Medium).fontColor(colorsFor(this.skyTheme).ink).maxLines(1)
                  Text(this.drawerLabel(item)).fontColor(colorsFor(this.skyTheme).muted).fontSize(13).maxLines(2).textOverflow({overflow:TextOverflow.Ellipsis})
                }.layoutWeight(1).alignItems(HorizontalAlign.Start).onClick(()=>this.historyAction(item).catch(failure)).constraintSize({minHeight:48})
                if (this.drawerTab===1) {
                  Glyph({icon:$r('sys.symbol.trash'),label:'删除通话记录',press:()=>this.erase(item).catch(failure)})
                }
              }.width('100%').alignItems(VerticalAlign.Center).padding({top:12,bottom:12,left:12})
                .backgroundColor(this.drawerTab===0 && id(item)===id(this.bot)?colorsFor(this.skyTheme).tint:Color.Transparent).borderRadius(18)
            }
          })
        }.layoutWeight(1).width('100%')
        this.drawerFooter()
      }.width('86%').constraintSize({maxWidth:360}).height('100%').backgroundColor(colorsFor(this.skyTheme).paper)
        .padding({left:gutter,right:gutter,top:barPadding,bottom:16})
      .borderRadius({topRight:28,bottomRight:28}).translate({x:((this.reveal-1)*100)+'%'})
      .onAreaChange((_,area)=>{this.drawerWidth=Number(area.width)||360})
      .onAppear(()=>this.revealDrawer(false))
      .gesture(PanGesture({direction:PanDirection.Left,distance:10})
        .onActionUpdate(e=>{if(!this.closing) this.reveal=revealFraction(e.offsetX,this.drawerWidth)})
        .onActionEnd(e=>{
          if (closeAfterDrag(e.offsetX,e.velocityX,this.drawerWidth)) this.dismissDrawer()
          else this.revealDrawer(true)
        }).onActionCancel(()=>this.revealDrawer(true)))
    }.width('100%').height('100%')
  }
  @Builder
  inboxPage() {
    Column({space:14}) {
      BackTitle({title:'发送给',label:'取消分享',back:()=>this.back()})
      Scroll() {
        Column({space:12}) {
          if (this.shared()['error']) {Text(str(this.shared(),'error')).fontColor(danger)}
          if (this.shared()['text']) {Text(str(this.shared(),'text')).fontColor(colorsFor(this.skyTheme).ink).maxLines(5)}
          ForEach(this.sharedFiles(),(uri:string)=>{
            Row({space:10}) {
              if (mimeOf(fileName(uri)).startsWith('image/')) {Image(uri).width(64).height(64).borderRadius(12)}
              else { SymbolGlyph($r('sys.symbol.folder')).fontSize(24).fontColor([colorsFor(this.skyTheme).accent]) }
              Text(fileName(uri)).fontSize(15).fontColor(colorsFor(this.skyTheme).ink).layoutWeight(1)
              Text('预览').fontColor(colorsFor(this.skyTheme).accent)
            }.width('100%').constraintSize({minHeight:56}).onClick(()=>this.showPreview(this.localFile(uri)))
          })
          if (!this.shared()['error']) {
            Text('选择后直接发送').fontSize(14).fontColor(colorsFor(this.skyTheme).muted)
            ForEach(this.bots.filter((b:Obj)=>!b['archived']),(b:Obj)=>{
              OptionRow({title:str(b,'name'),detail:str(b,'description'),press:()=>this.shareTo(b).catch(failure)})
            })
          }
        }.width('100%').alignItems(HorizontalAlign.Start)
      }.layoutWeight(1)
    }.padding({left:gutter,right:gutter,top:barPadding,bottom:16}).width('100%').height('100%').backgroundColor(colorsFor(this.skyTheme).canvas)
  }
  @Builder
  callRecord() {
    Column({space:16}) {
      BackTitle({title:str(this.callInfo,'companion_name')+' · 通话记录',label:'返回通话记录',back:()=>this.back()})
      Text(dateText(str(this.callInfo,'created_at'))+'  '+this.callSummary(this.callInfo)).fontSize(14).fontColor(colorsFor(this.skyTheme).muted)
      if (!this.transcript.length) {Text('没有通话字幕').fontColor(colorsFor(this.skyTheme).muted)}
      List({space:16}) {
        ForEach(this.transcript,(line:Obj)=>{
          ListItem() {
            Column({space:6}) {
              Text(str(line,'role')==='user'?'你':str(this.callInfo,'companion_name')).fontColor(colorsFor(this.skyTheme).muted).fontSize(13)
              Text(str(line,'content')).fontSize(this.font).fontColor(colorsFor(this.skyTheme).ink).copyOption(CopyOptions.LocalDevice)
            }.alignItems(HorizontalAlign.Start)
          }
        })
      }.layoutWeight(1)
    }.width('100%').height('100%').padding({left:gutter,right:gutter,top:barPadding,bottom:16}).backgroundColor(colorsFor(this.skyTheme).canvas)
  }
  @Builder
  actionChip(a: Obj,key: string) {
    if (['located','opened'].includes(str(a,'status'))) {
      Column() {
        Place({device:this.device,action:a,maps:obj(this.caps['maps']),sharedKey:key,open:p=>this.map(a,key,p)})
      }.width(242).constraintSize({maxWidth:'92%'})
    } else if (this.locating && this.locating===str(a,'action_id')) {
      Row({space:8}) {
        LoadingProgress().width(18).height(18).color(colorsFor(this.skyTheme).accent)
        Text(this.acting?'正在定位…':'等待确认位置分享').fontSize(14).fontColor(colorsFor(this.skyTheme).muted)
      }.constraintSize({minHeight:48})
    } else {
      Row({space:8}) {
        SymbolGlyph(['location','maps'].includes(str(a,'permission'))?$r('sys.symbol.location_up'):$r('sys.symbol.lock'))
          .fontSize(19).fontColor([colorsFor(this.skyTheme).accent])
        Column({space:3}) {
          Text(str(a,'title') || names[str(a,'permission')]+'权限').fontSize(15).fontWeight(FontWeight.Medium).fontColor(colorsFor(this.skyTheme).ink)
          if (str(a,'action')==='device.get_location') {
            Text('仅分享给本次对话').fontSize(13).fontColor(colorsFor(this.skyTheme).muted)
          } else if (clockLabel(obj(a['parameters'])) || str(a,'reason')) {
            Text(clockLabel(obj(a['parameters'])) || str(a,'reason')).fontSize(13).fontColor(colorsFor(this.skyTheme).muted)
          }
        }.layoutWeight(1).alignItems(HorizontalAlign.Start)
        Button(this.actionLabel(a)).fontColor(colorsFor(this.skyTheme).paper).backgroundColor(colorsFor(this.skyTheme).primaryAction).fontSize(14)
          .constraintSize({minHeight:48,maxWidth:'40%'}).onClick(()=>this.execute(a).catch(failure))
        Glyph({icon:$r('sys.symbol.xmark'),label:'取消操作',press:()=>this.execute(a,true).catch(failure)})
      }.width('100%').constraintSize({maxWidth:420}).padding({top:4,bottom:4})
        .alignItems(VerticalAlign.Center).enabled(!this.acting)
    }
  }
  private actionLabel(a: Obj): string {
    const key=str(a,'permission')
    if (this.device.state(key)==='disabled' || key==='location' && !this.device.allowed('maps')) return '隐私设置'
    if (str(a,'status')==='permission_required') return '授权'
    if (key==='location') return '分享一次'
    if (key==='maps') return '查看'
    if (key==='clock') return '设置'
    return '打开'
  }
  @Builder
  activityChip(op: Obj) {
    Row({space:10}) {
      if (this.device.store.enabled('motion') && str(op,'phase')!=='approval') {
        LoadingProgress().width(18).height(18).color(colorsFor(this.skyTheme).accent)
      } else {
        SymbolGlyph($r('sys.symbol.clock')).fontSize(18).fontColor([colorsFor(this.skyTheme).accent])
      }
      Column({space:2}) {
        Text(str(op,'title')).fontSize(15).fontWeight(FontWeight.Medium).fontColor(colorsFor(this.skyTheme).ink)
        Text(this.disconnected?'重新连接中':str(op,'phase')==='approval'?'等待确认':str(op,'phase')==='running'?'处理中':'正在跟踪')
          .fontSize(12).fontColor(colorsFor(this.skyTheme).accent)
      }.alignItems(HorizontalAlign.Start).flexShrink(1)
    }.accessibilityGroup(true)
  }
  // 优先定位刚返回结果的消息，其次选择不在当前跟随位置的未完成操作。
  private operationIndex(): number {
    return this.messages.findIndex((m,i)=>id(m)===this.receiptID ||
      (!this.receiptID && !!m['operation'] && (!this.following || i<this.messages.length-1)))
  }
  private jumpToOperation(): void {
    const i=this.operationIndex()
    if (i<0) return
    this.following=i===this.messages.length-1
    this.scroll.scrollToIndex(i,false,ScrollAlign.CENTER)
    this.receiptID=''
  }
  // 统一构建双方气泡，依据角色、媒体类型、操作状态决定展示内容和可用手势。
  @Builder
  bubble(msg: Obj, mine: boolean,index: number) {
    Column({space:6}) {
      Column({space:8}) {
        if (hasMessageAudio(msg)) {
          VoiceBar({mine:mine,resolveDuration:()=>this.clips.duration(this.device.api,id(msg)),
            duration:num(obj(msg['audio']),'duration_ms'),playing:this.playing===id(msg),
            play:()=>this.play(msg).catch(failure),menu:()=>this.menu(msg).catch(failure)})
        }
        if (msg['operation']) {
          this.activityChip(obj(msg['operation']))
         } else if (msg['activity']) {
          this.activityChip(obj(msg['activity']))
        } else if (showMessageText(msg, this.expanded.includes(id(msg)))) {
          Text(str(msg,'content')).fontSize(this.font).fontColor(mine?colorsFor(this.skyTheme).sentInk:colorsFor(this.skyTheme).ink).lineHeight(this.font*1.58)
            .enableDataDetector(!mine).dataDetectorConfig({types:[TextDataDetectorType.URL]})
            .gesture(LongPressGesture().onAction(()=>this.menu(msg).catch(failure)))
        }
        ForEach(rows(msg['images']),(image:Obj,i:number)=>{
          Image(imageURL(image)).width(206).constraintSize({maxWidth:'100%',maxHeight:268}).autoResize(true).borderRadius(14)
            .geometryTransition('img-'+id(msg)+'-'+i,{follow:true})
            .objectFit(ImageFit.Contain).onClick(()=>this.showPreview(image,'img-'+id(msg)+'-'+i))
            .gesture(LongPressGesture().onAction(()=>this.fileMenu(image).catch(failure)))
        })
        ForEach(rows(msg['attachments']),(file:Obj)=>{
          Row({space:10}) {
            if (str(file,'kind')==='video_job') {
              this.activityChip({title:'生成视频',phase:'listening'})
            } else {
            SymbolGlyph(str(file,'kind')==='audio'?$r('sys.symbol.waveform'):str(file,'kind').startsWith('video')?$r('sys.symbol.video'):$r('sys.symbol.folder')).fontSize(21).fontColor([mine?colorsFor(this.skyTheme).sentIcon:colorsFor(this.skyTheme).accent])
            Text(str(file,'name','文件')).fontColor(mine?colorsFor(this.skyTheme).sentInk:colorsFor(this.skyTheme).ink).fontSize(15).maxLines(3)
            }
          }.constraintSize({minHeight:48,maxWidth:'100%'}).onClick(()=>{
            if (str(file,'kind')==='video_job') this.fileMenu(file).catch(failure)
            else this.showPreview(file)
          }).gesture(LongPressGesture().onAction(()=>this.fileMenu(file).catch(failure)))
        })
        if (!msg['activity'] && !msg['operation'] && !str(msg,'content') && !msg['audio'] && !rows(msg['images']).length && !rows(msg['attachments']).length) {
          Text(str(msg,'status')==='streaming'?'···':'回复未完成').fontColor(mine?colorsFor(this.skyTheme).sentInk:colorsFor(this.skyTheme).muted)
        }
        ForEach(rows(msg['capability_diagnostics']),(r:Obj)=>{
          OptionRow({title:str(r,'name'),detail:str(r,'summary'),press:()=>this.settings('diagnose')})
        })
      }.constraintSize({maxWidth:mine?'84%':'90%'}).alignItems(mine?HorizontalAlign.End:HorizontalAlign.Start)
      .padding({left:14,right:14,top:msg['audio']?0:10,bottom:msg['audio'] && !this.expanded.includes(id(msg))?0:10})
      .backgroundColor(mine?colorsFor(this.skyTheme).sentBubble:(colorsFor(this.skyTheme).controlSurface))
      .borderRadius({topLeft:mine?18:6,topRight:mine?6:18,bottomLeft:18,bottomRight:18})
      if (!mine) {
        ForEach(this.actions(index),(a:Obj,i:number)=>{this.actionChip(a,'map-'+id(msg)+'-'+str(a,'action_id',String(i)))})
      }
    }.width('100%').alignItems(mine?HorizontalAlign.End:HorizontalAlign.Start)
  }
  @Builder
  startChat() {
    Column({space:16}) {
      SymbolGlyph($r('sys.symbol.leaf')).fontSize(44).fontColor([colorsFor(this.skyTheme).leaf])
      Text('今天，想聊些什么？').fontSize(26).fontWeight(FontWeight.Medium).fontColor(colorsFor(this.skyTheme).ink)
      Text('一点近况，或一个没想清楚的念头。').fontSize(15).fontColor(colorsFor(this.skyTheme).muted)
      ForEach(['今天发生了一件小事','有件事，想一起想想','我想让你记住一个偏好'],(s:string)=>{
        Text(s).fontSize(15).fontColor(colorsFor(this.skyTheme).ink).padding({left:16,right:16,top:14,bottom:14})
          .constraintSize({minHeight:48}).backgroundColor(colorsFor(this.skyTheme).controlSurface).borderRadius(22).onClick(()=>{this.draft=s;this.audioMode=false;this.client=uuid()})
      })
    }.width('100%').alignItems(HorizontalAlign.Start).padding({top:36,bottom:20})
  }
  @Builder
  itemAction(icon: Resource,label: string,kind: string) {
    Column({space:6}) {
      Stack() { SymbolGlyph(icon).fontSize(23).fontColor([colorsFor(this.skyTheme).accent]) }.width(48).height(48).backgroundColor(colorsFor(this.skyTheme).tint).borderRadius(18)
      Text(label).fontColor(colorsFor(this.skyTheme).ink).fontSize(13).width('100%').textAlign(TextAlign.Center)
    }.layoutWeight(1).alignItems(HorizontalAlign.Center).onClick(()=>{
      if (['camera','photos','files'].includes(kind)) this.attach(kind)
      else {this.mode=kind;this.showSheet=false;this.audioMode=false;this.client=uuid()}
    }).accessibilityGroup(true)
  }
  @Builder
  panel() {
    Scroll() {
      Column({space:16}) {
        Row() {
          Text(this.sheet==='add'?'发送':this.sheet==='info'?'详情':'会话工具').fontSize(18).fontWeight(FontWeight.Medium).fontColor(colorsFor(this.skyTheme).ink).layoutWeight(1)
          Glyph({icon:$r('sys.symbol.xmark'),label:'关闭',press:()=>this.showSheet=false})
        }.width('100%').alignItems(VerticalAlign.Center)
        if (this.sheet==='add') {
          Row() {
            this.itemAction($r('sys.symbol.camera'),'拍照','camera')
            this.itemAction($r('sys.symbol.picture_on_square'),'相册','photos')
            this.itemAction($r('sys.symbol.folder'),'文件','files')
          }.width('100%')
          Divider().color(colorsFor(this.skyTheme).line)
          Text('创作').fontSize(14).fontColor(colorsFor(this.skyTheme).muted)
          Row() {
            this.itemAction($r('sys.symbol.wand_and_stars'),'生成图片','image')
            this.itemAction($r('sys.symbol.video'),'生成视频','video')
            Column().layoutWeight(1)
          }.width('100%')
        } else if (this.sheet==='info') {
          Text(this.info).fontSize(15).fontColor(colorsFor(this.skyTheme).ink).copyOption(CopyOptions.LocalDevice)
        } else {
          Text((obj(this.caps['tools'])['enabled']?'自动工具已开启':'自动工具未开启')+'  ·  MCP '+num(obj(this.caps['tools']),'mcp_enabled')+' 个').fontColor(colorsFor(this.skyTheme).muted)
          Search({value:this.query,placeholder:'联网搜索'}).height(48).onChange(t=>this.query=t).onSubmit(()=>this.search().catch(failure))
          Action({title:'搜索互联网',press:()=>this.search().catch(failure)})
          ForEach(this.results,(r:Obj)=>{
            OptionRow({title:str(r,'title'),detail:str(r,'snippet'),press:()=>{
              if (/^https?:\/\//.test(str(r,'url'))) this.device.ctx.openLink(str(r,'url')).catch(failure)
            }})
          })
          OptionRow({title:'检查功能配置',press:()=>{this.showSheet=false;this.settings('diagnose')}})
          if (this.conversation) {
            OptionRow({title:'当前会话记忆',press:()=>this.device.api.get('/conversations/'+this.conversation+'/memory-state').then(r=>this.detail(JSON.stringify(r,null,2))).catch(failure)})
            OptionRow({title:'刷新记录',press:()=>{this.showSheet=false;this.load()}})
          }
        }
      }.alignItems(HorizontalAlign.Start).width('100%').padding({left:gutter,right:gutter,bottom:24,top:barPadding})
    }
  }
  @Builder
  composer() {
    if (this.recording) {
      Text((this.cancelling?'松开取消':'松开发送 · 上滑取消')+'   '+(60-this.seconds)+' 秒').fontSize(15)
        .fontColor(this.cancelling?danger:colorsFor(this.skyTheme).accent).padding(12)
    }
    if (this.voice['data'] && !this.busy) {
      Row() {
        Action({title:'重新发送语音',press:()=>this.send()})
        Action({title:'试听',press:()=>this.player.play(this.device.ctx,b64.decodeSync(str(this.voice,'data')).buffer as ArrayBuffer).catch(failure)})
        Action({title:'丢弃',destructive:true,press:()=>this.voice={}})
      }
    }
    if (this.items.length || this.mode!=='chat') {
      Scroll() {
        Row({space:8}) {
          if (this.mode!=='chat') {Action({title:(this.mode==='video'?'生成视频':'生成图片')+' ×',press:()=>this.mode='chat'})}
          ForEach(this.items,(file:Obj,i:number)=>{
            Row() {
              if (file['data']) { Image(imageURL(file)).width(52).height(52).borderRadius(10).onClick(()=>this.showPreview(file)) }
              else { Text(str(file,'name')).fontColor(colorsFor(this.skyTheme).ink).fontSize(14).constraintSize({maxWidth:120}).maxLines(2).onClick(()=>this.showPreview(file)) }
              Glyph({icon:$r('sys.symbol.xmark'),label:'移除附件',press:()=>{this.items=this.items.filter((_,j)=>i!==j);this.client=uuid()}})
            }
          })
        }
      }.scrollable(ScrollDirection.Horizontal).width('100%').align(Alignment.Start).enabled(!this.busy)
    }
    Row({space:4}) {
      Glyph({label:'添加附件和创作',press:()=>{if(!this.busy){this.sheet='add';this.showSheet=true}}})
      if (this.audioMode) {
        Text(this.recording?(this.cancelling?'松开取消':'松开发送'):'按住说话').fontSize(16).fontColor(colorsFor(this.skyTheme).ink)
          .textAlign(TextAlign.Center).layoutWeight(1).height(48).borderRadius(24).backgroundColor(this.recording?colorsFor(this.skyTheme).tint:colorsFor(this.skyTheme).paper)
          .onTouch(e=>{
            if (e.type===TouchType.Down) this.hold(e.touches[0].windowY)
            if (e.type===TouchType.Move && this.held) this.cancelling=e.touches[0].windowY<this.finger-60
            if (e.type===TouchType.Up || e.type===TouchType.Cancel) this.finish(this.cancelling || e.type===TouchType.Cancel)
          })
      } else {
        TextArea({text:this.draft,placeholder:this.mode==='chat'?'想说什么，都可以…':'描述想创作的内容'})
          .layoutWeight(1).fontSize(16).lineHeight(24).backgroundColor(Color.Transparent).fontColor(colorsFor(this.skyTheme).ink)
          .padding({left:4,right:4,top:12,bottom:12}).maxLines(5)
          .constraintSize({minHeight:48,maxHeight:144}).onChange(t=>{this.draft=t;this.client=uuid()}).enabled(!this.busy)
      }
      Glyph({icon:this.audioMode?$r('sys.symbol.keyboard'):$r('sys.symbol.mic'),label:this.audioMode?'键盘输入':'语音消息',press:()=>{
        if(!this.busy && !this.recording) this.audioMode=!this.audioMode
      }})
      if (!this.audioMode || this.busy) {
        Glyph({icon:this.busy?$r('sys.symbol.xmark'):$r('sys.symbol.arrow_up'),label:this.busy?'停止回复':'发送',solid:true,
          press:()=>{if (this.busy) { if (!this.adding) this.cancel().catch(failure) } else this.send()}})
      }
    }.alignItems(VerticalAlign.Center).padding(5).width('100%').backgroundColor(colorsFor(this.skyTheme).paper).borderRadius(29)
      .border({width:1,color:colorsFor(this.skyTheme).composerEdge})
      .shadow({radius:12,color:'#0C103828',offsetY:3})
  }
  @Builder
  main() {
    Column({space:6}) {
      Row({space:4}) {
        Glyph({icon:$r('sys.symbol.line_3_horizontal'),label:'打开侧边栏',press:()=>this.openDrawer()})
        Column({space:2}) {
          Row({space:6}) {
            Text(str(this.bot,'name','聊天')).fontSize(20).fontWeight(FontWeight.Medium).fontColor(colorsFor(this.skyTheme).ink).maxLines(1)
              .textOverflow({overflow:TextOverflow.Ellipsis}).constraintSize({maxWidth:'85%'})
            SymbolGlyph($r('sys.symbol.chevron_down')).fontSize(12).fontColor([colorsFor(this.skyTheme).muted])
          }
          if (this.busy) { Text(this.adding?'正在添加附件…':'对方正在输入…').fontColor(colorsFor(this.skyTheme).accent).fontSize(12) }
        }.alignItems(HorizontalAlign.Start).layoutWeight(1).constraintSize({minHeight:48}).justifyContent(FlexAlign.Center)
          .onClick(()=>{this.sheet='tools';this.showSheet=true}).accessibilityText(str(this.bot,'name')+'，会话工具')
        Glyph({icon:$r('sys.symbol.phone'),label:'语音通话',press:()=>this.dial().catch(failure)})
      }.width('100%').constraintSize({minHeight:headerHeight}).alignItems(VerticalAlign.Center)
        .padding({left:gutter-12,right:gutter-12})
      if (this.loading) { LoadingProgress().width(36).color(colorsFor(this.skyTheme).accent) }
      List({scroller:this.scroll,space:12}) {
        if (!this.messages.length && !this.loading) { ListItem() {this.startChat()} }
        ForEach(this.messages,(msg:Obj,index:number)=>{
          ListItem() { this.bubble(msg,str(msg,'role')==='user',index) }
            .onAreaChange((old,area)=>{if(index===this.messages.length-1 && old.height!==area.height)this.bottom()})
        },(msg:Obj)=>id(msg)+'-'+str(msg,'content').length+'-'+str(msg,'status')+'-'+rows(msg['images']).length+'-'+rows(msg['attachments']).length+'-'+!!msg['audio']+'-'+str(obj(msg['operation']),'phase')+'-'+str(obj(msg['operation']),'title')+'-'+str(obj(msg['activity']),'title'))
        if (this.voice['data'] && this.busy) {
          ListItem() {
            Row() {
              Blank()
              Row({space:10}) {
                Text(Math.ceil(num(this.voice,'duration_ms')/1000)+'″').fontSize(16).fontColor(colorsFor(this.skyTheme).sentInk)
                LoadingProgress().width(20).height(20).color(colorsFor(this.skyTheme).sentIcon)
              }.padding({left:14,right:14}).constraintSize({minHeight:48,minWidth:116}).justifyContent(FlexAlign.End)
                .backgroundColor(colorsFor(this.skyTheme).sentBubble).borderRadius({topLeft:18,topRight:6,bottomLeft:18,bottomRight:18})
                .accessibilityText('正在发送语音消息')
            }.width('100%')
          }
        }
      }.width('100%').layoutWeight(1).padding({left:gutter-12,right:gutter-12}).scrollBar(BarState.Off)
      .onAreaChange((old,area)=>{if(old.height!==area.height)this.bottom()})
      .onDidScroll((offset:number,state:ScrollState)=>{
        if(offset<0 && state===ScrollState.Scroll){this.following=false;this.forceBottom=false}
      }).onReachEnd(()=>this.following=true)
      if (!this.following || this.operationIndex()>=0) {
        Row({space:8}) {
          if (this.operationIndex()>=0) {
            Button(this.receiptID?'查看操作结果':'查看进行中的操作').height(48).fontSize(14)
              .backgroundColor(colorsFor(this.skyTheme).tint).fontColor(colorsFor(this.skyTheme).ink)
              .onClick(()=>this.jumpToOperation())
          }
          if (!this.following) {
            Button('回到最新').height(48).fontSize(14).backgroundColor(colorsFor(this.skyTheme).controlSurface)
              .fontColor(colorsFor(this.skyTheme).accent).onClick(()=>this.bottom(true))
          }
        }
      }
      if (this.inbox && !this.layer) {Action({title:'继续分享',press:()=>this.layer='share'})}
      if (this.error) {
        Row() {
          Text(this.error).fontSize(14).fontColor(danger).layoutWeight(1).maxLines(4)
          Action({title:'刷新',press:()=>this.load()})
        }
      }
      if (this.bot['archived']) {Text('机器人已停用，仅可查看记录').fontColor(colorsFor(this.skyTheme).muted)}
      else {this.composer()}
    }.width('100%').height('100%').padding({left:12,right:12,top:barPadding,bottom:8})
      .bindSheet($$this.showSheet,this.panel(),panelStyle())
  }
  build() {
    Stack() {
      if (this.skyTheme && this.skyScenery && !this.layer && !this.messages.length && !this.loading && !this.busy) {
        Column() {
          Blank()
          Image($r('app.media.qiban_meadow')).width('100%').height('25%').objectFit(ImageFit.Cover)
        }.width('100%').height('100%').padding({bottom:76}).hitTestBehavior(HitTestMode.None).accessibilityLevel('no-hide-descendants')
      }
      this.main()
      if (this.layer==='drawer') { this.drawer() }
      else if (this.layer==='record') {this.callRecord()}
      else if (this.layer==='share') {this.inboxPage()}
      else if (this.layer==='call') {
        Phone({device:this.device,bot:id(this.bot),title:str(this.bot,'name'),options:obj(this.prefs['voice']),
          tool:a=>this.execute(a),hang:()=>{this.layer='';this.refreshBots().catch(failure)}})
      } else if (this.layer==='map') {
        Place({device:this.device,action:this.place,maps:obj(this.caps['maps']),full:true,
          sharedKey:this.sharedKey,origin:this.focusPoint,close:()=>this.back(),pickSource:()=>this.settings('maps')})
      } else if (this.layer==='preview') {
        Preview({device:this.device,item:this.selected,sharedKey:this.sharedKey,close:()=>this.back()})
      }
    }.width('100%').height('100%')
  }
}
