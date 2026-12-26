import {useState} from 'react';
import {ChevronDown, Play} from 'lucide-react';
import {api} from './api';
import {ReviewPanel} from './MemoryBenchmark';
import {contextScore,pct,prepareReview,reviewStats} from './memory-benchmark';
import {examModes,feeLabel,questionRows,roleNames,roleFee,stageCounts,strategyNames,type ExamFile,type ExamMode,type ExamParams,type ExamSection,type Estimate} from './memory-exam';

const notes:Record<ExamMode,string>={
  offline:'预设记忆写入，用本地检索检查上下文。不会调用外部模型。',
  vector:'预设记忆写入，对比本地检索与加入正文、场景和专用向量后的效果。',
  rerank:'在向量增强基础上按需重排，与本地、向量两组逐题对照。',
  mixed:'用记忆模型判断意图、提取记忆，按需生成摘要和检索线索，再用向量与重排检索。',
  full:'在真实记忆基础上生成回答。跨会话题另生成无记忆回答，可逐题盲评。'
};

export function ExamModels({sections,busy,start}:{sections:ExamSection[];busy:boolean;start:(id:string,options:ExamParams)=>void}){
  const [suite,setSuite]=useState('all'),[mode,setMode]=useState<ExamMode>('vector'),[sample,setSample]=useState(30);
  const [estimate,setEstimate]=useState<Estimate>(),[loading,setLoading]=useState(false),[error,setError]=useState('');
  const [limit,setLimit]=useState(''),[budget,setBudget]=useState(''),[confirm,setConfirm]=useState(false);
  const count=sections.filter(s=>suite==='all'||s.id===suite).reduce((a,s)=>a+s.planned,0);
  function reset(){setEstimate(undefined);setConfirm(false);setBudget('');setError('')}
  // 修改抽样范围或真实模型参与方式后先重新预估用量，旧估算不能继续代表本次运行。
  async function preview(){
    reset();setLoading(true);
    try{
      const v=await api<Estimate>('/admin/memory-lab/exams/estimate','POST',{suite,mode,sample});
      setEstimate(v);setLimit(String(Math.min(30000,Math.ceil(v.requests*1.25))));
    }catch(e){setError((e as Error).message)}
    finally{setLoading(false)}
  }
  const live=mode!=='offline';
  const valid=!live||!!estimate&&confirm&&Number.isInteger(+limit)&&+limit>0&&+limit<=30000&&(!budget||Number.isFinite(+budget)&&+budget>0);
  return <details className="exam-models" onToggle={e=>{if(!e.currentTarget.open)setConfirm(false)}}>
    <summary><span>模型对照与抽样</span><small>可选 · 先预估费用</small><ChevronDown size={15}/></summary>
    <div className="lab-inspect">
      <div className="exam-choices">
        <label>运行模式<select disabled={loading} value={mode} onChange={e=>{reset();setMode(e.target.value as ExamMode)}}>
          {Object.entries(examModes).map(([k,v])=><option value={k} key={k}>{v}</option>)}
        </select></label>
        <label>测试范围<select disabled={loading} value={suite} onChange={e=>{reset();setSuite(e.target.value);setSample(30)}}>
          <option value="all">全部题库</option>
          {sections.map(s=><option value={s.id} key={s.id}>{s.name}</option>)}
        </select></label>
        <label>题目数量<select disabled={loading} value={sample} onChange={e=>{reset();setSample(+e.target.value)}}>
          {[30,100,300].filter(n=>n<count).map(n=><option key={n} value={n}>{n} 题</option>)}
          <option value={0}>全部 {count} 题</option>
        </select></label>
      </div>
      <p>{notes[mode]}</p>
      {error&&<p role="alert" className="lab-error">{error}</p>}
      {live&&!estimate?<div className="lab-row"><button type="button" className="lab-run" disabled={busy||loading} onClick={preview}>{loading?'正在预估…':'预估请求与费用'}</button><small>仅检查已保存的模型绑定和价格</small></div>:<>
        {live&&estimate&&<>
          <div className="exam-estimate">
            <strong>{estimate.count} 题 · 预计 {estimate.requests} 次请求 · {estimate.cost===null?'价格不全或币种不同':estimate.cost.toFixed(5)+' '+estimate.currency}</strong>
            {Object.entries(estimate.models).map(([k,v])=><div key={k}><span>{roleNames[k]}</span><span>{v}</span><span>约 {estimate.by_role[k]} 次</span></div>)}
            <small>按典型文本长度粗估，实际取决于提取条数、缓存和重排。请求上限严格生效，达到上限后保存未完成报告。</small>
          </div>
          <div className="exam-choices">
            <label>本次请求上限<input type="number" min="1" max="30000" value={limit} onChange={e=>{setLimit(e.target.value);setConfirm(false)}}/></label>
            {estimate.cost!==null&&<label>预算（{estimate.currency}，可选）<input type="number" min="0" step="any" placeholder="留空只限制请求数" value={budget} onChange={e=>{setBudget(e.target.value);setConfirm(false)}}/></label>}
          </div>
          <small>{estimate.cost===null?'没有可比较的同币种报价，仅支持限制请求数。':'预算按请求内容和输出上限预留，可能提前停止，实际扣费以供应商为准。'}取消前的请求仍可能计费。</small>
          <label className="lab-check"><input type="checkbox" checked={confirm} onChange={e=>setConfirm(e.target.checked)}/>同意本次向以上模型发送虚构测试资料，并承担可能的费用</label>
        </>}
        <div className="lab-row"><button type="button" className="lab-run" disabled={!valid||busy} onClick={()=>{start(suite,{mode,sample,limit:live?+limit:0,budget:live?+budget:0,quote:estimate?.quote??'',confirm});setConfirm(false)}}>
          <Play size={15}/>{live?'确认并开始评测':'开始离线评测'}
        </button>{live&&<button type="button" disabled={busy} onClick={preview}>重新预估</button>}</div>
      </>}
    </div>
  </details>;
}

