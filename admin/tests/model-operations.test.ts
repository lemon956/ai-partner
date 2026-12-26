import {test} from 'node:test';
import assert from 'node:assert/strict';
import type {ModelCatalog,ModelProfile,ProtocolDefinition} from '../../shared/contracts.ts';
import {makeOperation,operationsIssue,usesConnection} from '../src/model-operations.ts';
import {endpointDependents,projectCatalog,mergeCatalog} from '../src/catalog-draft.ts';
const protocol={id:'openai.responses',version:1,name:'Responses',capabilities:['chat','vision'],invocations:['request_response','server_stream'],transport:'http',framing:'sse',model_field:'model_id',paths:{chat:'/responses'},description:''} satisfies ProtocolDefinition;
// 同一个端点下的不同能力可使用不同操作，检查初始化和校验时是否错误继承了其他操作的字段。
test('operation initialization and validation isolate protocol, connection, kind and version',()=>{
 const operation=makeOperation('vision',protocol,'second');
 const model={id:'model',name:'test',endpoint_id:'first',kind:'generation',operations:{vision:operation},capabilities:['vision']} as ModelProfile;
 const connections=['first','second'].map(id=>({id,name:id,adapter:'explicit' as const,enabled:true,base_url:'',api_key_env:''}));
 assert.equal(operation.invocation,'server_stream');assert.equal(usesConnection(model,'second'),true);assert.equal(operationsIssue(model,connections,[protocol]),'');
 assert.match(operationsIssue({...model,kind:'speech'},connections,[protocol]),/类型与能力/);
 assert.match(operationsIssue(model,connections.filter(e=>e.id!=='second'),[protocol]),/引用的服务/);
 const changed=structuredClone(model);changed.operations!.vision.adapter_version=99;assert.match(operationsIssue(changed,connections,[protocol]),/版本不可用/);
});
test('removing a secondary operation connection only affects the scoped save',()=>{
 const base={revision:1,endpoints:['first','second'].map(id=>({id,name:id,adapter:'explicit',base_url:'',api_key_env:'',enabled:true})),models:[{id:'model',name:'base',endpoint_id:'first',kind:'generation',operations:{chat:makeOperation('chat',protocol,'second')},capabilities:['chat']}],bindings:{chat:{model_id:'model',operation:'chat'}}} as ModelCatalog;
 assert.deepEqual(endpointDependents(base,'second').roles,['chat']);
 const draft=structuredClone(base);draft.endpoints=draft.endpoints.filter(e=>e.id!=='second');draft.models=[];
 assert.equal(projectCatalog(base,draft,'apis').models.length,0);
 assert.equal(base.models.length,1);assert.equal(base.endpoints.length,2);
});
test('parallel edits to different operations merge while the same protocol change conflicts',()=>{
 const model={id:'model',name:'base',endpoint_id:'first',operations:{one:makeOperation('chat',protocol,'first'),two:makeOperation('chat',protocol,'first')}} as ModelProfile;
 const base={revision:1,endpoints:[],models:[model],bindings:{}} as unknown as ModelCatalog;
 const left=structuredClone(base),right=structuredClone(base);left.models[0].operations!.one.parameters.model_id='left';right.models[0].operations!.two.parameters.model_id='right';
 const merged=mergeCatalog(base,left,right);assert.deepEqual(merged.conflicts,[]);assert.equal(merged.value.models[0].operations!.one.parameters.model_id,'left');assert.equal(merged.value.models[0].operations!.two.parameters.model_id,'right');
 right.models[0].operations!.one.parameters.model_id='other';assert.equal(mergeCatalog(base,left,right).conflicts.length,1);
});
