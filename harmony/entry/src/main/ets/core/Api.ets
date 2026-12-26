import { rcp } from '@kit.RemoteCommunicationKit'
import { util } from '@kit.ArkTS'
import { preferences } from '@kit.ArkData'
import { common } from '@kit.AbilityKit'
import asset from '@ohos.security.asset'
import { Obj, obj, rows, str, StreamEvents, Emit, assertPath, join } from './Wire'

export const uuid = (): string => util.generateRandomUUID()
export const encode = (s: string): Uint8Array => new util.TextEncoder().encodeInto(s)
export const decode = (b: ArrayBuffer): string => util.TextDecoder.create('utf-8').decodeToString(new Uint8Array(b))
export const b64 = new util.Base64Helper()
export function message(e: Error): string { return e.message || '操作未完成，请检查连接和系统权限' }

// Store 管理本机偏好、已保存服务和登录状态，服务标识用于隔离不同连接下的本地数据。
export class Store {
  private data: preferences.Preferences
  readonly device: string
  readonly bundleName: string
  constructor(ctx: common.Context) {
    this.bundleName = ctx.applicationInfo.name
    this.data = preferences.getPreferencesSync(ctx, { name: 'companion' })
    this.device = this.get('device') || 'hm-' + uuid()
    this.put('device', this.device)
  }
  get(key: string, fallback: string = ''): string { return this.data.getSync(key, fallback) as string }
  put(key: string, value: string): void {
    this.data.putSync(key, value)
    this.data.flush()
  }
  enabled(key: string, initial: boolean = true): boolean { return this.get(key, initial ? '1' : '0') === '1' }
  private alias(key: string): asset.AssetMap {
    const tags: asset.AssetMap = new Map()
    tags.set(asset.Tag.ALIAS, encode(key))
    return tags
  }
  // 通过系统提供的安全存储读取连接凭据，普通设置中只需保留相应引用。
  secret(key: string): string {
    const q = this.alias(key)
    q.set(asset.Tag.RETURN_TYPE, asset.ReturnType.ALL)
    try {
      const item = asset.querySync(q)[0]
      if (item) return util.TextDecoder.create().decodeToString(item.get(asset.Tag.SECRET) as Uint8Array)
    } catch (_) {}
    return ''
  }
  protect(key: string, value: string): void {
    const q = this.alias(key)
    if (!value) {
      if (this.secret(key)) asset.removeSync(q)
      return
    }
    q.set(asset.Tag.SECRET, encode(value))
    q.set(asset.Tag.CONFLICT_RESOLUTION, asset.ConflictResolution.OVERWRITE)
    asset.addSync(q)
  }
  // Non-secret service labels live in Preferences. Tokens stay in per-service system assets.
  services(): Obj[] {
    const current=this.get('address')
    const saved=rows(JSON.parse(this.get('services','[]')))
    const other=saved.filter(item=>str(item,'base')!==current)
    if (!current) return other
    // Installs from before multi-service support used the single 'session' asset.
    const active=saved.find(item=>str(item,'base')===current) || {base:current,label:'',id:'legacy'} as Obj
    return [active,...other]
  }
  private sessionKey(item: Obj): string {
    const key=str(item,'id')
    return key==='legacy'?'session':'service.'+key
  }
  private record(base: string): Obj {
    const item=this.services().find(entry=>str(entry,'base')===base)
    if (!item || !base) return {}
    const data=obj(JSON.parse(this.secret(this.sessionKey(item)) || '{}'))
    if (str(data,'base')!==base || !str(data,'token') || !(Date.parse(str(data,'expires_at'))>Date.now())) return {}
    return data
  }
  savedScopes(): string[] {
    return this.services().map(entry=>str(this.record(str(entry,'base')),'scope')).filter(scope=>!!scope)
  }
  restore(): Api {
    const data=this.record(this.get('address'))
    return new Api(str(data,'base'),str(data,'token'),str(data,'scope'))
  }
  renameService(base: string, label: string): void {
    const list=this.services()
    const item=list.find(entry=>str(entry,'base')===base)
    if (!item) throw new Error('服务已移除')
    item['label']=label.trim()
    this.put('services',JSON.stringify(list))
  }
  signOut(): void {
    const item=this.services().find(entry=>str(entry,'base')===this.get('address'))
    if (item) this.protect(this.sessionKey(item),'')
  }
  forget(base: string): void {
    const list=this.services()
    const item=list.find(entry=>str(entry,'base')===base)
    if (!item) return
    if (this.get('address')===base && str(this.record(base),'token')) throw new Error('请先退出当前服务')
    this.protect(this.sessionKey(item),'')
    if (base===this.get('address')) this.put('address','')
    this.put('services',JSON.stringify(list.filter(entry=>str(entry,'base')!==base)))
  }
  // 先用候选连接检查凭据，等待期间仍需确认用户没有离开页面或修改目标服务。
  async select(base: string, active: ()=>boolean): Promise<Api | undefined> {
    const data=this.record(base)
    const token=str(data,'token')
    if (!token) return undefined
    const candidate=new Api(base,token)
    try { await candidate.get('/settings') }
    catch (e) {
      if (candidate.unauthorized) return undefined
      throw e as Error
    } finally { candidate.close() }
    if (!active() || str(this.record(base),'token')!==token) return undefined
    this.put('services',JSON.stringify(this.services()))
    this.put('address',base)
    return new Api(base,token,str(data,'scope'))
  }
  async login(base: string, token: string, label: string, active: ()=>boolean): Promise<Api> {
    const candidate=new Api(base,token)
    const response=await candidate.get('/auth/session','POST',{mode:'device'}).finally(()=>candidate.close())
    const session=str(response,'token')
    if (!session || !(Date.parse(str(response,'expires_at'))>Date.now())) throw new Error('后端未签发有效设备令牌')
    if (!active()) throw new Error('已取消连接')
    const scope=uuid()
    const list=this.services()
    const existing=list.find(entry=>str(entry,'base')===base)
    const item: Obj={id:existing?str(existing,'id'):uuid(),base:base,label:label.trim()}
    this.protect(this.sessionKey(item),JSON.stringify({base:base,token:session,scope:scope,expires_at:str(response,'expires_at')}))
    this.put('services',JSON.stringify([item,...list.filter(entry=>str(entry,'base')!==base)]))
    this.put('address',base)
    return new Api(base,session,scope)
  }
}