// 分阶段展示实际请求量和费用，区分固定回归样例与有模型参与的运行。
export function ModelResults({file:f}:{file:ExamFile}){
  const s=f.stats,e=f.estimate;
  if(!s||!e)return <p className="paper-note">离线 · 预设提取 · 未调用模型。通过率只衡量记忆上下文。</p>;
  return <section className="exam-model-report">
    <h3>{examModes[f.summary.mode!]} · {s.requests} / {f.limit} 次请求</h3>
    {s.stopped&&<p className="lab-error">{s.stopped}</p>}
    <p>{feeLabel(f)}　缓存命中 {s.cache_hits} 次　向量匹配 {f.embedding_ok} 题　重排 {f.rerank_ok} 题</p>
    {!!f.unavailable&&<p className="lab-error">{f.unavailable} 题发生模型降级，详见逐题召回诊断。</p>}
    <div className="lab-scroll"><table><thead><tr><th>用途</th><th>模型</th><th>请求</th><th>HTTP 失败</th><th>已知 Token</th><th>累计耗时</th><th>估算费用</th></tr></thead>
      <tbody>{Object.entries(e.models).map(([k,name])=>{
        const r=s.roles[k];
        return <tr key={k}><td>{roleNames[k]}</td><td>{name}</td><td>{r?.calls??'未调用'}</td><td>{r?.failed??'—'}</td>
          <td>{r?r.missing_usage===r.calls?'未知':r.tokens+(r.missing_usage?'（部分）':''):'—'}</td><td>{r?(r.duration_ms/1000).toFixed(2)+' s':'—'}</td><td>{roleFee(r)}</td></tr>
      })}</tbody></table></div>
    {stageCounts(f)&&<small>{stageCounts(f)}</small>}
    {!f.embedding_ok&&<p className="lab-error">本轮没有题目成功使用向量匹配，请检查模型、索引和记忆写入情况。</p>}
    {f.summary.complete&&f.strategies&&<>
      <h3>同题检索对照</h3>
      {Object.entries(f.strategies).map(([k,v])=><div className="lab-caption" key={k}><span>{strategyNames[k]}　{pct(v.passed,v.passed+v.failed)} → 本次 {contextScore(f.summary.totals).label}</span>
        <small>本次新增通过 {v.gained}　退步 {v.lost}</small></div>)}
      <small>各组共用同一份写入结果和原始问题。自动分数只衡量回答前的上下文。</small>
    </>}
  </section>;
}

// 结合单题表现和实际调用记录判断问题发生在写入、检索还是回答阶段。
export function ExamReview({file}:{file:ExamFile}){
  const [revealed,setRevealed]=useState(false);
  const [reviews,setReviews]=useState(()=>prepareReview(questionRows(file).map(r=>r.q),()=>crypto.getRandomValues(new Uint8Array(1))[0]<128));
  const [page,setPage]=useState(0);
  const stats=reviewStats(reviews);
  if(!stats.total)return null;
  const cases=file.sections.flatMap(s=>s.cases).filter(c=>c.results.length);
  const report={...file.sections[0],cases:cases.slice(page,page+1),totals:file.summary.totals};
  return <details className="paper-extras">
    <summary>回答盲评 · 已评 {stats.rated} / {stats.total}</summary>
    <p>评分仅保存在当前页面，离开前请导出。</p>
    {revealed?<p>可比较 {stats.paired} 对。有记忆通过 {stats.memory}，空白对照通过 {stats.control}，无法判断 {stats.unclear} 对，另有单答题 {stats.standalone} 道。</p>:<>
      <div className="lab-row"><button type="button" disabled={!page} onClick={()=>setPage(n=>n-1)}>上一段</button>{page+1} / {cases.length}
        <button type="button" disabled={page>=cases.length-1} onClick={()=>setPage(n=>n+1)}>下一段</button></div>
      <ReviewPanel report={report} reviews={reviews} grade={(id,arm,value)=>setReviews(prev=>({...prev,[id]:{...prev[id],grades:{...prev[id].grades,[arm]:value}}}))} reveal={()=>setRevealed(true)}/>
    </>}
    {revealed&&<button type="button" onClick={()=>{
      const a=document.createElement('a');
      a.href=URL.createObjectURL(new Blob([JSON.stringify({report:file.summary.id,reviews,stats},null,2)],{type:'application/json'}));
      a.download='回答盲评-'+file.summary.id+'.json';a.click();setTimeout(()=>URL.revokeObjectURL(a.href),1000);
    }}>导出盲评分数</button>}
  </details>
}
