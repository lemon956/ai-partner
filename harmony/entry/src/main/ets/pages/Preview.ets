import { Obj, id, str, num } from '../core/Wire'
import { Device } from '../core/Device'
import { gallery, save, read, share, cache, mediaBytes, mimeOf, imageURL, Player } from '../core/Media'
import { toast, failure } from './Kit'
import { decode, message } from '../core/Api'

@Component
export struct Preview {
  device: Device=AppStorage.get<Device>('device')!
  item: Obj={}
  sharedKey: string=''
  private inlineImage: string=''
  close: ()=>void=()=>{}
  @State uri: string=''
  @State kind: string=''
  @State name: string=''
  @State error: string=''
  @State text: string=''
  @State playing: boolean=false
  @State ratio: number=1
  @State dx: number=0
  @State dy: number=0
  private start: number=1
  private x: number=0
  private y: number=0
  private bytes: ArrayBuffer=new ArrayBuffer(0)
  private player: Player=new Player()
  aboutToAppear(): void { this.load() }
  aboutToDisappear(): void { this.player.stop() }
  // 依据附件类型加载预览，无法内嵌展示的文件保留基本信息和系统打开入口。
  private async load(): Promise<void> {
    this.name=str(this.item,'name','文件')
    try {
      const local=str(this.item,'uri')
      this.kind=str(this.item,'content_type',this.sharedKey?'image/jpeg':mimeOf(this.name)).split('/')[0]
      if (this.kind==='image' && this.item['data']) this.inlineImage=imageURL(this.item)
      this.bytes=local?await read(local):await mediaBytes(this.device.api,this.item)
      if (this.kind==='text' || this.name.endsWith('.json')) this.text=decode(this.bytes.slice(0,65536))
      this.uri=await cache(this.device.ctx,this.bytes,this.name)
    } catch (e) { this.error=message(e as Error) }
  }
  @Builder
  icon(symbol: Resource,title: string,click: ()=>void) {
    Button({type:ButtonType.Circle}) {
      SymbolGlyph(symbol).fontSize(22).fontColor([Color.White])
    }.width(48).height(48).backgroundColor(Color.Transparent)
      .backgroundBlurStyle(BlurStyle.COMPONENT_THICK,{colorMode:ThemeColorMode.DARK}).accessibilityText(title).onClick(click)
  }
  build() {
    Stack() {
      if (this.error) { Text(this.error).fontColor(Color.White).padding(16) }
      else if (!this.uri && !this.inlineImage) { LoadingProgress().color(Color.White) }
      else if (this.kind==='image') {
        Image(this.inlineImage || this.uri).objectFit(ImageFit.Contain).width('100%').height('100%')
          .geometryTransition(this.sharedKey)
          .scale({x:this.ratio,y:this.ratio}).translate({x:this.dx,y:this.dy})
          .gesture(GestureGroup(GestureMode.Exclusive,
            PinchGesture().onActionStart(()=>this.start=this.ratio).onActionUpdate(e=>this.ratio=Math.max(1,Math.min(6,this.start*e.scale))),
            PanGesture().onActionStart(()=>{this.x=this.dx;this.y=this.dy}).onActionUpdate(e=>{this.dx=this.x+e.offsetX;this.dy=this.y+e.offsetY}),
            TapGesture({count:2}).onAction(()=>{this.ratio=this.ratio>1?1:2;this.dx=0;this.dy=0})))
      } else if (this.kind==='video') {
        Video({src:this.uri}).width('100%').height('78%').controls(true).objectFit(ImageFit.Contain)
          .onError(()=>this.error='视频格式暂不支持，可另存到文件管理器查看')
      } else {
        Column({space:16}) {
          SymbolGlyph(this.kind==='audio'?$r('sys.symbol.waveform'):$r('sys.symbol.folder')).fontSize(50).fontColor([Color.White])
          Text(this.name).fontColor(Color.White).fontSize(20)
          Text((this.bytes.byteLength/1024).toFixed(1)+' KiB').fontColor('#ADBFB8')
          if (this.kind==='audio') {
            Button(this.playing?'停止播放':'播放').onClick(async()=>{
              if (this.playing) { this.player.stop();return }
              this.playing=true
              try {await this.player.play(this.device.ctx,this.bytes)} catch(e){failure(e as Error)} finally {this.playing=false}
            })
          }
          if (this.text) { Scroll() { Text(this.text).fontColor(Color.White).copyOption(CopyOptions.LocalDevice) }.layoutWeight(1) }
        }.padding(24).constraintSize({maxHeight:'76%'}).justifyContent(FlexAlign.Center)
      }
      Column() {
        Row() { this.icon($r('sys.symbol.xmark'),'关闭',this.close); Blank() }.width('100%')
        Blank()
        if (this.uri) {
          Row({space:12}) {
            Blank()
            if (this.kind==='image' || this.kind==='video' && this.name.toLowerCase().endsWith('.mp4')) {
              SaveButton({icon:SaveIconStyle.LINES,buttonType:ButtonType.Circle}).width(48).height(48)
                .backgroundColor('#363B39').iconColor(Color.White)
                .onClick((_:ClickEvent,result:SaveButtonOnClickResult)=>{
                  if (result===SaveButtonOnClickResult.SUCCESS) {
                    gallery(this.device.ctx,this.bytes,this.kind==='video').then(()=>toast('已保存到相册')).catch(failure)
                  } else toast('系统未允许保存到相册')
                })
            }
            this.icon($r('sys.symbol.square_and_arrow_down'),'另存为文件',()=>save(this.device.ctx,this.name,this.bytes).catch(failure))
            this.icon($r('sys.symbol.share'),'分享',()=>share(this.device.ctx,this.uri,this.name).catch(failure))
          }.width('100%').alignItems(VerticalAlign.Center)
        }
      }.width('100%').height('100%').padding(16).hitTestBehavior(HitTestMode.Transparent)
    }.width('100%').height('100%').backgroundColor('#0D1110')
  }
}
