import {test} from 'node:test';
import assert from 'node:assert/strict';
import {presets,stats,sameScenario,step,type Report} from '../src/memory-lab.ts';

test('内置场景都包含跨会话检查，且答案不在对应的提问中',()=>{
  for(const s of presets){
    assert.ok(s.steps.some(t=>t.fresh&&(t.expected||t.forbidden)),s.name);
    for(const [i,t] of s.steps.entries()){
      assert.ok(t.day>=(s.steps[i-1]?.day??0));
      if(t.expected)assert.ok(!t.text.includes(t.expected));
    }
  }
});
test('前五命中只计已执行的正例，未执行、观察和中断不冒充通过',()=>{
  const r={input:{mode:'mock',steps:[step(),step('a',1,{expected:'A'}),step('b',2,{expected:'B'}),step('c',3,{forbidden:'Z'}),step('d',4,{expected:'D'})]},
    turns:[{status:'unchecked'},{status:'pass',rank:1},{status:'pass',rank:6},{status:'fail'},{status:'error'}],usage:[]} as Report;
  assert.deepEqual(stats(r),{checked:3,passed:2,hits:1,targets:2,errors:1,tokens:'0',cost:'免费'});
  const b=structuredClone(r);
  b.input.mode='mixed';
  assert.ok(sameScenario(r,b));
  b.input.steps[1].expected='other';
  assert.ok(!sameScenario(r,b));
});
test('缺报用量和单价标记未知，保留不同货币',()=>{
  const r={input:{mode:'full'},turns:[],usage:[{total_tokens:100,currency:'USD',estimated_cost:.003},{total_tokens:55,currency:'CNY',estimated_cost:.1},{total_tokens:null,estimated_cost:null}]} as Report;
  assert.equal(stats(r).tokens,'155 + 未知');
  assert.equal(stats(r).cost,'USD 0.003 + CNY 0.1 + 未知');
  r.usage=[];
  assert.equal(stats(r).tokens,'未知');
  assert.equal(stats(r).cost,'未知');
});
