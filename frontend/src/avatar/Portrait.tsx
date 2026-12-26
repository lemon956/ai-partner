import {useEffect,useRef,useState} from 'react';
import {ArrowLeft, Check, Copy, FileUp, Leaf, Maximize2, Minimize2, RotateCcw, RotateCw, Smile, UserRound} from 'lucide-react';
import type {createPortrait} from './renderer';
import {demoPhase} from './demo';
import {initial,portraitStore,cacheKey,syncPortrait,type Portrait} from './storage';
import prompt from './prompt.txt?raw';
import {modelHint,maxModelBytes} from './model';
import sprout from './sprout.glb?url';
import './room.css';
import './portrait.css';
import {availableShots,type Scope,type CameraChoice,type PerformanceSample} from './director';

type Stage = ReturnType<typeof createPortrait>;
type LoadState = 'loading'|'ready'|'error'|'unsupported';
const safeError = (e:unknown)=>e instanceof Error && /^[\u4e00-\u9fa5]/.test(e.message)?e.message:'无法读取模型。请检查文件内容，或导出带贴图的 GLB。';

// 形象预览共用加载、切换与保存逻辑。渲染器实例放在页面生命周期内，避免组件更新时重复创建。
export function usePortrait(id:string,name:string,phase:string,volume:()=>number,preview=false,action?:()=>PerformanceSample){
  const [saved,setSaved]=useState<Portrait>(initial),[draft,setDraft]=useState<Portrait>(initial);
  const [editing,setEditing]=useState(preview),[saving,setSaving]=useState(false);
  const [state,setState]=useState<LoadState>('loading'),[message,setMessage]=useState(''),[hasMouth,setMouth]=useState(false),[canMove,setMove]=useState(false);
  const [loaded,setLoaded]=useState(false),[copy,setCopy]=useState('复制提示词'),[demo,setDemo]=useState('');
  const canvas=useRef<HTMLCanvasElement>(null),stage=useRef<Stage|null>(null),file=useRef<HTMLInputElement>(null);
  const [shot,setShot]=useState<CameraChoice>('auto');
  const [scope,setScope]=useState<Scope>('head');
  const testUntil=useRef(0),live=useRef({phase,volume,draft,demo,shot,editing,action}),text=useRef<HTMLTextAreaElement>(null);
  const trigger=useRef<HTMLButtonElement>(null),back=useRef<HTMLButtonElement>(null);
  live.current={phase,volume,draft,demo,shot,editing,action};
  const key=cacheKey(id,preview);
  useEffect(()=>{
    let valid=true;
    const controller=new AbortController();
    const timer=setTimeout(()=>controller.abort(),20000);
    async function read(){
      const cached=await portraitStore(key).catch(()=>initial);
      if(preview)return cached;
      try {
        const synced=await syncPortrait(id,cached,controller.signal);
        if(valid && synced!==cached)await portraitStore(key,synced).catch(()=>{if(valid)setMessage('本机无法缓存，先使用本次同步的形象。')});
        return synced;
      }catch{if(valid)setMessage('暂未同步到后台，先使用上次的形象或小芽。');return cached}
    }
    read().then(p=>{if(valid){setSaved(p);setDraft(p)}}).catch(()=>{if(valid)setMessage('本机存储不可用，暂时使用默认形象。')}).finally(()=>{if(valid)setLoaded(true)});
    return ()=>{valid=false;controller.abort();clearTimeout(timer)};
  },[key,id,preview]);
  useEffect(()=>{
    if(!demo)return;
    const timer=setTimeout(()=>setDemo(''),demo==='动作'?6400:3000);
    return ()=>clearTimeout(timer);
  },[demo]);
  const off=draft.mode==='off';
  const builtin=draft.mode==='builtin';
  const cameraView=off||editing||state!=='ready'?'off':shot!=='auto'?'locked':scope;
  useEffect(()=>{
    if(!loaded||off)return;
    const motion=matchMedia('(prefers-reduced-motion: reduce)');
    let valid=true;
    setState('loading');
    const lost=()=>{if(valid)setState('unsupported')};
    import('./renderer').then(({createPortrait})=>{
      if(!valid||!canvas.current)return;
      stage.current=createPortrait(canvas.current,()=>{
        const {phase,volume,draft,demo}=live.current;
        const ms=testUntil.current-performance.now(),playing=ms>0&&['ready','ended'].includes(phase);
        return {...(playing?{}:live.current.action?.()),shot:live.current.editing?undefined:live.current.shot,phase:playing?(demo==='动作'?demoPhase(ms):'speaking'):phase,level:playing?Math.max(0,.34+.42*Math.sin(ms*.021)+.23*Math.sin(ms*.037)):volume(),angle:draft.angle,zoom:draft.zoom,still:motion.matches};
      },lost);
      return loadModel();
    }).catch(lost);
    // 将模型资源送入渲染器并等待解析结果，只有仍对应当前选择时才更新预览状态。
    async function loadModel(){
      try{
        if(!builtin && !draft.file)throw Error('找不到已保存的模型，请重新导入。');
        const data=!builtin && draft.file ? await draft.file.arrayBuffer() :
          await fetch(sprout).then(r=>{if(!r.ok)throw Error('内置形象加载失败。');return r.arrayBuffer()});
        if(!valid)return;
        const result=await stage.current?.load(data,builtin,draft.frame);
        if(valid && result){
          setScope(result.scope);
          setShot(current=>current==='manual'||current==='auto'||availableShots(result.scope).includes(current)?current:'auto');
          setMouth(result.lipSync);setMove(result.motion);setState('ready')
        }
      }catch(e){if(valid){setState('error');setMessage(safeError(e))}}
    }
    return ()=>{valid=false;stage.current?.dispose();stage.current=null};
  },[loaded,draft.file,draft.mode,draft.frame,off,builtin]);
  const update=(patch:Partial<Portrait>)=>{setDraft(d=>({...d,...patch}));setMessage('')};
  function select(mode:Portrait['mode'],newFile=draft.file) {
    // An unverified replacement must not overwrite a previously working file.
    if(mode!=='import' && draft.mode==='import' && state!=='ready')newFile=saved.file;
    if(mode!=='off' && (mode!==draft.mode||newFile!==draft.file)) setState('loading');
    testUntil.current=0;setDemo('');setCopy('复制提示词');
    update({mode,file:newFile,angle:0,zoom:1});
  }
  function cancel(){
    if(saving)return;
    setDraft(saved);setEditing(false);setCopy('复制提示词');testUntil.current=0;setDemo('');
    setMessage('');requestAnimationFrame(()=>trigger.current?.focus());
  }
  // 用户确认后保存当前形象和展示参数，临时预览可以在确认前取消。
  async function save(){
    setSaving(true);
    try {
      await portraitStore(key,draft);
      setSaved(draft);setEditing(false);testUntil.current=0;setDemo('');
      setMessage('');requestAnimationFrame(()=>trigger.current?.focus());
    }catch{setMessage('保存失败，请检查本机可用空间和浏览器存储权限。')}
    finally{setSaving(false)}
  }
  const selectable=loaded && (off || state==='ready');
  const toggle=<button className="portrait-open" ref={trigger} aria-label="通话形象" title="通话形象" aria-expanded={editing} disabled={!loaded||saving}
    onClick={()=>{if(editing){cancel();return}setEditing(true);setCopy('复制提示词');requestAnimationFrame(()=>back.current?.focus())}}>
    <Smile size={21}/><span>通话形象</span></button>;
  const view=<div className={'portrait-stage'+(editing?' editing':' portrait-live')}>
    {!off&&<canvas ref={canvas} role="img" aria-label={builtin?'小芽，扎着高双马尾、别着双叶发夹的动漫青年女性':draft.file?.name}
      style={{opacity:state==='ready'?1:0}}/>}
    {(off || state==='unsupported' || state==='error')&&<div className="portrait-initial">{Array.from(name)[0]}</div>}
    {!off&&state!=='ready'&&<span className="portrait-status" role="status">
      {state==='unsupported'?'3D 渲染不可用，语音仍可使用':state==='loading'?'正在加载形象…':'形象无法显示'}</span>}
    {demo&&<span className="portrait-status">{demo}预览</span>}
  </div>;
  const settings=<aside className="portrait-options" aria-label="通话形象设置">
    <div className="portrait-heading"><button ref={back} aria-label="返回通话" onClick={cancel}><ArrowLeft size={19}/></button><h3>通话形象</h3></div>
    <div className="portrait-scroll">
      <p>{preview?'本地预览，不会更改机器人配置。':'「'+name+'」的形象由管理后台同步，显示偏好仅保存在本机。'}{builtin&&'轻点小芽，她会眨眼挥手。'}</p>
      <fieldset disabled={saving||!loaded}>
        {(preview||!draft.file)&&<button aria-pressed={draft.mode==='builtin'} onClick={()=>select('builtin')}><Leaf/>小芽 · 高双马尾{draft.mode==='builtin'&&<Check/>}</button>}
        {draft.file&&<button aria-pressed={draft.mode==='import'} onClick={()=>select('import')}><UserRound/><span>{draft.file.name}</span>{draft.mode==='import'&&<Check/>}</button>}
        <button aria-pressed={off} onClick={()=>select('off')}><UserRound/>使用首字头像{off&&<Check/>}</button>
        {preview&&<><input ref={file} type="file" hidden accept=".glb,.vrm,.gltf,.obj,.zip,model/gltf-binary,model/gltf+json" onChange={e=>{
          const selected=e.target.files?.[0];e.target.value='';
          if(!selected)return;
          if(!/\.(glb|vrm|gltf|obj|zip)$/i.test(selected.name)||selected.size>maxModelBytes||!selected.size){setMessage(modelHint);return}
          select('import',selected);
        }}/>
        <button className="portrait-pick" onClick={()=>file.current?.click()}><FileUp/>{draft.file?'替换本机模型':'导入本机模型'}</button>
        <small>支持 GLB、VRM、glTF、OBJ 和 glTF 资源 ZIP，最大 100 MiB。预览后点保存才会替换本机模型。</small></>}
        {message&&<p role="alert">{message}</p>}
        {!off&&state==='ready'&&<>
          <div className="portrait-transform">
            <button aria-label="向左转 45 度" onClick={()=>update({angle:draft.angle-45})}><RotateCcw/></button>
            <button aria-label="向右转 45 度" onClick={()=>update({angle:draft.angle+45})}><RotateCw/></button>
            <button aria-label="缩小形象" disabled={draft.zoom<=.8} onClick={()=>update({zoom:Math.max(.8,draft.zoom-.2)})}><Minimize2/></button>
            <button aria-label="放大形象" disabled={draft.zoom>=2.4} onClick={()=>update({zoom:Math.min(2.4,draft.zoom+.2)})}><Maximize2/></button>
            <button onClick={()=>update({angle:0,zoom:1})}>复位</button>
          </div>
          {canMove&&['ready','ended'].includes(phase)&&<button className="portrait-test" disabled={!!demo} onClick={()=>{testUntil.current=performance.now()+6400;setDemo('动作')}}>预览通话动作</button>}
          {hasMouth?(['ready','ended'].includes(phase)&&<button className="portrait-test" disabled={!!demo} onClick={()=>{testUntil.current=performance.now()+3000;setDemo('口型')}}><Smile/>试试看口型</button>):<small>模型没有匹配的口型，可正常显示和通话。</small>}
        </>}
        {preview&&<details><summary>导入说明与生成提示词</summary>
          <p>下载好的模型可直接导入。glTF 有独立贴图或 .bin 时，请保留目录结构打成 ZIP。OBJ 仅读取网格和顶点色。新建角色建议导出 VRM 或内嵌贴图的 GLB，口型可用 jawOpen。</p>
          <textarea ref={text} aria-label="生成提示词" defaultValue={prompt} onChange={()=>setCopy('复制提示词')}/>
          <button onClick={async()=>{if(!text.current)return;try{await navigator.clipboard.writeText(text.current.value);setCopy('已复制')}catch{text.current.select();setCopy('已选中，请手动复制')}}}><Copy/>{copy}</button>
        </details>}
        {preview&&draft.file&&<button className="portrait-remove" onClick={()=>{
          if(draft.mode==='import') setState('loading');
          setDraft(d=>d.mode==='import'?initial:{...d,file:undefined});
          setMessage('保存后将移除本机模型。返回可撤销。')
        }}>移除本机模型</button>}
      </fieldset>
    </div>
    <div className="portrait-actions"><button disabled={saving} onClick={cancel}>取消</button><button disabled={saving||!selectable} onClick={()=>void save()}>{saving?'保存中…':'保存形象'}</button></div>
  </aside>;
  return {view,editing,toggle,settings,cancel,builtin,shot,setShot,scope,cameraView,visible:!off&&state==='ready'};
}
