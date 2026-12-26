import {useEffect,useState,type ReactNode} from 'react';
import {RefreshCw,ExternalLink} from 'lucide-react';
import type {BillingSource,BillingTarget,ModelProfile,ModelEndpoint} from '../../shared/contracts.ts';
import type {UsagePrice} from '../../shared/usage.ts';
import {api} from './api';
import './pricing.css';
import {billingOptions,ownBillingRefs,sameBillingRefs} from './billing-credentials.ts';

const platforms:Record<string,string>={
 'models.dev':'Models.dev（社区参考）',
 ark:'火山方舟',doubao:'豆包语音',tokenhub:'腾讯云 TokenHub',deepseek:'DeepSeek',openrouter:'OpenRouter',
 openai:'OpenAI',bailian:'阿里云百炼',claude:'Claude',gemini:'Gemini',azure:'Azure',gcp:'Google Cloud',unknown:'未匹配',off:'已关闭'
};
const hosts:Record<string,string>={
 'ark.cn-beijing.volces.com':'ark','openspeech.bytedance.com':'doubao','voice.cn-beijing.volces.com':'doubao',
 'api.deepseek.com':'deepseek','openrouter.ai':'openrouter',
 'dashscope.aliyuncs.com':'bailian','api.openai.com':'openai','api.anthropic.com':'claude','tokenhub.tencentmaas.com':'tokenhub',
 'generativelanguage.googleapis.com':'gemini'
};
// 仅对可以确认的官方地址推断计费来源，代理端点不能靠模型名直接套用官方价。
function identify(base:string){
 try{
  const url=new URL(base);
  if(url.protocol!=='https:'||url.port||url.username||url.password)return '';
  const host=url.hostname;
  if(host.endsWith('.openai.azure.com')||host.endsWith('.services.ai.azure.com'))return 'azure';
  if(host==='aiplatform.googleapis.com'||host.endsWith('-aiplatform.googleapis.com'))return 'gcp';
  return hosts[host]||'';
 }catch{return ''}
}
const sourceType=(source:string)=>['azure','gcp','ark','openrouter'].includes(source)?'官方接口':'内置公开价';
const names:Record<string,string>={input:'未缓存输入',cached:'缓存读取',write:'缓存写入',hour:'1 小时缓存写入',output:'输出',characters:'字符',audio_seconds:'秒',images:'张',input_images:'输入图',generated_audio_seconds:'生成音频',requests:'请求'};
const when=(s?:string)=>s&&!s.startsWith('0001')?new Date(s).toLocaleString():'';
const amount=(v:number)=>v.toLocaleString('zh-CN',{maximumFractionDigits:12});
type Pool={label:string;unit:string;remaining:number;total?:number;used?:number;grant?:number;paid?:number;reclaimed?:number;synced?:string};
type Quote={community?:boolean;model_id:string;operation?:string;endpoint:string;model:string;source:string;listing:string;link?:string;rates?:UsagePrice[];hint?:string;pool_group?:number;balance?:{cost?:{from:string;to:string;currency:string;amount:number};updated_at:string;problem?:string;pools?:Pool[]}};
type Report={quotes:Quote[]};
// 获取服务端最后一次同步的报价及额度快照，手动刷新和初次读取使用同一份报表结构。
function usePricing(){
 const [data,set]=useState<Quote[]>([]),[busy,setBusy]=useState(false),[message,setMessage]=useState('');
 useEffect(()=>{
  const controller=new AbortController();
  void api<Report>('/admin/pricing','GET',undefined,controller.signal).then(v=>set(v.quotes||[])).catch(e=>{if(!controller.signal.aborted)setMessage(e.message)});
  return ()=>controller.abort();
 },[]);
 async function sync(after?:()=>void){
  setBusy(true);setMessage('');
  try{
   const result=await api<Report>('/admin/pricing/sync','POST');
   set(result.quotes);
   after?.();
   setMessage('已检查启用中的服务，内置公开价随版本更新。');
  }catch(e){setMessage((e as Error).message)}finally{setBusy(false)}
 }
 return {data,busy,sync,message};
}

