// Audio capture and rendering both supply mono PCM16 frames.
export function level(pcm: Uint8Array): number {
  const sample=new Int16Array(pcm.buffer,pcm.byteOffset,pcm.length/2)
  let sum=0
  for (const x of sample) sum+=x*x
  return Math.sqrt(sum/Math.max(1,sample.length))/32768
}

// Retain only the peak RMS between UI ticks. Reset across turns and interrupts.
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
