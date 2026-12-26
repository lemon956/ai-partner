import {strategies,type Strategy,type RetrievalTrace} from './memory-lab';

const descriptions={
  classic:'仅使用原有关键词和已绑定的模型检索，便于与升级前对照。',
  expanded:'加入长期记忆的同义表达与别称，辅助识别换一种说法的问题。',
  contextual:'在同义扩展基础上，按当前活动匹配条件偏好、约定和待跟进事件。',
  adaptive:'按问题调整各路权重，并为长期交流偏好保留最多 2 个名额。'
};
export function StrategyField({value,onChange}:{value:Strategy;onChange:(s:Strategy)=>void}){
  return <label>召回策略<select value={value} onChange={e=>onChange(e.target.value as Strategy)}>
    {Object.entries(strategies).map(([k,text])=><option key={k} value={k}>{text}</option>)}
  </select><small className="hint">{descriptions[value]}</small></label>;
}
const channels:Record<string,string>={clause:'分句',rewrite:'改写线索',rewrite_vector:'改写向量',support_vector:'陪伴向量',constraint_vector:'约束向量',event_vector:'事件向量',keyword:'关键词',vector:'正文向量',context_vector:'场景向量',alias:'同义表达',scene:'场景偏好',anchor:'全局偏好',event:'未完成事件'};
const reasons:Record<string,string>={boundary:'权限或有效期限制',threshold:'低于阈值',shortlist:'候选数超限',duplicate:'同一事实去重',limit:'条数超限',trimmed:'上下文裁剪',clarify:'只允许澄清',rerank:'重排淘汰',selected:'已选中',delivered:'已送入上下文'};
const stages:Record<string,string>={ok:'正常',unavailable:'不可用，已降级',too_few:'无需重排',not_configured:'未启用',no_index:'索引未就绪'};
const pairs=(d:Record<string,number>,labels:Record<string,string>)=>Object.entries(d).map(([k,n])=>(labels[k]??k)+' '+n).join('　');

// 将一次查询的各路候选、排序结果和进入提示词的情况串联展示，辅助解释最终命中。
export default function Trace({trace:t}:{trace?:RetrievalTrace}){
  if(!t?.strategy)return null;
  return <details className="retrieval-trace">
    <summary>召回诊断 · {strategies[t.strategy]} · 合并 {t.merged} 条 → 送入 {t.delivered} 条 · {t.duration_ms} ms</summary>
    <p>向量 {stages[t.embedding]}　重排 {stages[t.rerank]}{t.rewrite&&'　问题改写 '+stages[t.rewrite]}</p>
    <p>{pairs(t.lanes,channels)||'没有可用候选。请检查写入状态、适用场景和检索模型。'}</p>
    {Object.keys(t.dropped).length>0&&<p>未送入　{pairs(t.dropped,reasons)}</p>}
    {t.weights&&<p>本轮权重　{pairs(t.weights,channels)}</p>}
    {t.candidates?.length?<div className="lab-scroll"><table>
      <thead><tr><th>来源或编号</th><th>召回路径与相关度</th><th>融合分</th><th>重排</th><th>排序分</th><th>结果</th></tr></thead>
      <tbody>{t.candidates.map(c=><tr key={c.id}>
        <td>{c.sources?.length?c.sources.map(n=>'#'+n).join('、'):c.id.slice(0,8)}</td>
        <td>{Object.entries(c.scores).map(([k,v])=>(channels[k]??k)+' '+v.toFixed(2)).join(' · ')}</td>
        <td>{c.rrf.toFixed(4)}</td><td>{c.rerank?.toFixed(3)??'—'}</td>
        <td>{c.reason==='shortlist'||c.reason==='threshold'&&!c.score?'—':c.score.toFixed(3)}</td><td>{reasons[c.reason]??c.reason}</td>
      </tr>)}</tbody></table></div>:null}
    <small>各路可能命中同一条。受限内容隐藏明细，检索线索不作为事实传给聊天模型。</small>
  </details>;
}
