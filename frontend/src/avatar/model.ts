export const maxModelBytes = 100 * 1024 * 1024;
// Absolute pre-decode budgets, shared with the importer. Device recommendations
// are computed separately from the visible scene and never reject an upload.
export const maxNodes = 8192, maxMeshes = 4096, maxTriangles = 2_000_000;
export const maxComponents = 48_000_000;
export const modelHint = '请导入 GLB、VRM、glTF、OBJ 或 glTF 资源 ZIP，最大 100 MiB。';

// Check both resource references and declared sizes before the loader allocates
// geometry or decodes images. The loader only sees a self-contained GLB.
// 检查 GLB 头、声明长度和场景结构，再允许渲染器分配几何及纹理资源。
export function checkModel(data: ArrayBuffer) {
  if (data.byteLength > maxModelBytes || data.byteLength < 28) throw Error(modelHint);
  const v = new DataView(data);
  if (v.getUint32(0,true)!==0x46546c67 || v.getUint32(4,true)!==2 ||
      v.getUint32(8,true)!==data.byteLength || v.getUint32(16,true)!==0x4e4f534a) throw Error(modelHint);
  const length = v.getUint32(12,true);
  if (length > 8*1024*1024 || length+28>data.byteLength) throw Error('模型描述损坏或过大。');
  const def = JSON.parse(new TextDecoder().decode(new Uint8Array(data,20,length)));
  if (def.asset?.version !== '2.0' || def.buffers?.length!==1 || def.buffers[0].uri != null ||
      !def.scenes?.length || !def.meshes?.length || !Array.isArray(def.nodes)) throw Error(modelHint);
  if (def.extensionsUsed?.some((s:string)=>/draco|meshopt|basisu|gpu_instancing/i.test(s)))
    throw Error('请在导出时关闭网格压缩、实例化和 KTX2 贴图。');
  const start = length + 28;
  if (v.getUint32(start-4,true)!==0x004e4942 || v.getUint32(start-8,true)+start!==data.byteLength ||
      def.buffers[0].byteLength>data.byteLength-start) throw Error('模型数据不完整，请重新导出。');
  for (const view of def.bufferViews??[]) {
    const offset=view.byteOffset??0;
    if (view.buffer!==0 || !Number.isSafeInteger(offset) || offset<0 ||
        !Number.isSafeInteger(view.byteLength) || view.byteLength<1 ||
        offset+view.byteLength>def.buffers[0].byteLength) throw Error('模型缓冲区超出文件范围。');
  }
  let size = 0;
  for (const a of def.accessors ?? []) {
    size += a.count * ({SCALAR:1,VEC2:2,VEC3:3,VEC4:4,MAT2:4,MAT3:9,MAT4:16}[String(a.type)] ?? 16);
    if (!Number.isSafeInteger(a.count) || a.count<0 || size>maxComponents) throw Error('网格数据过大，请简化模型。');
  }
  if (def.nodes.length>maxNodes) throw Error('节点超过 8192 个，请清理重复节点。');
  if (def.meshes.length>maxMeshes) throw Error('网格超过 4096 个，请合并网格。');
  let pixels = 0;
  for (const image of def.images ?? []) {
    if (image.uri != null || !['image/png','image/jpeg'].includes(image.mimeType))
      throw Error('请把 PNG 或 JPEG 贴图嵌入 GLB 后再试。');
    const view = def.bufferViews?.[image.bufferView];
    if (!view || !Number.isSafeInteger(image.bufferView)) throw Error('贴图数据缺失，请重新导出。');
    const b = new DataView(data, start+(view.byteOffset??0), view.byteLength);
    pixels=imagePixels(b,image.mimeType,pixels);
  }
  // Nodes in glTF form a forest. Avoid cycles / repeated instantiation.
  const parents = new Set<number>();
  for (const node of def.nodes) for (const i of node.children??[]) {
    if (!def.nodes[i] || parents.has(i)) throw Error('模型节点结构异常。');
    parents.add(i);
  }
  const seen = new Set<number>();
  // 遍历节点引用时检查层级关系，防止异常结构造成无限递归。
  function visit(i:number,depth:number) {
    if (depth>128 || seen.has(i)) throw Error('模型层级异常。');
    seen.add(i);
    for (const child of def.nodes[i].children??[]) visit(child,depth+1);
  }
  def.nodes.forEach((_:unknown,i:number)=>{if (!parents.has(i)) visit(i,0)});
  if (seen.size!==def.nodes.length) throw Error('模型节点循环引用。');
}

// 从内嵌图片头部估算像素规模，用于评估纹理解码后的开销。
export function imagePixels(b:DataView,mime:string,pixels:number){
    let w=0,h=0;
    if (mime==='image/png' && b.byteLength>=24 && b.getUint32(0)===0x89504e47) {
      w=b.getUint32(16);h=b.getUint32(20);
    } else if (mime==='image/jpeg' && b.byteLength>=2 && b.getUint16(0)===0xffd8) {
      for(let p=2;p+9<b.byteLength && b.getUint8(p)===255;) {
        const tag=b.getUint8(p+1);
        if ([192,193,194].includes(tag)) { h=b.getUint16(p+5);w=b.getUint16(p+7);break; }
        p+=2+b.getUint16(p+2);
      }
    }
    pixels+=w*h;
    if (!w || !h) throw Error('无法读取贴图尺寸，请检查 PNG 或 JPEG 文件。');
    if (Math.max(w,h)>8192) throw Error('单张贴图边长超过 8192 像素，请缩小后再试。');
    if (pixels>128*1024*1024) throw Error('全部内嵌图片解码后预计超过 512 MiB，请缩小贴图或移除未使用的图片。');
    return pixels;
}
