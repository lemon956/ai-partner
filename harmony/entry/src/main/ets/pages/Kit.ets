import { colorsFor } from './Theme'
import { promptAction, LengthMetrics } from '@kit.ArkUI'
import { deviceInfo } from '@kit.BasicServicesKit'
import { message } from '../core/Api'

export const danger: Resource=$r('app.color.danger')
export const gutter: number=20
export const headerHeight: number=56
export const barPadding: number=8

export function panelStyle(): SheetOptions {
  const sheet: SheetOptions={height:SheetSize.FIT_CONTENT,showClose:false,blurStyle:BlurStyle.COMPONENT_ULTRA_THICK}
  if (deviceInfo.sdkApiVersion>=15) {
    sheet.radius=LengthMetrics.vp(28)
  }
  return sheet
}

let activeUI: UIContext | undefined
export function attachUI(ui: UIContext): void { activeUI=ui }
export function toast(text: string): void { activeUI?.getPromptAction().showToast({message:text,duration:2600}) }
// 把常见接口错误整理成用户可理解的提示，供不同页面使用统一反馈方式。
export function failure(error: Error): void { toast(message(error)) }
export async function confirm(title: string, text: string, label: string='继续'): Promise<boolean> {
  try {
    const colors=colorsFor(AppStorage.get<boolean>('skyTheme')??false)
    const result=await activeUI!.getPromptAction().showDialog({title:title,message:text,buttons:[
      {text:'取消',color:colors.muted},{text:label,color:colors.accent}]})
    return result.index===1
  } catch (_) { return false }
}
// 统一构建系统选项弹窗，将用户选择结果返回给发起页面。
export async function choose(title: string, options: string[]): Promise<number> {
  try {
    const colors=colorsFor(AppStorage.get<boolean>('skyTheme')??false)
    const buttons: [promptAction.Button,promptAction.Button?,promptAction.Button?,promptAction.Button?,promptAction.Button?,promptAction.Button?]=[{text:options[0],color:colors.accent}]
    for (let i=1;i<Math.min(6,options.length);i++) buttons.push({text:options[i],color:colors.accent})
    const result=await activeUI!.getPromptAction().showActionMenu({title:title,buttons:buttons})
    return result.index
  } catch (_) { return -1 }
}
@Component
export struct Glyph {
  @StorageProp('skyTheme') skyTheme: boolean=false
  icon: Resource=$r('sys.symbol.plus')
  label: string=''
  press: ()=>void=()=>{}
  @Prop solid: boolean=false
  build() {
    Button({type:ButtonType.Circle}) {
      SymbolGlyph(this.icon).fontSize(22).fontColor([this.solid?colorsFor(this.skyTheme).paper:colorsFor(this.skyTheme).ink])
    }.width(48).height(48).backgroundColor(this.solid?colorsFor(this.skyTheme).primaryAction:Color.Transparent)
    .accessibilityText(this.label).onClick(this.press)
  }
}
@Component
export struct BackTitle {
  @StorageProp('skyTheme') skyTheme: boolean=false
  @Prop title: string=''
  label: string='返回'
  back: ()=>void=()=>{}
  build() {
    Row() {
      Glyph({icon:$r('sys.symbol.chevron_left'),label:this.label,press:this.back})
      Text(this.title).fontSize(21).fontColor(colorsFor(this.skyTheme).ink).fontWeight(FontWeight.Medium).maxLines(1)
        .layoutWeight(1).textAlign(TextAlign.Center).textOverflow({overflow:TextOverflow.Ellipsis})
      Stack().width(48)
    }.width('100%').alignItems(VerticalAlign.Center).constraintSize({minHeight:headerHeight})
  }
}
@Component
export struct Action {
  @StorageProp('skyTheme') skyTheme: boolean=false
  @Prop title: string=''
  press: ()=>void=()=>{}
  @Prop strong: boolean=false
  @Prop destructive: boolean=false
  build() {
    Button(this.title).fontSize(15).fontWeight(FontWeight.Medium).height(48)
    .backgroundColor(this.strong?colorsFor(this.skyTheme).primaryAction:Color.Transparent)
    .fontColor(this.strong?colorsFor(this.skyTheme).paper:(this.destructive?danger:colorsFor(this.skyTheme).accent)).onClick(this.press)
  }
}
@Component
export struct OptionRow {
  @StorageProp('skyTheme') skyTheme: boolean=false
  @Prop marked: boolean=false
  @Prop title: string=''
  @Prop detail: string=''
  @Prop destructive: boolean=false
  press: ()=>void=()=>{}
  build() {
    Row({space:12}) {
      Column({space:5}) {
        Text(this.title).fontSize(17).fontColor(this.destructive?danger:colorsFor(this.skyTheme).ink)
        if (this.detail) { Text(this.detail).fontSize(13).fontColor(this.marked?colorsFor(this.skyTheme).leaf:colorsFor(this.skyTheme).muted) }
      }.alignItems(HorizontalAlign.Start).layoutWeight(1)
      Stack() {
        SymbolGlyph($r('sys.symbol.chevron_right')).fontSize(15).fontColor([this.marked?colorsFor(this.skyTheme).leaf:colorsFor(this.skyTheme).muted])
      }.width(24).height(24).borderRadius(12).backgroundColor(this.marked?colorsFor(this.skyTheme).pinned:Color.Transparent)
    }.alignItems(VerticalAlign.Center).padding({top:14,bottom:14}).width('100%').constraintSize({minHeight:56})
    .onClick(this.press).accessibilityGroup(true)
  }
}
@Component
export struct Segments {
  @StorageProp('skyTheme') skyTheme: boolean=false
  labels: string[]=[]
  @Prop selected: number=0
  pick: (i:number)=>void=()=>{}
  build() {
    Scroll() {
      Row({space:4}) {
        ForEach(this.labels,(label:string,i:number)=>{
          Button(label).height(48).fontSize(15).fontWeight(i===this.selected?FontWeight.Bold:FontWeight.Regular)
            .fontColor(i===this.selected?colorsFor(this.skyTheme).accent:colorsFor(this.skyTheme).muted).backgroundColor(i===this.selected?colorsFor(this.skyTheme).tint:Color.Transparent)
            .onClick(()=>this.pick(i))
        })
      }
    }.width('100%').align(Alignment.Start).scrollable(ScrollDirection.Horizontal).scrollBar(BarState.Off)
  }
}
