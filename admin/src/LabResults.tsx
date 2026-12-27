import {decisionText} from './memory-decisions.ts';
import {useState} from 'react';
import {ArrowLeft,Download,Trash2} from 'lucide-react';
import Trace from './RetrievalTrace';
import {strategies,retrievals,stats,sameScenario,type Report,type Turn} from './memory-lab';

const scopeNames:Record<string,string>={personal:'个人共享',relationship:'双方关系',companion:'机器人设定',private:'私密'};
const useNames:Record<string,string>={ask:'仅澄清，未提供正文',implicit:'默默适配',explicit:'可引用',follow_up:'可跟进'};
const statusNames={pass:'通过',fail:'未通过',error:'中断',unchecked:'观察'};
const changes:Record<string,string>={added:'新增',confirmed:'再确认',superseded:'转历史',deleted:'已删除'};
const jobNames:Record<string,string>={intent:'信息提取与意图判断',explicit:'立即整理',periodic:'周期整理',summary:'会话摘要',embedding:'向量化'};
const roles:Record<string,string>={information:'信息提取',memory:'记忆',chat:'对话',lab_user:'虚拟用户',rerank:'重排',summary:'摘要',embedding:'向量'};
const score=(n:number|null)=>n==null?'—':n.toFixed(3);
const title=(r:Report)=>[new Date(r.started).toLocaleTimeString(),'端到端',r.input.user,r.input.steps.length+' 轮'].join(' · ');
function firstProbe(r:Report){
  const failure=r.turns.findIndex(t=>t.status==='error'||t.status==='fail');
  return failure>=0?failure:Math.max(0,r.turns.findIndex(t=>t.status==='pass'));
}
function exportReport(r:Report){
  const url=URL.createObjectURL(new Blob([JSON.stringify(r,null,2)],{type:'application/json'}));
  const a=document.createElement('a');a.href=url;a.download='memory-lab-'+Date.parse(r.started)+'.json';a.click();
  setTimeout(()=>URL.revokeObjectURL(url),1000);
}
function Grade({report}:{report:Report}){
  const s=stats(report);
  return <div className="lab-stats">
    <div><span>召回检查通过</span><strong>{s.checked?s.passed+' / '+s.checked:'无检查'}</strong></div>
    <div><span>前五条命中</span><strong>{s.targets?s.hits+' / '+s.targets:'—'}</strong></div>
    <div><span>总 Token</span><strong>{s.tokens}</strong></div>
    <div><span>估算费用</span><strong>{s.cost}</strong></div>
  </div>;
}
// 列出每轮可用的检索证据，帮助分辨模型没有拿到事实和拿到事实却未正确使用。
function ContextTable({turn}:{turn:Turn}){
  if(!turn.recalled.length)return <p>本轮未注入长期记忆。</p>;
  return <div className="lab-scroll"><table>
    <thead><tr>{['实际注入的记忆','关键词','向量','重排','相关度','置信度','衰减','基础分'].map(h=><th key={h}>{h}</th>)}</tr></thead>
    <tbody>{turn.recalled.map(m=><tr key={m.id}><td>{m.content}<small>{[scopeNames[m.scope||''],useNames[m.decision||'']].filter(Boolean).join(' · ')}</small></td>
      {[m.keyword,m.vector,m.rerank,m.relevance,m.confidence,m.decay,m.score].map((v,i)=><td key={i}>{score(v)}</td>)}
    </tr>)}</tbody>
  </table></div>;
}

// 对齐可比较运行的统计与场景差异，方便逐项查看新策略的收益和退步。
function Comparison({report,other}:{report:Report;other:Report}){
  const rows=[report,other].map(r=>{
    const p=r.input.policy;
    const s=stats(r);
    return {
      实验:title(r),模型:r.models.memory||'未记录',检索:retrievals[r.input.retrieval as keyof typeof retrievals],
      召回策略:strategies[p.retrieval_strategy||'adaptive'],...(p.enhanced_vectors===undefined?{场景向量:p.extra_vectors?'开':'关',专用向量:p.semantic_facets?'开':'关'}:{增强语义向量:p.enhanced_vectors?'开':'关'}),语义深度理解:p.query_rewrite?'开':'关',整理周期:p.extraction_interval+' 轮',置信度下限:p.minimum_confidence,召回下限:p.recall_threshold,召回条数:p.max_recalled,
      稳定期:p.event_stability_days+' 天',衰减系数:p.decay_beta,消息数:p.history_messages,原文预算:p.context_tokens,写入:p.enabled?'开':'关',摘要:p.summary_enabled?'开':'关',
      通过:s.passed+'/'+s.checked,前五命中:s.hits+'/'+s.targets,中断:s.errors,Token:s.tokens,估算费用:s.cost,
    };
  });
  return <>
    {!sameScenario(report,other)&&<p className="lab-error">两组的测试用户或对话脚本不同，结果仅供参考。</p>}
    <div className="lab-scroll"><table className="lab-compare">
      <thead><tr><th>对比项</th><th>当前实验</th><th>参照实验</th></tr></thead>
      <tbody>{(Object.keys(rows[0]) as (keyof typeof rows[0])[]).filter(k=>rows[0][k]!==rows[1][k]||['实验','模型','通过','前五命中','Token','估算费用'].includes(k)).map(k=>
        <tr key={k}><td>{k}</td><td>{rows[0][k]}</td><td>{rows[1][k]}</td></tr>)}</tbody>
    </table></div>
  </>;
}

