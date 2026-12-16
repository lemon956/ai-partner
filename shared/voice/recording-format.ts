import type {ModelProfile} from '../contracts.ts';

// The operation's media contract takes priority over legacy adapter defaults.
export function recordingNeedsWAV(profile?:ModelProfile, operationID?:string):boolean {
 if(!profile)return false;
 const candidates=Object.entries(profile.operations||{}).filter(([,op])=>op.capability==='stt');
 const operation=operationID?profile.operations?.[operationID]:candidates.length===1?candidates[0][1]:undefined;
 if(operation?.media?.container)return operation.media.container.toLowerCase()==='wav';
 return ['volcengine_asr','azure_speech'].includes(profile.adapter);
}
