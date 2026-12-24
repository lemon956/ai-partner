import {test} from 'node:test';
import assert from 'node:assert/strict';
import {billingOptions,ownBillingRefs,sameBillingRefs} from '../src/billing-credentials.ts';
import type {BillingSource,ModelEndpoint} from '../../shared/contracts.ts';

function endpoint(id:string,billing:BillingSource):ModelEndpoint {
 return {id,name:id,adapter:'compatible',enabled:true,base_url:'https://ark.cn-beijing.volces.com/api/v3',api_key_env:'PARTNER_MODEL_TEST',billing};
}

test('只列出同平台且 AK 和 SK 都已配置的凭据，每组显示一次',()=>{
 const pair={provider:'ark',...ownBillingRefs('main','ark')};
 const services=[endpoint('other',{...pair,quota:true}),endpoint('main',pair),endpoint('partial',{...pair,key_ref:'PARTNER_BILLING_EMPTY'}),endpoint('single',{provider:'ark',key_ref:'PARTNER_BILLING_ONLY'}),endpoint('elsewhere',{provider:'gcp',key_ref:'PARTNER_BILLING_DIFFERENT'})];
 const choices=billingOptions(services,'ark',ref=>ref!=='PARTNER_BILLING_EMPTY');
 assert.deepEqual(choices.map(v=>v.id),['main']);
 assert.ok(sameBillingRefs(services[0].billing,pair));
 assert.ok(!sameBillingRefs(services[2].billing,pair));
 assert.deepEqual(billingOptions(services,'ark',()=>false),[]);
});
test('单独配置使用独立引用，保留推理密钥隔离',()=>{
 assert.notEqual(ownBillingRefs('a-b','ark').access_ref,ownBillingRefs('a_b','ark').access_ref);
 const gcp={provider:'gcp',...ownBillingRefs('service','gcp')};
 assert.equal(gcp.access_ref,undefined);
 assert.equal(billingOptions([endpoint('service',gcp)],'gcp',()=>true).length,1);
 assert.ok(!sameBillingRefs({...gcp,provider:'openai'},gcp));
});
