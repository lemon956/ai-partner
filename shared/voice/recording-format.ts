import type {ModelProfile} from '../contracts.ts';

// The operation's media contract takes priority over legacy adapter defaults.
// 根据当前转写模型要求判断是否使用 WAV，避免录音结束后才发现浏览器默认容器无法识别。
export function recordingNeedsWAV(profile?:ModelProfile, operationID?:string):boolean {
 if(!profile)return false;
 const candidates=Object.entries(profile.operations||{}).filter(([,op])=>op.capability==='stt');
 const operation=operationID?profile.operations?.[operationID]:candidates.length===1?candidates[0][1]:undefined;
 if(operation?.media?.container)return operation.media.container.toLowerCase()==='wav';
 return ['volcengine_asr','azure_speech'].includes(profile.adapter);
}
