import {decisionText} from './memory-decisions.ts';
import {useEffect,useRef,useState} from 'react';
import {ArrowLeft,ArrowUpRight,BookOpen,ChevronDown,Download,FlaskConical,LoaderCircle,Play,SlidersHorizontal} from 'lucide-react';
import {api} from './api';
import Trace from './RetrievalTrace';
import {strategies,retrievals,type Policy} from './memory-lab';
import {scoreGroups,type ScoreGroup,contextScore,unscoredCount,questionCount,suiteCases,type CaseInfo,type Suite,pct,retrievalSummary,type BenchReport,type Catalog} from './memory-benchmark';

const path='/admin/memory-lab/benchmark';
const checks={pass:'通过',fail:'未通过',review:'不计上下文分'};
const stateNames:Record<string,string>={active:'生效',quiet:'避免主动提及',forgotten:'已遗忘',obsolete:'被更新',skip:'未写入'};
const ratio=(n:number,d:number)=>d?n+' / '+d:'—';

function exportReport(report:BenchReport){
  const blob=new Blob([JSON.stringify({...report,context_score:contextScore(report.totals)},null,2)],{type:'application/json'});
  const link=document.createElement('a');
  link.href=URL.createObjectURL(blob);
  link.download=[report.protocol,report.mode,report.started.replace(/[:.]/g,'-')].join('-')+'.json';
  link.click();
  setTimeout(()=>URL.revokeObjectURL(link.href),1000);
}

function Source({suite}:{suite:Suite}){
  return suite.paper?<a href={suite.url} target="_blank" rel="noreferrer">{suite.paper}{suite.venue&&' · '+suite.venue} <ArrowUpRight size={14}/></a>:<span>栖伴 · {suite.protocol}</span>;
}

export function Preview({suite,selected}:{suite:Suite;selected:CaseInfo[]}){
  const groups=new Map<string,CaseInfo[]>();
  for(const c of selected){
    const row=groups.get(c.group)??[];
    row.push(c);groups.set(c.group,row);
  }
  const unscored=unscoredCount(selected);
  return <section className="lab-inspect paper-preview">
    <div className="lab-caption">
      <h3><BookOpen size={17}/>题目预览</h3>
      <small>{selected.length} 段对话 · {questionCount(selected)-unscored} 题检查上下文{unscored>0&&' · '+unscored+' 题不计上下文分'}</small>
    </div>
    {[...groups].map(([name,rows])=><details key={name}>
      <summary><strong>{name}</strong><span>{rows[0].probes[0].text}</span><small>{questionCount(rows)} 题</small><ChevronDown size={15}/></summary>
      {rows.map(c=><div key={c.id} className="paper-history">
        <strong>{c.id} · {c.title}</strong>
        {c.steps.map((s,i)=><p key={i}>第 {s.day} 天{s.bot==='b'?' · 机器人 B':''}　{s.text}</p>)}
        {c.probes.map((p,i)=><div className="bench-question" key={i}>
          <strong>第 {p.day} 天 · {p.same?'保留近期对话':p.bot==='b'?'机器人 B':'隔离近期对话'}　{p.text}</strong>
          <p>回答标准　{p.rubric}</p>
        </div>)}
      </div>)}
    </details>)}
    {suite.paper&&<small>题目按论文方法在栖伴中改编为中文短对话，分数仅供项目内对比。</small>}
  </section>;
}

