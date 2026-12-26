import * as THREE from 'three';
import type {vrmControls} from './vrm';

type Binding=ReturnType<typeof vrmControls>;
export type Joint={node:THREE.Object3D,standard:boolean,segments:THREE.Object3D[]};
export type Joints=Map<string,Joint>;
const axial:Record<string,string>={
  head:'head',neck:'neck',neck01:'neck',hips:'hips',pelvis:'hips',spine:'spine',spine1:'chest',
  spine2:'upperChest',chest:'chest',upperchest:'upperChest',spine01:'spine',spine02:'chest',
  spine03:'upperChest',skeletontorsojoint1:'hips',skeletontorsojoint2:'spine',torsojoint3:'chest',
  skeletonneckjoint1:'neck',skeletonneckjoint2:'head',頭:'head',首:'neck',上半身:'spine',上半身2:'chest',下半身:'hips'
};
const limbs:Record<string,string>={
  arm:'UpperArm',upperarm:'UpperArm',lowerarm:'LowerArm',forearm:'LowerArm',elbow:'LowerArm',
  shoulder:'Shoulder',clavicle:'Shoulder',hand:'Hand',wrist:'Hand',thigh:'UpperLeg',upleg:'UpperLeg',
  upperleg:'UpperLeg',foot:'Foot',腕:'UpperArm',ひじ:'LowerArm',肘:'LowerArm',肩:'Shoulder',手首:'Hand',足:'UpperLeg',足首:'Foot'
};
const digits:Record<string,string>={親指:'thumb',人指:'index',人差指:'index',中指:'middle',薬指:'ring',小指:'little',pinky:'little'};
const rigifySpine=['hips','spine','chest','upperChest','neck','neck','head'];
// 归一化不同建模工具的关节名称，将可识别的常用命名映射到统一人体部位。
function semantic(name:string){
  const raw=name.normalize('NFKC').toLowerCase();
  // Three removes dots from glTF and FBX node names when creating animation tracks.
  const def=/^def-spine(?:\.?(\d{3}))?$/.exec(raw);
  if(def)return rigifySpine[Number(def[1]||0)];
  const key=raw.replace(/[^a-z0-9\u3040-\u9fff]/g,'').replace(/^(mixamorig\d*|jbip|bip0*1|def)/,'');
  if(Object.hasOwn(axial,key))return axial[key];
  for(const side of ['left','right']){
    for(const s of [side,side[0],side==='left'?'左':'右']){
      // Try both directions. "lowerarm_l" begins and ends in L.
      for(const part of [key.startsWith(s)?key.slice(s.length):'',key.endsWith(s)?key.slice(0,-s.length):'']){
        if(!part)continue;
        if(Object.hasOwn(limbs,part))return side+limbs[part];
        const finger=/^(?:hand|f)?(thumb|index|middle|ring|pinky|little|親指|人指|人差指|中指|薬指|小指)(?:metacarpal|proximal|intermediate|distal|0?[0-4])$/.exec(part);
        if(finger)return side+'Finger'+(digits[finger[1]]??finger[1]);
      }
    }
  }
}
// 从角色层级中建立骨骼引用。缺少某个关节时只影响依赖它的动作。
export function joints(root:THREE.Object3D,vrm?:Binding) {
  const result:Joints=new Map(),claimed=new Set<THREE.Object3D>();
  function add(key:string,node:THREE.Object3D,standard:boolean){
    if(claimed.has(node))return;
    const existing=result.get(key);
    if(!existing)result.set(key,{node,standard,segments:[node]});
    else if(key.includes('Finger')&&existing.segments.length<4){
      existing.segments.push(node);
      existing.standard=existing.standard&&standard;
    }else return;
    claimed.add(node);
  }
  vrm?.bones.forEach((node,key)=>add(semantic(key)??key,node,true));
  root.traverse(node=>{
    let key=semantic(node.name);
    // Some interchange rigs use numbered chains such as leg_joint_L_1.
    const limb=/(?:^|_)(leg|arm)_joint_([lr])(?:_|$)/i.exec(node.name);
    if(limb && node instanceof THREE.Bone){
      const side=limb[2].toLowerCase()==='l'?'left':'right';
      const type=limb[1].toLowerCase();
      const chain=type==='leg'?['UpperLeg','LowerLeg','Foot']:['UpperArm','LowerArm','Hand'];
      let ancestor=node.parent,index=0;
      while(ancestor && ancestor.name.toLowerCase().includes(type+'_joint_')){index++;ancestor=ancestor.parent}
      if(index<chain.length)key=side+chain[index];
    }
    // A "Hand" mesh is not a wrist joint. Accept actual joints or articulated groups.
    if (key && (node instanceof THREE.Bone || (node.children.length && !(node instanceof THREE.Mesh))))add(key,node,false);
  });
  return result;
}

