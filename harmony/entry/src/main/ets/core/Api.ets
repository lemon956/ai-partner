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
  restore(): Api {
    const data = obj(JSON.parse(this.secret('session') || '{}'))
    if (Date.parse(str(data,'expires_at')) <= Date.now()) return new Api()
    return new Api(str(data,'base'),str(data,'token'),str(data,'scope'))
  }
  async login(base: string, token: string): Promise<Api> {
    const candidate = new Api(base, token)
    const response = await candidate.get('/auth/session','POST',{ mode: 'device' }).finally(()=>candidate.close())
    const session = str(response,'token')
    if (!session) throw new Error('后端未签发设备令牌')
    const scope=uuid()
    this.protect('session',JSON.stringify({ base: base, token: session, scope:scope, expires_at: str(response,'expires_at') }))
    this.put('address',base)
    return new Api(base,session,scope)
  }
}

export class Api {
  readonly base: string
  readonly scope: string
  private token: string
  private session: rcp.Session = rcp.createSession()
  private streaming?: rcp.Request
  closed: boolean = false
  constructor(base: string = '', token: string = '', scope: string = '') {
    this.scope=scope
    this.base = base
    this.token = token
    if (/[\x00-\x1f\x7f]/.test(token) || token.length > 4096) throw new Error('令牌格式有误')
  }
  stop(): void { if (this.streaming) this.session.cancel(this.streaming) }
  close(): void { if(this.closed) return; this.closed = true; this.session.cancel(); this.session.close() }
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
        if (this.scope && reply.statusCode === 401) AppStorage.setOrCreate('expiredBase',this.base)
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
