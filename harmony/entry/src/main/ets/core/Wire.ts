// Pure wire-format code shared by the application and offline regression tests.
export type Obj = Record<string, Object>
export function obj(value: Object | undefined): Obj {
  return value && typeof value === 'object' && !Array.isArray(value) ? value as Obj : {}
}
export function rows(value: Object | undefined): Obj[] {
  return Array.isArray(value) ? value as Obj[] : []
}
export function str(o: Obj, key: string, fallback: string = ''): string {
  const v = o[key]
  return typeof v === 'string' || typeof v === 'number' ? String(v) : fallback
}
export function num(o: Obj, key: string, fallback: number = 0): number {
  const v = o[key]
  return typeof v === 'number' && Number.isFinite(v) ? v : fallback
}
export function id(o: Obj): string { return str(o, 'id') }
// 把用户输入的服务入口规范化，后续路径在该地址之下构造，避免重复附加协议或路径。
export function cleanBase(input: string): string {
  let address = input.trim().replace(/\/+$/, '').replace(/\/api$/, '')
  if (!address.includes('://')) address = 'http://' + address
  const parts = address.match(/^https?:\/\/(\[[a-fA-F0-9:]+\]|[a-zA-Z0-9.-]+)(?::(\d+))?(\/[a-zA-Z0-9_.~/-]*)?$/)
  if (!parts || /(^|\/)\.{1,2}(\/|$)/.test(address) || (parts[2] && (+parts[2] < 1 || +parts[2] > 65535))) {
    throw new Error('请填写 IP 和端口或完整的 HTTP(S) 地址，支持反向代理路径')
  }
  if (!parts[1].startsWith('[') && parts[1].split('.').some(part=>!part || part.startsWith('-') || part.endsWith('-'))) throw new Error('主机名无效')
  if (/^[\d.]+$/.test(parts[1]) && (parts[1].split('.').length !== 4 ||
    parts[1].split('.').some(x => !x || +x > 255))) throw new Error('请检查 IPv4 地址')
  return address.replace(/\/+$/, '')
}
// 将一次性票据与当前服务地址组合成通话连接，业务请求继续使用原 HTTP 入口。
export class VoiceEndpoint {
  url: string
  headers: Record<string,string>={}
  constructor(base: string, ticket: string, nativeHeader: boolean) {
    if (!ticket || /[\r\n]/.test(ticket)) throw new Error('通话凭据无效，请重新拨打')
    this.url=cleanBase(base).replace(/^http/,'ws')+'/api/voice/realtime'
    if (nativeHeader) this.headers['X-Partner-Voice-Ticket']=ticket
    else this.url+='?ticket='+encodeURIComponent(ticket)
  }
}