// Api 封装同一服务下的请求与取消操作，切换服务时可整体关闭旧实例。
export class Api {
  readonly base: string
  readonly scope: string
  private token: string
  private session: rcp.Session = rcp.createSession()
  private streaming?: rcp.Request
  closed: boolean = false
  unauthorized: boolean = false
  constructor(base: string = '', token: string = '', scope: string = '') {
    this.scope=scope
    this.base = base
    this.token = token
    if (/[\x00-\x1f\x7f]/.test(token) || token.length > 4096) throw new Error('令牌格式有误')
  }
  stop(): void { if (this.streaming) this.session.cancel(this.streaming) }
  close(): void { if(this.closed) return; this.closed = true; this.session.cancel(); this.session.close() }
  // 统一处理请求地址、授权、响应状态和增量读取，具体业务接口只负责整理输入输出。
  private async fetch(path: string, method: string, body: string | ArrayBuffer = '', mime: string = 'application/json', emit?: Emit): Promise<ArrayBuffer> {
    if (this.closed || !this.base) throw new Error('请先连接个人服务')
    assertPath(path)
    const headers: rcp.RequestHeaders = { 'content-type': mime }
    if (this.token) headers.authorization = 'Bearer ' + this.token
    const request = new rcp.Request(this.base+'/api'+path,method,headers,method === 'GET' ? undefined : body)
    request.configuration = { transfer: { autoRedirect:false, timeout: { connectMs:15000, transferMs:240000 } } }
    let preview = ''
    if (emit) {
      const parser = new StreamEvents(emit)
      const decoder = util.TextDecoder.create('utf-8')
      this.streaming = request
      request.destination = (chunk: ArrayBuffer): void => {
        const part = decoder.decodeToString(new Uint8Array(chunk), { stream: true })
        if (preview.length < 4096) preview += part.slice(0,4096)
        parser.feed(part)
      }
    }
    try {
      const reply = await this.session.fetch(request)
      if (this.closed) throw new Error('已切换连接')
      if (reply.statusCode < 200 || reply.statusCode >= 300) {
        let detail = ''
        try { detail = str(obj(JSON.parse(preview || decode(reply.body!))), 'detail') } catch (_) {}
        this.unauthorized=reply.statusCode===401
        if (this.scope && this.unauthorized) AppStorage.setOrCreate('expiredBase',this.base)
        throw new Error(detail || '服务返回 HTTP '+reply.statusCode)
      }
      return reply.body || new ArrayBuffer(0)
    } finally { if (request === this.streaming) this.streaming = undefined }
  }
  async raw(path: string, method: string = 'GET', body: Obj = {}): Promise<ArrayBuffer> {
    return this.fetch(path, method, JSON.stringify(body))
  }
  async get(path: string, method: string = 'GET', body: Obj = {}): Promise<Obj> {
    const bytes = await this.raw(path,method,body)
    return bytes.byteLength ? obj(JSON.parse(decode(bytes))) : {}
  }
  async list(path: string): Promise<Obj[]> { return rows(JSON.parse(decode(await this.raw(path)))) }
  // 聊天通过事件流逐段返回，客户端应区分已收到部分数据与正常结束。
  async stream(path: string, body: Obj, emit: Emit): Promise<void> {
    await this.fetch(path,'POST',JSON.stringify(body),'application/json',emit)
  }
  async upload(path: string, name: string, mime: string, data: ArrayBuffer): Promise<Obj> {
    const boundary = 'partner-' + uuid()
    const safe = name.replace(/["\r\n\\/]/g,'_').slice(-120)
    const start = '--'+boundary+'\r\nContent-Disposition: form-data; name="file"; filename="'+safe+'"\r\nContent-Type: '+mime+'\r\n\r\n'
    const body = join([encode(start),new Uint8Array(data),encode('\r\n--'+boundary+'--\r\n')])
    return obj(JSON.parse(decode(await this.fetch(path,'POST',body.buffer,'multipart/form-data; boundary='+boundary))))
  }
}