export type Feature={name:string,evidence:string,active:boolean,kind:'standard'|'named'|'none'};
// 汇总模型可驱动的面部和身体能力，供预览检测及移动端决定哪些动作能够执行。
export function features(bones:Joints,pose:{lipSync:boolean;blink:boolean;driven:Set<string>;faceSources?:string[]},vrm?:Binding) {
  const rows:Feature[]=[];
  const bindings=Array.from(vrm?.bindings.values()??[]).flat();
  for(const drive of ['mouth','blink'] as const){
    const active=drive==='mouth'?pose.lipSync:pose.blink;
    const standard=bindings.some(item=>item.drive===drive);
    rows.push({name:drive==='mouth'?'说话口型':'眨眼',active,kind:standard?'standard':active?'named':'none',
      evidence:standard?'VRM 表情':active?(pose.faceSources?.[drive==='mouth'?0:1]||'形态键名称'):'未检测到'});
  }
  const group=(name:string,keys:string[])=>{
    const found=keys.filter(k=>bones.has(k));
    const standard=found.length>0 && found.every(k=>bones.get(k)!.standard);
    const named=found.map(k=>bones.get(k)!.node.name).join(' ');
    const method=standard?'VRM 绑定':/mixamorig/i.test(named)?'Mixamo 名称':
      /DEF-/i.test(named)?'Rigify 名称':/[左右首頭]/.test(named)?'MMD 名称':'名称推断';
    rows.push({name,active:found.some(k=>pose.driven.has(k)),kind:standard?'standard':found.length?'named':'none',
      evidence:found.length?method+' · '+found.length+'/'+keys.length:'未检测到'});
  };
  group('头部点头与侧倾',['head']);
  group('颈部',['neck']);
  group('躯干 · 脊柱与胸部',['spine','chest','upperChest']);
  group('双肩',['leftShoulder','rightShoulder']);
  for(const side of ['left','right']){
    const prefix=side==='left'?'左':'右';
    group(prefix+'臂 · 上臂与前臂',[side+'UpperArm',side+'LowerArm']);
    group(prefix+'手腕',[side+'Hand']);
    group(prefix+'手指',['thumb','index','middle','ring','little'].map(f=>side+'Finger'+f));
  }
  return rows;
}

// Keep a full character's waist at the bottom of the call window. Prefer
// actual pelvis height, then infer a full body from leg joints or proportions.
export function upperBody(box:THREE.Box3,bones:Joints,builtin:boolean,frame=''){
  const size=box.getSize(new THREE.Vector3()),center=box.getCenter(new THREE.Vector3());
  const hip=bones.get('hips')?.node.getWorldPosition(new THREE.Vector3());
  const fraction=hip?(box.max.y-hip.y)/size.y:1;
  const legs=['leftFoot','rightFoot','leftUpperLeg','rightUpperLeg'].some(k=>bones.has(k));
  const full=!builtin && frame!=='bust' && (frame==='full' || fraction<.76 || legs || size.y>1.48*Math.max(size.x,size.z));
  const height=builtin&&hip?box.max.y-hip.y:full?size.y*(fraction>.31 && fraction<.76?fraction:.51):size.y;
  if(full||builtin) center.y=box.max.y-height/2;
  const factor=full?1.88/height:Math.min(1.88/height,2.12/size.x,2.12/size.z);
  return {center,height,factor,full};
}

// Use the actual loaded model, not its filename. A cropped VRM may still
// contain leg bones, so a skeleton alone cannot establish visible legs.
// 根据实际模型覆盖范围判断适用景别，半身资源无法提供完整的全身构图。
export function portraitScope(box:THREE.Box3,bones:Joints,builtin:boolean,frame=''):'head'|'bust'|'whole' {
  if(builtin)return 'bust';
  const size=box.getSize(new THREE.Vector3());
  const fraction=(key:string)=>{
    const node=bones.get(key)?.node;
    return node?(box.max.y-node.getWorldPosition(new THREE.Vector3()).y)/size.y:NaN;
  };
  const neck=fraction('neck'),hips=fraction('hips');
  const arms=['leftUpperArm','rightUpperArm','spine','chest','upperChest'].some(k=>bones.has(k)&&fraction(k)<1.02);
  if((bones.has('head')||bones.has('neck')) && !arms && !(hips>0 && hips<=1.02) &&
      (!Number.isFinite(neck)||neck>.69))return 'head';
  if(frame==='bust')return 'bust';
  if(frame==='full')return 'whole';
  if(Number.isFinite(hips))return hips>.29 && hips<.71?'whole':'bust';
  const feet=['leftFoot','rightFoot'].some(k=>fraction(k)>.65&&fraction(k)<=1.04);
  if(feet||size.y>1.58*Math.max(size.x,size.z))return 'whole';
  return 'bust';
}
