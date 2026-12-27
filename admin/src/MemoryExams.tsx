import {decisionText} from './memory-decisions.ts';
import {useEffect,useRef,useState} from 'react';
import {ArrowLeft,ArrowUpRight,BookOpen,ChevronDown,Download,History,LoaderCircle,Play,SlidersHorizontal} from 'lucide-react';
import {api} from './api';
import Trace from './RetrievalTrace';
import {strategies} from './memory-lab';
import {contextScore,type Catalog,suiteCases} from './memory-benchmark';
import {Preview} from './MemoryBenchmark';
import {ExamModels,ModelResults} from './ExamModels';
import {reportLabel,stageNames,roleNames,type ExamParams,change,dateOf,explain,describeState,judgmentStats,judgmentText,exportText,questionRows,titleOf,type ExamIndex,type ExamFile,type ExamSection,type ExamTask} from './memory-exam';

const path='/admin/memory-lab/exams';
type Props={active:boolean;advanced:()=>void};
// 支持导出可阅读的报告和保留完整字段的原始数据，便于后续复核。
function save(file:ExamFile,sections:ExamSection[],raw=false){
  const data=raw?JSON.stringify(file,null,2):exportText(file,sections);
  const blob=new Blob([data],{type:raw?'application/json':'text/markdown;charset=utf-8'});
  const a=document.createElement('a');
  a.href=URL.createObjectURL(blob);
  a.download='栖伴记忆评测-'+file.summary.suite+'-'+file.summary.started.slice(0,19).replaceAll(':','-')+(raw?'.json':'.md');
  a.click();setTimeout(()=>URL.revokeObjectURL(a.href),1000);
}

