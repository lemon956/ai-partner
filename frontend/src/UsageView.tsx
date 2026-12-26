import {useEffect,useRef,useState} from 'react';
import {api,type Settings,type Conversation} from './api';
import {tokenDisplay,usagePurposeNames,type UsageReport} from '../../shared/usage.ts';
import {usageOverview,money,type UsageLine} from '../../shared/usage-overview.ts';
import './usage-view.css';
function amounts(line:UsageLine){
 return Array.from(line.amounts,([currency,n])=>money(n,currency)).join(' / ')||'—';
}
// 以同一组时间与维度条件读取统计结果，金额按币种展示，未知金额不可直接计作免费。
export default function UsageView({settings,conversations}:{settings:Settings|null;conversations:Conversation[]}){
 const [days,setDays]=useState(30),[group,setGroup]=useState('model'),[report,setReport]=useState<UsageReport|null>(null),[busy,setBusy]=useState(false),[error,setError]=useState('');const version=useRef(0);
 async function load(){const n=++version.current;setBusy(true);setError('');try{const data=await api<UsageReport>('/usage?group='+group+'&from='+encodeURIComponent(new Date(Date.now()-days*86400000).toISOString()));if(n===version.current)setReport(data);}catch(e){if(n===version.current)setError((e as Error).message);}finally{if(n===version.current)setBusy(false);}}
 useEffect(()=>{void load();return()=>{version.current++;};},[days,group]);
 function label(key:string){if(group==='model')return settings?.profiles.find(p=>p.id===key)?.name||key;if(group==='provider')return settings?.endpoints?.find(e=>e.id===key)?.name||key;if(group==='conversation')return conversations.find(c=>c.id===key)?.title||key||'后台独立调用';if(group==='purpose')return usagePurposeNames[key]||key;return key;}
 const {total,rows}=usageOverview(report?.totals??[],report?.groups??[],group==='day');
 return <div className="client-usage"><div className="page-intro"><p className="eyebrow">USAGE</p><h1>用量与费用</h1><p>查看对话与后台任务的实际记录。费用按官方报价估算，最终以供应商账单为准。</p></div><div className="client-usage-filters"><label>时间范围<select value={days} onChange={e=>setDays(Number(e.target.value))}><option value={1}>最近24小时</option><option value={7}>最近7天</option><option value={30}>最近30天</option><option value={90}>最近90天</option></select></label><label>统计维度<select value={group} onChange={e=>setGroup(e.target.value)}>{[['model','模型'],['provider','供应商／API'],['conversation','对话'],['purpose','能力用途'],['day','每日']].map(([value,name])=><option value={value} key={value}>{name}</option>)}</select></label><button className="button secondary" disabled={busy} onClick={()=>void load()}>{busy?'读取中…':'刷新统计'}</button></div>{error&&<p role="alert" className="form-error">{error}</p>}{report&&<>{!!report.allowances?.length&&<details><summary>当前余额与额度</summary>{report.allowances.map((a,i)=><p key={i}>{a.label}　<strong>{a.remaining} {a.unit}</strong> · {a.stale?'上次成功同步 ':'更新于 '}{new Date(a.updated_at).toLocaleString()}</p>)}</details>}
 {!total.requests?<p>当前时间范围没有调用记录。</p>:<>
  <div className="client-usage-summary">
    <article><p>调用次数</p><strong>{tokenDisplay(total.requests)}</strong></article>
    <article><p>Token 用量</p><strong>{total.withTokens?tokenDisplay(total.tokens):'—'}</strong></article>
    <article><p>费用小计</p><strong>{amounts(total)}</strong>{total.withCost>0&&<small>来自 {tokenDisplay(total.withCost)} 次调用</small>}</article>
  </div>
  <div className="client-usage-table"><table>
    <thead><tr><th>分组</th><th>调用次数</th><th>输入</th><th>输出</th><th>Token 用量</th><th>费用小计</th></tr></thead>
    <tbody>{rows.map(v=><tr key={v.key}><td>{label(v.key)}</td><td>{tokenDisplay(v.requests)}</td><td>{v.knownInput?tokenDisplay(v.input):'—'}</td><td>{v.knownOutput?tokenDisplay(v.output):'—'}</td><td>{v.withTokens?tokenDisplay(v.tokens):'—'}</td><td>{amounts(v)}</td></tr>)}</tbody>
  </table></div>
 </>}
 </>}</div>;
}
