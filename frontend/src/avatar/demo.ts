// Match the same phase ordering and smoothed motion as a live call.
// 预览时用模拟阶段驱动形象，无需建立真正的语音连接或访问麦克风。
export function demoPhase(remaining:number){
  return remaining>5100?'hearing':remaining>3950?'thinking':remaining>0?'speaking':'ready';
}
