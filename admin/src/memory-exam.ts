import {decisionText} from './memory-decisions.ts';
import {contextScore, type BenchReport, type Totals, type ProbeResult} from './memory-benchmark.ts';

// 旧报告保留原来的标识，仅供查阅，不能用于创建任务。
type RecordedMode='full'|'offline'|'mock'|'mixed'|'vector'|'rerank';
export function reportLabel(mode?:RecordedMode){
  if(mode==='full')return '端到端评测';
  const previous={offline:'离线',mock:'模拟',mixed:'混合',vector:'向量',rerank:'重排'};
  return '旧版报告 · '+(previous[mode??'offline']??'历史评测');
}
export const roleNames:Record<string,string>={router_classifier:'路由决策',information:'信息提取',memory:'记忆',summary:'摘要',embedding:'向量',rerank:'重排',chat:'回答'};
export const stageNames:Record<string,string>={judge:'AI 评分',intent:'信息提取与意图判断',extract:'记忆整理',summary:'摘要',rewrite:'语义深度理解',rewrite_vector:'补充查询向量',index:'正文索引',enhanced_vector:'增强语义索引',context_vector:'场景索引',constraint_vector:'约束索引',support_vector:'陪伴索引',event_vector:'事件索引',embedding:'查询向量',rerank:'重排',chat:'生成回答',control:'旧版对照回答'};
export interface Estimate {
  history_turns?:number;judges?:number;
  count:number;requests:number;by_role:Record<string,number>;models:Record<string,string>;cost:number|null;currency:string;quote:string;
}
export type ExamParams={mode:'full';judge:boolean;sample:number;quote:string;confirm:boolean;limit:number;budget:number};
export interface ExamSection {
  id:string;name:string;planned:number;description:string;paper?:string;url?:string;
}
export interface ExamTask {
  requests?:number;stage?:string;model?:string;
  mode?:RecordedMode;id:string;suite:string;section:string;status:'running'|'done'|'cancelled'|'failed';
  completed:number;planned:number;error?:string;
}
export interface ExamSummary {
  degraded?:boolean;mode?:RecordedMode;id:string;suite:string;protocol:string;started:string;dataset_sha256:string;build:string;
  duration_ms:number;p95_ms:number;totals:Totals;complete:boolean;
}
export interface ExamIndex {sections:ExamSection[];history:ExamSummary[];task:ExamTask|null;protocol:string}
export interface ExamFile {
  summary:ExamSummary;sections:BenchReport[];
  embedding_ok?:number;rerank_ok?:number;unavailable?:number;estimate?:Estimate;limit?:number;budget?:number;
  stats?:{costs?:Record<string,number>;stage_ms?:Record<string,number>;stages?:Record<string,number>;requests:number;cost:number;cache_hits:number;unknown:number;estimated:number;stopped?:string;roles:Record<string,{models?:Record<string,number>;costs?:Record<string,number>;calls:number;failed:number;duration_ms:number;tokens:number;missing_usage:number;cost?:number;currency?:string;estimated?:number;unknown?:number}>};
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
const stateNames:Record<string,string>={
  active:'生效',obsolete:'由新记录取代',superseded:'已被取代',forgotten:'彻底遗忘',skip:'不写入',quiet:'不主动提及',
  personal:'个人共享',relationship:'仅当前关系',companion:'单个机器人',session:'当前会话',normal:'正常使用',
  agreement:'约定',preference:'偏好',event:'事件',episode:'共同经历',fact:'事实',goal:'目标',constraint:'约束'
};
export function describeState(v:{expected:string;observed:string[]}){
  const expected=stateNames[v.expected]??v.expected;
  const observed=v.observed.map(value=>value.split('/').map(k=>stateNames[k]??k).filter(Boolean).join(' · '));
  return '预期'+expected+'。'+(observed.length?'实际记录为'+observed.join('、')+'。请核对来源轮次、状态和适用范围。':'未匹配到预期内容，可能未写入或已改写。');
}

// 把题库内的逐题结果整理成一致的行结构，供筛选、对照和导出共用。
export function questionRows(f:ExamFile){
  return f.sections.flatMap(s=>s.cases.flatMap(c=>c.results.map(q=>({suite:s.suite,c,q}))));
}
// 根据失败类型生成可操作的检查方向，区分未召回、错误引用和状态更新等问题。
export function explain(q:ProbeResult){
  if(q.status==='review')return q.judgment?.answer==='pass'?'AI 评分通过':q.judgment?.answer==='fail'?'AI 评分未通过':'不计上下文分';
  const reasons:string[]=[];
  q.ranks?.forEach((rank,i)=>{
    const n=q.probe.need?.[i];
    if(!rank)reasons.push('未核实证据 #'+n);
    else if(rank>5)reasons.push('记忆 #'+n+' 排在第 '+rank+' 位');
  });
  if(q.leaks?.length)reasons.push('带入禁用信息 #'+q.leaks.join('、#'));
  if(q.short_miss?.length)reasons.push('缺少近期原文 #'+q.short_miss.join('、#'));
  return reasons.join('，')||(q.status==='pass'?'通过':'未通过');
}
// 老报告只有逐次用量和用途汇总。优先读取新报告的实际模型，避免把路由名称误当成模型。
export function actualModels(f:ExamFile,role:string,fallback:string){
  const r=f.stats?.roles[role];
  if(!r?.calls)return fallback;
  const counts={...r.models};
  if(!r.models)for(const section of f.sections)for(const v of section.usage??[]){
    if(v.purpose!==role||!v.model)continue;
    const key=[v.model_id,v.model].filter(Boolean).join(' · ');
    counts[key]=(counts[key]??0)+1;
  }
  const rows=Object.entries(counts);
  return rows.map(([name,n])=>name+(rows.length>1?' × '+n:'')).join('、')||fallback;
}
function currencyText(costs:Record<string,number>){
  return Object.entries(costs).map(([unit,sum])=>sum.toFixed(5)+' '+unit).join(' / ');
}
export function roleFee(r?:{costs?:Record<string,number>;cost?:number;currency?:string;estimated?:number;unknown?:number}){
  if(!r)return '—';
  const known=currencyText(r.costs??(r.currency&&r.cost!==undefined?{[r.currency]:r.cost}:{}));
  return (known||'未知')+(r.unknown?'（缺 '+r.unknown+' 次）':r.estimated?'（含估计）':'');
}
export function stageRows(f:ExamFile){
  return Object.entries(f.stats?.stages??{}).map(([key,count])=>({
    key,name:stageNames[key]??roleNames[key]??key,count,ms:f.stats?.stage_ms?.[key]
  })).sort((a,b)=>(b.ms??0)-(a.ms??0)||b.count-a.count);
}
export function stageCounts(f:ExamFile){
  return stageRows(f).map(v=>v.name+' '+v.count+' 次'+(v.ms===undefined?'':' · '+(v.ms/1000).toFixed(2)+' s')).join('　');
}
export function feeLabel(f:ExamFile){
  const s=f.stats;
  if(!s?.requests)return '无外部请求';
  const costs={...s.costs};
  // 预估可能因某个未调用的备用模型缺少报价而没有币种。旧报告从已发生的调用还原。
  if(!s.costs){
    const usage=f.sections.flatMap(section=>section.usage??[]).filter(v=>v.currency&&v.estimated_cost!=null);
    if(usage.length===s.requests-s.unknown){
      for(const v of usage)costs[v.currency]=(costs[v.currency]??0)+v.estimated_cost!;
    }else for(const v of Object.values(s.roles)){
      if(v.currency&&v.cost!==undefined)costs[v.currency]=(costs[v.currency]??0)+v.cost;
    }
  }
  const known=currencyText(costs);
  return (known?'估算 '+known:'暂无费用数据')+(s.unknown?' · '+s.unknown+' 次费用未知':'')+(s.estimated?'（含 '+s.estimated+' 次保守估计）':'');
}
export function judgmentText(j:NonNullable<ProbeResult['judgment']>){
  const status={pass:'通过',fail:'未通过',na:'不适用'};
  if(!j.write || !j.recall)return 'AI 回答评分 · '+status[j.answer]+'。'+j.reason;
  return '旧版 AI 评分 · 写入'+status[j.write]+'，召回'+status[j.recall]+'，回答'+status[j.answer]+'。'+j.reason;
}
export function judgmentStats(f:ExamFile){
  const items=questionRows(f).flatMap(({q})=>q.judgment?[q.judgment]:[]);
  if(!items.length)return '';
  if(!items.some(j=>j.write||j.recall)){
    const rated=items.filter(j=>j.answer!=='na');
    return rated.length?'回答通过 '+rated.filter(j=>j.answer==='pass').length+' / '+rated.length:'回答无适用题';
  }
  const axes={write:'写入',recall:'召回',answer:'回答'};
  return (Object.keys(axes) as (keyof typeof axes)[]).map(k=>{
    const scored=items.filter(v=>v[k]&&v[k]!=='na');
    return axes[k]+' '+(scored.length?scored.filter(v=>v[k]==='pass').length+' / '+scored.length:'不适用');
  }).join('　');
}
// 导出的说明与网页报告使用同一份结果，便于离线查看统计和失败记录。
export function exportText(f:ExamFile,sections:ExamSection[]){
  const m=f.summary,t=m.totals,d=f.comparison;
  const lines=[
    '# 栖伴记忆评测 · '+titleOf(sections,m.suite),'',
    dateOf(m.started)+' · '+m.protocol+' · 构建 '+(m.build||'未知'),
    '',reportLabel(m.mode)+' · '+feeLabel(f)+'。规则评分检查上下文证据，AI 回答评分单独统计。',
    ...(m.degraded?['','部分模型未成功参与，本次不作为回归基准。']:[]),
    '','每个提问计一次。同一段历史有多种问法，部分题目使用相同模板。无上下文判定条件的题目不参与分母，统计结果仅用于项目内对比。',
    '',m.complete?'**上下文通过率 '+contextScore(t).label+'**':'**评测不完整，不计算总通过率。**',
    '','完成 '+t.completed+'/'+t.planned+' 题，通过 '+t.passed+'，未通过 '+t.failed+'，不计上下文分 '+t.review+'。',
    '','存储状态通过 '+t.state_passed+'/'+t.state_count+'，出现禁用信息 '+t.violations+' 题。检索 P95 为 '+m.p95_ms+' ms，耗时 '+(m.duration_ms/1000).toFixed(1)+' 秒。',
    '','| 题库 | 通过率 | 通过 | 未通过 | 不计上下文分 | 完成 |','| --- | ---: | ---: | ---: | ---: | ---: |'
  ];
  for(const s of f.sections){
    const v=s.totals;
    lines.push('| '+[titleOf(sections,s.suite),contextScore(v).label,v.passed,v.failed,v.review,v.completed+'/'+v.planned].join(' | ')+' |');
  }
  if(judgmentStats(f))lines.push('','AI 评阅　'+judgmentStats(f));
  if(f.stats&&f.estimate){
    const s=f.stats;
    lines.push('','## 模型用量与费用','',s.requests+' / '+f.limit+' 次请求，缓存复用 '+s.cache_hits+' 次。向量匹配 '+f.embedding_ok+' 题，重排 '+f.rerank_ok+' 题，降级 '+f.unavailable+' 题。',s.stopped??'',stageCounts(f));
    for(const role of new Set([...Object.keys(f.estimate.models),...Object.keys(s.roles)])){
      const name=f.estimate.models[role]??role;
      const v=s.roles[role];
      lines.push('- '+(roleNames[role]??role)+' · '+actualModels(f,role,name)+' · '+(v?v.calls+' 次，HTTP 失败 '+v.failed+' 次，累计 '+v.duration_ms+' ms，已知 '+v.tokens+' Token，缺少用量 '+v.missing_usage+' 次，'+roleFee(v):'未调用'));
    }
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
  lines.push('','## 异常与回答详情');
  for(const s of f.sections)for(const c of s.cases){
    for(const reason of c.summary_errors??[])lines.push('',c.id+' '+reason);
    if(c.decisions?.length){
      lines.push('','### '+c.id+' · 逐条处理');
      c.steps.forEach((s,i)=>{
        const text=decisionText(c.decisions,i+1);
        if(text)lines.push('- #'+(i+1)+' '+s.text+'　'+text);
      });
    }
    if(c.error)lines.push('',c.id+' 运行中断 · '+c.error);
    if(c.judge_error)lines.push('',c.id+' '+c.judge_error);
    for(const q of c.results){
      if(q.judgment)lines.push('',q.id+' '+judgmentText(q.judgment));
      if(q.merged?.length)lines.push('',q.id+' 合并证据 #'+q.merged.join('、#'));
    }
    for(const state of c.states)if(!state.passed)lines.push('',c.id+' 记忆与预期不符 #'+state.turn+' · '+c.steps[state.turn-1].text+' · '+describeState(state));
    for(const q of c.results)if(q.status!=='pass'){
      lines.push('','### '+q.id+' · '+c.group,'',q.probe.text,'',explain(q)+'。回答标准为「'+q.probe.rubric+'」');
      if(q.reply)lines.push('','实际回答　'+q.reply);
      for(const n of new Set([...(q.probe.need??[]),...(q.probe.short??[]),...(q.probe.avoid??[])]))
        lines.push('','- 来源 #'+n+'　'+c.steps[n-1].text);
    }
  }
  lines.push('','## 方法来源','','下列论文提供任务设计参考。压力测试使用栖伴工程场景，分数不与论文排行榜比较。');
  for(const s of sections)if(s.paper&&s.url&&f.sections.some(r=>r.suite===s.id))lines.push('- '+s.name+' · ['+s.paper+']('+s.url+')');
  lines.push('','题库 SHA-256　'+m.dataset_sha256);
  return lines.join('\n');
}