// 端点层配置计费来源及账号引用，同一账号可以供多个模型或连接复用。
export function BillingConnection({endpoint:e,endpoints,configured,secretField,change}:{endpoint:ModelEndpoint;endpoints:ModelEndpoint[];configured:(ref:string)=>boolean;secretField:(key:string,label:string)=>ReactNode;change:(b:BillingSource|undefined)=>void}){
 const id=identify(e.base_url),b=e.billing||{provider:'auto'};
 const mismatch=b.provider!=='off'&&b.provider!=='auto'&&b.provider!==id;
 const canReuse=id==='openrouter'||id==='deepseek';
 const own=ownBillingRefs(e.id,id),{key_ref:key,access_ref:ak}=own;
 const compatible=endpoints.filter(v=>identify(v.base_url)===id);
 const choices=billingOptions(compatible.filter(v=>v.id!==e.id),id,configured).filter(v=>v.billing?.key_ref!==key);
 const selected=choices.find(v=>sameBillingRefs(v.billing,b));
 const shared=compatible.filter(v=>v.id!==e.id&&sameBillingRefs(v.billing,b));
 function credentials(label:string){
  return <>
   <label>计费凭据<select value={selected?'use:'+selected.id:b.key_ref?'own':'none'} onChange={ev=>{
    const other=choices.find(v=>'use:'+v.id===ev.target.value)?.billing;
    change({...b,provider:id,...(other?{key_ref:other.key_ref,access_ref:other.access_ref}:own)});
   }}>
    {!b.key_ref&&<option value="none" disabled>选择已保存的凭据或单独配置</option>}
    {choices.map(v=><option key={v.id} value={'use:'+v.id}>复用 · {v.name}</option>)}
    <option value="own">单独配置{configured(key)?' · 已保存':''}</option>
   </select></label>
   {selected?<><small>与「{selected.name}」共用计费凭据，更新原凭据后同步生效。</small>
    {b.key_ref&&b.key_ref!==ownBillingRefs(selected.id,id).key_ref&&<details>
     <summary>修改共用凭据</summary><strong>更改会同时影响 {shared.map(v=>v.name).join('、')}</strong>
     {b.access_ref&&secretField(b.access_ref,'Access Key ID')}{secretField(b.key_ref,label)}
    </details>}</>:b.key_ref&&<>
    {shared.length>0&&<strong>修改或清除会同时影响 {shared.map(v=>v.name).join('、')}</strong>}
    {id==='ark'&&b.access_ref&&secretField(b.access_ref,'Access Key ID')}
    {secretField(b.key_ref,label)}
   </>}
  </>;
 }
 function select(value:string){
  if(value==='auto')return change(undefined);
  if(value==='off')return change({provider:'off'});
  change({provider:value,...(id==='ark'?{access_ref:ak,key_ref:key}:id==='gcp'?{key_ref:key}:{})});
 }
 return <section className="billing-box">
  <label>计费平台<select value={b.provider} onChange={ev=>select(ev.target.value)}>
   <option value="auto">自动识别{ id?' · '+platforms[id]:''}</option>
   {id&&<option value={id}>{platforms[id]} · {sourceType(id)}</option>}
   {mismatch&&<option value={b.provider}>{platforms[b.provider]} · 地址已变更</option>}
   <option value="off">关闭费用估算</option>
  </select></label>
  {mismatch?<p role="alert">地址与计费平台不匹配，请重新选择。</p>:b.provider!=='off'&&<>
   {!id?<small>仅支持官方 HTTPS 地址。其他连接保留用量统计。</small>:<>
    {id==='ark'&&<>{credentials('Secret Access Key')}<small>查询账户报价和免费额度需要 ListModelPrices 和 GetModelActivation 权限。只在同一火山账号的服务间复用。</small></>}
    {id==='doubao'&&<small>按时长或字符估算。语音试用包独立于方舟，暂不自动查询。请在豆包语音「开通管理 → 资源包」核对。 <a target="_blank" rel="noreferrer" href="https://docs.volcengine.com/docs/doubao-voice/quick-start-new-console?lang=zh">查看说明</a></small>}
    {id==='gcp'&&credentials('Cloud Billing API Key')}
    {id==='openai'&&<>
     <label className="catalog-check"><input type="checkbox" checked={!!b.costs} onChange={ev=>change({provider:id,costs:ev.target.checked,key_ref:ev.target.checked?key:undefined})}/>核对本月组织费用</label>
     {b.costs&&b.key_ref&&<><small>按 UTC 月份查询整个组织，包含其他应用的费用。需要独立管理密钥。</small>{credentials('OpenAI Admin API Key')}</>}
    </>}
    {(canReuse||id==='ark')&&<label className="catalog-check"><input type="checkbox" checked={!!b.quota} onChange={ev=>change({...b,provider:id,quota:ev.target.checked,...(id==='ark'?{key_ref:b.key_ref||key,access_ref:b.access_ref||ak}:{})})}/>{id==='ark'?'查询模型免费额度':'查询账户余额'}</label>}
    {canReuse&&b.quota&&<>
     <label>查询密钥<select value={b.key_ref?'separate':'reuse'} onChange={ev=>change({...b,key_ref:ev.target.value==='reuse'?undefined:key})}><option value="reuse">复用当前模型 API Key</option><option value="separate">单独配置</option></select></label>
     {b.key_ref&&credentials('额度查询 API Key')}</>}
    <small>{sourceType(id)} · 在模型库核对计费标识，在用量与预算查看报价和额度。</small>
   </>}
  </>}
 </section>
}

