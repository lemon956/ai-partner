import { colorsFor } from './Theme'

@Component
export struct VoiceBar {
  @StorageProp('skyTheme') skyTheme: boolean=false
  resolveDuration: ()=>Promise<number>=async ()=>0
  mine: boolean=false
  @Prop duration: number=0
  @Prop playing: boolean=false
  @State measured: number=0
  @State reading: boolean=false
  private timer: number=-1
  play: ()=>void=()=>{}
  menu: ()=>void=()=>{}

  aboutToDisappear(): void { clearTimeout(this.timer) }
  private seconds(): number { return Math.ceil((this.duration || this.measured)/1000) }
  // 消息缺少时长时按需读取音频，测量失败也要保留播放和重试能力。
  private async measure(): Promise<void> {
    if (this.seconds()>0 || this.reading) return
    this.reading=true
    try { this.measured=await this.resolveDuration() }
    catch (_) { /* An unreadable duration must never disable play or retry. */ }
    finally { this.reading=false }
  }
  @Builder
  speaker() {
    SymbolGlyph(this.playing?$r('sys.symbol.waveform'):$r('sys.symbol.speaker_wave_2'))
      .fontSize(21).fontColor([this.mine?colorsFor(this.skyTheme).sentIcon:colorsFor(this.skyTheme).accent]).scale({x:this.mine?-1:1})
  }
  build() {
    Row({space:10}) {
      if (!this.mine) { this.speaker() }
      if (this.seconds()>0) {
        Text(this.seconds()+'″').fontColor(this.mine?colorsFor(this.skyTheme).sentInk:colorsFor(this.skyTheme).ink).fontSize(16).fontWeight(FontWeight.Medium)
      } else if (this.reading) {
        LoadingProgress().width(16).height(16).color(this.mine?colorsFor(this.skyTheme).sentIcon:colorsFor(this.skyTheme).accent)
      } else {
        SymbolGlyph($r('sys.symbol.waveform')).fontSize(16).fontColor([this.mine?colorsFor(this.skyTheme).sentIcon:colorsFor(this.skyTheme).accent])
      }
      if (this.mine) { this.speaker() }
    }.alignItems(VerticalAlign.Center).justifyContent(this.mine?FlexAlign.End:FlexAlign.Start)
      .constraintSize({minWidth:88+Math.min(84,this.seconds()*2),minHeight:48,maxWidth:'100%'})
      .onVisibleAreaChange([0],(visible:boolean)=>{
        clearTimeout(this.timer)
        if (visible && !this.seconds()) this.timer=setTimeout(()=>this.measure(),150)
      })
      .onClick(this.play).gesture(LongPressGesture().onAction(this.menu))
      .accessibilityGroup(true)
      .accessibilityText((this.mine?'我发的':'收到的')+'语音，'+(this.seconds()?this.seconds()+'秒，':'')+
        (this.playing?'点击停止':'点击播放')+'，长按更多操作')
  }
}