// 图表从同一份结果按分组绘制，不同评测指标可能对应不同的有效样本数。
function Charts({report,groups,group,choose}:{report:BenchReport;groups:ScoreGroup[];group:string;choose:(name:string)=>void}){
  const t=report.totals,score=contextScore(t);
  const storageErrors=t.state_count-t.state_passed;
  return <section className="lab-inspect paper-charts" aria-label="上下文评测统计">
    {!score.complete&&<p role="alert" className="lab-error">评测中断，已完成 {t.completed} / {t.planned} 题，暂不计算总通过率。{report.cases.find(c=>c.error)?.error}</p>}
    <div className="paper-figures">
      <div className="paper-summary">
        <div className="paper-donut">
          <svg viewBox="0 0 120 120" aria-hidden="true">
            <circle cx="60" cy="60" r="53" stroke={score.fraction==null?'#e4eae6':'#edb294'}/>
            {score.fraction!=null&&<circle cx="60" cy="60" r="53" stroke="#38805f" pathLength="100" strokeDasharray={(100*score.fraction)+' 100'} transform="rotate(-90 60 60)"/>}
          </svg>
          <div><strong>{score.label}</strong><span>上下文通过率</span></div>
        </div>
        <div className="paper-legend"><span>通过 {t.passed}</span><span>未通过 {t.failed}</span></div>
        {!!t.review&&<small>另有 {t.review} 题不计上下文分</small>}
      </div>
      <div className="paper-bars">
        <div className="lab-caption"><h3>各项表现</h3><small>通过 / 自动评分题</small></div>
        {groups.map(({name,score:row,rows})=>{
          return <button type="button" key={name} disabled={!rows.length} aria-label={'查看'+name+'的题目 · '+(row.scored&&row.complete?row.label:row.complete?'不计上下文分':'未完成')} aria-pressed={group===name} onClick={()=>choose(group===name?'':name)}>
            <span>{name}</span>
            <span className="paper-track" aria-hidden="true" data-scored={row.fraction!==null}>
              <span style={{width:100*(row.fraction??0)+'%'}}/>
            </span>
            <span>{!row.complete?'未完成':row.scored?ratio(row.passed,row.scored):'不计上下文分'}</span>
          </button>;
        })}
      </div>
    </div>
    <p className="paper-note">{score.complete&&score.scored>0?'通过 '+t.passed+' / '+score.scored+' 题。':''}只检查回答前是否找对记忆、避开禁用信息。</p>
    {!!storageErrors&&<p role="alert" className="lab-error">另有 {storageErrors} 项记忆存储状态异常，已在题目中标出。</p>}
    {!!t.violations&&<p role="alert" className="lab-error">{t.violations} 题出现了不应提供的记忆片段。</p>}
  </section>;
}

