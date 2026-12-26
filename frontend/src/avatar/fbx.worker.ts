// Only the admin editor starts this worker. Clients receive the validated GLB.
// A fresh worker per file also isolates FBXLoader's module-scoped parse state.
import {LoadingManager,Mesh,Texture,TextureLoader} from 'three';
import {FBXLoader} from 'three/examples/jsm/loaders/FBXLoader.js';
import {GLTFExporter} from 'three/examples/jsm/exporters/GLTFExporter.js';
import {checkModel,imagePixels,maxModelBytes,maxComponents,maxNodes,maxTriangles} from './model';

const invalid='请导出二进制 FBX 7.x，或改用内嵌贴图的 GLB。';
const embedded='请在 FBX 中嵌入 PNG、JPEG 贴图，或改用 GLB。';
// Limit declared array sizes before Three expands compressed FBX records.
// 在工作线程内先检查 FBX 容器和数据范围，再进行开销较高的场景解析。
function checkFbx(data:ArrayBuffer){
  if(data.byteLength<27 || data.byteLength>maxModelBytes ||
    new TextDecoder().decode(new Uint8Array(data,0,21))!=='Kaydara FBX Binary  \0')throw Error(invalid);
  const v=new DataView(data),u=(at:number)=>v.getUint32(at,true);
  const version=u(23);
  if(version<7000 || version>=8000)throw Error(invalid);
  const step=version>=7500?8:4,header=step*3+1;
  const number=(at:number)=>step===4?u(at):Number(v.getBigUint64(at,true));
  let records=0,entries=0;
  function scan(start:number,end:number,depth:number){
    if(depth>128)throw Error(invalid);
    for(let p=start;p+header<=end;){
      const next=number(p);
      if(next===0)return;
      if(next<=p+header||next>end||++records>80000)throw Error(invalid);
      const props=number(p+step),bytes=number(p+2*step);
      let at=p+header+v.getUint8(p+3*step);
      const limit=at+bytes;
      if(limit>next||props>100000)throw Error(invalid);
      for(let n=0;n<props;n++){
        const type=String.fromCharCode(v.getUint8(at++));
        if('bcdfil'.includes(type)){
          entries+=u(at);
          if(entries>maxComponents)throw Error('FBX 数据过大，请简化网格和动画后再试。');
          at+=12+u(at+8);
        }else if(type==='R'||type==='S')at+=4+u(at);
        else if('CYIFDL'.includes(type))at+=[1,2,4,4,8,8]['CYIFDL'.indexOf(type)];
        else throw Error(invalid);
        if(at>limit)throw Error(invalid);
      }
      if(at!==limit)throw Error(invalid);
      if(limit<next)scan(limit,next,depth+1);
      p=next;
    }
  }
  scan(27,data.byteLength,0);
}

// 将导入的资源转换为渲染器可以统一读取的模型格式，避免主线程直接处理大型 FBX。
async function convert(bytes:ArrayBuffer){
  checkFbx(bytes);
  const images=new Map<string,Blob>(),textures=new Map<Texture,Blob>();
  // FBXLoader addresses embedded media via window.URL. Give it private keys,
  // without making network requests or creating persistent object URLs.
  const media={createObjectURL(blob:Blob){
    const key='blob:embedded-'+images.size;
    images.set(key,blob);return key;
  }};
  Object.assign(globalThis,{window:{URL:media,innerWidth:1,innerHeight:1}});
  class EmbeddedTextures extends TextureLoader {
    override load(key:string){
      const image=images.get(key);
      if(!image || !['image/jpeg','image/png'].includes(image.type))throw Error(embedded);
      const texture=new Texture();
      textures.set(texture,image);return texture;
    }
  }
  const manager=new LoadingManager();
  manager.setURLModifier(()=>{throw Error(embedded)});
  manager.addHandler(/.*/,new EmbeddedTextures(manager));
  const group=new FBXLoader(manager).parse(bytes,'');
  let nodes=0,triangles=0,pixels=0;
  group.traverse(node=>{
    if(++nodes>maxNodes)throw Error('模型节点过多，请合并网格。');
    node.userData={};
    if(node instanceof Mesh)triangles+=(node.geometry.index?.count??node.geometry.attributes.position.count)/3;
  });
  if(!triangles||triangles>maxTriangles)throw Error('FBX 须包含不超过 200 万三角面的角色网格。');
  for(const [texture,blob] of textures){
    pixels=imagePixels(new DataView(await blob.arrayBuffer()),blob.type,pixels);
    texture.image=await createImageBitmap(blob);
    texture.needsUpdate=true;
  }
  group.updateMatrixWorld(true);
  const result=await new GLTFExporter().parseAsync(group,{binary:true,trs:true,maxTextureSize:2048});
  if(!(result instanceof ArrayBuffer))throw Error(invalid);
  checkModel(result);
  return result;
}

globalThis.onmessage=async (event:MessageEvent<ArrayBuffer>)=>{
  try{
    const data=await convert(event.data);
    globalThis.postMessage({data},{transfer:[data]});
  }catch(e){
    const error=e instanceof Error&&/^[\u4e00-\u9fa5]|^FBX /.test(e.message)?e.message:invalid;
    globalThis.postMessage({error});
  }
};
