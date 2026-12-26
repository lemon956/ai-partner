import {Mesh,Texture,type BufferGeometry,type Object3D} from 'three';
import {maxTriangles} from './model';

export type Phone = {
  platform:'Android'|'HarmonyOS';
  model:string;
  ram_mib:number;
  max_texture:number;
};

const MiB=1024*1024;

// Inspect the loaded scene. VRM files can carry thumbnails and extension-only
// textures which the active materials never sample. UV transforms also create
// texture clones backed by the same source. Count each source once.
// 统计场景中实际的网格、三角形和纹理资源，压缩文件大小不能直接代表运行内存。
export function sceneStats(root:Object3D) {
  const sources=new Set<Texture['source']>();
  const buffers=new Set<ArrayBufferView>();
  const images:{width:number;height:number}[]=[];
  let triangles=0,draws=0,geometryBytes=0;
  root.traverseVisible(node=>{
    if (!(node instanceof Mesh))return;
    const geometry:BufferGeometry=node.geometry;
    const materials=[node.material].flat();
    const groups=Array.isArray(node.material)?geometry.groups:undefined;
    const visible=groups?.filter(group=>materials[group.materialIndex??0]?.visible);
    if(visible ? !visible.length : !materials[0]?.visible)return;
    draws+=visible?.length??1;
    triangles+=(visible?visible.reduce((sum,g)=>sum+g.count,0):geometry.index?.count??geometry.attributes.position.count)/3;
    if(draws>8192 || triangles>maxTriangles)throw Error('渲染数据超过 8192 个绘制批次或 200 万三角面，请合并或简化网格。');
    for(const attr of [geometry.index,...Object.values(geometry.attributes),...Object.values(geometry.morphAttributes).flat()]){
      if(attr && !buffers.has(attr.array)){
        buffers.add(attr.array);
        geometryBytes+=attr.array.byteLength;
      }
    }
    for (const material of visible?visible.map(g=>materials[g.materialIndex??0]):materials){
      for(const value of Object.values(material)){
        if(!(value instanceof Texture) || sources.has(value.source))continue;
        const {width,height}=value.image??{};
        if(!width || !height)continue;
        sources.add(value.source);
        images.push({width,height});
      }
    }
  });
  if(!draws || !Number.isFinite(triangles))throw Error('没有可显示的角色网格。');
  const pixels=images.reduce((sum,i)=>sum+i.width*i.height,0);
  return {triangles:Math.ceil(triangles),draws,images,geometryBytes,
    maxEdge:images.reduce((max,i)=>Math.max(max,i.width,i.height),0),textureBytes:pixels*4};
}

export type SceneStats=ReturnType<typeof sceneStats>;

// Conservative planning targets for a call sharing resources with audio and
// a WebView. These are heuristics, not GPU benchmarks or upload limits.
const tiers=[
  {ram:4,memory:96,triangles:80000,draws:40,edge:2048},
  {ram:6,memory:160,triangles:140000,draws:65,edge:2048},
  {ram:8,memory:240,triangles:220000,draws:100,edge:4096},
  {ram:12,memory:360,triangles:320000,draws:150,edge:4096},
  {ram:16,memory:480,triangles:450000,draws:200,edge:8192},
];

// 将模型开销与手机配置结合生成展示建议，供用户在导入前判断适用设备。
export function recommend(stats:SceneStats,phone:Pick<Phone,'ram_mib'|'max_texture'>) {
  // Both OSes may report less than the marketed memory after reservations.
  const tier=tiers.filter(t=>phone.ram_mib>=t.ram*1024*.88).pop()??tiers[0];
  const edge=Math.min(tier.edge,phone.max_texture||Infinity);
  const geometry=stats.geometryBytes/MiB;
  const estimate=geometry+stats.textureBytes*4/3/MiB;
  const actions:string[]=[];
  if(phone.max_texture && stats.maxEdge>phone.max_texture)actions.push('单张贴图超出本机上限 '+phone.max_texture+' px');
  if(stats.maxEdge>edge || (estimate>tier.memory && stats.textureBytes>0)){
    let target=Math.min(edge,stats.maxEdge);
    const textureMiB=(limit:number)=>stats.images.reduce((sum,{width,height})=>
      sum+width*height*Math.min(1,limit/Math.max(width,height))**2,0)*4*4/3/MiB;
    while(target>512 && geometry+textureMiB(target)>tier.memory)target=Math.max(512,Math.floor(target/2));
    if(target<stats.maxEdge)actions.push('将贴图长边缩到 '+target+' px 以内');
    if(textureMiB(target)>tier.memory*.8)actions.push('合并或精简贴图');
  }
  if(stats.triangles>tier.triangles)actions.push('将三角面减至 '+tier.triangles/10000+' 万以内');
  if(stats.draws>tier.draws)actions.push('合并材质，将绘制批次减少到 '+tier.draws+' 以内');
  if(geometry>tier.memory*.6)actions.push('精简网格和未使用的表情形态');
  const high=actions.length>0;
  const near=!high && Math.max(estimate/tier.memory,stats.triangles/tier.triangles,stats.draws/tier.draws)>.75;
  const title=high?'建议制作轻量版':near?'建议先试通话':'建议使用原模型';
  const detail=high?actions.join('，'):near?'模型接近建议预算，先在本机试动作，留意卡顿和发热。':'当前模型在建议预算内，可保留贴图和动作。';
  return {title,detail,high,near,estimate:Math.ceil(estimate),budget:tier.memory};
}
