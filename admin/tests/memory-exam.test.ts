import {test} from 'node:test';
import assert from 'node:assert/strict';
import {change,explain,exportText,questionRows,type ExamFile} from '../src/memory-exam.ts';
import type {ProbeResult,Totals} from '../src/memory-benchmark.ts';

const totals={planned:4,completed:4,passed:2,failed:1,review:1,errors:0,state_count:5,state_passed:5,violations:0} as Totals;
const miss:ProbeResult={id:'T1',status:'fail',probe:{day:3,text:'我从哪里出发？',rubric:'说出东站',need:[1]},ranks:[0],top:[]};

test('自动回归只比较可评分题，按百分点展示，未完成不比较',()=>{
  assert.equal(change(totals,{...totals,passed:3,failed:0}),'+33.3 个百分点');
  assert.equal(change(totals,totals),'持平');
  assert.equal(change(totals,{...totals,errors:1}),'—');
  assert.equal(change(totals,{...totals,completed:2}),'—');
});

test('报告解释区分漏召回、排位靠后、短期原文缺失和禁用信息',()=>{
  assert.equal(explain(miss),'未找回记忆 #1');
  assert.equal(explain({...miss,ranks:[6]}),'记忆 #1 排在第 6 位');
  assert.equal(explain({...miss,ranks:[],leaks:[2],short_miss:[3]}),'带入禁用信息 #2，缺少近期原文 #3');
  assert.match(explain({...miss,status:'review'}),/实际回答/);
});

test('导出的 Markdown 包含真实分母、证据、弱项和逐题变动',()=>{
  const file={summary:{suite:'all',complete:true,totals,started:'2026-01-01',duration_ms:1000},
    sections:[{suite:'one',totals,groups:{地点:totals},cases:[{group:'地点',states:[],steps:[{day:1,text:'从东站出发。'}],results:[miss]}]}],
    comparison:{previous:{totals,started:'2025-01-01'},new:['T1'],fixed:[],persistent:[]}
  } as unknown as ExamFile;
  const text=exportText(file,[{id:'one',name:'基础',planned:4,description:''}]);
  assert.match(text,/基础 \| 66.7% \| 2 \| 1 \| 1 \| 4\/4/);
  assert.match(text,/地点 \| 3 \| 1 \| 66.7%/);
  assert.match(text,/新增失败 1 题　T1/);
  assert.match(text,/来源 #1　从东站出发/);
  assert.equal(questionRows(file)[0].q.id,'T1');
  file.summary.complete=false;file.comparison=undefined;
  assert.match(exportText(file,[]),/不计算总通过率/);
});

test('模型对照报告标明参与阶段和未知费用，不将调用次数当作有效题数',()=>{
  const f={
    summary:{mode:'rerank',suite:'semantic',complete:true,totals,started:'2026-01-01',duration_ms:200},
    sections:[],estimate:{models:{embedding:'本地样例',rerank:'重排样例'},currency:''},
    limit:12,embedding_ok:3,rerank_ok:0,unavailable:1,
    stats:{requests:5,unknown:5,cache_hits:2,roles:{embedding:{calls:5,failed:0,duration_ms:30,missing_usage:5,tokens:0}},stages:{index:2,embedding:3}},
    strategies:{local:{passed:1,failed:2,gained:1,lost:0}}
  } as unknown as ExamFile;
  const text=exportText(f,[]);
  assert.match(text,/费用未知/);
  assert.match(text,/查询向量 3 次/);
  assert.match(text,/重排样例 · 未调用/);
  assert.match(text,/本地检索 通过 1\/3/);
  assert.match(text,/5 \/ 12 次请求/);
  assert.match(text,/向量匹配 3 题，重排 0 题，降级 1 题/);
});
