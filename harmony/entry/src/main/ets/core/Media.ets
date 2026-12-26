import { fileIo as fs, fileUri, picker } from '@kit.CoreFileKit'
import { photoAccessHelper } from '@kit.MediaLibraryKit'
import { cameraPicker, camera } from '@kit.CameraKit'
import { image } from '@kit.ImageKit'
import { systemShare } from '@kit.ShareKit'
import { media } from '@kit.MediaKit'
import { common } from '@kit.AbilityKit'
import { pasteboard } from '@kit.BasicServicesKit'
import { Api, b64, uuid } from './Api'
import { Obj, str, id } from './Wire'

export function copy(text: string): void {
  pasteboard.getSystemPasteboard().setData(pasteboard.createData(pasteboard.MIMETYPE_TEXT_PLAIN,text))
}
export function fileName(uri: string): string {
  try { return new fileUri.FileUri(uri).name || '文件' } catch (_) { return '文件' }
}
export function mimeOf(name: string): string {
  const types: Record<string,string>={'jpg':'image/jpeg','jpeg':'image/jpeg','png':'image/png','webp':'image/webp',
    'heic':'image/heic','gif':'image/gif','mp3':'audio/mpeg','m4a':'audio/mp4','ogg':'audio/ogg','wav':'audio/wav',
    'mov':'video/quicktime','mp4':'video/mp4','webm':'video/webm','pdf':'application/pdf','txt':'text/plain','md':'text/markdown','json':'application/json'}
  return types[name.toLowerCase().split('.').pop()||''] || 'application/octet-stream'
}
// 将不同媒体入口交给相应的系统选择器，后续统一以资源地址读取内容。
export async function pick(ctx: common.UIAbilityContext, kind: string): Promise<string[]> {
  if (kind==='camera') {
    const result=await cameraPicker.pick(ctx,[cameraPicker.PickerMediaType.PHOTO],{cameraPosition:camera.CameraPosition.CAMERA_POSITION_BACK})
    return result.resultUri ? [result.resultUri] : []
  }
  if (kind==='photos' || kind==='avatar') {
    const result=await new photoAccessHelper.PhotoViewPicker().select({
      MIMEType:kind==='avatar'?photoAccessHelper.PhotoViewMIMETypes.IMAGE_TYPE:photoAccessHelper.PhotoViewMIMETypes.IMAGE_VIDEO_TYPE,
      maxSelectNumber:kind==='avatar'?1:4
    })
    return result.photoUris
  }
  return new picker.DocumentViewPicker(ctx).select({maxSelectNumber:4})
}
export async function read(uri: string,limit: number=33554432): Promise<ArrayBuffer> {
  if (!uri.startsWith('file://')) throw new Error('请通过系统选择器选择文件')
  const f=await fs.open(uri,fs.OpenMode.READ_ONLY)
  try {
    const size=(await fs.stat(f.fd)).size
    if (size<=0 || size>limit) throw new Error('文件为空或超过 '+(limit/1048576)+' MiB')
    const data=new ArrayBuffer(size)
    if (await fs.read(f.fd,data)!==size) throw new Error('文件未完整读取')
    return data
  } finally { await fs.close(f) }
}
async function write(path: string, bytes: ArrayBuffer): Promise<void> {
  const f=await fs.open(path,fs.OpenMode.CREATE|fs.OpenMode.WRITE_ONLY|fs.OpenMode.TRUNC)
  try {
    if (await fs.write(f.fd,bytes)!==bytes.byteLength) throw new Error('文件未完整保存')
  } finally { await fs.close(f) }
}
export async function save(ctx: common.UIAbilityContext, name: string, bytes: ArrayBuffer): Promise<void> {
  const uris=await new picker.DocumentViewPicker(ctx).save({newFileNames:[name.replace(/[\/\\:*?"<>|]/g,'_').slice(-120)]})
  if (uris.length) await write(uris[0],bytes)
}
export async function gallery(ctx: common.UIAbilityContext, bytes: ArrayBuffer, video: boolean): Promise<void> {
  const helper=photoAccessHelper.getPhotoAccessHelper(ctx)
  const kind=video?photoAccessHelper.PhotoType.VIDEO:photoAccessHelper.PhotoType.IMAGE
  const ext=video?'mp4':new Uint8Array(bytes)[0]===137?'png':'jpg'
  const output=await helper.createAsset(kind,ext)
  const fd=await fs.open(output,fs.OpenMode.READ_WRITE|fs.OpenMode.CREATE)
  try {
    if (await fs.write(fd.fd,bytes)!==bytes.byteLength) throw new Error('相册写入不完整')
  } finally { await fs.close(fd) }
}

export async function cache(ctx: common.UIAbilityContext, bytes: ArrayBuffer, name: string): Promise<string> {
  const ext=(name.split('.').pop() || 'bin').replace(/[^a-z0-9]/gi,'').slice(0,8)
  const path=ctx.cacheDir+'/partner-'+uuid()+'.'+ext
  await write(path,bytes)
  return fileUri.getUriFromPath(path)
}
export async function share(ctx: common.UIAbilityContext, uri: string, name: string): Promise<void> {
  const kind=mimeOf(name).split('/')[0]
  const data=new systemShare.SharedData({utd:['image','audio','video'].includes(kind)?'general.'+kind:'general.file',uri:uri,title:name})
  await new systemShare.ShareController(data).show(ctx,{})
}
// 准备发送附件，区分可以直接附带的数据和需要单独上传后引用的文件。
export async function attachment(api: Api, uri: string): Promise<Obj> {
  const bytes=await read(uri)
  const name=fileName(uri), mime=mimeOf(name)
  if (!mime.startsWith('image/')) return api.upload('/attachments',name,mime,bytes)
  return {name:name.slice(0,110)+'.jpg',content_type:'image/jpeg',data:await jpegData(bytes)}
}
// 从本机图像生成适合上传的 JPEG，转换后释放解码和编码资源。
export async function jpegData(bytes: ArrayBuffer, avatar: boolean=false): Promise<string> {
  const source=image.createImageSource(bytes)
  try {
    const info=await source.getImageInfo()
    const w=info.size.width,h=info.size.height
    if (w*h>100000000 || w*h===0) throw new Error('图片尺寸超出限制')
    const scale=Math.min(1,1600/Math.max(w,h))
    const pixel=await source.createPixelMap({editable:avatar,desiredSize:{width:Math.max(1,Math.round(w*scale)),height:Math.max(1,Math.round(h*scale))}})
    const packer=image.createImagePacker()
    try {
      if (avatar) {
        const size=(await pixel.getImageInfo()).size
        const side=Math.min(size.width,size.height)
        await pixel.crop({x:Math.floor((size.width-side)/2),y:Math.floor((size.height-side)/2),size:{width:side,height:side}})
        if (side>256) await pixel.scale(256/side,256/side)
      }
      const jpg=await packer.packToData(pixel,{format:'image/jpeg',quality:avatar?92:86})
      if (jpg.byteLength>2097152) throw new Error('图片压缩后超过 2 MiB')
      return b64.encodeToStringSync(new Uint8Array(jpg))
    } finally { await packer.release(); await pixel.release() }
  } finally { await source.release() }
}
export async function mediaBytes(api: Api, item: Obj): Promise<ArrayBuffer> {
  if (item['data']) return b64.decodeSync(str(item,'data')).buffer
  if (item['message']) return api.raw('/messages/'+str(item,'message')+'/audio')
  return api.raw('/attachments/'+id(item))
}
export function imageURL(item: Obj): string { return 'data:'+str(item,'content_type','image/jpeg')+';base64,'+str(item,'data') }

// Older services supply duration_ms only for PCM WAV. Probe visible clips in
// memory without starting playback, writing another file or running TTS.
export async function voiceDuration(bytes: ArrayBuffer): Promise<number> {
  const extractor=await media.createAVMetadataExtractor()
  try {
    const input=new Uint8Array(bytes)
    let cursor=0
    extractor.dataSrc={fileSize:input.length,callback:(buffer:ArrayBuffer,length:number,pos?:number):number=>{
      if (pos!==undefined && pos>=0) cursor=pos
      if (cursor>=input.length) return -1
      const count=Math.min(length,buffer.byteLength,input.length-cursor)
      new Uint8Array(buffer).set(input.subarray(cursor,cursor+count))
      cursor+=count
      return count
    }}
    const ms=Number((await extractor.fetchMetadata()).duration)
    return Number.isFinite(ms) && ms>0?ms:0
  } finally { await extractor.release() }
}

// Owned by a single conversation. The duration probe, playback and export
// share a request. Keep at most 4 MiB of recently fetched audio in memory.
// 按消息获取语音数据并管理本地复用，播放和时长显示共享同一份录音。
export class VoiceClips {
  private clips: Map<string,ArrayBuffer>=new Map()
  private pending: Map<string,Promise<ArrayBuffer>>=new Map()
  private size: number=0
  private limit: number=4*1024*1024
  private durations: Map<string,number>=new Map()

  async read(api: Api,key: string): Promise<ArrayBuffer> {
    const saved=this.clips.get(key)
    if (saved) return saved
    const current=this.pending.get(key)
    if (current) return current
    const request=api.raw('/messages/'+key+'/audio')
    this.pending.set(key,request)
    try {
      const bytes=await request
      if (bytes.byteLength>0 && bytes.byteLength<=this.limit) {
        while (this.size+bytes.byteLength>this.limit) {
          const first=this.clips.keys().next().value as string
          this.size-=this.clips.get(first)!.byteLength
          this.clips.delete(first)
        }
        this.clips.set(key,bytes)
        this.size+=bytes.byteLength
      }
      return bytes
    } finally { this.pending.delete(key) }
  }

  async duration(api: Api,key: string): Promise<number> {
    const known=this.durations.get(key)
    if (known) return known
    const ms=await voiceDuration(await this.read(api,key))
    if (ms>0) this.durations.set(key,ms)
    return ms
  }
}

// 集中管理媒体播放实例，切换消息前停止旧音频并释放资源。
export class Player {
  private player?: media.AVPlayer
  get positionMS(): number {
    try { return this.player?.state==='playing'?this.player.currentTime:-1 }
    catch (_) { return -1 }
  }
  private metering: boolean=false
  private fd?: fs.File
  private generation: number = 0
  private done?: () => void
  stop(): void {
    this.generation++
    const file=this.fd
    const player=this.player
    this.fd=undefined
    this.player=undefined
    if (player) {
      if (this.metering) {
        try { player.off('amplitudeUpdate') } catch (_) {}
        this.metering=false
      }
      player.off('stateChange')
      player.off('error')
      player.release().catch(()=>{}).finally(()=>{ if (file) fs.close(file) })
    }
    this.done?.()
    this.done=undefined
  }
  async play(ctx: common.UIAbilityContext, bytes: ArrayBuffer, meter?: (value:number)=>void): Promise<void> {
    this.stop()
    const generation=this.generation
    const uri=await cache(ctx,bytes,'voice.audio')
    const av=await media.createAVPlayer()
    const file=await fs.open(uri,fs.OpenMode.READ_ONLY)
    await fs.unlink(new fileUri.FileUri(uri).path)
    if (generation!==this.generation) { await av.release(); await fs.close(file); return }
    this.player=av
    this.fd=file
    try {
      await new Promise<void>((resolve,reject)=>{
        this.done=resolve
        av.on('error',()=>reject(new Error('音频播放失败')))
        if (meter) {
          try {
            av.on('amplitudeUpdate',(samples:number[])=>{
              if (generation!==this.generation || !samples.length) return
              const value=Math.abs(samples[samples.length-1])
              meter(value>1?value/32768:value)
            })
            this.metering=true
          } catch (_) { /* Playback also works on devices without amplitude events. */ }
        }
        av.on('stateChange',(state:string)=>{
          if (state==='initialized') av.prepare().catch(reject)
          if (state==='prepared') av.play().catch(reject)
          if (state==='completed') resolve()
        })
        av.fdSrc={fd:file.fd}
      })
    } finally { if (generation===this.generation) this.stop() }
  }
}
