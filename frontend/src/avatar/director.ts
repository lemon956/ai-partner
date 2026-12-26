import {readActions,sampleAction,type AvatarAction,type ActionSample} from './actions';
import type {Shot} from './shot';

export type Scope='head'|'bust'|'whole';
export type CameraChoice='auto'|'manual'|Shot;
export const shotLabels={close:'特写',near:'近景',bust:'半身',whole:'全身'} as const;
// 根据模型范围限制用户可选镜头，避免选择不存在的身体区域。
export function availableShots(scope:Scope):Shot[]{
  return scope==='head'?['close']:scope==='whole'?['close','near','bust','whole']:['close','near','bust'];
}
export function isCameraChoice(value:unknown):value is CameraChoice{
  return typeof value==='string' && (value==='auto'||value==='manual'||Object.hasOwn(shotLabels,value));
}
type ShotCue={shot:Shot;start:number;end:number};
export type Plan={actions:AvatarAction[];camera?:ShotCue};
export type PerformanceSample={action?:ActionSample;camera?:ShotCue;buffering?:boolean};

// 把模型返回的动作与镜头指令整理成同一时间线，供每帧按播放时间采样。
export function readPlan(value:unknown):Plan{
  const empty={actions:[]};
  if(typeof value==='string'){
    if(value.length>512)return empty;
    try{value=JSON.parse(value)}catch{return empty}
  }
  if(!Array.isArray(value)||value.length>4)return empty;
  const isShot=(item:unknown)=>typeof item==='object' && item!==null && 'name' in item &&
    typeof item.name==='string' && item.name.startsWith('shot_');
  const actions=readActions(value.filter(item=>!isShot(item)));
  const raw=value.find(isShot);
  if(!raw)return {actions};
  const {start_ms:start,duration_ms:duration}=raw;
  const shot=raw.name.slice(5);
  if(!Object.hasOwn(shotLabels,shot)||!Number.isInteger(start)||start<0||start>30000||
    !Number.isInteger(duration)||duration<1800||duration>12000)return {actions};
  const end=start+duration;
  // Plan the entire move before cutting in. Leave time to pull back ahead
  // of a hand gesture. Never zoom in halfway through the wave.
  const wide=actions.some(c=>['wave','bow','turn'].includes(c.name)&&c.start_ms<end+500&&c.start_ms+c.duration_ms>start);
  return {actions,camera:{shot:wide && shot!=='whole'?'bust':shot,start,end}};
}
export function samplePlan(plan:Plan,position:number):PerformanceSample{
  if(position<0 || !Number.isFinite(position))return {buffering:true};
  const camera=plan.camera;
  return {action:sampleAction(plan.actions,position),
    camera:camera && position>=camera.start && position<camera.end?camera:undefined};
}

// Keep camera timing independent of network latency. Only a live, supported
// cue can move the camera. A user override invalidates the current cue.
// 结合手动选择、当前景别与动作需要决定取景，镜头变化独立于角色骨骼动画。
export function director(){
  let seen:ShotCue|undefined,active:ShotCue|undefined,last=-Infinity;
  return (scope:Scope,choice:CameraChoice,sample:PerformanceSample,now:number,speaking:boolean,still:boolean):Shot=>{
    const base=scope==='head'?'close':'bust';
    const cue=sample.camera;
    if(choice!=='auto'||still||!speaking||scope==='head'){
      active=undefined;
      if(cue)seen=cue;
      return choice==='auto'||choice==='manual'||!availableShots(scope).includes(choice)?base:choice;
    }
    if(sample.buffering)return active?.shot??base;
    if(!cue){active=undefined;return base}
    if(cue!==seen){
      seen=cue;
      active=undefined;
      if(now-last>=4500 && cue.shot!==base && availableShots(scope).includes(cue.shot)){
        active=cue;last=now;
      }
    }
    return active?.shot??base;
  };
}
