import { colorsFor } from './Theme'
import { geoLocationManager } from '@kit.LocationKit'
import { Device } from '../core/Device'
import { Obj, str, obj, num } from '../core/Wire'
import { Point, Tile, tiles, maxZoom, mapBase, mapCredit, sources } from '../core/MapMath'
import { b64, message } from '../core/Api'
import { Glyph, Action, toast } from './Kit'
import { copy } from '../core/Media'
import { http } from '@kit.NetworkKit'

@Component
struct MapTile {
  @StorageProp('skyTheme') skyTheme: boolean=false
  device: Device=AppStorage.get<Device>('device')!
  tile: Tile=new Tile('',0,0)
  @State url: string=''
  @State error: boolean=false
  private request?: http.HttpRequest
  aboutToAppear(): void { this.load() }
  aboutToDisappear(): void { this.request?.destroy() }
  // 瓦片异步加载完成后检查当前条目是否仍在使用，避免旧地图源覆盖新画面。
  private async load(): Promise<void> {
    try {
      let bytes: ArrayBuffer
      if (this.tile.path.startsWith('/maps/tianditu/')) bytes=await this.device.api.raw(this.tile.path)
      else {
        this.request=http.createHttp()
        const headers: Obj={'User-Agent':'Qiban-Companion/0.8.6 (HarmonyOS; '+this.device.store.bundleName+')'}
        const reply=await this.request.request(this.tile.path,{header:headers,expectDataType:http.HttpDataType.ARRAY_BUFFER,
          usingCache:true,connectTimeout:8000,readTimeout:12000,maxLimit:2097152})
        if (reply.responseCode!==200) throw new Error('图源暂不可用')
        bytes=reply.result as ArrayBuffer
      }
      this.url='data:image/'+(new Uint8Array(bytes)[0]===255?'jpeg':'png')+';base64,'+b64.encodeToStringSync(new Uint8Array(bytes))
    } catch (_) { this.error=true }
  }
  build() {
    Stack() {
      if (this.url) { Image(this.url).width(256).height(256).objectFit(ImageFit.Fill).onError(()=>this.error=true) }
      if (this.error) { Text('地图加载失败').fontSize(13).fontColor(colorsFor(this.skyTheme).muted) }
    }.width(256).height(256).position({x:this.tile.left,y:this.tile.top})
  }
}