function Rates({rates}:{rates?:UsagePrice[]}){
 if(!rates?.length)return null;
 return <div className="quote-rates">
  {rates.map((r,i)=><div key={i}>
   <b>{r.tier} · {r.currency}</b>
   {r.image_tiers?.length?<><span>输入图 {amount(r.input_image_price??0)} / 张</span>
    {r.image_tiers.map((t,j)=><span key={t.max_pixels}>输出图 {j?(r.image_tiers![j-1].max_pixels/10000)+' 万 < 像素 ≤ ':'像素 ≤ '}{t.max_pixels/10000} 万 · {amount(t.price)} / 张</span>)}</>
    :r.unit?<span>{amount(r.unit_price)} / {r.unit==='generated_audio_seconds'?'分钟':names[r.unit]||r.unit}</span>:<>
    <span>每百万 Token　输入 {amount(r.input_per_million)}{!r.no_output&&'　输出 '+amount(r.output_per_million)}{!r.unknown_cache&&'　缓存 '+amount(r.cached_per_million)}</span>
    {r.write_per_million!=null&&<span>缓存写入 {amount(r.write_per_million)}{r.hour_per_million!=null&&'　1 小时 '+amount(r.hour_per_million)}</span>}
    {!!r.per_request&&<span>另计 {amount(r.per_request)} / 请求</span>}</>}
   {(r.valid_from||r.valid_until)&&<small>{when(r.valid_from)||'已生效'} 至 {when(r.valid_until)||'未指定'}</small>}
  </div>)}
  <small>{rates[0].version} · {when(rates[0].updated_at)}</small>
 </div>
}
// 模型层指定实际计费商品和区域，单价、适用档位与额度由服务端同步。
export function ModelBilling({model:m,endpoints,change}:{model:ModelProfile;endpoints:ModelEndpoint[];change:(t:Record<string,BillingTarget>)=>void}){
 const {data,message}=usePricing();
 const ids=Object.keys(m.operations||{});if(!ids.length)ids.push('*');
 const quotes=data.filter(q=>q.model_id===m.id);
 return <details className="billing-box"><summary>价格与额度 · {quotes.length?platforms[quotes[0].source]:'跟随服务'}</summary>
  {message&&<p role="alert">{message}</p>}
  {ids.map(id=>{
   const op=m.operations?.[id],e=endpoints.find(v=>v.id===(op?.connection_ref||m.endpoint_id));
   const source=identify(e?.base_url||''),cloud=source==='gcp'||source==='azure';
   const current=m.billing_targets?.[id]||m.billing_targets?.['*']||{};
   const quote=quotes.find(q=>(q.operation||'*')===id);
   const set=(patch:BillingTarget)=>change({...m.billing_targets,[id]:{...current,...patch}});
   const online=op?.parameters.resource_id||op?.parameters.model_id||m.model;
   return <div className="quote-operation" key={id}>
    <strong>{id==='*'?m.name:id} · {e?.name} · {online}</strong>
    <label>计费来源<select value={current.disabled?'off':'service'} onChange={ev=>set({disabled:ev.target.value==='off'})}>
     <option value="service">跟随服务 · {e?.billing?.provider==='off'?'已关闭':platforms[source]||'未匹配'}</option>
     <option value="off">仅统计用量</option></select></label>
    {!current.disabled&&source&&e?.billing?.provider!=='off'&&<>
     {source!=='azure'&&<label>{source==='gcp'?'Google Cloud 服务 ID':source==='ark'?'方舟基础模型名称': '计费模型标识'}<input value={current.listing||''} placeholder={online||'默认跟随线上模型'} onChange={ev=>set({listing:ev.target.value.trim()})}/></label>}
     {['openai','claude','gemini','deepseek','bailian'].includes(source)&&<label className="catalog-check"><input type="checkbox" checked={!!current.community} onChange={ev=>set({community:ev.target.checked})}/>缺少官方价时，允许使用 Models.dev 社区参考价</label>}
     {(cloud||source==='ark')&&<label>计费区域{!cloud&&'（可选）'}<input value={current.region||''} onChange={ev=>set({region:ev.target.value.trim()})}/></label>}
     {cloud&&<div className="two-columns"><label>输入 {source==='gcp'?'SKU ID':'Meter ID'}<input value={current.input_sku||''} onChange={ev=>set({input_sku:ev.target.value.trim()})}/></label><label>输出 {source==='gcp'?'SKU ID':'Meter ID'}<input value={current.output_sku||''} onChange={ev=>set({output_sku:ev.target.value.trim()})}/></label></div>}
    </>}
    {quote?<><small>已保存的报价 · {quote.listing}　{quote.link&&<a href={quote.link} target="_blank" rel="noreferrer">{quote.community?'社区目录':'官方说明'} <ExternalLink size={12}/></a>}</small>{quote.balance?.pools?.map((p,i)=><small key={i}>{p.label}　{amount(p.remaining)} {p.unit} · {when(quote.balance?.updated_at)}</small>)}{quote.balance?.problem&&<small>{quote.balance.problem}</small>}<Rates rates={quote.rates}/>{quote.hint&&<small>{quote.hint}</small>}</>:<small>保存后匹配官方报价</small>}
   </div>
  })}
 </details>
}

