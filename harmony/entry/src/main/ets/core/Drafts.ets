import { fileIo as fs } from '@kit.CoreFileKit'
import { Obj, obj, str } from './Wire'
import { decode, encode, uuid } from './Api'

// Unsent material stays inside the application's cache, scoped to a device login.
// Never include the bearer token or a local URI in the draft.
// 草稿按本机服务和对话隔离，重新进入页面时从对应文件恢复。
export class DraftCache {
  private folder: string
  private scope: string
  constructor(folder: string, scope: string) { this.folder=folder; this.scope=scope }
  private path(bot: string): string {
    if (!/^[\w-]{1,64}$/.test(bot) || !/^[\w-]{1,64}$/.test(this.scope)) return ''
    return this.folder+'/draft-'+this.scope+'-'+bot+'.json'
  }
  restore(bot: string): Obj {
    const path=this.path(bot)
    try {
      if (path && fs.accessSync(path) && fs.statSync(path).size<=16*1024*1024) return obj(JSON.parse(fs.readTextSync(path)))
    } catch (_) {}
    return {}
  }
  save(bot: string, data: Obj): void {
    const path=this.path(bot)
    if (!path) return
    if (!data['text'] && !data['voice'] && !data['items']) {
      if (fs.accessSync(path)) fs.unlinkSync(path)
      return
    }
    const bytes=encode(JSON.stringify(data))
    if (bytes.length>16*1024*1024) throw new Error('草稿过大，请先发送部分附件')
    const temp=path+'.'+uuid()
    const out=fs.openSync(temp,fs.OpenMode.CREATE|fs.OpenMode.WRITE_ONLY)
    try {
      if (fs.writeSync(out.fd,bytes.buffer)!==bytes.byteLength) throw new Error('本机空间不足，草稿未保存')
    } finally {fs.closeSync(out)}
    fs.renameSync(temp,path)
  }
}
// 清理不再需要的草稿缓存，避免切换或移除服务后继续长期占用空间。
export async function cleanup(folder: string,scopes: string[]): Promise<void> {
  for (const name of await fs.listFile(folder)) {
    if (!/^(partner-[\w-]+\.[a-zA-Z0-9]+|draft-[\w-]+\.json(\.[\w-]+)?)$/.test(name)) continue
    const path=folder+'/'+name
    try {
      if (name.startsWith('draft-') && !scopes.some(scope=>name.startsWith('draft-'+scope+'-')) ||
        name.startsWith('partner-') && Date.now()/1000-(await fs.stat(path)).mtime>24*3600) await fs.unlink(path)
    } catch (_) {}
  }
}