@Component
export struct Place {
  @StorageProp('skyTheme') skyTheme: boolean=false
  device: Device=AppStorage.get<Device>('device')!
  action: Obj={}
  maps: Obj={}
  full: boolean=false
  sharedKey: string=''
  origin?: Point
  open: (point?:Point)=>void=()=>{}
  close: ()=>void=()=>{}
  pickSource: ()=>void=()=>{}
  @StorageLink('mapIndex') @Watch('changeSource') source: number=0
  @State title: string=''
  @State label: string=''
  @State error: string=''
  @State grid: Tile[]=[]
  @State x: number=0
  @State y: number=0
  @State zoom: number=15
  @State w: number=0
  @State h: number=0
  @State dx: number=0
  @State dy: number=0
  @State factor: number=1
  private point?: Point
  aboutToAppear(): void { this.resolve() }
  private async resolve(): Promise<void> {
    try {
      this.title=str(obj(this.action['parameters']),'query') || '当前位置'
      if (!this.device.allowed('maps')) throw new Error('请在隐私设置允许地图')
      if (this.origin) this.point=this.origin
      else if (this.action['location']) {
        const fix=obj(this.action['location'])
        this.point=new Point(num(fix,'latitude',NaN),num(fix,'longitude',NaN))
      } else {
        const parts=this.title.replace('，',',').split(',')
        if (parts.length===2 && parts.every(p=>!!p.trim() && Number.isFinite(Number(p)))) this.point=new Point(Number(parts[0]),Number(parts[1]))
        else {
          const result=await geoLocationManager.getAddressesFromLocationName({description:this.title,maxItems:1})
          if (!result.length) throw new Error('未找到地点，试试地图应用')
          this.point=new Point(result[0].latitude!,result[0].longitude!)
        }
      }
      this.label=this.point.label()
      this.x=this.point.x()
      this.y=this.point.y()
      this.changeSource()
    } catch (e) { this.error=message(e as Error) }
  }
  private changeSource(): void { this.draw(this.zoom) }
  // 根据视口中心和缩放级别更新可见范围，预览和全屏页面共用坐标换算。
  private draw(z: number): void {
    if (!this.point || !this.w || !this.h) return
    this.zoom=Math.max(2,Math.min(z,maxZoom(this.source,this.maps)))
    this.grid=tiles(this.source,this.maps,this.zoom,this.x,this.y,this.w,this.h)
    this.error=this.grid.length?'':'请更换可用的地图来源'
  }
  // 从当前地点构造外部地图入口，用户选择的已安装应用负责后续导航。
  private async external(): Promise<void> {
    if (!this.device.allowed('maps')) { toast('请先在隐私设置开启地图'); return }
    const point=this.label || '0,0', q=encodeURIComponent(this.label||this.title)
    try { await this.device.ctx.startAbility({action:'ohos.want.action.viewData',uri:'geo:'+point+'?q='+q}) }
    catch (_) {
      try { await this.device.ctx.startAbility({action:'ohos.want.action.viewData',uri:'map://map/search?q='+q}) }
      catch (_) { copy(this.label||this.title);toast('未找到可打开的地图应用，已复制地点') }
    }
  }
  build() {
    Stack() {
      Stack({alignContent:Alignment.TopStart}) {
        ForEach(this.grid,(tile:Tile)=>{ MapTile({tile:tile,device:this.device}) },(t:Tile)=>t.path+'-'+t.left+'-'+t.top)
        if (this.point && this.label) {
          Stack() {
            Circle().width(22).height(22).fill(Color.White).shadow({radius:5,color:'#50241F1C',offsetY:2})
            Circle().width(16).height(16).fill('#BA453C')
          }.width(28).height(28)
            .position({x:this.w/2+(this.point.x()-this.x)*256*Math.pow(2,this.zoom)-14,y:this.h/2+(this.point.y()-this.y)*256*Math.pow(2,this.zoom)-14})
        }
      }.width('100%').height('100%').translate({x:this.dx,y:this.dy}).scale({x:this.factor,y:this.factor})
      .enabled(this.full).gesture(GestureGroup(GestureMode.Exclusive,
        PinchGesture().onActionUpdate(e=>this.factor=e.scale).onActionEnd(e=>{
          this.factor=1; this.draw(this.zoom+Math.round(Math.log2(e.scale)))
        }).onActionCancel(()=>this.factor=1),
        PanGesture().onActionUpdate(e=>{this.dx=e.offsetX;this.dy=e.offsetY}).onActionEnd(()=>{
          this.x-=this.dx/(256*Math.pow(2,this.zoom));this.y=Math.min(1,Math.max(0,this.y-this.dy/(256*Math.pow(2,this.zoom))))
          this.dx=0;this.dy=0;this.draw(this.zoom)
        }).onActionCancel(()=>{this.dx=0;this.dy=0})
      ),this.full?GestureMask.Normal:GestureMask.IgnoreInternal)
      if (this.error) { Text(this.error).fontColor(colorsFor(this.skyTheme).ink).padding(8).backgroundColor(colorsFor(this.skyTheme).paper) }
      if (!this.full) {
        Column() {
          Row({space:4}) {
            SymbolGlyph($r('sys.symbol.location_up')).fontSize(14).fontColor([colorsFor(this.skyTheme).accent])
            Text(this.title).fontSize(14).fontWeight(FontWeight.Medium).fontColor(colorsFor(this.skyTheme).ink).maxLines(1)
              .textOverflow({overflow:TextOverflow.Ellipsis}).constraintSize({maxWidth:'82%'})
          }.padding({left:8,right:10,top:5,bottom:5}).backgroundColor(colorsFor(this.skyTheme).paper).borderRadius(12).margin({left:8,top:8})
          Blank()
          Text(mapCredit(this.source,this.maps)).fontSize(10).fontColor(colorsFor(this.skyTheme).muted).backgroundColor(colorsFor(this.skyTheme).paper)
        }.alignItems(HorizontalAlign.Start).width('100%').height('100%').onClick(()=>this.open(this.point))
          .accessibilityGroup(true).accessibilityText(this.title+'，点击展开地图')
      } else {
        Column() {
          Row() {
            Glyph({icon:$r('sys.symbol.chevron_left'),label:'返回',press:this.close})
            Text(this.title).fontColor(colorsFor(this.skyTheme).ink).maxLines(1).textOverflow({overflow:TextOverflow.Ellipsis}).layoutWeight(1)
            Button(sources[this.source]).height(48).fontSize(14).fontColor(colorsFor(this.skyTheme).ink).backgroundColor(Color.Transparent)
              .constraintSize({maxWidth:'48%'}).onClick(this.pickSource)
          }.width('100%').alignItems(VerticalAlign.Center).backgroundBlurStyle(BlurStyle.COMPONENT_THICK).borderRadius(24)
          Blank()
          Column() {
            Glyph({icon:$r('sys.symbol.plus'),label:'放大',press:()=>this.draw(this.zoom+1)})
            Glyph({icon:$r('sys.symbol.minus'),label:'缩小',press:()=>this.draw(this.zoom-1)})
            Glyph({icon:$r('sys.symbol.location_up'),label:'回到标记',press:()=>{if (this.point) {this.x=this.point.x();this.y=this.point.y();this.draw(15)}}})
          }.width(48).backgroundBlurStyle(BlurStyle.COMPONENT_THICK).borderRadius(24)
          Row({space:8}) {
            Column() {
              Text(this.label).fontColor(colorsFor(this.skyTheme).ink).fontSize(14).copyOption(CopyOptions.LocalDevice)
              Text(mapCredit(this.source,this.maps)).fontSize(11).fontColor(colorsFor(this.skyTheme).muted)
            }.layoutWeight(1).alignItems(HorizontalAlign.Start).padding(10).constraintSize({minHeight:48})
              .backgroundBlurStyle(BlurStyle.COMPONENT_THICK).borderRadius(16)
            Action({title:'打开地图应用',strong:true,press:()=>this.external()})
          }.width('100%').alignItems(VerticalAlign.Center).margin({top:12})
        }.width('100%').height('100%').alignItems(HorizontalAlign.End).padding(12).hitTestBehavior(HitTestMode.Transparent)
      }
    }.width('100%').height(this.full?'100%':124).backgroundColor(colorsFor(this.skyTheme).tint).borderRadius(this.full?0:16).clip(true)
    .geometryTransition(this.sharedKey,{follow:!this.full})
    .onAreaChange((_,area)=>{this.w=Number(area.width);this.h=Number(area.height);this.draw(this.zoom)})
  }
}