// 展示总分与分类指标，保留样本数量，避免把小样本的高通过率误作整体效果。
function ScoreBoard({report}:{report:BenchReport}){
  const [group,setGroup]=useState('');
  const t=report.totals;
  const issues=t.failed+t.errors+t.state_count-t.state_passed;
  const [failedOnly,setFailedOnly]=useState(issues>0);
  const timing=retrievalSummary(report.cases.flatMap(c=>c.results));
  const known=report.usage.filter(u=>u.total_tokens!=null);
  const groups=scoreGroups(report);
  const rows=groups.find(g=>g.name===group)?.rows??report.cases;
  const hasIssues=rows.some(c=>c.error||c.states.some(s=>!s.passed)||c.results.some(r=>r.status==='fail'));
  return <div className="lab-results">
    <Charts report={report} groups={groups} group={group} choose={name=>{setGroup(name);setFailedOnly(false)}}/>
    <div className="lab-inspect">
    <div className="lab-caption">
      <h3>{group||'逐题结果'}</h3>
      <div className="lab-row">
        {group&&<button type="button" onClick={()=>setGroup('')}>全部类别</button>}
        {hasIssues&&<label className="lab-check"><input type="checkbox" checked={failedOnly} onChange={e=>setFailedOnly(e.target.checked)}/>只看异常</label>}
      </div>
    </div>
    {rows.map(c=>{
      const badState=c.states.some(s=>!s.passed);
      const failed=c.results.filter(r=>r.status==='fail');
      const results=failedOnly&&!badState&&!c.error?failed:c.results;
      if(!results.length&&!badState&&!c.error)return null;
      const status=c.error?'中断':badState?'状态异常':failed.length?failed.length+' 题未通过':c.results.every(r=>r.status==='review')?'不计上下文分':c.results.filter(r=>r.status==='pass').length+' 题通过';
      return <details key={c.id}>
      <summary>{c.id} · {c.title}　<span className={badState||failed.length||c.error?'lab-error':''}>{status}</span>
        {failedOnly&&failed.length===1&&<span className="paper-missed">{failed[0].probe.text}</span>}
      </summary>
      {c.summary_errors?.map(reason=><p key={reason} className="lab-error">{reason}</p>)}
      {c.steps.map((s,i)=>{
        const st=c.states.find(v=>v.turn===i+1);
        return <p key={i}>#{i+1} · 第 {s.day} 天 · {s.text} {decisionText(c.decisions,i+1)} {st&&<span className={st.passed?'':'lab-error'}>{stateNames[st.expected]} {st.passed?'✓':'未通过 · '+(st.observed.join('、')||'无记录')}</span>}</p>;
      })}
      {results.map(r=><section key={r.id} className="bench-question">
        <strong className={r.status==='fail'?'lab-error':''}>{r.id} · {checks[r.status]}{r.probe.challenge?' · 挑战题':''} · 第 {r.probe.day} 天 · {r.probe.bot==='b'?'机器人 B':r.probe.same?'保留近期对话':'隔离近期对话'} · {r.probe.text}</strong>
        <p>回答标准　{r.probe.rubric}</p>
        {r.ranks?.map((rank,i)=><p key={i}>来源 #{r.probe.need?.[i]} · {rank?'排名 '+rank:'未找回'}</p>)}
        {!!r.leaks?.length&&<p className="lab-error">出现禁用片段 · 来源 {r.leaks.join('、')}</p>}
        {!!r.short_miss?.length&&<p className="lab-error">近期原文缺失 · 来源 {r.short_miss.join('、')}</p>}
        {r.top.map((v,i)=><p key={i}>{i+1}. {v.content||'原文未交给模型'} · {v.sources?.map(n=>'#'+n).join('、')||'无来源'} · {v.decision} · 置信度 {v.confidence.toFixed(2)} · 衰减 {v.decay.toFixed(2)}</p>)}
        <Trace trace={r.trace}/>
        {r.reply&&<p>实际回答　{r.reply}</p>}
      </section>)}
    </details>})}
    </div>

    <details className="paper-extras">
      <summary>详细指标与运行参数</summary>
    <div className="lab-stats">
      <span>存储状态通过<strong>{ratio(t.state_passed,t.state_count)}</strong></span>
      <span>前 5 条证据找全<strong>{ratio(t.all_hits,t.positive)}</strong></span>
      <span>禁用片段出现<strong className={t.violations?'lab-error':''}>{ratio(t.violations,t.negative)}</strong></span>
      <span>上下文检查未通过<strong className={t.failed?'lab-error':''}>{t.failed} 题</strong></span>
    </div>
    {timing.p95!=null&&<p>检索耗时 P95 · {timing.p95} ms　服务降级 {timing.degraded} 题　向量索引未就绪 {timing.unindexed} 题</p>}
    <div className="bench-table" tabIndex={0} aria-label="按场景查看评测结果">
      <table><thead><tr><th>场景</th><th>完成</th><th>状态通过</th><th>找全@5</th><th>Recall@5</th><th>前 5 条精确率</th><th>单证据 nDCG@5</th><th>禁用片段出现</th></tr></thead>
        <tbody>{[...Object.entries(report.groups),['合计',t] as const].map(([group,v])=><tr key={group}>
          <th scope="row">{group}</th><td>{ratio(v.completed,v.planned)}</td><td>{ratio(v.state_passed,v.state_count)}</td>
          <td>{ratio(v.all_hits,v.positive)}</td><td>{pct(v.recall_sum,v.positive)}</td><td>{pct(v.relevant_at_5,v.visible_at_5)}</td>
          <td>{v.single?(v.ndcg_sum/v.single).toFixed(3):'—'}</td><td className={v.violations?'lab-error':''}>{ratio(v.violations,v.negative)}</td>
        </tr>)}</tbody>
      </table>
    </div>

      <p>找全要求全部指定证据进入上下文前 5 条。Recall 是各题证据找回比例的平均值。精确率为有长期证据题的前 5 条可见记忆中，首次命中指定事实的条目占比。nDCG 对排名靠后的命中降权，只统计需要一条证据的题。禁用片段检查完整上下文。</p>
      <p>{report.protocol} · 题库 SHA-256 {report.dataset_sha256}</p>
      <p>{report.started} · {report.policy.enhanced_vectors?'增强语义向量已启用 · ':report.policy.extra_vectors?'额外向量已选 · ':''}最多召回 {report.policy.max_recalled} 条 · {retrievals[report.retrieval as keyof typeof retrievals]}</p>
      {Object.entries(report.models).map(([role,v])=><p key={role}>{role} · {v}</p>)}
      {!!report.usage.length&&<p>{report.usage.length} 次模型调用 · 已报告 {known.reduce((n,u)=>n+(u.total_tokens??0),0)} Token · {report.usage.length-known.length} 次用量未知</p>}

    </details>
  </div>;
}

type Props={back:()=>void;visible:boolean;policy:Policy;onCustom:()=>void};
// 单场景与批量评测共用题库，完成后直接展示证据和实际回答。
export default function MemoryBenchmark({back,visible,policy,onCustom}:Props){
  const [bank,setBank]=useState<Catalog>(),[report,setReport]=useState<BenchReport>();
  const [suiteId,setSuiteId]=useState(''),[advanced,setAdvanced]=useState(false);
  const [view,setView]=useState(false),[retry,setRetry]=useState(0);
  const [id,setId]=useState('');
  const [error,setError]=useState(''),[busy,setBusy]=useState(false);
  const controller=useRef<AbortController|null>(null);
  const root=useRef<HTMLDivElement>(null);
  useEffect(()=>()=>controller.current?.abort(),[]);
  useEffect(()=>{
    if(!visible||bank)return;
    const c=new AbortController();
    void api<Catalog>(path+'?exam=1','GET',undefined,c.signal).then(v=>{
      if(!v.suites?.length)throw new Error('服务端尚未提供论文题库，请同步更新后端。');
      for(const s of v.suites)suiteCases(v,s);
      setBank(v);setError('');
    }).catch(e=>{if(!c.signal.aborted)setError(e.message)});
    return ()=>c.abort();
  },[visible,bank,retry]);
  if(!visible)return null;
  if(!bank)return error?<div role="alert">{error} <button type="button" onClick={()=>{setError('');setRetry(n=>n+1)}}>重试</button></div>:<p role="status">正在加载题库…</p>;
  const suite=bank.suites.find(s=>s.id===suiteId)??bank.suites[0];
  const available=suiteCases(bank,suite).filter(c=>c.steps.length<=12&&!c.probes.some(p=>p.noise));
  const selected=available.filter(c=>!id||id===c.id);
  const questions=questionCount(selected);
  const canRun=!!questions&&!!id;
  const currentStrategy=policy.retrieval_strategy||'unified';
  function navigate(results:boolean){
    setView(results);
    if(root.current?.getClientRects().length)root.current.closest('.memory-lab')?.scrollIntoView({block:'start'});
  }
  async function run(){
    if(!canRun||controller.current)return;
    if(!window.confirm('将向已配置的模型服务发送这段虚构对话，共 '+questions+' 道题。模型调用可能产生费用，确认运行？'))return;
    const c=new AbortController();
    controller.current=c;setBusy(true);setError('');
    try{
      const input={mode:"full",suite:suite.id,case:id,confirm:true};
      const result=await api<BenchReport>(path,'POST',input,c.signal);
      if(result.suite!==suite.id||result.dataset_sha256!==suite.dataset_sha256||result.totals.planned!==questions)
        throw new Error('题库已改变，请刷新后重新评测。');
      setReport(result);navigate(true);
    }catch(e){setError(c.signal.aborted?'已停止。已经发出的模型请求可能仍会计费。':(e as Error).message)}
    finally{setBusy(false);controller.current=null;}
  }
  const source=bank.suites.find(s=>s.id===report?.suite);
  return <div className="lab-results paper-lab" ref={root}>
    {error&&<p role="alert" className="lab-error">{error}</p>}
    {busy?<div className="lab-bar" role="status">
      <div><strong><LoaderCircle className="lab-spinner" size={18}/> 正在评测 · {suite.title}</strong>
        <p>{selected.length} 段虚构对话，共 {questions} 题。完成后自动显示报告。</p></div>
      <button type="button" onClick={()=>controller.current?.abort()}>停止评测</button>
    </div>:view&&report&&source?<div className="lab-results" key={report.started}>
      <div className="lab-caption paper-report-head">
        <div><h3>{source.title} · {report.case?report.case+' · ':''}{report.totals.planned} 题</h3>
          <small>{source.paper??'栖伴'} · 端到端评测 · {strategies[report.policy.retrieval_strategy||'adaptive']}</small>
        </div>
        <div className="lab-row">
          <button type="button" onClick={()=>{setError('');navigate(false)}}><ArrowLeft size={16}/>返回题库</button>
          <button type="button" onClick={()=>exportReport(report)}><Download size={16}/>导出报告</button>
        </div>
      </div>
      <ScoreBoard report={report}/>
    </div>:<>
      <div className="lab-caption">
        <button type="button" onClick={back}><ArrowLeft size={15}/>返回综合评测</button>
        <button type="button" onClick={onCustom}><FlaskConical size={15}/>自定义实验</button>
      </div>
      <div className="lab-bar paper-start">
        <div>
          <label>评测题库
            <select value={suite.id} onChange={e=>{setSuiteId(e.target.value);setId('');setError('')}}>
              {bank.suites.map(s=><option key={s.id} value={s.id}>{s.title} · {questionCount(suiteCases(bank,s))} 题</option>)}
            </select>
          </label>
          <label>测试场景
            <select disabled={!available.length} value={id} onChange={e=>setId(e.target.value)}>
              <option value="">{available.length?'请选择一段虚构对话':'此题库仅支持批量评测'}</option>
              {available.map(c=><option key={c.id} value={c.id}>{c.id} · {c.group} · {c.title}</option>)}
            </select>
          </label>
          <p>{suite.focus}</p>
          <Source suite={suite}/>
        </div>
        <div className="paper-action">
          <button type="button" className="lab-run" disabled={!canRun} onClick={()=>void run()}><Play size={15}/>运行端到端评测</button>
          <small>{canRun?'单段 · 可能计费':available.length?'请先选择一段对话':'请返回综合评测'}</small>
        </div>
      </div>
      <div className="lab-caption paper-options">
        <div className="lab-row">
          <button type="button" aria-expanded={advanced} onClick={()=>setAdvanced(v=>!v)}><SlidersHorizontal size={15}/>记忆参数</button>
          <small>{strategies[currentStrategy]} {id}</small>
        </div>
        {report&&<button type="button" onClick={()=>{setError('');navigate(true)}}>上次报告 · {source?.title}</button>}
      </div>
      {advanced&&<div className="lab-inspect">
    <fieldset className="lab-controls" id="paper-settings">
      <p>沿用已保存的功能模型和记忆策略，每轮整理。每题生成一份回答。</p>

    </fieldset>
        <div className="lab-caption">
          <small>独立实验不参与自动回归对比。</small>
        </div>
      </div>}
      <Preview key={suite.id+id} suite={suite} selected={selected}/>
    </>}
  </div>;
}
