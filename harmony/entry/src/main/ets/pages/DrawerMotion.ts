// Project a short flick forward. All distances are in vp, velocities in vp/s.
// 将手势位移换算为抽屉展开比例，供抽屉位置与遮罩动画共同使用。
export function revealFraction(offset: number, width: number): number {
  return Math.max(0, Math.min(1, 1 + offset / Math.max(1, width)))
}

// 松手时同时考虑滑动距离和速度，短促的快速回滑也能自然触发关闭。
export function closeAfterDrag(offset: number, velocity: number, width: number): boolean {
  if (offset > -12 || velocity > 500) return false
  return offset <= -width * 0.32 || velocity < -750
}
