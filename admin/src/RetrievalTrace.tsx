import {strategies, type RetrievalTrace} from './memory-lab';

const channels:Record<string,string>={reference:'指代补全',multi:'多事件检索',clause:'分句',rewrite:'补充检索词',rewrite_vector:'补充查询向量',support_vector:'陪伴向量',constraint_vector:'约束向量',event_vector:'事件向量',keyword:'关键词',vector:'正文向量',enhanced_vector:'增强语义向量',context_vector:'场景向量',alias:'同义表达',scene:'场景偏好',anchor:'全局偏好',event:'未完成事件'};
const reasons:Record<string,string>={boundary:'权限或有效期限制',threshold:'低于阈值',shortlist:'候选数超限',duplicate:'同一事实去重',limit:'条数超限',trimmed:'上下文裁剪',clarify:'只允许澄清',rerank:'重排淘汰',selected:'已选中',delivered:'已送入上下文'};
const stages:Record<string,string>={ok:'已完成',not_needed:'本轮无需补充',standard:'常规检索',covered:'已命中（旧版）',clarify:'需要澄清',unavailable:'不可用，已降级',too_few:'无需重排',not_configured:'未启用',no_index:'索引未就绪'};
const needs:Record<string,string>={lookup:'普通事实',reference:'指代消解',complex:'复杂语义',multi:'多事件关联',context:'结合上下文（旧版）'};
const pairs=(d:Record<string,number>,labels:Record<string,string>)=>Object.entries(d).map(([k,n])=>(labels[k]??k)+' '+n).join('　');

// 将一次查询的各路候选、排序结果和进入提示词的情况串联展示，辅助解释最终命中。
export default function Trace({trace:t}:{trace?:RetrievalTrace}){
  if(!t?.strategy)return null;
  return <details className="retrieval-trace">
    <summary>召回诊断 · {strategies[t.strategy]} · 合并 {t.merged} 条 → 送入 {t.delivered} 条 · {t.duration_ms} ms</summary>
    <p>向量 {stages[t.embedding]}　重排 {stages[t.rerank]}{t.rewrite&&'　语义深度理解 '+stages[t.rewrite]}{t.semantic_reason && needs[t.semantic_reason] && '（'+needs[t.semantic_reason]+'）'}</p>
    <p>{pairs(t.lanes,channels)||'没有可用候选。请检查写入状态、适用场景和检索模型。'}</p>
    {Object.keys(t.dropped).length>0&&<p>未送入　{pairs(t.dropped,reasons)}</p>}
    {t.candidates?.length?<div className="lab-scroll"><table>
      <thead><tr><th>来源或编号</th><th>召回路径与相关度</th><th>重排</th><th>排序分</th><th>结果</th></tr></thead>
      <tbody>{t.candidates.map(c=><tr key={c.id}>
        <td>{c.sources?.length?c.sources.map(n=>'#'+n).join('、'):c.id.slice(0,8)}</td>
        <td>{Object.entries(c.scores).map(([k,v])=>(channels[k]??k)+' '+v.toFixed(2)).join(' · ')}</td>
        <td>{c.rerank?.toFixed(3)??'—'}</td>
        <td>{c.reason==='shortlist'||c.reason==='threshold'&&!c.score?'—':c.score.toFixed(3)}</td><td>{reasons[c.reason]??c.reason}</td>
      </tr>)}</tbody></table></div>:null}
    <small>各路可能命中同一条。受限内容隐藏明细，检索线索不作为事实传给聊天模型。</small>
  </details>;
}
