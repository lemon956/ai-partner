import {useState} from 'react';
import {CheckCircle2,CloudDownload,LoaderCircle,Search} from 'lucide-react';
import {api,type ModelCatalog} from './api';
import {modelCredentialReferences} from '../../shared/model-auth';
import {capabilityNames} from '../../shared/model-framework';
import CatalogDialog from './CatalogDialog';
import './companion-library.css';
import {arkImportRequest,planArkImport,type ArkDiscovery} from './ark-import';
export function isArkEndpoint(e:ModelCatalog['endpoints'][number]){try{return e.adapter==='volcengine_ark'||new URL(e.base_url).hostname==='ark.cn-beijing.volces.com';}catch{return false;}}
type ArkProps = {
  catalog:ModelCatalog; fileRevision:string; pendingSecrets:string[]; capacity:number; blocked:boolean;
  imported:(catalog:ModelCatalog,count:number,report:ArkDiscovery)=>void; close:()=>void;
};

export default function ArkModelsDialog({catalog,fileRevision,pendingSecrets,capacity,blocked,imported,close}:ArkProps){
  const endpoints=catalog.endpoints.filter(e=>e.enabled&&isArkEndpoint(e));
  const [useSaved,setUseSaved]=useState(false);
  const [key,setKey]=useState('');
  const [endpointID,setEndpointID]=useState(endpoints[0]?.id||'');
  const [report,setReport]=useState<ArkDiscovery|null>(null);
  const [selected,setSelected]=useState<string[]>([]);
  const [query,setQuery]=useState('');
  const [busy,setBusy]=useState('');
  const [error,setError]=useState('');
  const pending=(id:string)=>{
    const e=endpoints.find(v=>v.id===id);
    return !!e && modelCredentialReferences(e).some(ref=>pendingSecrets.includes(ref));
  };
  const pendingHint='这个连接有未保存的密钥，请先在「服务与密钥」保存后再探测。';
  const disabled=blocked||!!busy||(useSaved?(!endpointID||pending(endpointID)):!key.trim());
  const visible=report?.models.filter(m=>[m.id,m.name,m.domain,...m.capabilities].join(' ').toLowerCase().includes(query.trim().toLowerCase()))||[];
  const plan=report && planArkImport(report,capacity);
  function reset(){
    setReport(null);setSelected([]);setQuery('');setError('');
  }
  async function save(result:ArkDiscovery,ids:string[]){
    setBusy('add');
    const data=await api<{catalog:ModelCatalog;added:string[]}>('/admin/volcengine/models/import','POST',arkImportRequest(result,ids,key));
    setKey('');
    imported(data.catalog,data.added.length,result);
    close();
  }
  // 一键操作复用先探测再导入的接口。探测没有副作用，容量不足时只打开选择列表。
  async function probe(auto:boolean){
    if(disabled)return;
    reset();setBusy('probe');
    try {
      const input=useSaved?{endpoint_id:endpointID}:{api_key:key.trim(),file_revision:fileRevision};
      const result=await api<ArkDiscovery>('/admin/volcengine/models/discover','POST',input);
      if(result.revision!==catalog.revision)throw new Error('模型库已变更，请刷新后重新探测。');
      if(pending(result.endpoint_id))throw new Error(pendingHint);
      const next=planArkImport(result,capacity);
      if(auto&&!next.hint)await save(result,next.ids);
      else setReport(result);
    }catch(e){setError((e as Error).message);}
    finally{setBusy('');}
  }
  async function add(){
    if(!report||disabled||!selected.length||selected.length>capacity)return;
    setError('');
    try{await save(report,selected);}
    catch(e){setError((e as Error).message);}
    finally{setBusy('');}
  }
  const modeLabel=useSaved?'已有连接':'填写 API Key';
  return <CatalogDialog compact={!report} title="接入火山方舟"
    description={report?'选择要导入的模型，功能模型的分配保持不变。':useSaved?'从已保存的方舟连接中查找可以添加的模型。':'填写一次 API Key，自动保存官方连接、密钥和可导入的模型。'}
    busy={!!busy} dirty={!!key||selected.length>0} close={close}
    footer={report?<div className="library-dialog-actions">
      <span>{selected.length} 个已选 · 可用位置 {capacity}</span>
      <div><button type="button" className="text-button" disabled={!!busy} onClick={reset}>返回</button>
        <button type="button" className="button primary" disabled={disabled||!selected.length||selected.length>capacity} onClick={()=>void add()}>
          {busy==='add'?<LoaderCircle size={16} className="spin"/>:<CloudDownload size={16}/>}
          {report.new_endpoint?'保存连接及选中模型':'保存选中模型'}
        </button>
      </div>
    </div>:<div className="library-dialog-actions">
      <button type="button" className="button secondary" disabled={disabled} onClick={()=>void probe(false)}><Search size={16}/>探测并挑选</button>
      <button type="button" className="button primary" disabled={disabled} onClick={()=>void probe(true)}>
        {busy?<LoaderCircle size={16} className="spin"/>:<CloudDownload size={16}/>}
        {busy==='probe'?'正在探测…':busy==='add'?'正在保存…':useSaved?'导入全部可用项':'一键接入'}
      </button>
    </div>}>
    {!report&&<>
      {endpoints.length>0&&<div className="ark-source" role="group" aria-label="接入方式">
        {['填写 API Key','已有连接'].map(label=><button type="button" key={label} aria-pressed={modeLabel===label}
          disabled={!!busy} onClick={()=>{if(label!==modeLabel){reset();setUseSaved(!useSaved);setKey('');}}}>{label}</button>)}
      </div>}
      {useSaved?<label>火山方舟连接<select value={endpointID} disabled={!!busy} onChange={e=>{setEndpointID(e.target.value);reset();}}>
        {endpoints.map(e=><option key={e.id} value={e.id}>{e.name}</option>)}
      </select></label>:<label>方舟 API Key<input type="password" autoComplete="off" spellCheck={false} data-dialog-autofocus
        placeholder="粘贴火山方舟 API Key" maxLength={8192} value={key} disabled={!!busy}
        onChange={e=>{setKey(e.target.value);setError('');}} onKeyDown={e=>{if(e.key==='Enter'){e.preventDefault();if(!e.nativeEvent.isComposing)void probe(true);}}}/></label>}
      {useSaved&&pending(endpointID)&&<p className="hint">{pendingHint}</p>}
      {!useSaved&&<p className="hint">同一密钥复用已有官方连接。不同密钥会新建连接，保留原配置。</p>}
      <p className="hint">仅读取模型目录，调用权限和额度需另行验证。保留当前功能分配，豆包语音单独配置。</p>
    </>}
    {error&&<p className="form-error" role="alert">{error}</p>}
    {report&&plan&&<>
      <div className="library-result-bar"><span><CheckCircle2 size={16}/>{report.endpoint_name} · 目录返回 {report.models.length} 个模型</span><span>已添加 {plan.existing} · 可添加 {plan.ids.length}</span></div>
      {plan.hint&&<p role="status" className="hint">{plan.hint}</p>}
      {report.new_endpoint&&plan.ids.length>0&&<p className="hint">保存时将同时创建方舟连接并保存密钥。目录可见的模型仍需验证实际调用权限。</p>}
      <div className="library-selection-bar">
        <label className="catalog-search"><Search size={16}/><input aria-label="筛选探测模型" placeholder="模型名称、ID 或能力" value={query} onChange={e=>setQuery(e.target.value)}/></label>
        <button type="button" className="text-button" disabled={!!busy||visible.filter(m=>m.addable).length>capacity} onClick={()=>setSelected(visible.filter(m=>m.addable).map(m=>m.id))}>选择可添加项</button>
        <button type="button" className="text-button" disabled={!!busy} onClick={()=>setSelected([])}>清空</button>
      </div>
   <div className="ark-model-table"><table><thead><tr><th>选择</th><th>模型</th><th>能力</th><th>上下文</th><th>状态</th></tr></thead><tbody>{visible.map(m=><tr key={m.id}><td><input type="checkbox" aria-label={`选择 ${m.name}`} checked={selected.includes(m.id)} disabled={!!busy||!m.addable||(!selected.includes(m.id)&&selected.length>=capacity)} onChange={e=>setSelected(v=>e.target.checked?[...v,m.id]:v.filter(id=>id!==m.id))}/></td><td><strong>{m.name}</strong><small>{m.id}</small>{!m.addable&&!m.already_added&&<small>{m.reason}</small>}</td><td>{m.capabilities.map(c=>capabilityNames[c as keyof typeof capabilityNames]||c).join('、')||'未声明'}</td><td>{m.context_window?m.context_window.toLocaleString():'未知'}</td><td><span className={'library-state '+(m.already_added?'saved':m.addable?'ready':'')}>{m.already_added?'已添加':m.addable?'可添加':'需手动配置'}</span>{m.status==='Retiring'&&<small>计划下线</small>}</td></tr>)}</tbody></table>{!visible.length&&<p className="hint">没有匹配模型。</p>}</div>{report.truncated&&<p className="hint">已达到 512 项目录展示上限。</p>}
    </>}
  </CatalogDialog>;
}
