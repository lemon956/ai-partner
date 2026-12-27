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
  assert.equal(explain(miss),'未核实证据 #1');
  assert.equal(explain({...miss,ranks:[6]}),'记忆 #1 排在第 6 位');
  assert.equal(explain({...miss,ranks:[],leaks:[2],short_miss:[3]}),'带入禁用信息 #2，缺少近期原文 #3');
  assert.equal(explain({...miss,status:'review'}),'不计上下文分');
  assert.equal(explain({...miss,status:'review',judgment:{answer:'fail',reason:'遗漏'}}),'AI 评分未通过');
});

test('导出的 Markdown 包含真实分母、证据、弱项和逐题变动',()=>{
  const file={summary:{suite:'all',complete:true,totals,started:'2026-01-01',duration_ms:1000},
    sections:[{suite:'one',totals,groups:{地点:totals},cases:[{id:'CASE',group:'地点',decisions:[{id:'I2',turn:1,status:'applied',attempts:2},{id:'I3',turn:1,status:'deferred',attempts:1}],states:[],steps:[{day:1,text:'从东站出发。'}],results:[miss]}]}],
    comparison:{previous:{totals,started:'2025-01-01'},new:['T1'],fixed:[],persistent:[]}
  } as unknown as ExamFile;
  const text=exportText(file,[{id:'one',name:'基础',planned:4,description:''}]);
  assert.match(text,/基础 \| 66.7% \| 2 \| 1 \| 1 \| 4\/4/);
  assert.match(text,/地点 \| 3 \| 1 \| 66.7%/);
  assert.match(text,/新增失败 1 题　T1/);
  assert.match(text,/来源 #1　从东站出发/);
  assert.match(text,/I2 已写入（补充处理） · I3 把握不足，等下一批/);
  assert.equal(questionRows(file)[0].q.id,'T1');
  file.summary.complete=false;file.comparison=undefined;
  assert.match(exportText(file,[]),/不计算总通过率/);
});

test('端到端报告标明参与阶段和未知费用，不将调用次数当作有效题数',()=>{
  const f={
    summary:{mode:'full',suite:'semantic',complete:true,totals,started:'2026-01-01',duration_ms:200},
    sections:[],estimate:{models:{embedding:'本地样例',rerank:'重排样例'},currency:''},
    limit:12,embedding_ok:3,rerank_ok:0,unavailable:1,
    stats:{requests:5,unknown:5,cache_hits:2,roles:{embedding:{calls:5,failed:0,duration_ms:30,missing_usage:5,tokens:0}},stages:{index:2,embedding:3}},
    strategies:{local:{passed:1,failed:2,gained:1,lost:0}}
  } as unknown as ExamFile;
  const text=exportText(f,[]);
  assert.match(text,/费用未知/);
  assert.match(text,/查询向量 3 次/);
  assert.match(text,/重排样例 · 未调用/);
  assert.match(text,/端到端评测/);
  assert.doesNotMatch(text,/本地检索|同题对照/);
  assert.match(text,/5 \/ 12 次请求/);
  assert.match(text,/向量匹配 3 题，重排 0 题，降级 1 题/);
});

test('历史预估缺报价时按实际用途恢复币种和费用，并显示实际模型',()=>{
  const f={
    summary:{mode:'full',suite:'all',complete:true,totals,started:'2026-01-01',duration_ms:182134},
    sections:[{suite:'all',cases:[],groups:{},totals,usage:[{model_id:'实际模型',model:'m',purpose:'memory'}]}],
    estimate:{currency:'',models:{memory:'全局路由',chat:'聊天'}},
    stats:{requests:205,unknown:0,estimated:0,roles:{
      memory:{calls:96,cost:.06948,currency:'CNY'},chat:{calls:32,cost:.02139336,currency:'CNY'}
    },stages:{intent:66,extract:27},stage_ms:{intent:12500,extract:30700}}
  } as unknown as ExamFile;
  const text=exportText(f,[]);
  assert.match(text,/估算 0.09087 CNY/);
  assert.match(text,/实际模型 · m/);
  assert.match(text,/信息提取与意图判断 66 次 · 12.50 s/);
  assert.match(text,/记忆整理 27 次 · 30.70 s/);
  f.stats!.costs={CNY:.05,USD:.03};
  f.stats!.unknown=2;
  const mixed=exportText(f,[]);
  assert.match(mixed,/0.05000 CNY \/ 0.03000 USD · 2 次费用未知/);
  assert.doesNotMatch(mixed,/0.08000/);
});

test('语义分项不覆盖规则核验结果，不适用项排除在分母外',()=>{
  const result={...miss,judgment:{write:'pass',recall:'na',answer:'pass',reason:'同义改写'}};
  const f={summary:{suite:'all',complete:true,totals,started:'2026-01-01',duration_ms:500},
    sections:[{suite:'one',totals,groups:{},cases:[{group:'地点',states:[],steps:[{text:'从东站出发。'}],results:[result]}]}]
  } as unknown as ExamFile;
  const text=exportText(f,[]);
  assert.match(text,/写入 1 \/ 1　召回 不适用　回答 1 \/ 1/);
  assert.match(text,/未核实证据 #1/);
  assert.match(text,/同义改写/);
});

test('新版回答评分仅统计有效答案，保留规则未命中的结果',()=>{
  const results=[
    {...miss,judgment:{answer:'pass',reason:'等价表述'}},
    {...miss,id:'T2',judgment:{answer:'na',reason:'标准不足'}},
  ];
  const f={summary:{suite:'all',complete:true,totals,started:'2026-01-01',duration_ms:500},
    sections:[{suite:'one',totals,groups:{},cases:[{group:'地点',states:[],steps:[{text:'从东站出发。'}],results}]}]
  } as unknown as ExamFile;
  const text=exportText(f,[]);
  assert.match(text,/回答通过 1 \/ 1/);
  assert.match(text,/AI 回答评分 · 通过。等价表述/);
  assert.doesNotMatch(text,/旧版 AI 评分|写入通过|召回通过/);
  assert.equal(questionRows(f)[0].q.status,'fail');
});

test('读取含旧版对照的历史报告时，只导出实际回答并保留当时的用量',()=>{
  const f={
    summary:{mode:'full',suite:'all',complete:true,totals,started:'2026-01-01',duration_ms:200},
    sections:[{suite:'one',totals,groups:{},cases:[{group:'地点',states:[],steps:[{text:'从东站出发。'}],
      results:[{...miss,reply:'实际出发地点为东站',control:'旧版答案内容'}]}]}],
    estimate:{models:{chat:'测试模型'},currency:''},limit:12,
    stats:{requests:2,unknown:2,roles:{chat:{calls:2,failed:0,duration_ms:30,missing_usage:2,tokens:0}},stages:{chat:1,control:1}}
  } as unknown as ExamFile;
  const text=exportText(f,[]);
  assert.match(text,/实际回答　实际出发地点为东站/);
  assert.match(text,/2 \/ 12 次请求/);
  assert.doesNotMatch(text,/盲评|人工评阅|旧版答案内容/);
});
