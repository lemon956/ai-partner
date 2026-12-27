import {useState} from 'react';
import {Play} from 'lucide-react';
import {api} from './api';
import {reportLabel,feeLabel,roleNames,roleFee,stageRows,actualModels,type ExamFile,type ExamParams,type ExamSection,type Estimate} from './memory-exam';

export function ExamModels({sections,suite,selectSuite,busy,start}:{
  sections:ExamSection[];suite:string;selectSuite:(id:string)=>void;busy:boolean;start:(id:string,options:ExamParams)=>void
}){
  const count=sections.filter(s=>suite==='all'||s.id===suite).reduce((a,s)=>a+s.planned,0);
  const [sample,setSample]=useState(count>30?30:0);
  const [estimate,setEstimate]=useState<Estimate>(),[loading,setLoading]=useState(false),[error,setError]=useState('');
  const [judge,setJudge]=useState(false);
  const [limit,setLimit]=useState(''),[budget,setBudget]=useState(''),[confirm,setConfirm]=useState(false);
  function reset(){setEstimate(undefined);setConfirm(false);setBudget('');setError('')}
  // 选择其他题库会重建组件。切换题量、修改上限后同样不能沿用之前的授权。
  async function preview(){
    reset();setLoading(true);
    try{
      const v=await api<Estimate>('/admin/memory-lab/exams/estimate','POST',{suite,mode:'full',sample,judge});
      setEstimate(v);setLimit(String(Math.min(30000,Math.ceil(v.requests*1.25))));
    }catch(e){setError((e as Error).message)}
    finally{setLoading(false)}
  }
  const valid=!!estimate?.quote&&confirm&&Number.isInteger(+limit)&&+limit>0&&+limit<=30000&&(!budget||Number.isFinite(+budget)&&+budget>0);
  return <section className="lab-inspect exam-setup">
      <div className="lab-caption"><h3>端到端评测</h3><small>{sections.length} 套题库 · {sections.reduce((n,s)=>n+s.planned,0)} 题</small></div>
      <p>沿用已保存的模型与记忆策略，每轮整理。确认后向模型发送虚构测试内容，不读取个人聊天和记忆。</p>
      <div className="exam-choices">
        <label>测试范围<select disabled={loading||busy} value={suite} onChange={e=>selectSuite(e.target.value)}>
          <option value="all">全部题库</option>
          {sections.map(s=><option value={s.id} key={s.id}>{s.name}</option>)}
        </select></label>
        <label>题目数量<select disabled={loading||busy} value={sample} onChange={e=>{reset();setSample(+e.target.value)}}>
          {[30,100,300].filter(n=>n<count).map(n=><option key={n} value={n}>{n} 题</option>)}
          <option value={0}>全部 {count} 题</option>
        </select></label>
      </div>
      <div className="exam-options">
        <label className="lab-check"><input type="checkbox" disabled={busy||loading} checked={judge} onChange={e=>{reset();setJudge(e.target.checked)}}/>AI 回答评分 · 每段历史额外调用一次记忆模型</label>
      </div>
      {error&&<p role="alert" className="lab-error">{error}</p>}
      {!estimate?<div className="lab-row">
        <button type="button" className="lab-run" disabled={busy||loading} onClick={preview}>{loading?'正在预估…':'预估请求与费用'}</button>
      </div>:<>
          <div className="exam-estimate">
            <strong>{estimate.count} 题 · 保守预估 {estimate.requests} 次请求 · {estimate.cost===null?'价格不全或币种不同':estimate.cost.toFixed(5)+' '+estimate.currency}</strong>
            <small>回放 {estimate.history_turns} 轮历史 · 生成 {estimate.count} 份回答{estimate.judges?' · '+estimate.judges+' 次 AI 评分':''}</small>
            {Object.entries(estimate.models).map(([k,v])=><div key={k}><span>{roleNames[k]}</span><span>{v}</span><span>约 {estimate.by_role[k]} 次</span></div>)}
            <small>含路由最大尝试次数。缓存、实际提取和重排次数会影响请求量。请求上限严格生效，达到上限后保存未完成报告。</small>
          </div>
          <div className="exam-choices">
            <label>本次请求上限<input type="number" min="1" max="30000" value={limit} onChange={e=>{setLimit(e.target.value);setConfirm(false)}}/></label>
            {estimate.cost!==null&&<label>预算（{estimate.currency}，可选）<input type="number" min="0" step="any" placeholder="留空只限制请求数" value={budget} onChange={e=>{setBudget(e.target.value);setConfirm(false)}}/></label>}
          </div>
          <small>{estimate.cost===null?'没有可比较的同币种报价，仅支持限制请求数。':'预算按请求内容和输出上限预留，可能提前停止，实际扣费以供应商为准。'}取消前的请求仍可能计费。</small>
          <label className="lab-check"><input type="checkbox" checked={confirm} onChange={e=>setConfirm(e.target.checked)}/>同意本次向以上模型发送虚构测试资料，并承担可能的费用</label>
        <div className="lab-row">
          <button type="button" className="lab-run" disabled={!valid||busy} onClick={()=>{
            start(suite,{mode:'full',sample,judge,limit:+limit,budget:+budget,quote:estimate.quote,confirm});
            setConfirm(false)
          }}><Play size={15}/>确认并开始评测</button>
          <button type="button" disabled={busy} onClick={preview}>重新预估</button>
        </div>
      </>}
  </section>;
}

