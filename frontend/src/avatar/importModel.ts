import {unzipSync} from 'fflate';
import {OBJLoader} from 'three/examples/jsm/loaders/OBJLoader.js';
import {GLTFLoader} from 'three/examples/jsm/loaders/GLTFLoader.js';
import {checkModel, maxModelBytes, maxMeshes, maxTriangles, modelHint} from './model';

const decoder = new TextDecoder('utf-8', {fatal:true});
const tooLarge = '模型超过 100 MiB，请先压缩贴图或简化网格。';
const missing = '找不到配套资源。请把一个 .gltf 及其 .bin 和贴图按原目录打成 ZIP，或导出 GLB。';
const aligned = (n:number) => Math.ceil(n/4)*4;

// Resolve relative references in memory only. Never extract files, call fetch,
// or use the location of the page to resolve paths from an imported asset.
// 资源路径必须在本次导入范围内解析，避免引用本机其他目录或任意远程文件。
function relativePath(path:string) {
  if (/^[\\/]|[:\\?#\0]/.test(path)) throw Error('模型只能引用压缩包内的相对路径。');
  const parts:string[]=[];
  for (const part of path.split('/')) {
    if (!part || part==='.') continue;
    if (part==='..') {
      if (!parts.length) throw Error(missing);
      parts.pop();
    } else parts.push(part);
  }
  return parts.join('/');
}

// 清点压缩包内的模型和贴图，后续按相对路径解析引用。
function archive(input:Uint8Array) {
  let total=0, count=0;
  const names=new Set<string>();
  const entries=unzipSync(input,{filter(entry) {
    if (++count>256) throw Error('压缩包文件过多，请只保留模型和贴图。');
    if (entry.name.endsWith('/') || /(^|\/)(__MACOSX\/|\._)/.test(entry.name)) return false;
    const path=relativePath(entry.name);
    if (!path || names.has(path)) throw Error('压缩包内有重复文件。');
    names.add(path);
    total+=entry.originalSize;
    if (!Number.isSafeInteger(total) || total>maxModelBytes || entry.originalSize<0 ||
        (entry.compression===0 && entry.size!==entry.originalSize)) throw Error(tooLarge);
    return true;
  }});
  const files=new Map(Object.entries(entries).map(([name,bytes])=>[relativePath(name),bytes]));
  const models=[...files.keys()].filter(name=>/\.(gltf|glb|vrm)$/i.test(name));
  if (models.length!==1) throw Error('ZIP 中只放一个 glTF、GLB 或 VRM 模型和它的资源。');
  return {files, path:models[0]};
}

// Join data URIs or bundled glTF resources into one GLB. It goes through
// exactly the same texture, node and accessor checks as binary imports.
// 将分离的描述、缓冲区与贴图整理为可独立保存和同步的二进制模型。
function pack(text:string, files:Map<string,Uint8Array>, path:string) {
  const def=JSON.parse(text);
  if (def?.asset?.version!=='2.0' || !Array.isArray(def.buffers) || !def.buffers.length ||
      def.buffers.length>256) throw Error(modelHint);
  const chunks:Uint8Array[]=[];
  let length=0;
  function resource(uri:string) {
    if(typeof uri!=='string') throw Error(missing);
    let bytes:Uint8Array|undefined;
    if (/^data:(application\/(octet-stream|gltf-buffer)|image\/(png|jpeg));base64,/i.test(uri)) {
      const offset=uri.indexOf(',')+1;
      if ((uri.length-offset)*.75>maxModelBytes-length+2) throw Error(tooLarge);
      const raw=atob(uri.slice(offset));
      bytes=new Uint8Array(raw.length);
      for(let i=0;i<raw.length;i++) bytes[i]=raw.charCodeAt(i);
    } else {
      const name=decodeURIComponent(uri);
      if (/^[\\/]/.test(name)) throw Error(missing);
      bytes=files.get(relativePath(path.slice(0,path.lastIndexOf('/')+1)+name));
    }
    if (!bytes?.length) throw Error(missing);
    const start=length;
    length+=aligned(bytes.length);
    if (length>maxModelBytes) throw Error(tooLarge);
    chunks.push(bytes);
    return {start,bytes};
  }
  const offsets:number[]=[];
  for(const buffer of def.buffers) {
    const {start,bytes}=resource(buffer.uri);
    if (buffer.byteLength!==bytes.length) throw Error('模型与配套数据长度不符。');
    offsets.push(start);
  }
  for(const view of def.bufferViews??[]) {
    const src=def.buffers[view.buffer], offset=view.byteOffset??0;
    if (!Number.isInteger(view.buffer) || !src || !Number.isSafeInteger(offset) || offset<0 ||
        !Number.isSafeInteger(view.byteLength) || view.byteLength<1 || offset+view.byteLength>src.byteLength)
      throw Error('模型缓冲区超出文件范围。');
    view.byteOffset=offsets[view.buffer]+offset;
    view.buffer=0;
  }
  for(const image of def.images??[]) {
    if (image.uri==null) continue;
    const {start,bytes}=resource(image.uri);
    image.mimeType=bytes[0]===137?'image/png':'image/jpeg';
    image.bufferView=(def.bufferViews??=[]).push({buffer:0,byteOffset:start,byteLength:bytes.length})-1;
    delete image.uri;
  }
  def.buffers=[{byteLength:length}];
  const json=new TextEncoder().encode(JSON.stringify(def)), jsonSize=aligned(json.length);
  if (28+jsonSize+length>maxModelBytes) throw Error(tooLarge);
  const out=new Uint8Array(28+jsonSize+length), view=new DataView(out.buffer);
  [0x46546c67,2,out.length,jsonSize,0x4e4f534a].forEach((n,i)=>view.setUint32(i*4,n,true));
  out.fill(32,20,20+jsonSize);out.set(json,20);
  view.setUint32(20+jsonSize,length,true);view.setUint32(24+jsonSize,0x004e4942,true);
  let cursor=28+jsonSize;
  for(const bytes of chunks) { out.set(bytes,cursor);cursor+=aligned(bytes.length); }
  return out.buffer;
}

function parseObj(text:string) {
  // Bound triangulation before OBJLoader expands faces into vertex arrays.
  let triangles=0, vertices=0, groups=0;
  const lines:string[]=[];
  for (const match of text.matchAll(/[^\r\n]+/g)) {
    const line=match[0].split('#',1)[0].trim();
    if (!line || /^(mtllib|usemtl|s)\s/.test(line)) continue;
    if (line.length>65536) throw Error(modelHint);
    if (/^f\s/.test(line)) {
      const fields=line.split(/\s+/);
      if (fields.length<4 || fields.some((f,i)=>i>0 && !/^-?\d+(?:\/(?:-?\d+)?(?:\/-?\d+)?)?$/.test(f))) throw Error(modelHint);
      triangles+=fields.length-3;
    } else if (/^v(t|n)?\s/.test(line)) {
      vertices++;
      if (line.length>512) throw Error(modelHint);
    } else if (/^[og]\s/.test(line)) groups++;
    else throw Error(modelHint);
    if (vertices>3_000_000 || triangles>maxTriangles || groups>maxMeshes) throw Error('OBJ 网格过大，请简化后再试。');
    lines.push(line);
  }
  if (!triangles) throw Error(modelHint);
  // No MTL or sidecar requests. OBJ vertex colors survive, if supplied.
  const scene=new OBJLoader().parse(lines.join('\n'));
  return {scene,scenes:[scene],parser:undefined};
}

// 按实际文件类型选择解析器，最终统一交给同一个预览和能力检查流程。
export function prepareModel(data:ArrayBuffer) {
  if (!data.byteLength || data.byteLength>maxModelBytes) throw Error(modelHint);
  let bytes=new Uint8Array(data), path='';
  let files=new Map<string,Uint8Array>();
  if (bytes[0]===80 && bytes[1]===75) {
    ({files,path}=archive(bytes));
    bytes=new Uint8Array(files.get(path)!);
    data=bytes.buffer;
  }
  if (bytes[0]!==0x67 || bytes[1]!==0x6c || bytes[2]!==0x54 || bytes[3]!==0x46) {
    const text=decoder.decode(bytes).trimStart();
    if (!text.startsWith('{')) {
      // Many OBJ exporters put an mtllib declaration before the first vertex.
      // parseObj skips those declarations without requesting a material file.
      if (path) throw Error(modelHint);
      return {data,text};
    }
    data=pack(text,files,path);
  }
  checkModel(data);
  return {data,text:''};
}

export async function importModel(data:ArrayBuffer, loader:GLTFLoader) {
  const prepared=prepareModel(data);
  return prepared.text?parseObj(prepared.text):loader.parseAsync(prepared.data,'');
}
