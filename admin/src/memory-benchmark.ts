import type {Mode,Policy,Report,RetrievalTrace} from './memory-lab.ts';

export interface HistoryStep { day:number;text:string;marker?:string;fresh?:boolean }
export interface Probe {
  day:number;text:string;bot?:string;rubric:string;noise?:number;challenge?:boolean;unknown?:boolean;
  same?:boolean;need?:number[];avoid?:number[];short?:number[];
}
export interface CaseInfo { id:string;title:string;group:string;steps:HistoryStep[];probes:Probe[] }
export interface Suite {
  id:string;title:string;focus:string;paper?:string;venue?:string;url?:string;
  protocol:string;dataset_sha256:string;case_ids:string[];
}
export interface Catalog {protocol:string;dataset_sha256:string;cases:CaseInfo[];supplement:CaseInfo[];suites:Suite[]}
// 从题库目录提取所选范围内的场景，保留题号供跨次运行对应。
export function suiteCases(bank:Catalog,suite:Suite){
  const cases=new Map([...bank.cases,...bank.supplement].map(c=>[c.id,c]));
  return suite.case_ids.map(id=>{
    const scenario=cases.get(id);
    if(!scenario)throw new Error('题库缺少场景 '+id);
    return scenario;
  });
}
export const questionCount=(cases:CaseInfo[])=>cases.reduce((n,c)=>n+c.probes.length,0);
export const manualCount=(cases:CaseInfo[])=>cases.reduce((n,c)=>n+c.probes.filter(p=>!p.need?.length&&!p.short?.length&&!p.avoid?.length).length,0);
export interface ProbeResult {
  trace?:RetrievalTrace;
  variants?:Record<string,{status:string;duration_ms:number;embedding:string}>;
  id:string;probe:Probe;status:'pass'|'fail'|'review';ranks?:number[];leaks?:number[];short_miss?:number[];
  top:{content?:string;sources:number[]|null;scope:string;decision:string;confidence:number;decay:number}[];
  reply?:string;control?:string
}
type ScenarioResult=Omit<CaseInfo,'probes'>&{
  error?:string;states:{turn:number;expected:string;observed:string[];passed:boolean}[];results:ProbeResult[];
};
export interface Totals {
  planned:number;completed:number;passed:number;failed:number;review:number;errors:number;
  state_count:number;state_passed:number;positive:number;all_hits:number;recall_sum:number;
  relevant_at_5:number;visible_at_5:number;
  single:number;ndcg_sum:number;negative:number;violations:number;
}
export interface BenchReport {
  suite:string;case?:string;
  protocol:string;dataset_sha256:string;started:string;mode:Mode;retrieval:string;models:Record<string,string>;
  policy:Policy;usage:Report['usage'];cases:ScenarioResult[];groups:Record<string,Totals>;totals:Totals;
}
export const pct=(v:number,n:number)=>n?(100*v/n).toFixed(1)+'%':'—';
// Pass rate measures the context only. Store assertions, answers and missing
// runs have different units and must never inflate the number of passes.
export function contextScore(t:Pick<Totals,'planned'|'completed'|'errors'|'passed'|'failed'|'review'>){
  const scored=t.passed+t.failed;
  const complete=!t.errors&&t.planned===t.completed&&scored+t.review===t.completed;
  const fraction=complete&&scored?t.passed/scored:null;
  return {complete,scored,passed:t.passed,fraction,label:complete?pct(t.passed,scored):'—'};
}
export interface ScoreGroup {
  name:string;score:ReturnType<typeof contextScore>;rows:ScenarioResult[];
}

// Preference histories have paired direct and indirect probes. Show the
// wording effect instead of grouping them by the source of the fixture.
// 按评测类别汇总各项得分和样本数，供总览与图表重复使用。
export function scoreGroups(report:Pick<BenchReport,'suite'|'totals'|'groups'|'cases'>):ScoreGroup[]{
  if(report.suite==='locomo-plus'&&contextScore(report.totals).complete){
    return [false,true].map(indirect=>{
      const rows=report.cases.map(c=>({...c,results:c.results.filter(r=>!!r.probe.challenge===indirect)})).filter(c=>c.results.length);
      const probes=rows.flatMap(c=>c.results);
      const count=(status:ProbeResult['status'])=>probes.filter(r=>r.status===status).length;
      const score=contextScore({completed:probes.length,planned:probes.length,errors:0,passed:count('pass'),failed:count('fail'),review:count('review')});
      return {name:indirect?'换场景问':'直接问',score,rows};
    });
  }
  const names=new Set([...report.cases.map(c=>c.group),...Object.keys(report.groups)]);
  return [...names].map(name=>({name,rows:report.cases.filter(c=>c.group===name),score:contextScore(report.groups[name])}));
}

export type Arm='reply'|'control';
export type Grade='pass'|'fail'|'unclear';
export type Review={order:Arm[];grades:Partial<Record<Arm,Grade>>};
// 准备人工复核需要的对照组与记录，原始自动评测结果仍可单独查看。
export function prepareReview(rows:ProbeResult[],flip:()=>boolean){
  const result:Record<string,Review>={};
  for(const row of rows){
    if(row.reply) result[row.id]={order:!row.control?['reply']:flip()?['reply','control']:['control','reply'],grades:{}};
  }
  return result;
}
export function reviewStats(reviews:Record<string,Review>){
  let total=0,rated=0,paired=0,memory=0,control=0,unclear=0,standalone=0;
  for(const {order,grades} of Object.values(reviews)){
    for(const arm of order){total++;if(grades[arm])rated++;}
    if(order.length!==2){standalone++;continue;}
    if(!grades.reply||!grades.control)continue;
    if(grades.reply==='unclear'||grades.control==='unclear'){unclear++;continue;}
    paired++;
    if(grades.reply==='pass')memory++;
    if(grades.control==='pass')control++;
  }
  return {total,rated,paired,memory,control,unclear,standalone};
}

export function retrievalSummary(rows:ProbeResult[]){
  const traces=rows.flatMap(row=>row.trace?[row.trace]:[]);
  const sorted=traces.map(v=>v.duration_ms).sort((a,b)=>a-b);
  const p95=sorted.length?sorted[Math.ceil(.95*sorted.length)-1]:null;
  const degraded=traces.filter(v=>v.embedding==='unavailable'||v.rerank==='unavailable').length;
  const unindexed=traces.filter(v=>v.embedding==='no_index').length;
  return {p95,degraded,unindexed};
}
