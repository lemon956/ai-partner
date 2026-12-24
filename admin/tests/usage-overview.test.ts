import {test} from 'node:test';
import assert from 'node:assert/strict';
import type {UsageGroup} from '../../shared/usage.ts';
import {usageOverview,money} from '../../shared/usage-overview.ts';

const unknown:UsageGroup={key:'chat',currency:'',requests:699,failed:75,unknown_tokens:172,unknown_cost:699,input_tokens:900000,output_tokens:79976,cached_tokens:220,total_tokens:979976,estimated_cost:0};
const known:UsageGroup={key:'chat',currency:'CNY',requests:13,failed:0,unknown_tokens:3,unknown_cost:0,input_tokens:21000,output_tokens:671,cached_tokens:0,total_tokens:21671,estimated_cost:.27237};

test('同一个模型的已知费用和缺失费用归到同一行',()=>{
 const {total,rows}=usageOverview([unknown,known],[unknown,known]);
 assert.equal(rows.length,1);
 assert.deepEqual(rows[0],{...total,key:'chat'});
 assert.equal(total.requests,712);
 assert.equal(total.failed,75);
 assert.equal(total.withCost,13);
 assert.equal(total.withTokens,537);
 assert.equal(total.tokens,1001647);
 assert.deepEqual([...total.amounts],[['CNY',.27237]]);
 assert.equal(money(.27237,'CNY'),'¥0.2724');
 assert.equal(money(.27237,'CNY',true),'¥0.27237');
});

test('多个币种分开展示，零费用和没有金额分开，合计不受表格行数上限影响',()=>{
 const usd={...known,currency:'USD',estimated_cost:0};
 const missing={...known,unknown_cost:13,estimated_cost:0};
 const {total,rows}=usageOverview([usd,unknown,known],[missing]);
 assert.deepEqual([...total.amounts],[['USD',0],['CNY',.27237]]);
 assert.equal(total.withCost,26);
 assert.equal(rows[0].amounts.size,0);
 assert.equal(money(0,'USD'),'US$0.00');
 assert.equal(money(.000002,'USD'),'US$0.000002');
 assert.equal(usageOverview([],[]).total.requests,0);
});

test('按天倒序，其他维度按调用量排序',()=>{
 const data=[{...unknown,key:'2026-03-17'},{...known,key:'2026-03-18'}];
 assert.equal(usageOverview([],data,true).rows[0].key,'2026-03-18');
 assert.equal(usageOverview([],data).rows[0].key,'2026-03-17');
});