// 各阶段的实际调用量与有效题数分别统计。
export function ModelResults({file:f}:{file:ExamFile}){
  const s=f.stats,e=f.estimate;
  if(!s||!e)return <p className="paper-note">此历史报告没有模型用量记录。</p>;
  const stages=stageRows(f);
  const peak=Math.max(1,...stages.map(v=>v.ms??0));
  return <section className="exam-model-report">
    <h3>{reportLabel(f.summary.mode)} · {s.requests} / {f.limit} 次请求</h3>
    {s.stopped&&<p className="lab-error">{s.stopped}</p>}
    <p>{feeLabel(f)}　缓存命中 {s.cache_hits} 次　向量匹配 {f.embedding_ok} 题　重排 {f.rerank_ok} 题</p>
    {!!f.unavailable&&<p className="lab-error">{f.unavailable} 题发生模型降级，详见逐题召回诊断。</p>}
    <div className="lab-scroll"><table><thead><tr><th>用途</th><th>实际模型</th><th>请求</th><th>HTTP 失败</th><th>已知 Token</th><th>累计耗时</th><th>估算费用</th></tr></thead>
      <tbody>{Array.from(new Set([...Object.keys(e.models),...Object.keys(s.roles)])).map(k=>{
        const r=s.roles[k];
        return <tr key={k}><td>{roleNames[k]??k}</td><td>{actualModels(f,k,e.models[k]??'—')}</td><td>{r?.calls??'未调用'}</td><td>{r?.failed??'—'}</td>
          <td>{r?r.missing_usage===r.calls?'未知':r.tokens+(r.missing_usage?'（部分）':''):'—'}</td><td>{r?(r.duration_ms/1000).toFixed(2)+' s':'—'}</td><td>{roleFee(r)}</td></tr>
      })}</tbody></table></div>
    {stages.length>0&&<details className="exam-stages">
      <summary>分阶段调用 · {stages[0].name} {stages[0].count} 次{stages[0].ms!==undefined?'，累计 '+(stages[0].ms/1000).toFixed(2)+' 秒':''}</summary>
      {stages.map(v=><div key={v.key}><span>{v.name}</span><span>{v.count} 次</span>
        {v.ms!==undefined&&<><span className="paper-track" aria-hidden="true" data-scored="true"><span style={{width:(v.ms/peak*100)+'%'}}/></span><span>{(v.ms/1000).toFixed(2)} 秒</span></>}
      </div>)}
    </details>}
    {e.models.embedding&&!f.embedding_ok&&<p className="lab-error">本轮没有题目成功使用向量匹配，请检查模型、索引和记忆写入情况。</p>}
  </section>;
}
