// Audio capture and rendering both supply mono PCM16 frames.
// 从有符号 PCM 样本计算音频强度，供声音活动判断和形象开口幅度使用。
export function level(pcm: Uint8Array): number {
  const sample=new Int16Array(pcm.buffer,pcm.byteOffset,pcm.length/2)
  let sum=0
  for (const x of sample) sum+=x*x
  return Math.sqrt(sum/Math.max(1,sample.length))/32768
}

// Retain only the peak RMS between UI ticks. Reset across turns and interrupts.
// 只保留两次界面刷新之间的最大音量，读取后清零，切换轮次或打断时一并重置。
export class VoiceMeter {
  private peak: number=0
  epoch: number=0
  push(value: number): void {
    if (Number.isFinite(value)) this.peak=Math.max(this.peak,value)
  }
  take(): number {
    const peak=this.peak
    this.peak=0
    return Math.min(1,Math.sqrt(Math.max(0,peak-0.004)*5))
  }
  reset(): void {
    this.peak=0
    this.epoch++
  }
}
