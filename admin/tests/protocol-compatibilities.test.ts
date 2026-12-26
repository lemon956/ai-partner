import {test} from 'node:test';
import assert from 'node:assert/strict';
import {blankOperation,compatibleProtocols,makeOperation,selectOperationProtocol} from '../src/model-operations.ts';
import {projectCatalog} from '../src/catalog-draft.ts';
import type {ModelCatalog,ProtocolDefinition} from '../../shared/contracts.ts';
const driver={id:'generic.http_json',name:'JSON',driver:'generic.http_json',version:1,capabilities:['chat','stt'],invocations:['request_response'],transport:'http',framing:'json',model_field:'',paths:{chat:'/'},description:'',fields:[]} satisfies ProtocolDefinition;
// 新增模型操作时让用户明确选择协议，避免默认填入一个与实际服务不匹配的适配器。
test('new operations require an explicit protocol choice and never insert a provider resource',()=>{
 const op=blankOperation('stt','connection');assert.equal(op.protocol_adapter,'');assert.deepEqual(op.parameters,{});
 const custom={...driver,id:'custom.asr',defaults:{parameters:{resource_id:'chosen-by-config'},media:{sample_rate:44100,channels:2}}};const made=makeOperation('stt',custom,'connection');assert.equal(made.parameters.resource_id,'chosen-by-config');assert.equal(made.media?.sample_rate,44100);
});
test('changing a protocol preserves user resource IDs, routes, media and invocation for review',()=>{
 const old={...blankOperation('stt','connection'),protocol_adapter:'first',parameters:{resource_id:'my-custom-resource'},paths:{stt:'/proxy/path'},media:{container:'m4a',sample_rate:48000},execution:{timeout_seconds:86400}};
 const next=selectOperationProtocol(old,driver);assert.equal(next.protocol_adapter,driver.id);assert.deepEqual(next.parameters,old.parameters);assert.deepEqual(next.paths,old.paths);assert.deepEqual(next.media,old.media);assert.equal(next.invocation,old.invocation);assert.deepEqual(old.parameters,{resource_id:'my-custom-resource'});
});
test('custom compatibility can override fields/defaults without changing the builtin',()=>{
 const defs=compatibleProtocols([driver],[{id:'operator.json',name:'Operator',driver:driver.id,version:7,fields:[],defaults:{parameters:{extra:{account:'one'}}},paths:{chat:'/endpoint'}}]);assert.equal(defs.length,2);assert.equal(defs[1].version,7);assert.equal(defs[1].paths.chat,'/endpoint');assert.equal(driver.paths.chat,'/');assert.deepEqual(driver.fields,[]);
});
test('compatibility version and explicitly confirmed operation versions save atomically',()=>{
 const op={...blankOperation('chat','connection'),protocol_adapter:'company.chat'};
 const base={revision:1,endpoints:[],models:[{id:'model',name:'saved',operations:{chat:op}}],protocol_compatibilities:[{id:'company.chat',driver:driver.id,name:'Old',version:1}],bindings:{}} as unknown as ModelCatalog;
 const draft=structuredClone(base);draft.protocol_compatibilities![0].version=2;draft.models[0].operations!.chat.adapter_version=2;draft.models[0].name='unrelated pending edit';
 const projected=projectCatalog(base,draft,'protocols');assert.equal(projected.models[0].operations!.chat.adapter_version,2);assert.equal(projected.models[0].name,'saved');assert.equal(projected.protocol_compatibilities![0].version,2);assert.equal(base.models[0].operations!.chat.adapter_version,1);
});
