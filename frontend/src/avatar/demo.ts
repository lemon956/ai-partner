// Match the same phase ordering and smoothed motion as a live call.
export function demoPhase(remaining:number){
  return remaining>5100?'hearing':remaining>3950?'thinking':remaining>0?'speaking':'ready';
}
