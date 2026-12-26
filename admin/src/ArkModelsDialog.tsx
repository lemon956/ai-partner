import {useState} from 'react';
import {CheckCircle2,CloudDownload,LoaderCircle,Search} from 'lucide-react';
import {api,type ModelCatalog} from './api';
import {modelCredentialReferences} from '../../shared/model-auth';
import {capabilityNames} from '../../shared/model-framework';
import CatalogDialog from './CatalogDialog';
import './companion-library.css';
type Candidate={id:string;name:string;domain:string;status:string;capabilities:string[];context_window:number;max_output_tokens:number;already_added:boolean;addable:boolean;reason:string;permission:string};
type Discovery={discovery_id:string;endpoint_id:string;revision:number;models:Candidate[];truncated:boolean};
export function isArkEndpoint(e:ModelCatalog['endpoints'][number]){try{return e.adapter==='volcengine_ark'||new URL(e.base_url).hostname==='ark.cn-beijing.volces.com';}catch{return false;}}
export default function ArkModelsDialog({catalog,pendingSecrets,capacity,blocked,imported,close}:{catalog:ModelCatalog;pendingSecrets:string[];capacity:number;blocked:boolean;imported:(catalog:ModelCatalog,count:number)=>void;close:()=>void}){
 const endpoints=catalog.endpoints.filter(e=>e.enabled&&isArkEndpoint(e));
 const [endpointID,setEndpointID]=useState(endpoints[0]?.id||''),[report,setReport]=useState<Discovery|null>(null),[selected,setSelected]=useState<string[]>([]),[query,setQuery]=useState(''),[busy,setBusy]=useState(''),[error,setError]=useState('');
 const endpoint=endpoints.find(e=>e.id===endpointID),pending=!!endpoint&&modelCredentialReferences(endpoint).some(ref=>pendingSecrets.includes(ref));
 const visible=report?.models.filter(m=>[m.id,m.name,m.domain,...m.capabilities].join(' ').toLowerCase().includes(query.trim().toLowerCase()))||[];
 // 探测返回当前凭据可见的候选模型，先由用户勾选，已有条目和不可添加项单独标记。
 async function probe(){setBusy('probe');setError('');setReport(null);setSelected([]);try{setReport(await api<Discovery>('/admin/volcengine/models/discover','POST',{endpoint_id:endpointID}));}catch(e){setError((e as Error).message);}finally{setBusy('');}}
 // 仅导入本次明确选择的模型，服务连接信息继续复用当前端点。
 async function add(){if(!report)return;setBusy('add');setError('');try{const result=await api<{catalog:ModelCatalog;added:string[]}>('/admin/volcengine/models/import','POST',{discovery_id:report.discovery_id,revision:report.revision,ids:selected});imported(result.catalog,result.added.length);close();}catch(e){setError((e as Error).message);}finally{setBusy('');}}
 return <CatalogDialog title="火山模型探测" description="使用已保存的方舟 API Key 查询目录，选择模型后点击保存，才会批量加入模型列表。" busy={!!busy} dirty={selected.length>0} close={close} footer={<div className="library-dialog-actions"><span>{selected.length} 个已选 · 可用位置 {Math.max(0,capacity)}</span><button type="button" className="button primary" disabled={blocked||!!busy||!selected.length||selected.length>capacity} onClick={()=>void add()}>{busy==='add'?<LoaderCircle size={16} className="spin"/>:<CloudDownload size={16}/>}保存选中模型</button></div>}>
  <div className="library-probe-row"><label>火山方舟连接<select value={endpointID} disabled={!!busy} onChange={e=>{setEndpointID(e.target.value);setReport(null);setSelected([]);setError('');}}>{!endpoints.length&&<option value="">请先添加方舟服务连接</option>}{endpoints.map(e=><option key={e.id} value={e.id}>{e.name}</option>)}</select></label><button type="button" className="button secondary" disabled={blocked||!!busy||!endpointID||pending} onClick={()=>void probe()}>{busy==='probe'?<LoaderCircle size={16} className="spin"/>:<Search size={16}/>}探测模型</button></div>
  {pending&&<p className="hint">此连接有未保存的密钥，请先到服务连接保存。</p>}{!endpoints.length&&<p className="hint">在“服务连接与密钥”中添加火山方舟、保存 API Key，再打开此列表。</p>}
  {error&&<p className="form-error" role="alert">{error}</p>}
  {report&&<><div className="library-result-bar"><span><CheckCircle2 size={16}/>目录返回 {report.models.length} 个模型</span><span>已添加 {report.models.filter(m=>m.already_added).length} · 可添加 {report.models.filter(m=>m.addable).length}</span></div><p className="hint">目录可见不等于已获得调用授权；只添加模型，不自动分配用途。豆包语音需独立配置。</p>
   <div className="library-selection-bar"><label className="catalog-search"><Search size={16}/><input aria-label="筛选探测模型" placeholder="模型名称、ID 或能力" value={query} onChange={e=>setQuery(e.target.value)}/></label><button type="button" className="text-button" disabled={!!busy} onClick={()=>setSelected(visible.filter(m=>m.addable).slice(0,Math.max(0,capacity)).map(m=>m.id))}>选择可添加项</button><button type="button" className="text-button" onClick={()=>setSelected([])}>清空</button></div>
   <div className="ark-model-table"><table><thead><tr><th>选择</th><th>模型</th><th>能力</th><th>上下文</th><th>状态</th></tr></thead><tbody>{visible.map(m=><tr key={m.id}><td><input type="checkbox" aria-label={`选择 ${m.name}`} checked={selected.includes(m.id)} disabled={!!busy||!m.addable||(!selected.includes(m.id)&&selected.length>=capacity)} onChange={e=>setSelected(v=>e.target.checked?[...v,m.id]:v.filter(id=>id!==m.id))}/></td><td><strong>{m.name}</strong><small>{m.id}</small>{!m.addable&&!m.already_added&&<small>{m.reason}</small>}</td><td>{m.capabilities.map(c=>capabilityNames[c as keyof typeof capabilityNames]||c).join('、')||'未声明'}</td><td>{m.context_window?m.context_window.toLocaleString():'未知'}</td><td><span className={'library-state '+(m.already_added?'saved':m.addable?'ready':'')}>{m.already_added?'已添加':m.addable?'可添加':'需手动配置'}</span>{m.status==='Retiring'&&<small>计划下线</small>}</td></tr>)}</tbody></table>{!visible.length&&<p className="hint">没有匹配模型。</p>}</div>{report.truncated&&<p className="hint">已达到 512 项目录展示上限。</p>}
  </>}
 </CatalogDialog>;
}
