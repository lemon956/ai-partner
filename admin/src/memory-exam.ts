import {contextScore, type BenchReport, type Totals, type ProbeResult} from './memory-benchmark.ts';

export const examModes={offline:'离线评测',vector:'向量增强',rerank:'混合检索',mixed:'真实记忆',full:'端到端回答'};
export type ExamMode=keyof typeof examModes;
export const roleNames:Record<string,string>={memory:'记忆',summary:'摘要',embedding:'向量',rerank:'重排',chat:'回答'};
export const stageNames:Record<string,string>={intent:'意图判断',extract:'记忆提取',summary:'摘要',rewrite:'查询改写',rewrite_vector:'改写向量',index:'正文索引',context_vector:'场景索引',constraint_vector:'约束索引',support_vector:'陪伴索引',event_vector:'事件索引',embedding:'查询向量',rerank:'重排',chat:'有记忆回答',control:'空白对照'};
export const strategyNames:Record<string,string>={local:'本地检索',vector:'本地 + 向量'};
export interface Estimate {
  count:number;requests:number;by_role:Record<string,number>;models:Record<string,string>;cost:number|null;currency:string;quote:string;
}
export type ExamParams={mode:ExamMode;sample:number;quote:string;confirm:boolean;limit:number;budget:number};
export interface ExamSection {
  id:string;name:string;planned:number;description:string;paper?:string;url?:string;
}
export interface ExamTask {
  mode?:ExamMode;id:string;suite:string;section:string;status:'running'|'done'|'cancelled'|'failed';
  completed:number;planned:number;error?:string;
}
export interface ExamSummary {
  degraded?:boolean;mode?:ExamMode;id:string;suite:string;protocol:string;started:string;dataset_sha256:string;build:string;
  duration_ms:number;p95_ms:number;totals:Totals;complete:boolean;
}
export interface ExamIndex {sections:ExamSection[];history:ExamSummary[];task:ExamTask|null;protocol:string}
export interface ExamFile {
  summary:ExamSummary;sections:BenchReport[];
  embedding_ok?:number;rerank_ok?:number;unavailable?:number;estimate?:Estimate;limit?:number;budget?:number;
  strategies?:Record<string,{passed:number;failed:number;gained:number;lost:number}>;
  stats?:{stages?:Record<string,number>;requests:number;cost:number;cache_hits:number;unknown:number;estimated:number;stopped?:string;roles:Record<string,{calls:number;failed:number;duration_ms:number;tokens:number;missing_usage:number;cost?:number;currency?:string;estimated?:number;unknown?:number}>};
  comparison?:{previous:ExamSummary;new:string[];fixed:string[];persistent:string[];slower:boolean};
}
export const titleOf=(sections:ExamSection[],id:string)=>id==='all'?'全部题库':sections.find(s=>s.id===id)?.name??id;
export const dateOf=(value:string)=>new Date(value).toLocaleString('zh-CN',{hour12:false});
export function change(a:Totals,b:Totals){
  const from=contextScore(a).fraction,to=contextScore(b).fraction;
  if(from===null||to===null)return '—';
  const delta=Number(((to-from)*100).toFixed(1));
  return delta===0?'持平':(delta>0?'+':'')+delta+' 个百分点';
}
// 把题库内的逐题结果整理成一致的行结构，供筛选、对照和导出共用。
export function questionRows(f:ExamFile){
  return f.sections.flatMap(s=>s.cases.flatMap(c=>c.results.map(q=>({suite:s.suite,c,q}))));
}
// 根据失败类型生成可操作的检查方向，区分未召回、错误引用和状态更新等问题。
export function explain(q:ProbeResult){
  if(q.status==='review')return '需根据实际回答判断';
  const reasons:string[]=[];
  q.ranks?.forEach((rank,i)=>{
    const n=q.probe.need?.[i];
    if(!rank)reasons.push('未找回记忆 #'+n);
    else if(rank>5)reasons.push('记忆 #'+n+' 排在第 '+rank+' 位');
  });
  if(q.leaks?.length)reasons.push('带入禁用信息 #'+q.leaks.join('、#'));
  if(q.short_miss?.length)reasons.push('缺少近期原文 #'+q.short_miss.join('、#'));
  return reasons.join('，')||(q.status==='pass'?'通过':'未通过');
}
export function roleFee(r?:{cost?:number;currency?:string;estimated?:number;unknown?:number}){
  return !r?'—':!r.currency||r.unknown||r.cost===undefined?'未知':r.cost.toFixed(5)+' '+r.currency+(r.estimated?'（含估计）':'');
}
export function stageCounts(f:ExamFile){
  return Object.entries(f.stats?.stages??{}).map(([key,n])=>(stageNames[key]??key)+' '+n+' 次').join('　');
}
export function feeLabel(f:ExamFile){
  const s=f.stats;
  if(!s)return '无外部请求';
  if(!f.estimate?.currency||s.unknown)return '费用未知或币种不统一';
  return '估算 '+s.cost.toFixed(5)+' '+f.estimate.currency+(s.estimated?'（含 '+s.estimated+' 次保守估计）':'');
}
// 导出的说明与网页报告使用同一份结果，便于离线查看统计和失败记录。
export function exportText(f:ExamFile,sections:ExamSection[]){
  const m=f.summary,t=m.totals,d=f.comparison;
  const lines=[
    '# 栖伴记忆评测 · '+titleOf(sections,m.suite),'',
    dateOf(m.started)+' · '+m.protocol+' · 构建 '+(m.build||'未知'),
    '',examModes[m.mode??'offline']+' · '+(m.mode==='mixed'||m.mode==='full'?'模型提取':'预设提取')+' · '+feeLabel(f)+'。自动评分检查记忆上下文，回答质量需另行盲评。',
    ...(m.degraded?['','部分模型未成功参与，本次不作为回归基准。']:[]),
    '','每个提问计一次。同一段历史有多种问法，部分题目使用相同模板。仅人工评的题目不参与分母，统计结果仅用于项目内对比。',
    '',m.complete?'**上下文通过率 '+contextScore(t).label+'**':'**评测不完整，不计算总通过率。**',
    '','完成 '+t.completed+'/'+t.planned+' 题，通过 '+t.passed+'，未通过 '+t.failed+'，仅人工评 '+t.review+'。',
    '','存储状态通过 '+t.state_passed+'/'+t.state_count+'，出现禁用信息 '+t.violations+' 题。检索 P95 为 '+m.p95_ms+' ms，耗时 '+(m.duration_ms/1000).toFixed(1)+' 秒。',
    '','| 题库 | 通过率 | 通过 | 未通过 | 仅人工评 | 完成 |','| --- | ---: | ---: | ---: | ---: | ---: |'
  ];
  for(const s of f.sections){
    const v=s.totals;
    lines.push('| '+[titleOf(sections,s.suite),contextScore(v).label,v.passed,v.failed,v.review,v.completed+'/'+v.planned].join(' | ')+' |');
  }
  if(f.stats&&f.estimate){
    const s=f.stats;
    lines.push('','## 模型参与和同题对照','',s.requests+' / '+f.limit+' 次请求，缓存复用 '+s.cache_hits+' 次。向量匹配 '+f.embedding_ok+' 题，重排 '+f.rerank_ok+' 题，降级 '+f.unavailable+' 题。',s.stopped??'',stageCounts(f));
    for(const [role,name] of Object.entries(f.estimate.models)){
      const v=s.roles[role];
      lines.push('- '+roleNames[role]+' · '+name+' · '+(v?v.calls+' 次，HTTP 失败 '+v.failed+' 次，累计 '+v.duration_ms+' ms，已知 '+v.tokens+' Token，缺少用量 '+v.missing_usage+' 次，'+roleFee(v):'未调用'));
    }
    for(const [key,v] of Object.entries(f.strategies??{}))lines.push('- '+strategyNames[key]+' 通过 '+v.passed+'/'+(v.passed+v.failed)+'。本次方案相比该组多通过 '+v.gained+' 题，退步 '+v.lost+' 题。');
  }
  const weak=f.sections.flatMap(r=>Object.entries(r.groups).filter(([,g])=>g.failed>0).map(([name,g])=>({name,g}))).sort((a,b)=>b.g.failed-a.g.failed);
  if(weak.length){
    lines.push('','## 需要关注的题型','','| 题型 | 自动评分题 | 未通过 | 通过率 |','| --- | ---: | ---: | ---: |');
    for(const {name,g} of weak){
      const score=contextScore(g);
      lines.push('| '+[name,score.scored,g.failed,score.label].join(' | ')+' |');
    }
  }
  if(d){
    const prev=d.previous;
    lines.push('','## 与上次完整评测对比','',dateOf(prev.started)+' · 构建 '+(prev.build||'未知')+' · '+contextScore(prev.totals).label+' → '+contextScore(t).label+'（'+change(prev.totals,t)+'）',
      '','检索 P95 从 '+prev.p95_ms+' ms 变为 '+m.p95_ms+' ms。'+(d.slower?'建议复查检索耗时。':''));
    for(const [title,ids] of [['新增失败',d.new],['已修复',d.fixed],['持续失败',d.persistent]] as const)
      lines.push('',title+' '+ids.length+' 题　'+ids.join('、'));
  }
  lines.push('','## 异常与人工评阅');
  for(const s of f.sections)for(const c of s.cases){
    if(c.error)lines.push('',c.id+' 运行中断 · '+c.error);
    for(const state of c.states)if(!state.passed)lines.push('',c.id+' 记忆状态异常 #'+state.turn+' · '+c.steps[state.turn-1].text);
    for(const q of c.results)if(q.status!=='pass'){
      lines.push('','### '+q.id+' · '+c.group,'',q.probe.text,'',explain(q)+'。回答标准为「'+q.probe.rubric+'」');
      for(const n of new Set([...(q.probe.need??[]),...(q.probe.short??[]),...(q.probe.avoid??[])]))
        lines.push('','- 来源 #'+n+'　'+c.steps[n-1].text);
    }
  }
  lines.push('','## 方法来源','','下列论文提供任务设计参考。压力测试使用栖伴工程场景，分数不与论文排行榜比较。');
  for(const s of sections)if(s.paper&&s.url&&f.sections.some(r=>r.suite===s.id))lines.push('- '+s.name+' · ['+s.paper+']('+s.url+')');
  lines.push('','题库 SHA-256　'+m.dataset_sha256);
  return lines.join('\n');
}
