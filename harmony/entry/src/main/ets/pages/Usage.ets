import { colorsFor } from './Theme'
import { UsageBar, UsageLine, usageBars, usageCount, usageTotal, usageGroups, usageMoney } from '../core/UsageSummary'
import { Device } from '../core/Device'
import { Obj, id, str, num, rows } from '../core/Wire'
import { message } from '../core/Api'
import { Action, Segments, choose } from './Kit'

const groups=['model','provider','conversation','purpose','day']
const days=[1,7,30,90]
@Component
export struct Usage {
  @StorageProp('skyTheme') skyTheme: boolean=false
  device: Device=AppStorage.get<Device>('device')!
  @State group: number=0
  @State period: number=2
  @State metric: number=0
  @State metrics: string[]=['tokens']
  @State allowances: Obj[]=[]
  @State total: UsageLine=new UsageLine()
  @State report: UsageLine[]=[]
  @State trend: UsageLine[]=[]
  @State chats: Obj[]=[]
  @State loading: boolean=false
  @State error: string=''
  @State ascending: boolean=false
  private rev: number=0
  aboutToAppear(): void { this.refresh() }
  // 根据时间范围和统计维度刷新报表，概览数值与图表应来自同一次筛选结果。
  private async refresh(): Promise<void> {
    this.loading=true
    this.error=''
    const rev=++this.rev
    try {
      const query='&from='+encodeURIComponent(new Date(Date.now()-days[this.period]*86400000).toISOString())
      const result=await this.device.api.get('/usage?group='+groups[this.group]+query)
      const daily=this.group===4?result:await this.device.api.get('/usage?group=day'+query)
      const chats: Obj[]=this.group===2?await this.device.api.list('/conversations?kind=all'):[]
      if (rev!==this.rev) return
      this.chats=chats
      this.allowances=rows(result['allowances'])
      this.total=usageTotal(rows(result['totals']))
      const current=this.metrics[this.metric]
      this.metrics=this.total.metrics()
      this.metric=Math.max(0,this.metrics.indexOf(current))
      this.report=usageGroups(rows(result['groups']))
      this.trend=usageGroups(rows(daily['groups'])).sort((a,b)=>a.key.localeCompare(b.key))
    } catch(e) { if(rev===this.rev) this.error=message(e as Error) }
    finally { if(rev===this.rev) this.loading=false }
  }
  private label(x: UsageLine): string {
    const key=x.key
    if (this.group===2) {
      const chat=this.chats.find(c=>id(c)===key)
      if (chat) return (str(chat,'kind')==='call'?'通话 · ':'聊天 · ')+str(chat,'title')
    }
    return key || '未分组'
  }
  private sortedRows(): UsageLine[] {
    const field=this.metrics[this.metric]
    return this.report.slice().sort((a,b)=>{
      const left=a.value(field)
      const right=b.value(field)
      if (left===undefined) return right===undefined?0:1
      if (right===undefined) return -1
      return (this.ascending?1:-1)*(left-right)
    })
  }
  private allowance(pool: Obj): string {
    const unit=str(pool,'unit')
    return unit==='CNY'||unit==='USD'?usageMoney(num(pool,'remaining'),unit):num(pool,'remaining')+' '+unit
  }
  private countSummary(): string {
    return usageCount(this.total.requests)+' 次调用'+(this.total.tokens===undefined?'':'   ·   '+usageCount(this.total.tokens)+' Token')
  }
  @Builder
  cell(text: string, width: number, numeric: boolean=true) {
    Text(text).fontColor(colorsFor(this.skyTheme).ink).fontSize(14).width(width).padding({top:10,bottom:10,right:8})
      .textAlign(numeric?TextAlign.End:TextAlign.Start)
  }
  @Builder
  dailyBars() {
    // 让标题和 ForEach 各自订阅指标变化。通过 Builder 的普通值参数传入会保留初次渲染的值。
    Text('每日趋势 · '+this.total.metricName(this.metrics[this.metric]))
      .fontColor(colorsFor(this.skyTheme).ink).fontWeight(FontWeight.Medium)
    Scroll() {
      Row({space:8}) {
        ForEach(usageBars(this.trend,this.metrics[this.metric]),(bar:UsageBar)=>{
          Column({space:5}) {
            Text(bar.label).fontSize(12).fontColor(colorsFor(this.skyTheme).muted)
            Column().height(bar.ratio*96).width(20).backgroundColor(colorsFor(this.skyTheme).chart).borderRadius(6)
            Text(bar.date).fontColor(colorsFor(this.skyTheme).muted).fontSize(12)
          }.constraintSize({minWidth:52}).alignItems(HorizontalAlign.Center)
        },(bar:UsageBar)=>bar.key)
      }.alignItems(VerticalAlign.Bottom)
    }.scrollable(ScrollDirection.Horizontal).width('100%').align(Alignment.Start)
  }
  @Builder
  chart() {
    Column({space:6}) {
      if (this.total.priced>0) {
        Text('费用小计'+(this.total.priced<this.total.requests?' · 来自 '+usageCount(this.total.priced)+' 次调用':''))
          .fontSize(14).fontColor(colorsFor(this.skyTheme).muted)
        Text(this.total.fees()).fontSize(this.total.amounts.size>1?23:28).fontWeight(FontWeight.Bold).fontColor(colorsFor(this.skyTheme).ink)
      }
      Text(this.countSummary()).fontSize(this.total.priced>0?14:17).fontColor(colorsFor(this.skyTheme).ink)
    }.width('100%').alignItems(HorizontalAlign.Start).padding(18).borderRadius(20).backgroundColor(colorsFor(this.skyTheme).controlSurface)
    if (this.metrics.length>1) {
      Segments({labels:this.metrics.map((m:string)=>this.total.metricName(m)),selected:this.metric,pick:i=>this.metric=i})
    }
    this.dailyBars()
    Row() {
      Text('分类明细').fontColor(colorsFor(this.skyTheme).ink).layoutWeight(1)
      Action({title:this.ascending?'从低到高 ↑':'从高到低 ↓',press:()=>this.ascending=!this.ascending})
    }
    Scroll() {
      Column() {
        Row() {
          this.cell('分组',98,false)
          this.cell('次数',52)
          if (this.total.tokens!==undefined) { this.cell('Token',84) }
          if (this.total.priced>0) { this.cell('费用小计',102) }
          if (this.total.input!==undefined) { this.cell('输入',92) }
          if (this.total.output!==undefined) { this.cell('输出',92) }
        }
        ForEach(this.sortedRows(),(x:UsageLine)=>{
          Divider()
          Row() {
            this.cell(this.label(x),98,false)
            this.cell(usageCount(x.requests),52)
            if (this.total.tokens!==undefined) { this.cell(usageCount(x.tokens),84) }
            if (this.total.priced>0) { this.cell(x.fees(),102) }
            if (this.total.input!==undefined) { this.cell(usageCount(x.input),92) }
            if (this.total.output!==undefined) { this.cell(usageCount(x.output),92) }
          }
        })
      }.backgroundColor(colorsFor(this.skyTheme).paper)
    }.width('100%').scrollable(ScrollDirection.Horizontal).align(Alignment.Start)
  }
  build() {
    Column({space:14}) {
      Scroll() {
        Row({space:8}) {
          Button('近 '+['24 小时','7 天','30 天','90 天'][this.period]+' ﹀').fontSize(14).height(48)
            .backgroundColor(colorsFor(this.skyTheme).tint).fontColor(colorsFor(this.skyTheme).ink)
            .onClick(async()=>{const i=await choose('时间范围',['24 小时','7 天','30 天','90 天']);if(i>=0){this.period=i;this.refresh()}})
          Button('按'+['模型','供应商','会话','能力用途','日期'][this.group]+' ﹀').fontSize(14).height(48)
            .backgroundColor(colorsFor(this.skyTheme).tint).fontColor(colorsFor(this.skyTheme).ink)
            .onClick(async()=>{const i=await choose('统计维度',['模型','供应商','会话','能力用途','日期']);if(i>=0){this.group=i;this.refresh()}})
        }
      }.width('100%').scrollable(ScrollDirection.Horizontal).align(Alignment.Start).scrollBar(BarState.Off)
      if (this.loading) { LoadingProgress().width(40) }
      else if (this.error) { Text(this.error).fontColor(colorsFor(this.skyTheme).muted); Action({title:'重试',press:()=>this.refresh()}) }
      else if (!this.total.requests) { Text('这段时间还没有用量记录').fontColor(colorsFor(this.skyTheme).muted) }
      else { this.chart() }
      if (!this.loading && !this.error && this.allowances.length>0) {
        Text('当前余额与额度').fontColor(colorsFor(this.skyTheme).ink).fontWeight(FontWeight.Medium)
        ForEach(this.allowances,(pool: Obj) => {
          Column({space:4}) {
            Text(str(pool,'label')+'　'+this.allowance(pool)).fontColor(colorsFor(this.skyTheme).ink)
            Text((pool['stale']?'上次成功同步 ':'更新于 ')+new Date(str(pool,'updated_at')).toLocaleString()).fontColor(colorsFor(this.skyTheme).muted).fontSize(12)
          }.width('100%').alignItems(HorizontalAlign.Start)
        })
      }
    }.width('100%').alignItems(HorizontalAlign.Start)
  }
}
