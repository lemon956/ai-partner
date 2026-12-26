import { fileIo as fs } from '@kit.CoreFileKit'
import { Device } from './Device'
import { uuid, decode } from './Api'
import { copy } from './Media'
import { str, num } from './Wire'
import { cryptoFramework } from '@kit.CryptoArchitectureKit'

const maxBytes=100*1024*1024

export function hasPortrait(device: Device): boolean {
  try { return device.ctx.resourceManager.getRawFileListSync('portrait').some((file:string)=>file.endsWith('index.html')) }
  catch (_) { return false }
}

export async function copyPortraitPrompt(device: Device): Promise<void> {
  const prompt=await device.ctx.resourceManager.getRawFileContent('portrait/prompt.txt')
  copy(decode(prompt.buffer.slice(prompt.byteOffset,prompt.byteOffset+prompt.byteLength)))
}

// 文件命名限定在本机私有范围，避免把服务地址、令牌或机器人名称写进路径。
// File names never contain paths, URLs, tokens or companion names.
export class PortraitFiles {
  private device: Device
  private key: string
  private path: string
  readonly bot: string
  constructor(device: Device,bot: string) {
    this.device=device
    this.bot=bot
    let server=device.store.get('portrait.server.'+device.api.base)
    if (!server) {
      server=uuid()
      device.store.put('portrait.server.'+device.api.base,server)
    }
    this.key='portrait.sync.'+server+'.'+bot
    let file=device.store.get(this.key+'.file')
    if (!/^[a-fA-F0-9-]{36}$/.test(file)) {
      file=uuid()
      device.store.put(this.key+'.file',file)
    }
    // Preserve the private slot name. The renderer detects the actual format from its bytes.
    this.path=device.ctx.filesDir+'/portrait-'+file+'.glb'
  }
  exists(): boolean {
    try {return fs.accessSync(this.path)} catch (_) {return false}
  }
  mode(): string {
    const value=this.device.store.get(this.key)
    return value==='off' || (value==='custom' && this.exists()) ? value : 'builtin'
  }
  select(mode: string): void { this.device.store.put(this.key,mode) }
  angle(): number { return Number(this.device.store.get(this.key+'.angle','0')) }
  zoom(): number { return Number(this.device.store.get(this.key+'.zoom','1')) }
  async model(mode: string): Promise<ArrayBuffer> {
    if (mode!=='custom') {
      const bytes=await this.device.ctx.resourceManager.getRawFileContent('portrait/sprout.glb')
      return bytes.buffer.slice(bytes.byteOffset,bytes.byteOffset+bytes.byteLength)
    }
    const file=await fs.open(this.path,fs.OpenMode.READ_ONLY)
    try {
      const size=(await fs.stat(file.fd)).size
      if(size<1 || size>maxBytes)throw new Error('形象文件大小异常')
      const data=new ArrayBuffer(size)
      if(await fs.read(file.fd,data)!==size)throw new Error('形象文件不完整')
      return data
    } finally { await fs.close(file) }
  }
  frame(): string { return this.device.store.get(this.key+'.frame','custom') }
  label(): string { return this.device.store.get(this.key+'.name','小芽') }
  // 先获取机器人绑定的形象元数据，再决定沿用缓存、下载新模型或恢复内置形象。
  async sync(): Promise<boolean> {
    if(!/^[a-zA-Z0-9_-]{1,72}$/.test(this.bot))throw new Error('无效的机器人')
    const api=this.device.api
    const path='/companions/'+this.bot+'/portrait'
    const meta=await api.get(path)
    const id=str(meta,'id','invalid')
    const size=num(meta,'size')
    if(api!==this.device.api || api.closed)throw new Error('连接已切换')
    if(!id) {
      if(!this.exists() && !this.device.store.get(this.key+'.id'))return false
      await this.remove()
      this.device.store.put(this.key+'.frame','custom')
      this.device.store.put(this.key+'.id','')
      this.device.store.put(this.key+'.name','小芽')
      return true
    }
    if(!/^[a-f0-9]{64}$/.test(id)||size<1||size>maxBytes)throw new Error('无效的形象信息')
    const framing=str(meta,'frame')
    const next=framing==='full'||framing==='bust'?framing:'custom'
    if(this.exists() && id===this.device.store.get(this.key+'.id') && fs.statSync(this.path).size===size){
      if(this.frame()===next)return false
      this.device.store.put(this.key+'.frame',next)
      this.device.store.put(this.key+'.angle','0')
      this.device.store.put(this.key+'.zoom','1')
      return true
    }
    const bytes=await api.raw(path+'/'+id)
    if(bytes.byteLength!==size)throw new Error('形象下载不完整')
    const md=cryptoFramework.createMd('SHA256')
    await md.update({data:new Uint8Array(bytes)})
    const sum=(await md.digest()).data
    let actual=''
    for(let i=0;i<sum.length;i++)actual+=sum[i].toString(16).padStart(2,'0')
    if(actual!==id)throw new Error('形象校验未通过')
    if(api!==this.device.api || api.closed)throw new Error('连接已切换')
    await this.saveModel(bytes)
    this.device.store.put(this.key+'.frame',next)
    this.device.store.put(this.key+'.id',id)
    this.device.store.put(this.key+'.name',str(meta,'name','后台形象'))
    this.device.store.put(this.key+'.angle','0')
    this.device.store.put(this.key+'.zoom','1')
    if(this.mode()!=='off')this.select('custom')
    return true
  }
  // 保存新文件前先完成内容准备，避免渲染器读取下载中的不完整模型。
  private async saveModel(draft:ArrayBuffer): Promise<void> {
    const temp=this.path+'.'+uuid()
    try {
      const file=await fs.open(temp,fs.OpenMode.CREATE|fs.OpenMode.WRITE_ONLY)
      try {
        if(await fs.write(file.fd,draft)!==draft.byteLength)throw new Error('形象未完整保存')
      } finally { await fs.close(file) }
      await fs.rename(temp,this.path)
    } catch (e) {
      try { await fs.unlink(temp) } catch (_) {}
      throw new Error('保存失败，请检查本机可用空间')
    }
  }
  async apply(mode:string,angle:number,zoom:number): Promise<void> {
    if(mode==='custom') {
      this.device.store.put(this.key+'.angle',String(angle))
      this.device.store.put(this.key+'.zoom',String(zoom))
    }
    this.select(mode)
  }
  async remove(): Promise<void> {
    if (this.exists())await fs.unlink(this.path)
    if(this.device.store.get(this.key)==='custom')this.select('builtin')
  }
}
