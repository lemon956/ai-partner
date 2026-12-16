import { promptAction, LengthMetrics } from '@kit.ArkUI'
import { deviceInfo } from '@kit.BasicServicesKit'
import { message } from '../core/Api'

export const ink: Resource=$r('app.color.ink')
export const muted: Resource=$r('app.color.muted')
export const accent: Resource=$r('app.color.accent')
export const tint: Resource=$r('app.color.tint')
export const paper: Resource=$r('app.color.surface')
export const canvas: Resource=$r('app.color.canvas')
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
export function failure(error: Error): void { toast(message(error)) }
export async function confirm(title: string, text: string, label: string='继续'): Promise<boolean> {
  try {
    const result=await activeUI!.getPromptAction().showDialog({title:title,message:text,buttons:[
      {text:'取消',color:muted},{text:label,color:accent}]})
    return result.index===1
  } catch (_) { return false }
}
export async function choose(title: string, options: string[]): Promise<number> {
  try {
    const buttons: [promptAction.Button,promptAction.Button?,promptAction.Button?,promptAction.Button?,promptAction.Button?,promptAction.Button?]=[{text:options[0],color:accent}]
    for (let i=1;i<Math.min(6,options.length);i++) buttons.push({text:options[i],color:accent})
    const result=await activeUI!.getPromptAction().showActionMenu({title:title,buttons:buttons})
    return result.index
  } catch (_) { return -1 }
}
@Component
export struct Glyph {
  icon: Resource=$r('sys.symbol.plus')
  label: string=''
  press: ()=>void=()=>{}
  @Prop solid: boolean=false
  build() {
    Button({type:ButtonType.Circle}) {
      SymbolGlyph(this.icon).fontSize(22).fontColor([this.solid?paper:ink])
    }.width(48).height(48).backgroundColor(this.solid?accent:Color.Transparent)
    .accessibilityText(this.label).onClick(this.press)
  }
}
@Component
export struct BackTitle {
  @Prop title: string=''
  label: string='返回'
  back: ()=>void=()=>{}
  build() {
    Row() {
      Glyph({icon:$r('sys.symbol.chevron_left'),label:this.label,press:this.back})
      Text(this.title).fontSize(21).fontColor(ink).fontWeight(FontWeight.Medium).maxLines(1)
        .layoutWeight(1).textAlign(TextAlign.Center).textOverflow({overflow:TextOverflow.Ellipsis})
      Stack().width(48)
    }.width('100%').alignItems(VerticalAlign.Center).constraintSize({minHeight:headerHeight})
  }
}
@Component
export struct Action {
  @Prop title: string=''
  press: ()=>void=()=>{}
  @Prop strong: boolean=false
  @Prop destructive: boolean=false
  build() {
    Button(this.title).fontSize(15).fontWeight(FontWeight.Medium).height(48)
    .backgroundColor(this.strong?accent:Color.Transparent)
    .fontColor(this.strong?paper:(this.destructive?danger:accent)).onClick(this.press)
  }
}
@Component
export struct OptionRow {
  @Prop marked: boolean=false
  @Prop title: string=''
  @Prop detail: string=''
  @Prop destructive: boolean=false
  press: ()=>void=()=>{}
  build() {
    Row({space:12}) {
      Column({space:5}) {
        Text(this.title).fontSize(17).fontColor(this.destructive?danger:ink)
        if (this.detail) { Text(this.detail).fontSize(13).fontColor(this.marked?accent:muted) }
      }.alignItems(HorizontalAlign.Start).layoutWeight(1)
      Stack() {
        SymbolGlyph($r('sys.symbol.chevron_right')).fontSize(15).fontColor([this.marked?accent:muted])
      }.width(24).height(24).borderRadius(12).backgroundColor(this.marked?tint:Color.Transparent)
    }.alignItems(VerticalAlign.Center).padding({top:14,bottom:14}).width('100%').constraintSize({minHeight:56})
    .onClick(this.press).accessibilityGroup(true)
  }
}
@Component
export struct Segments {
  labels: string[]=[]
  @Prop selected: number=0
  pick: (i:number)=>void=()=>{}
  build() {
    Scroll() {
      Row({space:4}) {
        ForEach(this.labels,(label:string,i:number)=>{
          Button(label).height(48).fontSize(15).fontWeight(i===this.selected?FontWeight.Bold:FontWeight.Regular)
            .fontColor(i===this.selected?accent:muted).backgroundColor(i===this.selected?tint:Color.Transparent)
            .onClick(()=>this.pick(i))
        })
      }
    }.width('100%').align(Alignment.Start).scrollable(ScrollDirection.Horizontal).scrollBar(BarState.Off)
  }
}
