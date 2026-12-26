export type Shot='close'|'near'|'bust'|'whole';

// Orthographic camera units after model normalization. The pivot stays at
// the middle of the upper body, even when framing the entire imported model.
export type CallBounds={
  height:number; width:number; depth:number;
  neckX:number; neckZ:number; waveRadius:number;
};

// 依据模型边界和目标景别求取相机参数，兼顾头顶留白、字幕区与屏幕两侧的裁切。
export function callShot(w:number,h:number,neckFraction:number,bustHeight:number,zoom:number,shot:Shot,bounds:CallBounds,yaw=0){
  const aspect=w/h;
  const neck=neckFraction>=.24 && neckFraction<=.7 ? neckFraction : .45;
  const landscape=aspect>1.2;
  const inset=landscape ? .055 : Math.min(.17,Math.max(.112,90/h));
  const cos=Math.cos(yaw),sin=Math.sin(yaw);
  const width=bounds.width*Math.abs(cos)+bounds.depth*Math.abs(sin);
  const axis=shot==='whole'?0:bounds.neckX*cos+bounds.neckZ*sin;
  const magnification=Math.min(1.16,Math.max(.82,zoom));
  let top=inset,scale:number;
  if(shot==='near'||shot==='close'){
    const face=shot==='close'?Math.min(.53,aspect*.97):Math.min(.385,aspect*.71);
    scale=2*Math.min(1.39,face/neck)*magnification/bustHeight;
  }else{
    // Keep both the actual outline and the arc swept by the raised hand
    // inside the viewport. Fit once, rather than following the hand per frame.
    const whole=shot==='whole';
    const height=whole?bounds.height:bustHeight;
    const halfWidth=Math.max(width/2+Math.abs(axis),bounds.waveRadius);
    const safeBottom=landscape ? .82 : 1-Math.min(.32,Math.max(.255,204/h));
    const span=whole?safeBottom-inset:Math.min(.73,.845-inset);
    scale=Math.min(2*span/height,.94*aspect/halfWidth)*Math.min(1,magnification);
    const slack=Math.max(0,span-height*scale/2);
    top+=whole?slack/2:Math.min(.058,slack*.4);
  }
  return {scale,top,x:-axis*scale,y:1-2*top-bustHeight*scale/2};
}