export function PriceDetail({price:p}:{price?:UsagePrice}){
 if(!p?.model_id)return null;
 return <details className="bill-detail"><summary>{p.confirmed!=null?'供应商回执':'计价明细'}</summary>
  <b>{p.source?platforms[p.source]:'历史价格'} · {p.listing||p.model_id} {p.operation}</b>
  {p.version&&<Rates rates={[p]}/>}
  {!p.source&&<span>{p.unit?amount(p.unit_price)+' / '+p.unit:'每百万 Token　输入 '+p.input_per_million+'　输出 '+p.output_per_million}</span>}
  {Object.entries(p.parts||{}).map(([key,n])=><span key={key}>{names[key]||key.replace(/^image_(\d+)$/,'输出图 $1')}　{amount(n)} {p.currency}</span>)}
  {p.gross!=null&&<span>报价估算　{amount(p.gross)} {p.currency}</span>}
  {p.confirmed!=null&&<span>平台回执　{amount(p.confirmed)} {p.currency}</span>}
  {p.reason&&<small>{p.reason}</small>}
 </details>
}

// 按报价和额度的实际来源展示同步结果，区分查不到额度与额度已经用完。
export function PricingSummary({models,endpoints,refresh}:{models:{name:string;id:string;enabled?:boolean}[];endpoints:ModelEndpoint[];refresh:()=>void}){
 const {data,busy,sync,message}=usePricing();
 const missing=new Map<string,Set<string>>();
 for(const q of data){
  if(!q.hint||q.rates?.length||q.source==='off'||models.find(m=>m.id===q.model_id)?.enabled===false)continue;
  const service=endpoints.find(e=>e.id===q.endpoint);
  if(service?.enabled===false)continue;
  const label=service?.name||q.endpoint||platforms[q.source];
  const affected=missing.get(q.hint)??new Set<string>();
  affected.add(label);
  missing.set(q.hint,affected);
 }
 const balances=data.filter((q,i)=>q.balance&&(!q.pool_group||data.findIndex(v=>v.pool_group===q.pool_group)===i));
 return <section className="billing-box">
  <div className="admin-section-heading"><h3>报价同步</h3>
   <button type="button" className="button secondary" disabled={busy} onClick={()=>void sync(refresh)}><RefreshCw size={15}/>{busy?'同步中…':'同步报价与额度'}</button></div>
  {Array.from(missing,([reason,services])=><div key={reason} className="bill-note">
   <b>{Array.from(services).join('、')} · 暂无报价</b>　{reason}
  </div>)}
  {data.some(q=>q.source==='doubao')&&<small>豆包语音按字符或时长估算。试用余额请在 <a href="https://docs.volcengine.com/docs/doubao-voice/quick-start-new-console?lang=zh" target="_blank" rel="noreferrer">豆包语音 · 开通管理</a> 的资源包中核对。</small>}
  {message&&<p role="status">{message}</p>}
  {balances.length>0&&<div className="billing-balances">{balances.map(q=><article key={q.pool_group||q.endpoint+q.listing}>
   <strong>{platforms[q.source]} · {q.source==='ark'?q.listing:endpoints.find(e=>e.id===q.endpoint)?.name||q.endpoint}</strong>
   {q.balance?.cost&&<span>本月组织费用（UTC）　<b>{amount(q.balance.cost.amount)} {q.balance.cost.currency}</b></span>}
   {q.balance?.pools?.map((a,i)=><div key={i}>
    <span>{a.label}　<b>{amount(a.remaining)} {a.unit}</b></span>
    <small>{[[a.total,'总量'],[a.used,'已用'],[a.reclaimed,'已回收'],[a.grant,'赠金'],[a.paid,'充值']].filter(([v])=>typeof v==='number').map(([v,k])=>k+' '+amount(Number(v))).join(' · ')}</small>
    {a.synced&&<small>平台数据时间 {when(a.synced)}</small>}
   </div>)}
   <small>{when(q.balance?.updated_at)} {q.balance?.problem}</small>
  </article>)}</div>}
  <details><summary>按模型查看报价 · {data.length} 项</summary>
   {data.map(q=><div className="quote-operation" key={q.model_id+'/'+q.operation}>
    <b>{models.find(m=>m.id===q.model_id)?.name||q.model_id} · {q.operation}　{platforms[q.source]}</b>
    <small>{q.listing}　{q.link&&<a href={q.link} target="_blank" rel="noreferrer">{q.community?'社区目录':'官方说明'} <ExternalLink size={12}/></a>}</small>
    {q.hint&&<span>{q.hint}</span>}<Rates rates={q.rates}/>
   </div>)}
  </details>
 </section>
}
