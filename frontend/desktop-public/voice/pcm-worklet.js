// 在音频线程内将输入声道混合为单声道，累计一批样本后再转移缓冲区，降低主线程消息频率。
class PartnerPCM extends AudioWorkletProcessor{
 constructor(){super();this.parts=[];this.size=0;}
 process(inputs){const channels=inputs[0];if(channels?.length){const count=channels[0].length,mono=new Float32Array(count);for(const channel of channels)for(let i=0;i<count;i++)mono[i]+=channel[i]/channels.length;this.parts.push(mono);this.size+=count;if(this.size>=2048){const data=new Float32Array(this.size);let at=0;for(const part of this.parts){data.set(part,at);at+=part.length;}this.port.postMessage(data,[data.buffer]);this.parts=[];this.size=0;}}return true;}
}
registerProcessor('partner-pcm',PartnerPCM);
