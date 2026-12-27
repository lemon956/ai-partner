import {test} from 'node:test';
import assert from 'node:assert/strict';
import type {ModelCatalog,ModelProfile,ModelEndpoint,ProtocolDefinition,ModelOperation} from '../../shared/contracts.ts';
import {bindModel,bindingInvocationChoices,catalogBindingsIssue,declaredModes,effectiveBinding,modelInvocationUsers,protocolModeIssue,purposeModeIssue,selectedBindingChoice,toggleDeclaredMode} from '../../shared/model-invocations.ts';
import {operationsIssue} from '../src/model-operations.ts';
const endpoint={id:'api',name:'API',enabled:true,adapter:'explicit',base_url:'http://fixture',api_key_env:''} satisfies ModelEndpoint;
const protocol={id:'text',name:'Text',driver:'openai.chat_completions',version:1,capabilities:['chat'],invocations:['request_response','server_stream'],transport:'http',framing:'json/sse',paths:{chat:'/chat'},model_field:'model_id',description:''} satisfies ProtocolDefinition;
const operation={capability:'chat',protocol_adapter:'text',adapter_version:1,invocation:'server_stream',parameters:{model_id:'fixture'}} satisfies ModelOperation;
const model={id:'model',name:'Model',kind:'generation',enabled:true,endpoint_id:'api',operations:{chat:operation},capabilities:['chat']} as ModelProfile;
const catalog={revision:1,endpoints:[endpoint],models:[model],bindings:{chat:{model_id:'model',operation:'chat'},memory:{model_id:'model',operation:'chat'},tools:{model_id:''},summary:{model_id:''}}} as ModelCatalog;

// 声明支持多种调用方式后，仍需结合具体协议和用途筛选可绑定的组合。
test('model checkboxes declare multiple modes without claiming every protocol mode is enabled',()=>{
 assert.deepEqual(declaredModes(operation),['server_stream']);
 const both=toggleDeclaredMode(operation,'request_response',true);assert.deepEqual(both.invocations,['request_response','server_stream']);assert.equal(both.invocation,'server_stream');assert.equal(operation.invocations,undefined);
 const single=toggleDeclaredMode(both,'server_stream',false);assert.equal(single.invocation,'request_response');assert.deepEqual(single.invocations,['request_response']);
 assert.match(operationsIssue({...model,operations:{chat:toggleDeclaredMode(single,'request_response',false)}},[endpoint],[protocol]),/至少勾选/);
 const choices=bindingInvocationChoices('chat',model,[endpoint],[protocol]);assert.equal(choices.length,5);assert.match(choices.find(c=>c.mode==='request_response')!.reason,/尚未勾选/);assert.equal(choices.find(c=>c.mode==='server_stream')!.reason,'');
});
test('purpose restrictions override model declarations and provide explicit disabled reasons',()=>{
 const realtime={...model,kind:'transcription',capabilities:['stt_stream'],operations:{recognition:{...operation,capability:'stt_stream',invocation:'duplex_stream',invocations:['duplex_stream']}}} as ModelProfile;
 const driver={...protocol,capabilities:['stt_stream'],invocations:['duplex_stream']} as ProtocolDefinition;
 const choices=bindingInvocationChoices('realtime_stt',realtime,[endpoint],[driver]);assert.equal(choices.length,5);assert.equal(choices.filter(c=>!c.reason).length,1);
 assert.match(choices.find(c=>c.mode==='request_response')!.reason,/通话实时转文字用途不支持完整响应/);
 assert.match(choices.find(c=>c.mode==='server_stream')!.reason,/用途不支持流式响应/);
 assert.equal(purposeModeIssue('memory','server_stream'),'');assert.equal(purposeModeIssue('memory','duplex_stream'),'');
 assert.match(purposeModeIssue('embedding','duplex_stream'),/记忆向量化用途不支持/);
});
test('protocol, callback setup, disabled connections and stale versions have distinct reasons',()=>{
 assert.match(protocolModeIssue(operation,'duplex_stream',protocol),/协议未实现/);
 assert.match(protocolModeIssue({...operation,adapter_version:2},'server_stream',protocol),/版本不一致/);
 assert.match(protocolModeIssue(operation,'async_callback',{...protocol,invocations:['async_callback']}),/回调地址与验签/);
 const choices=bindingInvocationChoices('chat',model,[{...endpoint,enabled:false}],[protocol]);assert.match(choices.find(c=>c.mode==='server_stream')!.reason,/服务连接已停用/);
});
test('one model can bind different modes to chat and memory without changing its default',()=>{
 const both={...model,operations:{chat:toggleDeclaredMode(operation,'request_response',true)}};
 const value={...catalog,models:[both],bindings:{...catalog.bindings,chat:{model_id:'model',operation:'chat',invocation:'server_stream'},memory:{model_id:'model',operation:'chat',invocation:'request_response'}}} as ModelCatalog;
 assert.equal(catalogBindingsIssue(value,[protocol]),'');assert.equal(both.operations.chat.invocation,'server_stream');
 assert.equal(selectedBindingChoice('memory',both,value.bindings.memory),'chat:request_response');
 assert.equal(effectiveBinding(value,'tools').invocation,'server_stream');assert.equal(effectiveBinding(value,'summary').invocation,'request_response');
 const users=modelInvocationUsers(value,'model');assert.deepEqual(users.chat.server_stream,['日常对话','工具调用规划']);assert.deepEqual(users.chat.request_response,['信息提取与意图判断','长期记忆整理与更新','会话摘要与状态整理']);
 const removed={...value,models:[model]};assert.match(catalogBindingsIssue(removed,[protocol]),/长期记忆.*取消|长期记忆.*勾选/);
});
test('duplicate configs for one mode stay distinguishable and are never silently selected',()=>{
 const duplicate={...model,operations:{first:operation,second:operation}};
 const choices=bindingInvocationChoices('chat',duplicate,[endpoint],[protocol]).filter(c=>!c.reason);assert.equal(choices.length,2);assert.notEqual(choices[0].id,choices[1].id);
 const binding=bindModel('chat',duplicate,{model_id:''},[endpoint],[protocol]);assert.equal(binding.operation,undefined);
 assert.equal(selectedBindingChoice('chat',duplicate,{model_id:'model',invocation:'server_stream'}),'');
 assert.equal(bindModel('chat',model,{model_id:''},[endpoint],[protocol]).invocation,'server_stream');
 const selected=bindModel('chat',undefined,{model_id:'model',operation:'chat',invocation:'server_stream',temperature:0.2},[endpoint],[protocol]);assert.equal(selected.operation,undefined);assert.equal(selected.invocation,undefined);assert.equal(selected.temperature,0.2);
});

test('暂停保留原绑定和跟随关系，同时检查协议和服务，禁止新选用',()=>{
 const paused={...model,enabled:false};
 const copy={...catalog,models:[paused]};
 assert.equal(catalogBindingsIssue(copy,[protocol]),'');
 assert.equal(effectiveBinding(copy,'summary').model_id,model.id);
 assert.ok(bindingInvocationChoices('chat',paused,[endpoint],[protocol]).every(c=>c.reason));
 assert.match(catalogBindingsIssue({...copy,endpoints:[{...endpoint,enabled:false}]},[protocol]),/服务连接已停用/);
 assert.match(catalogBindingsIssue({...copy,models:[{...paused,operations:{chat:{...operation,invocation:'request_response'}}}]},[{...protocol,invocations:['server_stream']}]),/协议/);
 assert.equal(paused.enabled,false);
});
