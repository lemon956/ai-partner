import * as THREE from 'three';
import type {GLTFParser} from 'three/examples/jsm/loaders/GLTFLoader.js';

type Drive = 'mouth'|'blink'|'smile';
function expression(name:string):Drive {
  if(name==='a'||name==='aa')return 'mouth';
  return name==='happy'||name==='joy'?'smile':'blink';
}
type Binding = {index:number, scale:number, drive:Drive, left?:boolean};
type Bone = {bone:string, node:number};
type LegacyGroup = {presetName:string, binds?:{mesh:number,index:number,weight:number}[]};
type Expression = {morphTargetBinds?:{node:number,index:number,weight:number}[]};
type Extensions = {
  VRM?:{humanoid?:{humanBones?:Bone[]}, blendShapeMaster?:{blendShapeGroups?:LegacyGroup[]}};
  VRMC_vrm?:{humanoid?:{humanBones?:Record<string,{node:number}>}, expressions?:{preset?:Record<string,Expression>}};
};

// VRM 0.x refers to mesh IDs and percentages, 1.0 to node IDs and unit
// weights. Use parser associations, not mesh names (which may be duplicated).
// 适配不同 VRM 版本的人形骨骼与表情定义，将模型内部索引转换为可直接驱动的引用。
export function vrmControls(root:THREE.Object3D, parser?:GLTFParser) {
  const ext:Extensions=parser?.json.extensions??{};
  const modern=ext.VRMC_vrm, legacy=ext.VRM;
  if (!parser || (!modern && !legacy)) return;
  const nodes=new Map<number,THREE.Object3D>();
  const meshes=new Map<number,THREE.Mesh[]>();
  root.traverse(obj=>{
    const ref=parser.associations.get(obj);
    if (ref?.nodes!=null) nodes.set(ref.nodes,obj);
    if (ref?.meshes!=null && obj instanceof THREE.Mesh) {
      const set=meshes.get(ref.meshes)??[];
      set.push(obj);
      meshes.set(ref.meshes,set);
    }
  });
  const bones=new Map<string,THREE.Object3D>();
  const addBone=(name:string,index:number)=>{
    const node=nodes.get(index);
    if (node) bones.set(name,node);
  };
  if (modern) {
    for(const [name,bone] of Object.entries(modern.humanoid?.humanBones??{})) addBone(name,bone.node);
  } else {
    for(const bone of legacy?.humanoid?.humanBones??[]) addBone(bone.bone,bone.node);
    root.rotateY(Math.PI);
  }
  const bindings=new Map<THREE.Mesh, Binding[]>();
  // 将表达式绑定到实际网格和变形目标，同一表情可能需要同时改变多个网格。
  function bind(mesh:THREE.Mesh,index:number,scale:number,name:string) {
    if (!mesh.morphTargetInfluences || !Number.isInteger(index) || index<0 ||
        index>=mesh.morphTargetInfluences.length || !Number.isFinite(scale) || scale<=0) return;
    const list=bindings.get(mesh)??[];
    const drive=expression(name),left=name==='blinkLeft'||name==='blink_l';
    const prior=list.find(item=>item.index===index);
    if (!prior) list.push({index,drive,left,scale:Math.min(1,scale)});
    else if (left && prior.drive==='blink') prior.left=true;
    bindings.set(mesh,list);
  }
  if(modern) {
    const expressions=modern.expressions?.preset??{};
    for (const name of ['aa','blink','blinkLeft','blinkRight','happy']) {
      for(const item of expressions[name]?.morphTargetBinds??[]) {
        const obj=nodes.get(item.node);
        if (!obj) continue;
        // Multi-primitive meshes use a group whose immediate children are meshes.
        for(const primitive of obj instanceof THREE.Mesh?[obj]:obj.children) {
          if (primitive instanceof THREE.Mesh) bind(primitive,item.index,item.weight,name);
        }
      }
    }
  } else {
    for(const group of legacy?.blendShapeMaster?.blendShapeGroups??[]) {
      const name=String(group.presetName).toLowerCase();
      if(!['a','blink','blink_l','blink_r','joy'].includes(name)) continue;
      for(const item of group.binds??[]) {
        for(const mesh of meshes.get(item.mesh)??[]) bind(mesh,item.index,item.weight/100,name);
      }
    }
  }
  return {head:bones.get('head'),bindings,bones,format:modern?'VRM 1.0':'VRM 0.x'};
}
