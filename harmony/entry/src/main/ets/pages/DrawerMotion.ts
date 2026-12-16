// Project a short flick forward. All distances are in vp, velocities in vp/s.
export function revealFraction(offset: number, width: number): number {
  return Math.max(0, Math.min(1, 1 + offset / Math.max(1, width)))
}

export function closeAfterDrag(offset: number, velocity: number, width: number): boolean {
  if (offset > -12 || velocity > 500) return false
  return offset <= -width * 0.32 || velocity < -750
}
