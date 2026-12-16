import { Device } from '../core/Device'
import { Obj, id, str, num, rows } from '../core/Wire'
import { message } from '../core/Api'
import { Action, Segments, ink, accent, muted, paper, tint } from './Kit'

const groups=['model','provider','conversation','purpose','day']
const metrics=['total_tokens','estimated_cost','requests']
const days=[1,7,30,90]
function amount(x: Obj, field: string): string {
  if (field==='requests') return String(num(x,field))
  const unknown=num(x,field==='estimated_cost'?'unknown_cost':field==='input_tokens'?'unknown_input':field==='output_tokens'?'unknown_output':'unknown_tokens',num(x,'unknown_tokens'))
  if (unknown>0 && unknown>=num(x,'requests')) return '—'
  return (unknown?'≥ ':'')+num(x,field).toFixed(field==='estimated_cost'?4:0)
}

@Component
export struct Usage {
  device: Device=AppStorage.get<Device>('device')!
  @State group: number=0
  @State period: number=2
  @State metric: number=0
  @State currency: number=0
  @State totals: Obj[]=[]
  @State report: Obj[]=[]
  @State trend: Obj[]=[]
  @State chats: Obj[]=[]
  @State loading: boolean=false
  @State error: string=''
  @State ascending: boolean=false
  private rev: number=0
  aboutToAppear(): void { this.refresh() }
  private async refresh(): Promise<void> {
    this.loading=true
    this.error=''
    const rev=++this.rev
    try {
      const query='&from='+encodeURIComponent(new Date(Date.now()-days[this.period]*86400000).toISOString())
      const result=await this.device.api.get('/usage?group='+groups[this.group]+query)
      const daily=this.group===4?result:await this.device.api.get('/usage?group=day'+query)
      if (this.group===2) this.chats=await this.device.api.list('/conversations?kind=all')
      if (rev!==this.rev) return
      this.currency=0
      this.totals=rows(result['totals'])
      this.report=rows(result['groups'])
      this.trend=rows(daily['groups'])
    } catch(e) { if(rev===this.rev) this.error=message(e as Error) }
    finally { if(rev===this.rev) this.loading=false }
  }
  private label(x: Obj): string {
    const key=str(x,'key')
    if (this.group===2) {
      const chat=this.chats.find(c=>id(c)===key)
      if (chat) return (str(chat,'kind')==='call'?'通话 · ':'聊天 · ')+str(chat,'title')
    }
    return key || '未分组'
  }
  private data(daily: boolean): Obj[] {
    const key=str(this.totals[this.currency],'currency')
    const list=(daily?this.trend:this.report).filter(x=>str(x,'currency')===key)
    return daily?list.sort((a,b)=>str(a,'key').localeCompare(str(b,'key'))):list.sort((a,b)=>
      (this.ascending?1:-1)*(num(a,metrics[this.metric])-num(b,metrics[this.metric])))
  }
  private ratio(row: Obj, daily: boolean): number {
    const field=metrics[this.metric]
    return num(row,field)/Math.max(0.0000001,this.data(daily).reduce((a:number,x:Obj)=>Math.max(a,num(x,field)),0))
  }
  @Builder
  cell(text: string, width: number, numeric: boolean=true) {
    Text(text).fontColor(ink).fontSize(14).width(width).padding({top:10,bottom:10,right:8})
      .textAlign(numeric?TextAlign.End:TextAlign.Start)
  }
  @Builder
  chart() {
    if (this.totals.length>1) {
      Segments({labels:this.totals.map(t=>str(t,'currency')||'未计价'),selected:this.currency,pick:i=>this.currency=i})
    }
    Column({space:6}) {
      Text('预估费用  ·  '+(str(this.totals[this.currency],'currency')||'未计价')).fontSize(14).fontColor(muted)
      Text(amount(this.totals[this.currency],'estimated_cost')).fontSize(32).fontWeight(FontWeight.Bold).fontColor(ink)
      Text(amount(this.totals[this.currency],'total_tokens')+' tokens    '+amount(this.totals[this.currency],'requests')+' 次调用').fontColor(ink)
      Text('用量未知 '+num(this.totals[this.currency],'unknown_tokens')+' 次 · 费用未知 '+num(this.totals[this.currency],'unknown_cost')+' 次').fontSize(13).fontColor(muted)
    }.width('100%').alignItems(HorizontalAlign.Start).padding(20).borderRadius(22).backgroundColor(tint)
    Segments({labels:['Token','费用','调用次数'],selected:this.metric,pick:i=>this.metric=i})
    Text('按日趋势 · 有调用的日期').fontColor(ink).fontWeight(FontWeight.Medium)
    Scroll() {
      Row({space:8}) {
        ForEach(this.data(true),(x:Obj)=>{
          Column({space:5}) {
            Text(amount(x,metrics[this.metric])).fontSize(12).fontColor(muted)
            Column().height(2+this.ratio(x,true)*94).width(22).backgroundColor(accent).borderRadius(6)
            Text(str(x,'key').slice(5,10)).fontColor(muted).fontSize(12)
          }.constraintSize({minWidth:52}).alignItems(HorizontalAlign.Center)
        })
      }.alignItems(VerticalAlign.Bottom)
    }.scrollable(ScrollDirection.Horizontal).width('100%').align(Alignment.Start)
    Row() {
      Text('分类明细').fontColor(ink).layoutWeight(1)
      Action({title:this.ascending?'从低到高 ↑':'从高到低 ↓',press:()=>this.ascending=!this.ascending})
    }
    Scroll() {
      Column() {
        Row() {
          this.cell('分组',154,false)
          this.cell('次数',65)
          this.cell('输入',92)
          this.cell('输出',92)
          this.cell('合计',92)
          this.cell('费用',96)
        }
        ForEach(this.data(false),(x:Obj)=>{
          Divider()
          Row() {
            this.cell(this.label(x),154,false)
            this.cell(amount(x,'requests'),65)
            this.cell(amount(x,'input_tokens'),92)
            this.cell(amount(x,'output_tokens'),92)
            this.cell(amount(x,'total_tokens'),92)
            this.cell(amount(x,'estimated_cost'),96)
          }
        })
      }.backgroundColor(paper).padding(10)
    }.width('100%').scrollable(ScrollDirection.Horizontal).align(Alignment.Start)
  }
  build() {
    Column({space:14}) {
      Segments({labels:['24 小时','7 天','30 天','90 天'],selected:this.period,pick:i=>{this.period=i;this.refresh()}})
      Segments({labels:['模型','供应商','对话','用途','日期'],selected:this.group,pick:i=>{this.group=i;this.refresh()}})
      if (this.loading) { LoadingProgress().width(40) }
      else if (this.error) { Text(this.error).fontColor(muted); Action({title:'重试',press:()=>this.refresh()}) }
      else if (!this.totals.length) { Text('这段时间还没有用量记录').fontColor(muted) }
      else { this.chart() }
    }.width('100%').alignItems(HorizontalAlign.Start)
  }
}
