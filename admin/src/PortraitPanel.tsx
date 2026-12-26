import {useEffect,useRef,useState} from 'react';
import {FileUp,Trash2,RotateCw,Smile} from 'lucide-react';
import {api} from './api';
import {PortraitAdvice} from './PortraitAdvice';
import {fbxToGlb} from './fbx';
import {actionNames,sampleAction,type AvatarAction} from '../../frontend/src/avatar/actions';
import {availableShots,shotLabels} from '../../frontend/src/avatar/director';
import {demoPhase} from '../../frontend/src/avatar/demo';
import {createPortrait} from '../../frontend/src/avatar/renderer';
import {prepareModel} from '../../frontend/src/avatar/importModel';
import {maxModelBytes} from '../../frontend/src/avatar/model';
import sprout from '../../frontend/src/avatar/sprout.glb?url';
import prompt from '../../frontend/src/avatar/prompt.txt?raw';
import './portrait-panel.css';

type Asset={id:string;name:string;size:number};
type Report=NonNullable<Awaited<ReturnType<ReturnType<typeof createPortrait>['load']>>>;
const path='/admin/portraits';
const fail=(e:unknown)=>e instanceof Error && /^[\u4e00-\u9fa5]/.test(e.message)?e.message:'无法读取形象，请检查文件、连接和浏览器 WebGL 2 支持。';
// 管理后台统一处理自定义形象上传、能力报告与预览，机器人绑定决定客户端实际同步哪份资源。
export default function PortraitPanel({id='',frame='',selected,changed}:{id?:string;frame?:string;selected:string[];changed:(id:string,frame:string)=>void}){
 const [items,setItems]=useState<Asset[]>([]);
 const [candidate,setCandidate]=useState<File>();
 const [candidateFrame,setCandidateFrame]=useState('');
 const source=candidate?candidateFrame:frame;
 const [report,setReport]=useState<Report>();
 const [error,setError]=useState(''),[libraryError,setLibraryError]=useState(''),[busy,setBusy]=useState(false);
 const [refresh,setRefresh]=useState(0);
 const canvas=useRef<HTMLCanvasElement>(null),input=useRef<HTMLInputElement>(null);
 const model=useRef<ArrayBuffer|undefined>(undefined),turn=useRef(0),talk=useRef(0);
 const cue=useRef<AvatarAction[]>([]);
 const alive=useRef(false);
 function playDemo(name?:AvatarAction['name'],length=6400){
   cue.current=name?[{name,start_ms:0,duration_ms:length}]:[];
   talk.current=performance.now()+length;
 }
 const current=items.find(item=>item.id===id);
 useEffect(()=>{alive.current=true;return ()=>{alive.current=false}},[]);
 useEffect(()=>{
   const abort=new AbortController();
   api<Asset[]>(path,'GET',undefined,abort.signal).then(list=>{if(!abort.signal.aborted){setItems(list);setLibraryError('')}})
    .catch(e=>{if(!abort.signal.aborted)setLibraryError(fail(e))});
   return ()=>abort.abort();
 },[refresh]);
 useEffect(()=>{
   const abort=new AbortController();
   let stage:ReturnType<typeof createPortrait>|undefined;
   setError('');setReport(undefined);model.current=undefined;turn.current=talk.current=0;cue.current=[];
   // 预览需要异步加载几何、材质和骨骼，切换资源时避免上一份模型的结果覆盖新选择。
   async function preview(){
     let data:ArrayBuffer;
     if(candidate){
       if(!candidate.size||candidate.size>maxModelBytes)throw Error('请选择非空且不超过 100 MiB 的模型文件。');
       const raw=await candidate.arrayBuffer();
       data=/\.fbx$/i.test(candidate.name)?await fbxToGlb(raw,abort.signal):prepareModel(raw).data;
     }else{
       const response=await fetch(id?'/api'+path+'/'+id:sprout,{headers:{'X-Partner-Client':'admin'},signal:abort.signal});
       if(!response.ok)throw Error('形象不可用，请重新选择。');
       data=await response.arrayBuffer();
     }
     if(abort.signal.aborted)return;
     stage=createPortrait(canvas.current!,()=>{
       const ms=talk.current-performance.now();
       const action=sampleAction(cue.current,(cue.current[0]?.duration_ms??0)-ms);
       return {phase:demoPhase(ms),action,level:ms>0 && !action ? .45+.4*Math.sin(ms*.019) : 0,angle:turn.current,zoom:1,still:matchMedia('(prefers-reduced-motion: reduce)').matches};
     },()=>{setError('图形渲染中断，请重新选择模型。');setReport(undefined)});
     const info=await stage.load(data,!id&&!candidate,source);
     if(!abort.signal.aborted && info){model.current=data;setReport(info)}
   }
   preview().catch(e=>{if(!abort.signal.aborted)setError(fail(e))});
   return ()=>{abort.abort();stage?.dispose()};
 },[candidate,id,source]);
 // 把本次选择的资源整理成可供移动端同步的格式，再提交到形象库。
 async function upload(){
   if(!model.current || !report || !candidate)return;
   setBusy(true);setError('');
   try{
     const response=await fetch('/api'+path+'?name='+encodeURIComponent(candidate.name),{method:'POST',headers:{'Content-Type':'application/octet-stream','X-Partner-Client':'admin'},body:model.current});
     if(!response.ok)throw Error((await response.json().catch(()=>({}))).detail||'上传失败，请检查网关的文件大小限制。');
     const asset=await response.json() as Asset;
     if(alive.current){setItems(old=>[asset,...old.filter(i=>i.id!==asset.id)]);setCandidate(undefined);changed(asset.id,source);setRefresh(n=>n+1)}
   }catch(e){if(alive.current)setError(fail(e))}
   finally{if(alive.current)setBusy(false)}
 }
 // 删除后需要同步更新本地资源列表，已有绑定的冲突由服务端返回。
 async function remove(){
   if(!current||!confirm('从后台形象库永久删除「'+current.name+'」？'))return;
   setBusy(true);
   try{await api(path+'/'+id,'DELETE');if(alive.current){changed('','');setRefresh(n=>n+1)}}
   catch(e){if(alive.current)setError(fail(e))}
   finally{if(alive.current)setBusy(false)}
 }
 return <section className="portrait-admin" aria-label="通话形象">
  <div className="pa-bar"><h4>通话形象</h4><span>上半身预览</span></div>
  <div className="pa-grid">
   <div className="pa-scene">
    <canvas ref={canvas} aria-label="通话半身预览" style={{opacity:report?1:0}}/>
    {!report&&<span>{error?'预览不可用':'正在加载形象…'}</span>}
    {report&&<div>
     <button type="button" onClick={()=>turn.current=(turn.current+45)%360}><RotateCw size={15}/>转向</button>
     {report.motion&&<button type="button" title="依次预览倾听、思考和说话" onClick={()=>playDemo()}>试动作</button>}
     {report.lipSync&&<button type="button" onClick={()=>playDemo(undefined,3000)}><Smile size={15}/>试口型</button>}
    </div>}
   </div>
   <div className="pa-fields">
    {!!report?.actions.length&&<label>预览 AI 动作<select value="" onChange={e=>{
      const name=report.actions.find(item=>item===e.target.value);
      if(name)playDemo(name,name==='wink'?700:name==='wave'?2100:1500);
    }}>
      <option value="" disabled>选择动作立即预览</option>
      {report.actions.map(name=><option key={name} value={name}>{actionNames[name]}</option>)}
    </select></label>}
    <label>机器人使用的形象<select disabled={busy} value={id} onChange={e=>{setCandidate(undefined);changed(e.target.value,'')}}>
      <option value="">小芽 · 客户端内置</option>
      {id&&!current&&<option value={id}>已绑定的形象</option>}
      {items.map(item=><option key={item.id} value={item.id}>{item.name} · {(item.size/1048576).toFixed(1)} MB</option>)}
    </select></label>
    {(id||candidate)&&<label>原模型范围<select aria-label="原模型范围" disabled={busy} value={source} onChange={e=>candidate?setCandidateFrame(e.target.value):changed(id,e.target.value)}>
     <option value="">自动识别{report?(report.full?' · 全身':' · 半身'):''}</option><option value="full">全身 · 取腰部以上</option><option value="bust">半身 · 保留原构图</option>
    </select></label>}
    <input ref={input} hidden type="file" accept=".glb,.vrm,.gltf,.zip,.obj,.fbx" onChange={e=>{
      const file=e.target.files?.[0];e.target.value='';
      if(file){setReport(undefined);model.current=undefined;setCandidateFrame('');setCandidate(file)}
    }}/>
    <div className="pa-actions"><button className="button secondary" disabled={busy} type="button" onClick={()=>input.current?.click()}><FileUp size={16}/>{candidate?'重新选择':'选择文件预览'}</button>
    {!candidate&&current&&!selected.includes(id)&&<button type="button" className="button secondary" disabled={busy} onClick={()=>void remove()}><Trash2 size={15}/>删除</button>}</div>
    {candidate?<><strong>待上传 · {candidate.name}{/\.fbx$/i.test(candidate.name)&&'（将转为 GLB）'}</strong>
     <div className="pa-actions"><button type="button" className="button primary" disabled={!report||busy} onClick={()=>void upload()}>{busy?'上传中…':'上传并选用'}</button>
     <button type="button" className="button secondary" disabled={busy} onClick={()=>setCandidate(undefined)}>取消</button></div></>:
     <small>支持 GLB、VRM、二进制 FBX 7.x、OBJ、glTF 及其资源 ZIP，最大 100 MiB。选择后在本地预览。</small>}
    <small>保存机器人配置后，客户端下次打开通话或形象设置时同步。</small>
    {(error||libraryError)&&<p role="alert">{error||libraryError} {libraryError&&<button type="button" onClick={()=>setRefresh(n=>n+1)}>重试</button>}</p>}
   </div>
  </div>
  <PortraitAdvice stats={report?.stats}/>
  {report&&<details className="pa-report" open>
    <summary>动作能力检测 <span>{report.format} · {report.triangles.toLocaleString()} 三角面</span></summary>
    <p className="pa-shots"><b>可用镜头</b>{availableShots(report.scope).map(shot=><span key={shot}>{shotLabels[shot]}</span>)}</p>
    <div className="pa-features">{report.features.map(row=><div key={row.name} data-state={row.active?'on':row.kind}>
      <b>{row.name}</b><small>{row.evidence}</small><em>{row.active?'已接入':row.kind==='none'?'—':'仅检出'}</em>
    </div>)}</div>
    <small>数字表示检出数量与检查总数。已接入的部位会参与通话动作，点击「试动作」检查关节方向和弯曲效果。</small>
  </details>}
  <details><summary>建模建议与生成提示词</summary><p>推荐带人形骨骼和表情的 VRM 或内嵌贴图的 GLB。二进制 FBX 7.x 需内嵌 PNG 或 JPEG 贴图，浏览器会将其转换为 GLB，动作片段和特殊材质不会完整保留。OBJ 只读取网格与顶点色。glTF 带贴图时，请把一个模型和所需资源按原目录压成 ZIP。</p><textarea readOnly aria-label="形象生成提示词" value={prompt} rows={5}/></details>
 </section>
}
