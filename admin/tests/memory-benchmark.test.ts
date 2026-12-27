import {test} from 'node:test';
import assert from 'node:assert/strict';
import {scoreGroups,type BenchReport,type Totals,contextScore,unscoredCount,questionCount,suiteCases,type Catalog,type Suite,pct,retrievalSummary,type ProbeResult} from '../src/memory-benchmark.ts';

test('上下文通过率排除无判定条件的题目、不完整报告与空分母',()=>{
  const base={passed:9,failed:3,review:3,planned:15,completed:15,errors:0};
  assert.deepEqual(contextScore(base),{complete:true,scored:12,passed:9,fraction:.75,label:'75.0%'});
  assert.equal(contextScore({...base,errors:1}).label,'—');
  assert.equal(contextScore({...base,planned:18}).fraction,null);
  assert.equal(contextScore({...base,review:0}).complete,false);
  assert.equal(contextScore({...base,passed:0,failed:12}).label,'0.0%');
  assert.deepEqual(contextScore({...base,passed:0,failed:0,review:15}),{complete:true,scored:0,passed:0,fraction:null,label:'—'});
});

test('按服务器定义的顺序组合原版和补充题，区分禁止召回、短期和无上下文判定条件的题目',()=>{
  const common={protocol:'version',dataset_sha256:'hash'};
  const s:Suite={...common,id:'test',title:'test',focus:'test',case_ids:['H01','A01']};
  const probe=sample('test').probe;
  const item={title:'test',group:'test',steps:[],probes:[{...probe,unknown:true}]};
  const bank:Catalog={...common,suites:[s],cases:[{...item,id:'A01'},{...item,id:'A02'}],
    supplement:[{...item,id:'H01',probes:[{...probe,avoid:[1],unknown:true},{...probe,need:[2]},{...probe,short:[3]}]}]};
  const rows=suiteCases(bank,s);
  assert.deepEqual(rows.map(c=>c.id),s.case_ids);
  assert.equal(questionCount(rows),4);
  assert.equal(unscoredCount(rows),1);
  assert.throws(()=>suiteCases(bank,{...s,case_ids:['bogus']}),/缺少场景/);
});

test('同一段历史按问法分组，图表和筛选使用相同的题目，未完成时不推算分母',()=>{
  const indirect=sample('indirect'),direct=sample('direct');
  indirect.status='fail';indirect.probe.challenge=true;direct.status='pass';
  const totals={completed:2,planned:2,errors:0,passed:1,failed:1,review:0} as Totals;
  const cases:BenchReport['cases']=[{id:'H01',title:'住宿',steps:[],group:'条件偏好',results:[indirect,direct],states:[]}];
  const data={suite:'locomo-plus',totals,groups:{条件偏好:totals},cases};
  const groups=scoreGroups(data);
  assert.deepEqual(groups.map(g=>[g.name,g.score.label,g.rows[0].results[0].id]),[['直接问','100.0%','direct'],['换场景问','0.0%','indirect']]);
  assert.equal(cases[0].results.length,2);
  totals.planned=4;
  assert.equal(scoreGroups(data)[0].score.label,'—');
});

function sample(id:string):ProbeResult{
  return {id,probe:{day:1,text:'记得吗',rubric:'材料不足时不猜测'},status:'review',top:[]};
}

test('没有证据题和模拟运行不会得到满分或虚构的回答',()=>{
  assert.equal(pct(0,0),'—');
  assert.equal(pct(0,2),'0.0%');
  assert.equal(pct(58,63),'92.1%');
});

test('检索 P95 使用最近秩，区分无索引和服务异常',()=>{
  const rows=Array.from({length:20},(_,i):ProbeResult=>({
    ...sample(String(i)),trace:{strategy:'adaptive',lanes:{},dropped:{},duration_ms:20-i,merged:0,delivered:0,
    embedding:i===0?'no_index':'ok',rerank:i===1?'unavailable':'too_few'}
  }));
  assert.deepEqual(retrievalSummary(rows),{p95:19,degraded:1,unindexed:1});
  assert.deepEqual(retrievalSummary([sample('empty')]),{p95:null,degraded:0,unindexed:0});
});