export function assertPath(path: string): void {
  if (!/^\/[A-Za-z0-9_./-]+(\?[^#\s]*)?$/.test(path) || path.split('?')[0].includes('..') || path.split('?')[0].includes('//')) {
    throw new Error('接口路径无效')
  }
}
export type Emit = (type: string, data: Obj) => void

// Only the current live tool event may initiate a system prompt. Replaying a
// transcript or opening another bot must never request access.
export function livePermission(tool: Obj, device: string, conversation: string, source: string): string {
  const result=obj(tool['result'])
  if (!conversation || !source || str(tool,'state')!=='succeeded' || str(result,'device_id')!==device ||
    str(result,'conversation_id')!==conversation || str(result,'source_message_id')!==source) return ''
  const name=str(tool,'name'), permission=str(result,'permission')
  if (name==='device.request_permission' && str(result,'status')==='permission_required') return permission
  if (name==='device.get_location' && str(result,'action')===name && permission==='location' &&
    str(result,'status')==='pending' && str(result,'action_id') && Date.parse(str(result,'expires_at'))>Date.now()) return permission
  return ''
}
// source_message_id identifies the initiating user turn, not the visual owner.
// A bot may have several archived segments, each with its own conversation_id.
// 从本轮工具结果中提取需要本机介入的动作，供消息气泡与权限提示共同使用。
export function replyActions(messages: Obj[], index: number, tools: Obj[], device: string, now: number): Obj[] {
  if (!tools.length || index<1 || index>=messages.length) return []
  const reply=messages[index], request=messages[index-1]
  const conversation=str(request,'conversation_id')
  if (str(reply,'role')!=='assistant' || str(request,'role')!=='user' || !id(request) ||
    !conversation || str(reply,'conversation_id')!==conversation) return []
  const latest=index===messages.length-1
  const actions: Obj[]=[]
  for (const tool of tools) {
    const a=obj(tool['result'])
    if (str(tool,'state')!=='succeeded' || str(a,'device_id')!==device ||
      str(a,'conversation_id')!==conversation || str(a,'source_message_id')!==id(request)) continue
    const name=str(tool,'name'), status=str(a,'status')
    if (name==='device.request_permission' && status==='permission_required' && (latest || !!reply['operation'])) {
      actions.push(a)
      continue
    }
    if (!name.startsWith('device.') || name!==str(a,'action') || !str(a,'action_id')) continue
    if (status==='located' && name==='device.get_location' && a['location'] ||
        status==='opened' && name==='device.open_map' ||
        (latest || !!reply['operation']) && status==='pending' && Date.parse(str(a,'expires_at'))>now) actions.push(a)
  }
  return actions.filter(a=>str(a,'status')!=='permission_required' ||
    !actions.some(other=>!!other['action_id'] && str(a,'permission')===str(other,'permission')))
}

// JSONB can reorder keys between the streamed preview and the claim.
// Action fields are scalars or a flat weekday array. Preserve types and array order.
export function matchesClaim(preview: Obj, claim: Obj): boolean {
  if (preview['status']!=='pending' || claim['status']!=='claimed') return false
  for (const key of ['device_id','conversation_id','source_message_id','action_id','action','permission']) {
    if (!str(preview,key) || preview[key]!==claim[key]) return false
  }
  const original=preview['parameters'], received=claim['parameters']
  if (!original || typeof original!=='object' || Array.isArray(original) ||
      !received || typeof received!=='object' || Array.isArray(received)) return false
  const left=obj(original), right=obj(received)
  const keys=Object.keys(left)
  if (keys.length!==Object.keys(right).length) return false
  for (const key of keys) {
    if (JSON.stringify(left[key])!==JSON.stringify(right[key])) return false
  }
  return true
}

// 网络数据块可能从事件中间断开，持续缓存未读完的行，遇到完整边界再分发。
export class StreamEvents {
  private buffer: string = ''
  private emit: Emit
  constructor(emit: Emit) { this.emit = emit }
  feed(chunk: string): void {
    this.buffer += chunk
    let boundary = this.buffer.match(/\r?\n\r?\n/)
    while (boundary && boundary.index !== undefined) {
      const block = this.buffer.slice(0, boundary.index)
      this.buffer = this.buffer.slice(boundary.index + boundary[0].length)
      let name = 'message'
      const values: string[] = []
      for (const line of block.split(/\r?\n/)) {
        if (line.startsWith('event:')) name = line.slice(6).trim()
        if (line.startsWith('data:')) values.push(line.slice(5).trimStart())
      }
      if (values.length) this.emit(name, obj(JSON.parse(values.join('\n'))))
      boundary = this.buffer.match(/\r?\n\r?\n/)
    }
    if (this.buffer.length > 16 * 1024 * 1024) throw new Error('单条消息太大')
  }
}
// 对系统分享提供的资源地址做范围检查，避免直接按任意文件路径访问。
export function safeSharedURI(uri: string, bundle: string): boolean {
  const authority = uri.match(/^file:\/\/([^/]+)\//)
  if (!authority || !bundle || authority[1].toLowerCase()===bundle.toLowerCase() || !/^[a-z\d._-]+$/i.test(authority[1])) return false
  try {
    const path=decodeURIComponent(uri.split('?')[0])
    return !path.includes('\\') && !path.includes('\0') && !path.split('/').includes('..')
  } catch (_) { return false }
}
// 给录制的原始音频补充 WAV 文件头，采样率和字节长度必须与后面的 PCM 一致。
export function wav(pcm: Uint8Array): ArrayBuffer {
  const buf = new ArrayBuffer(44 + pcm.length)
  const view = new DataView(buf)
  view.setUint32(0, 0x52494646)
  view.setUint32(4, 36 + pcm.length, true)
  view.setUint32(8, 0x57415645)
  view.setUint32(12, 0x666d7420)
  view.setUint32(16, 16, true)
  view.setUint16(20, 1, true)
  view.setUint16(22, 1, true)
  view.setUint32(24, 16000, true)
  view.setUint32(28, 32000, true)
  view.setUint16(32, 2, true)
  view.setUint16(34, 16, true)
  view.setUint32(36, 0x64617461)
  view.setUint32(40, pcm.length, true)
  new Uint8Array(buf,44).set(pcm)
  return buf
}
export function join(chunks: Uint8Array[]): Uint8Array {
  const out = new Uint8Array(chunks.reduce((sum, chunk) => sum + chunk.length, 0))
  let at = 0
  for (const chunk of chunks) { out.set(chunk, at); at += chunk.length }
  return out
}
export function dateText(value: string): string {
  if (!value || !Number.isFinite(Date.parse(value))) return ''
  const d = new Date(value)
  return [d.getMonth()+1,d.getDate()].join('月')+'日 '+String(d.getHours()).padStart(2,'0')+':'+String(d.getMinutes()).padStart(2,'0')
}
// transcript_only describes the text, not the audio. MP3 duration may be unknown.
export function hasMessageAudio(msg: Obj): boolean {
  return !!msg.audio
}
export function showMessageText(msg: Obj, expanded: boolean): boolean {
  return !!str(msg, 'content') && (!hasMessageAudio(msg) || expanded)
}
// 按事件类型把增量合并到对应助手消息，媒体、文本和操作结果可分多次到达。
export function applyMessage(messages: Obj[], event: string, data: Obj): Obj[] {
  const next = messages.slice()
  if (event === 'start') {
    for (const key of ['user','assistant']) {
      const msg = obj(data[key])
      if (!id(msg)) continue
      const i = next.findIndex(x => id(x) === id(msg))
      if (i >= 0) next[i] = msg
      else next.push(msg)
    }
  } else if (next.length) {
    const msg = next[next.length-1]
    if (str(msg,'role') !== 'assistant' || str(data,'assistant_id',id(msg)) !== id(msg)) return next
    if (event === 'activity') msg.activity = data
    if (['delta','image','audio','attachment','operation','done','error'].includes(event)) delete msg.activity
    if (event === 'operation') msg.operation = obj(data.operation)
    if (event === 'delta') msg.content = str(msg,'content') + str(data,'text')
    if (event === 'audio') { msg.audio = obj(data.audio); msg.content = str(data,'transcript',str(msg,'content')) }
    if (event === 'image' || event === 'attachment') msg[event+'s'] = rows(msg[event+'s']).concat([obj(data[event])])
    if (event === 'done') msg.status = str(data,'status')
    if (event === 'capability_diagnosis') msg.capability_diagnostics = rows(data.reports)
  }
  return next
}

// Match by assistant ID even when a more recent turn is streaming.
// 合并后台回执时保留原消息顺序，按标识替换已经完成的操作，避免重复追加气泡。
export function applyReceipts(messages: Obj[], updates: Obj[]): Obj[] {
  return messages.map(msg=>{
    if (!msg['operation'] || str(msg,'role')!=='assistant') return msg
    const update=updates.find(v=>id(v)===id(msg))
    if (!update) return msg
    const next: Obj=Object.assign({},msg)
    if (update['operation']) next['operation']=update['operation']
    else {
      delete next['operation']
      next['content']=str(update,'content')
      next['status']=str(update,'status','completed')
    }
    return next
  })
}