export default function LabResults({reports,clear,edit}:{reports:Report[];clear:()=>void;edit:()=>void}){
  const [index,setIndex]=useState(0),[compare,setCompare]=useState(-1);
  const [focus,setFocus]=useState(firstProbe(reports[0]));
  const r=reports[index],t=r.turns[focus],step=r.input.steps[focus];
  const error=r.turns.find(item=>item.error);
  const failed=r.usage.some(u=>u.status!=='completed');
  return <div className="lab-results">
    <div className="lab-caption"><button type="button" onClick={edit}><ArrowLeft size={15}/>调整实验</button>
      <div className="lab-row"><button type="button" onClick={()=>exportReport(r)}><Download size={15}/>导出 JSON</button>
        <button type="button" onClick={()=>{if(window.confirm('清空本页实验报告？已保存的测试用户和场景会保留。'))clear()}}><Trash2 size={15}/>清空报告</button></div>
    </div>
    <div className="lab-pair">
      <label>当前实验<select value={index} onChange={e=>{const n=Number(e.target.value);setIndex(n);setFocus(firstProbe(reports[n]));setCompare(-1)}}>
        {reports.map((v,i)=><option value={i} key={v.started}>{title(v)}</option>)}</select></label>
      <label>对比实验<select disabled={reports.length<2} value={compare} onChange={e=>setCompare(Number(e.target.value))}>
        <option value={-1}>{reports.length<2?'再运行一次即可对比':'选择其他实验'}</option>
        {reports.map((v,i)=>i!==index&&<option key={v.started} value={i}>{title(v)}</option>)}</select></label>
    </div>
    <Grade report={r}/>
    {error&&<p role="alert" className="lab-error">第 {r.turns.indexOf(error)+1} 轮中断，{error.error}。仅统计已完成的检查。</p>}
    {failed&&<p className="lab-error">部分模型调用未完成，可能发生检索降级。请查看用量明细。</p>}
    {compare>=0&&<Comparison report={r} other={reports[compare]}/>}
    <div className="lab-caption"><h3>记忆变化</h3><small>{r.turns.length} 轮 · {(r.duration_ms/1000).toFixed(2)} 秒</small></div>
    <div className="lab-timeline">{r.turns.map((v,i)=><button type="button" key={i} onClick={()=>setFocus(i)} aria-pressed={i===focus}>
      <span>第 {v.day} 天</span><span>{r.input.steps.some(s=>s.bot==='b')&&<b>{r.input.steps[i]?.bot==='b'?'B':'A'} · </b>}{v.text}</span>
      <span>{v.changes.length?[...new Set(v.changes.map(c=>changes[c.action]))].join(' · '):v.recalled.length?'召回 '+v.recalled.length+' 条':'—'}</span>
      <b className={'lab-'+v.status}>{statusNames[v.status]}</b></button>)}</div>
    <div className="lab-inspect">
      <small>第 {focus+1} 轮 · 机器人 {step.bot==='b'?'B':'A'} · {step.fresh?'已隔离近期对话':`带入 ${t.history} 条近期消息`}</small>
      <h3>{t.text}</h3>
      {r.input.mode==='full'&&<p>助手回复　{t.reply}</p>}
      {(step.expected||step.forbidden)&&<p>{step.expected&&`应含「${step.expected}」${t.rank?'第 '+t.rank+' 条':'未命中'}　`}{step.forbidden&&`排除「${step.forbidden}」`}</p>}
      <ContextTable turn={t}/>
      <Trace trace={t.trace}/>
      {t.recalled.length>0&&<small>关键词显示词项匹配度，向量显示余弦相似度。横线表示该通道未返回分数。重排全部同分且达标时保留原相关度。</small>}
      <div className="lab-row">{t.jobs.map((v,i)=><span className="lab-job" key={i}>{jobNames[v]||v}</span>)}</div>
      {t.changes.map(v=><p key={v.id}><b>{changes[v.action]}</b>　{v.content}　<small>{v.key} · 置信度 {score(v.confidence)}</small></p>)}
      {!!t.decisions?.length&&<p>逐条处理　{decisionText(t.decisions)}</p>}
      {t.summary_error&&<p className="lab-error">{t.summary_error}</p>}
      {t.summary&&<p>本轮结束后的会话摘要　{t.summary}</p>}
    </div>
    <details><summary>模型与用量 · {r.usage.length} 次调用</summary>
      {Object.entries(r.models).map(([role,name])=><p key={role}>{roles[role]}　{name}</p>)}
      {r.usage.length>0?<div className="lab-scroll"><table><thead><tr><th>模型</th><th>用途</th><th>输入</th><th>输出</th><th>总量</th><th>估算费用</th><th>状态</th></tr></thead>
        <tbody>{r.usage.map((u,i)=><tr key={i}><td>{u.model}</td><td>{roles[u.purpose]||u.purpose}</td><td>{u.input_tokens??'—'}</td><td>{u.output_tokens??'—'}</td><td>{u.total_tokens??'—'}</td><td>{u.estimated_cost==null?'未知':u.currency+' '+u.estimated_cost.toPrecision(5)}</td><td>{u.status==='completed'?'完成':'未完成'}</td></tr>)}</tbody></table></div>:<p>未记录到模型用量。</p>}
      <p>费用按调用时的官方报价估算。未返回用量或缺少单价时标为未知。</p></details>
    <p>通过仅代表长期记忆片段符合条件。报告仅保留在当前页面，最多 8 份，刷新后清空。</p>
  </div>;
}