// 按题集与结果筛选逐题记录，优先定位失败项，再查看对照运行中发生变化的题目。
function Questions({file,sections,suite}:{file:ExamFile;sections:ExamSection[];suite:string}){
  const diff=file.comparison;
  const rows=questionRows(file).filter(r=>!suite||r.suite===suite);
  const [filter,setFilter]=useState(rows.some(r=>r.q.status==='fail')?'fail':'all');
  const [count,setCount]=useState(12);
  const selected=rows.filter(({q})=>{
    if(filter==='all'||filter===q.status)return true;
    if(filter==='new'||filter==='fixed'||filter==='persistent')return diff?.[filter].includes(q.id);
    return false;
  });
  const label=(id:string)=>titleOf(sections,id);
  return <section className="lab-inspect exam-questions">
    <div className="lab-caption">
      <h3>{suite?label(suite):'逐题结果'} · {selected.length} 题</h3>
      <select aria-label="筛选题目" value={filter} onChange={e=>{setFilter(e.target.value);setCount(12)}}>
        <option value="fail">未通过</option>
        {diff&&<><option value="new">新增失败</option><option value="fixed">已修复</option><option value="persistent">持续失败</option></>}
        <option value="review">不计上下文分</option><option value="all">全部题目</option>
      </select>
    </div>
    {!selected.length&&<p>当前筛选下没有题目。</p>}
    {selected.slice(0,count).map(({c,q})=><details key={q.id}>
      <summary><small>{q.id} · {c.group}</small><span>{q.probe.text}</span>
        <span className={q.status==='fail'?'lab-error':''}>{explain(q)}</span><ChevronDown size={14}/></summary>
      <div className="paper-history">
        <strong>{c.title} · 第 {q.probe.day} 天 · {q.probe.bot==='b'?'机器人 B':q.probe.same?'保留近期对话':'隔离近期对话'}</strong>
        {c.steps.map((s,i)=><p key={i}><b>#{i+1}</b> 第 {s.day} 天　{s.text} <small>{decisionText(c.decisions,i+1)}</small></p>)}
        <div className="bench-question">
          <p>回答标准　{q.probe.rubric}</p>
          {q.reply&&<p>实际回答　{q.reply}</p>}
          {q.judgment&&<p>{judgmentText(q.judgment)}</p>}
          {!!q.merged?.length&&<p>合并记忆保留了完整事实 #{q.merged.join('、#')}</p>}
          {q.ranks?.map((rank,i)=><p key={i}>来源 #{q.probe.need?.[i]} · {rank?'排名 '+rank:'未找回'}</p>)}
          {q.top.map((v,i)=><p key={i}>召回 {i+1}　{v.content??'仅允许澄清'} · 置信度 {v.confidence.toFixed(2)} · 衰减 {v.decay.toFixed(2)}</p>)}
          <Trace trace={q.trace}/>
        </div>
      </div>
    </details>)}
    {count<selected.length&&<button type="button" onClick={()=>setCount(n=>n+24)}>显示更多题目</button>}
  </section>;
}

// 展示单次评测的整体表现、不同题库结果与对照变化，逐题明细保留证据供排查。
function ExamReport({file,sections,back}:{file:ExamFile;sections:ExamSection[];back:()=>void}){
  const m=file.summary,t=m.totals,d=file.comparison,score=contextScore(t);
  const [suite,setSuite]=useState('');
  const lookup=(id:string)=>titleOf(sections,id);
  return <>
    <div className="lab-caption paper-report-head">
      <div><h3>{m.suite==='all'?'综合评测':lookup(m.suite)}报告</h3><small>{reportLabel(m.mode)} · {dateOf(m.started)} · {t.completed} / {t.planned} 题 · {(m.duration_ms/1000).toFixed(1)} 秒</small></div>
      <div className="lab-row">
        <button type="button" onClick={back}><ArrowLeft size={15}/>返回题库</button>
        <button type="button" onClick={()=>save(file,sections)}><Download size={15}/>导出报告</button>
      </div>
    </div>
    <section className="lab-inspect paper-charts">
      {!m.complete&&<p role="alert" className="lab-error">已完成 {t.completed} / {t.planned} 题{t.errors>0?"，"+t.errors+" 个场景出错":""}。本次不计总分，不作为回归对照。</p>}
      <div className="paper-figures">
        <div className="paper-summary">
          <div className="paper-donut">
            <svg viewBox="0 0 120 120" aria-hidden="true">
              <circle cx="60" cy="60" r="53" stroke={score.fraction===null?'#e4eae6':'#edb294'}/>
              {score.fraction!==null&&<circle cx="60" cy="60" r="53" stroke="#38805f" pathLength="100" strokeDasharray={(100*score.fraction)+' 100'} transform="rotate(-90 60 60)"/>}
            </svg>
            <div><strong>{score.label}</strong><span>上下文通过率</span></div>
          </div>
          <div className="paper-legend"><span>通过 {t.passed}</span><span>未通过 {t.failed}</span></div>
          {t.review>0&&<small>另有 {t.review} 题不计上下文分</small>}
        </div>
        <div className="paper-bars exam-bars">
          <div className="lab-caption"><h3>各项表现</h3><small>通过 / 自动评分题</small></div>
          {file.sections.map(r=>{
            const v=contextScore(r.totals);
            return <button type="button" key={r.suite} aria-pressed={suite===r.suite}
              onClick={()=>setSuite(suite===r.suite?'':r.suite)}>
              <span>{lookup(r.suite)}</span>
              <span className="paper-track" aria-hidden="true" data-scored={v.fraction!==null}><span style={{width:((v.fraction??0)*100)+'%'}}/></span>
              <span>{v.complete?v.passed+' / '+v.scored:'未完成'}</span><b>{v.label}</b>
            </button>
          })}
        </div>
      </div>
      {d?<div className="exam-delta">
        <span>上次 {contextScore(d.previous.totals).label} · {change(d.previous.totals,t)}</span>
        <span className={d.new.length?'lab-error':''}>新增失败 {d.new.length}</span>
        <span>已修复 {d.fixed.length}</span><span>持续失败 {d.persistent.length}</span>
      </div>:m.degraded&&m.complete?<p className="lab-error">部分模型未成功参与，本次不作为回归基准。</p>:m.complete&&<p>尚无相同模式、样本与模型配置的完整报告可对比。</p>}
      {!!t.violations&&<p className="lab-error">有 {t.violations} 题带入了不应使用的信息，请优先检查。</p>}
      {d?.slower&&<p className="lab-error">检索 P95 从 {d.previous.p95_ms} ms 增至 {m.p95_ms} ms，建议复测。</p>}
      {file.sections.map(r=>r.cases.map(c=>{
        const bad=c.states.filter(v=>!v.passed);
        return (c.error||c.judge_error||!!c.summary_errors?.length||bad.length>0)&&<div key={c.id}>
          {c.summary_errors?.map(reason=><p key={reason} className="lab-error">{c.id} · {reason}</p>)}
          {c.error&&<p className="lab-error">{c.id} · {c.error}</p>}
          {c.judge_error&&<p className="lab-error">{c.id} · {c.judge_error}，本场景未计入 AI 评分。</p>}
          {bad.length>0&&<details className="exam-state">
            <summary>{c.id} · {c.title} · {bad.length} 条记忆与预期不符</summary>
            {bad.map(v=><p key={v.turn}>#{v.turn} {c.steps[v.turn-1].text}<br/><small>{describeState(v)} {decisionText(c.decisions,v.turn)}</small></p>)}
          </details>}
        </div>
      }))}
      {judgmentStats(file)&&<div className="exam-judgments">
        <h3>AI 回答评分</h3><p>{judgmentStats(file)}</p>
        <small>按题目标准评价最终回答，不计入上下文通过率。</small>
      </div>}
      <ModelResults file={file}/>
    </section>
    <Questions key={suite} file={file} sections={sections} suite={suite}/>
    <details className="paper-extras">
      <summary>运行指标与完整数据</summary>
      <p>记忆状态通过 {t.state_passed} / {t.state_count} 项 · 禁用信息出现 {t.violations} 题 · 检索 P95 {m.p95_ms} ms</p>
      <p>{m.protocol} · 构建 {m.build||'未知'} · {strategies[file.sections[0]?.policy.retrieval_strategy||'adaptive']} · {file.sections[0]?.policy.max_recalled} 条召回上限</p>
      {d&&<p>对照报告　{dateOf(d.previous.started)} · 构建 {d.previous.build||'未知'} · 检索 P95 {d.previous.p95_ms} ms</p>}
      <p>题库 SHA-256　{m.dataset_sha256}</p>
      <button type="button" onClick={()=>save(file,sections,true)}><Download size={15}/>下载逐题 JSON</button>
    </details>
  </>;
}

function SectionPreview({id}:{id:string}){
  const [bank,setBank]=useState<Catalog>(),[error,setError]=useState('');
  useEffect(()=>{
    const c=new AbortController();
    void api<Catalog>('/admin/memory-lab/benchmark?exam=1','GET',undefined,c.signal)
      .then(setBank).catch(e=>{if(!c.signal.aborted)setError(e.message)});
    return ()=>c.abort();
  },[]);
  const suite=bank?.suites.find(s=>s.id===id);
  if(error)return <p role="alert">{error}</p>;
  return bank&&suite?<Preview suite={suite} selected={suiteCases(bank,suite)}/>:<p>正在加载题目…</p>;
}

export default function MemoryExams({active,advanced}:Props){
  const [index,setIndex]=useState<ExamIndex>(),[task,setTask]=useState<ExamTask|null>(null);
  const [file,setFile]=useState<ExamFile>(),[history,setHistory]=useState(false);
  const [busy,setBusy]=useState(false),[error,setError]=useState(''),[retry,setRetry]=useState(0);
  const [notice,setNotice]=useState(''),[preview,setPreview]=useState('');
  const [suite,setSuite]=useState('all');
  const root=useRef<HTMLDivElement>(null);
  function top(){root.current?.closest('.memory-lab')?.scrollIntoView({block:'start'})}
  useEffect(()=>{
    if(!active)return;
    const c=new AbortController();
    void api<ExamIndex>(path,'GET',undefined,c.signal).then(v=>{
      if(c.signal.aborted)return;
      setIndex(v);setError('');
      setTask(prev=>v.task?.status==='running'||(prev&&v.task?.id===prev.id)?v.task:null);
    }).catch(e=>{if(!c.signal.aborted)setError(e.message)});
    return ()=>c.abort();
  },[active,retry]);

  const current=task?.id;
  useEffect(()=>{
    if(!active||!current)return;
    const c=new AbortController();
    let timer:number;
    // 页面轮询已创建的任务，刷新进度无需重新提交整套评测。
    async function poll(){
      try{
        const v=await api<ExamTask|null>(path+'?progress=1','GET',undefined,c.signal);
        if(c.signal.aborted)return;
        if(v&&v.id===current&&v.status==='running'){
          setTask(v);setError('');timer=window.setTimeout(poll,800);return;
        }
        const latest=await api<ExamIndex>(path,'GET',undefined,c.signal);
        if(c.signal.aborted)return;
        setIndex(latest);
        if(latest.history.some(h=>h.id===current)){
          const f=await api<ExamFile>(path+'/'+current,'GET',undefined,c.signal);
          if(c.signal.aborted)return;
          setFile(f);setError('');top();
        }else if(v?.status==='cancelled')setNotice('本次评测已停止，历史报告不受影响。');
        else setError(v?.error||'评测已中断，请重新运行。');
        setTask(null);
      }catch(e){
        if(!c.signal.aborted){
          setError((e as Error).message+' 正在重新连接…');
          timer=window.setTimeout(poll,3000);
        }
      }
    }
    void poll();
    return ()=>{c.abort();window.clearTimeout(timer)};
  },[active,current]);

  async function action(run:()=>Promise<void>){
    setBusy(true);setError('');setNotice('');
    try{await run()}catch(e){setError((e as Error).message)}
    finally{setBusy(false)}
  }
  // 按选定的题集和评测方式启动一次任务，打开已有记录只读取报告。
  function start(suite:string,options:ExamParams){
    void action(async()=>{
      const v=await api<ExamTask>(path,'POST',{suite,...options});
      setHistory(false);setPreview('');setFile(undefined);setTask(v);top();
    });
  }
  function open(id:string){
    void action(async()=>{setFile(await api<ExamFile>(path+'/'+id));setHistory(false);top()});
  }
  if(!active)return null;
  const sections=index?.sections??[],latest=index?.history.find(h=>h.suite==='all'&&h.complete&&h.mode==='full'&&!h.degraded&&h.totals.planned===index.sections.reduce((sum,s)=>sum+s.planned,0));
  return <div ref={root} className="lab-results paper-lab exam-page">
    {error&&<p role="alert" className="lab-error">{error} {!task&&<button type="button" onClick={()=>setRetry(n=>n+1)}>刷新</button>}</p>}
    {notice&&<p role="status">{notice}</p>}
    {!index?(!error&&<p>正在加载题库…</p>):task?<div className="lab-inspect exam-progress">
      <div className="lab-caption"><h3><LoaderCircle size={17} className="lab-spinner"/> 正在评测 · {reportLabel(task.mode)} · {task.section||'准备题库'}</h3>
        <button type="button" disabled={busy} onClick={()=>void action(()=>api<void>(path+'/'+task.id,'DELETE'))}>停止评测</button>
      </div>
      {task.stage&&<small>最近请求 · {stageNames[task.stage]??roleNames[task.stage]??task.stage} · {task.model}　已发送 {task.requests} 次</small>}
      <progress value={task.completed} max={task.planned} aria-label="评测进度"/>
      <div className="lab-caption"><strong>{task.completed} / {task.planned} 题</strong><small>可离开此页，完成后自动保存报告</small></div>
    </div>:file?<ExamReport key={file.summary.id} file={file} sections={sections} back={()=>{setFile(undefined);top()}}/>:
    history?<div className="lab-inspect exam-history">
      <div className="lab-caption"><h3>历史报告</h3><button type="button" onClick={()=>setHistory(false)}><ArrowLeft size={15}/>返回题库</button></div>
      <p>全量评测和每个单项各保留最近 10 份。仅对比同题库、同范围的完整结果。</p>
      {index.history.map(m=><button type="button" key={m.id} disabled={busy} onClick={()=>open(m.id)}>
        <span>{titleOf(sections,m.suite)} · {reportLabel(m.mode)}</span><small>{dateOf(m.started)} · {m.totals.completed} 题</small>
        <strong>{m.degraded&&m.complete?'降级 · ':''}{m.complete?contextScore(m.totals).label:'未完成'}</strong><ArrowUpRight size={15}/>
      </button>)}
    </div>:<>
      <ExamModels key={suite} suite={suite} selectSuite={setSuite} sections={sections} busy={busy} start={start}/>
      {latest&&<button type="button" disabled={busy} onClick={()=>open(latest.id)}>上次全量通过率 {contextScore(latest.totals).label}　查看报告 <ArrowUpRight size={14}/></button>}
      <div className="lab-caption paper-options">
        <button type="button" disabled={busy} onClick={advanced}><SlidersHorizontal size={15}/>进阶设置</button>
        {!!index.history.length&&<button type="button" disabled={busy} onClick={()=>setHistory(true)}><History size={16}/>历史报告</button>}
      </div>
      <div className="lab-inspect paper-preview exam-shelves">
        <div className="lab-caption"><h3><BookOpen size={17}/>评测内容</h3><small>展开查看题目或单独测试</small></div>
        {sections.map(s=><details key={s.id} open={preview===s.id}>
          <summary onClick={e=>{e.preventDefault();setPreview(v=>v===s.id?'':s.id)}}>
            <strong>{s.name}</strong><span>{s.description}</span><small>{s.planned} 题</small><ChevronDown size={15}/>
          </summary>
          {preview===s.id&&<div className="exam-preview">
            <div className="lab-caption">
              {s.url?<a href={s.url} target="_blank" rel="noreferrer">{s.paper} ↗</a>:<small>栖伴工程测试</small>}
              <button type="button" disabled={busy} onClick={()=>{setSuite(s.id);top()}}><Play size={14}/>单独测试</button>
            </div>
            <SectionPreview id={s.id}/>
          </div>}
        </details>)}
        <small>中文题目参考论文方法编写。自动评分检查记忆上下文，可选用 AI 检查实际回答。</small>
      </div>
    </>}
  </div>;
}
