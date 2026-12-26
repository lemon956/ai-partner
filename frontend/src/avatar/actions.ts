// One cue sheet per assistant turn. The clock counts played audio, excluding
// network stalls, microphone time, and queued buffers.
export const actionNames = {
  nod:'点头', shake:'摇头', tilt:'歪头', lean:'前倾', bow:'鞠躬',
  wave:'挥手', turn:'侧身展示', smile:'微笑', wink:'眨单眼'
} as const;
export type AvatarAction = {name:keyof typeof actionNames; start_ms:number; duration_ms:number};
export type ActionSample = {name:AvatarAction['name']; progress:number; weight:number; duration:number};

// 在渲染前校验动作名称、开始时间和持续时长，忽略无法执行的控制数据。
export function readActions(value:unknown): AvatarAction[] {
  if(typeof value==='string'){
    if(value.length>512)return [];
    try {value=JSON.parse(value)} catch {return []}
  }
  if(!Array.isArray(value) || value.length>3)return [];
  const result:AvatarAction[]=[];
  let end=0;
  for(const item of value) {
    if(!item || typeof item!=='object')continue;
    const {name,start_ms,duration_ms}=item;
    if(typeof name!=='string'|| !Object.prototype.hasOwnProperty.call(actionNames,name) ||
      !Number.isInteger(start_ms) || start_ms<end || start_ms>30000 ||
      !Number.isInteger(duration_ms) || duration_ms<400 || duration_ms>3000)continue;
    result.push({name:name as AvatarAction['name'],start_ms,duration_ms});
    end=start_ms+duration_ms;
  }
  return result;
}

// 以当前播放时间采样动作强度，进入和离开动作时平滑过渡，减少突然跳姿。
export function sampleAction(plan:readonly AvatarAction[],playedMS:number):ActionSample|undefined {
  if(!Number.isFinite(playedMS) || playedMS<0)return;
  for(const cue of plan) {
    if(playedMS<cue.start_ms)return;
    const progress=(playedMS-cue.start_ms)/cue.duration_ms;
    if(progress>=1)continue;
    const edge=cue.name==='nod'||cue.name==='bow' ? .5 : cue.name==='wink' ? .35 : .26;
    const x=Math.min(1,progress/edge,(1-progress)/edge);
    return {name:cue.name,progress,duration:cue.duration_ms,weight:x*x*(3-2*x)};
  }
}
