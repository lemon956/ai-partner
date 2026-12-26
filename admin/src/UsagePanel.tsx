import {useEffect,useRef,useState} from 'react';
import {api,type Settings,type Conversation,type ModelCatalog} from './api';
import {tokenDisplay,usagePurposeNames,type UsageReport,type UsagePolicy,type UsageLimit} from '../../shared/usage.ts';
import {PricingSummary,PriceDetail} from './Pricing';
import './usage.css';
import {RefreshCw} from 'lucide-react';
import UsageOverview from './UsageOverview';
import {money} from '../../shared/usage-overview.ts';
import {callStatus,usageMeasures} from './usage-measures.ts';
import type {UsageCall} from '../../shared/usage.ts';

function Measurement({call}:{call:UsageCall}){
 const lines=usageMeasures(call);
 if(!lines.length)return <>—</>;
 if(lines.length<3)return <>{lines.map(row=><div key={row}>{row}</div>)}</>;
 return <details className="call-measures"><summary>{lines[0]} · 展开</summary>{lines.slice(1).map(row=><div key={row}>{row}</div>)}</details>;
}

export default function UsagePanel({settings,value,changed}:{settings:Settings;value:UsagePolicy;changed:(value:UsagePolicy)=>void}){
 const [group,setGroup]=useState('model'),[days,setDays]=useState(30),[model,setModel]=useState(''),[provider,setProvider]=useState(''),[conversation,setConversation]=useState('');
 const [report,setReport]=useState<UsageReport|null>(null),[chats,setChats]=useState<Conversation[]>([]),[error,setError]=useState(''),[loading,setLoading]=useState(false);
 const [catalog,setCatalog]=useState<ModelCatalog|null>(null);
 const sequence=useRef(0),limits=value.limits||[];
 // 每次筛选变化后重新读取用量数据，分组、时间、模型、供应商与会话条件共同生效。
 async function load(){const n=++sequence.current;setLoading(true);setError('');try{const query=new URLSearchParams({group,from:new Date(Date.now()-days*86400000).toISOString(),model_id:model,provider,conversation_id:conversation});const result=await api<UsageReport>('/usage?'+query);if(n===sequence.current)setReport(result);}catch(e){if(n===sequence.current){setReport(null);setError((e as Error).message);}}finally{if(n===sequence.current)setLoading(false);}}
 useEffect(()=>{setReport(null);void load();return()=>{sequence.current++;};},[group,days,model,provider,conversation]);
 useEffect(()=>{let live=true;void api<Conversation[]>('/conversations').then(v=>{if(live)setChats(v);}).catch(()=>{});return()=>{live=false;};},[]);
 useEffect(()=>{let live=true;void api<ModelCatalog>('/admin/catalog').then(v=>{if(live)setCatalog(v);}).catch(e=>{if(live)setError('模型库读取失败：'+(e as Error).message);});return()=>{live=false;};},[]);
 const limit=(i:number,patch:Partial<UsageLimit>)=>changed({...value,limits:limits.map((v,j)=>i===j?{...v,...patch}:v)});
 const privateModels=new Map<string,{id:string;name:string}>();
 for(const route of catalog?.routers||[])for(const version of route.versions||[])for(const m of version.members){
  const id=catalog?.router_member_ids?.[route.id+'/'+m.id];if(id)privateModels.set(id,{id,name:route.name+' / '+m.name});
 }
 const models=[...(catalog?.models||settings.profiles),...privateModels.values()],endpoints=catalog?.endpoints||settings.endpoints||[];
 const modelOptions=models.map(m=><option key={m.id} value={m.id}>{m.name}</option>);
 const modelName=(key:string)=>models.find(v=>v.id===key)?.name||key;
 const label=(key:string)=>group==='model'?modelName(key):group==='provider'?(endpoints.find(v=>v.id===key)?.name||key):group==='conversation'?(chats.find(v=>v.id===key)?.title||key||'后台／独立调用'):group==='purpose'?(usagePurposeNames[key]||key):key;
 return <div className="usage-panel" aria-busy={loading}>
 <div className="admin-section-heading"><h2>用量与预算</h2>
   <button type="button" className="text-button" disabled={loading} onClick={()=>void load()}><RefreshCw size={15} className={loading?'spin':''}/>{loading?'读取中…':'刷新统计'}</button>
 </div>
 <div className="usage-filters"><label>时间范围<select value={days} onChange={e=>setDays(Number(e.target.value))}><option value={1}>最近 24 小时</option><option value={7}>最近 7 天</option><option value={30}>最近 30 天</option><option value={90}>最近 90 天</option></select></label><label>统计维度<select value={group} onChange={e=>setGroup(e.target.value)}>{[['model','模型'],['provider','供应商／API连接'],['conversation','对话'],['purpose','能力用途'],['day','每日趋势']].map(([id,name])=><option key={id} value={id}>{name}</option>)}</select></label><label>模型<select value={model} onChange={e=>setModel(e.target.value)}><option value="">全部模型</option>{modelOptions}</select></label><label>供应商／API<select value={provider} onChange={e=>setProvider(e.target.value)}><option value="">全部供应商</option>{endpoints.map(p=><option key={p.id} value={p.id}>{p.name}</option>)}</select></label><label>对话<select value={conversation} onChange={e=>setConversation(e.target.value)}><option value="">全部对话及后台调用</option>{chats.map(c=><option key={c.id} value={c.id}>{c.title}</option>)}</select></label></div>
 {error&&<p role="alert" className="form-error">{error}</p>}
 {report&&<>
 <UsageOverview key={[group,days,model,provider,conversation].join('/')} report={report} group={group} label={label}/>
 <details className="usage-fold"><summary>最近 {report.call_limit} 次调用明细</summary><p className="hint">保留近 {report.retention_days??90} 天的记录。费用按调用时的报价或供应商回执统计。</p><div className="usage-table"><table><thead><tr><th>时间／用途</th><th>模型／供应商</th><th>Token</th><th>费用</th><th>计量明细</th><th>请求耗时／状态</th></tr></thead><tbody>{report.calls.map(v=><tr key={v.id}><td>{new Date(v.started_at).toLocaleString()}<br/>{usagePurposeNames[v.purpose]||v.purpose}</td><td>{v.model}<br/>{v.provider}</td><td>{tokenDisplay(v.total_tokens)}</td><td>{v.estimated_cost!=null&&v.currency?<>{money(v.estimated_cost,v.currency,true)}<PriceDetail price={v.price_snapshot}/></>:"—"}</td><td><Measurement call={v}/></td><td>{v.duration_ms} ms<br/>{callStatus[v.status]||v.status}</td></tr>)}</tbody></table></div></details></>}
 <details className="usage-fold"><summary>模型报价与额度</summary><PricingSummary models={models} endpoints={endpoints} refresh={()=>void load()}/></details>
 <details className="usage-fold"><summary>预算与用量提醒</summary><h3>用量阈值提醒</h3><p className="hint">按配置时区统计自然日或自然月。费用提醒按抵扣前报价估算，缺少报价时使用可核实的回执。达到任一阈值时，每条规则每周期提醒一次；不自动停止服务。使用站内通知与已配置的免费标准 Web Push。供应商免费额度无法查询时保持未知。</p>
 {limits.map((v,i)=><fieldset key={i}><legend>规则 {i+1}</legend><div className="usage-filters"><label>规则标识<input value={v.id} onChange={e=>limit(i,{id:e.target.value})}/></label><label>周期<select value={v.period} onChange={e=>limit(i,{period:e.target.value as UsageLimit['period']})}><option value="day">每日</option><option value="month">每月</option></select></label><label>范围<select value={v.scope} onChange={e=>limit(i,{scope:e.target.value as UsageLimit['scope'],target:''})}><option value="all">全部调用</option><option value="model">指定模型</option><option value="provider">指定供应商／API</option></select></label>{v.scope!=='all'&&<label>目标<select value={v.target} onChange={e=>limit(i,{target:e.target.value})}><option value="">选择目标</option>{v.scope==='model'?modelOptions:endpoints.map(p=><option key={p.id} value={p.id}>{p.name}</option>)}</select></label>}<label>Token 阈值（0不设置）<input type="number" min={0} step={1} value={v.tokens} onChange={e=>limit(i,{tokens:Number(e.target.value)})}/></label><label>费用阈值（0不设置）<input type="number" min={0} step="any" value={v.cost} onChange={e=>limit(i,{cost:Number(e.target.value)})}/></label><label>币种<input maxLength={3} value={v.currency} onChange={e=>limit(i,{currency:e.target.value.toUpperCase()})}/></label></div><button type="button" className="text-button" onClick={()=>changed({...value,limits:limits.filter((_,j)=>i!==j)})}>移除规则</button></fieldset>)}<button type="button" className="button secondary" onClick={()=>changed({...value,limits:[...limits,{id:'limit-'+crypto.randomUUID().slice(0,8),period:'month',scope:'all',target:'',tokens:1000000,cost:0,currency:'CNY'}]})}>添加提醒规则</button>
 </details></div>;
}
