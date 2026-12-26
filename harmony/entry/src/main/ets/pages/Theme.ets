// Palette choice stays on this device. Color resources resolve day/night with the system.
// 主题只决定本机视图使用的颜色，语义色统一映射，避免每个页面分别判断主题。
export class ClientColors {
  readonly ink: Resource
  readonly muted: Resource
  readonly accent: Resource
  readonly chart: Resource
  readonly tint: Resource
  readonly paper: Resource
  readonly primaryAction: Resource
  readonly controlSurface: Resource
  readonly canvas: Resource
  readonly sentBubble: Resource
  readonly sentInk: Resource
  readonly sentIcon: Resource
  readonly line: Resource
  readonly composerEdge: Resource
  readonly leaf: Resource
  readonly pinned: Resource

  constructor(sky: boolean) {
    this.ink=sky?$r('app.color.sky_ink'):$r('app.color.ink')
    this.muted=sky?$r('app.color.sky_muted'):$r('app.color.muted')
    this.accent=sky?$r('app.color.sky_accent'):$r('app.color.accent')
    this.chart=sky?this.accent:$r('app.color.chart')
    this.tint=sky?$r('app.color.sky_tint'):$r('app.color.tint')
    this.paper=sky?$r('app.color.sky_surface'):$r('app.color.surface')
    this.primaryAction=sky?$r('app.color.sky_primary_action'):$r('app.color.primary_action')
    this.controlSurface=sky?$r('app.color.sky_surface'):$r('app.color.control_surface')
    this.canvas=sky?$r('app.color.sky_canvas'):$r('app.color.canvas')
    this.sentBubble=sky?$r('app.color.sky_sent_bubble'):$r('app.color.sent_bubble')
    this.sentInk=sky?$r('app.color.sky_sent_ink'):$r('app.color.ink')
    this.sentIcon=sky?$r('app.color.sky_sent_ink'):$r('app.color.accent')
    this.line=sky?$r('app.color.sky_line'):$r('app.color.line')
    this.composerEdge=sky?$r('app.color.sky_line'):$r('app.color.composer_edge')
    this.leaf=sky?$r('app.color.sky_leaf'):$r('app.color.accent')
    this.pinned=sky?$r('app.color.sky_pinned'):$r('app.color.tint')
  }
}

const charcoal=new ClientColors(false)
const skyColors=new ClientColors(true)
// Call directly during render. ArkUI can drop custom getters on @Component structs
// while leaving their property reads in the generated code.
export function colorsFor(sky: boolean): ClientColors {
  return sky?skyColors:charcoal
}
