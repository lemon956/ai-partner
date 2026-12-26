import { test } from 'node:test';
import assert from 'node:assert/strict';
import type { ModelCatalog, ModelEndpoint, ModelProfile } from '../../shared/contracts.ts';
import { catalogPageSecretReferences, endpointDependents, mergeCatalog, projectCatalog, rebaseCatalog, speechConfigurationIssue,synchronizeCatalogEditor } from '../src/catalog-draft.ts';

function fixture(): ModelCatalog {
  const endpoints = [{ id:'api', name:'原服务', adapter:'compatible', base_url:'https://example.com/v1', api_key_env:'PARTNER_MODEL_TEST', enabled:true }] satisfies ModelEndpoint[];
  const model = { id:'chat', name:'原模型', endpoint_id:'api', model:'test', enabled:true, capabilities:['chat'] } as ModelProfile;
  return { revision:1, endpoints, models:[model], bindings:{chat:{model_id:'chat'},memory:{model_id:'chat'}}} as ModelCatalog;
}
function withPreset(base: ModelCatalog) {
  const draft=structuredClone(base);
  draft.endpoints.push({...draft.endpoints[0],id:'preset-api',name:'预设服务'});
  draft.models.push({...draft.models[0],id:'preset-model',endpoint_id:'preset-api',name:'预设模型'});
  return draft;
}
// 预设会同时带入服务和模型。验证当前页保存的必要依赖完整，其他页面草稿仍保持独立。
test('saving a preset service also persists its models while leaving unrelated edits in the draft',()=>{
  const base=fixture(),draft=withPreset(base);draft.models[0].name='未保存的模型名';
  const scoped=projectCatalog(base,draft,'apis');
  assert.equal(scoped.models.length,2);assert.equal(scoped.models[0].name,'原模型');
  const saved={...structuredClone(scoped),revision:2};
  const next=rebaseCatalog(scoped,draft,saved);
  assert.equal(next.base.models[0].name,'原模型');assert.equal(next.draft.models[0].name,'未保存的模型名');
  assert.equal(next.base.models.length,2);assert.deepEqual(projectCatalog(next.base,next.draft,'apis'),next.base);
});
test('removing an unused service commits its model removal without mutating the saved service',()=>{
  const base=withPreset(fixture()),draft=structuredClone(base);
  draft.endpoints=draft.endpoints.filter(e=>e.id!=='preset-api');draft.models=draft.models.filter(m=>m.endpoint_id!=='preset-api');
  const scoped=projectCatalog(base,draft,'apis');assert.equal(scoped.endpoints.length,1);assert.equal(scoped.models.length,1);
  assert.equal(base.endpoints.length,2);assert.equal(base.models.length,2);
});
test('saving bindings keeps new service and model drafts out of the request',()=>{
  const base=fixture(),draft=withPreset(base);draft.bindings.memory={model_id:''};
  const request=projectCatalog(base,draft,'bindings');
  assert.deepEqual(request.endpoints,base.endpoints);assert.deepEqual(request.models,base.models);
  const saved={...request,revision:2};
  const next=rebaseCatalog(request,draft,saved);
  assert.deepEqual(next.draft.endpoints,draft.endpoints);assert.deepEqual(next.draft.models,draft.models);
  assert.deepEqual(projectCatalog(next.base,next.draft,'bindings'),saved);
});
test('saving an edited model keeps a pending connection change until its own save',()=>{
  const base=fixture(),draft=structuredClone(base);
  draft.endpoints[0].name='新连接';draft.models[0].name='新模型';
  const request=projectCatalog(base,draft,'models');
  const saved={...request,revision:2};
  const next=rebaseCatalog(request,draft,saved);
  assert.deepEqual(projectCatalog(next.base,next.draft,'models'),saved);
  const connection=projectCatalog(next.base,next.draft,'apis');
  assert.equal(connection.endpoints[0].name,'新连接');assert.equal(connection.models[0].name,'新模型');
});
test('model-only saves do not persist edited service connections or bindings',()=>{
  const base=fixture(),draft=structuredClone(base);draft.endpoints[0].name='未保存服务';draft.models[0].name='新模型名';draft.bindings.memory={model_id:''};
  const scoped=projectCatalog(base,draft,'models');assert.equal(scoped.models[0].name,'新模型名');assert.equal(scoped.endpoints[0].name,'原服务');assert.equal(scoped.bindings.memory.model_id,'chat');
});
test('concurrent edits to different catalog entries merge without overwriting either',()=>{
  const base=withPreset(fixture()),local=structuredClone(base),remote=structuredClone(base);
  local.models[0].name='本页模型';remote.models[1].name='另一页模型';remote.revision=2;
  const merged=mergeCatalog(base,local,remote);assert.deepEqual(merged.conflicts,[]);assert.equal(merged.value.models[0].name,'本页模型');assert.equal(merged.value.models[1].name,'另一页模型');assert.equal(merged.value.revision,2);
});
test('concurrent edit versus deletion remains a conflict and retains the local draft',()=>{
  const base=withPreset(fixture()),local=structuredClone(base),remote=structuredClone(base);
  local.models=local.models.filter(m=>m.id!=='preset-model');remote.models[1].name='另一页修改';
  const merged=mergeCatalog(base,local,remote);assert.deepEqual(merged.conflicts,['models.preset-model']);assert.equal(merged.value.models.length,1);
});
test('service deletion can identify all affected feature bindings',()=>{
  const info=endpointDependents(fixture(),'api');assert.equal(info.models.length,1);assert.deepEqual(info.roles,['chat','memory']);
});
test('provider hostnames and resource names do not impose frontend compatibility rules',()=>{
  const wrong:ModelEndpoint={...fixture().endpoints[0],base_url:'https://openspeech.bytedance.com/api/v3',paths:{stt:'/auc/bigmodel/submit'}};
  assert.equal(speechConfigurationIssue(wrong),'');
  assert.equal(speechConfigurationIssue({...wrong,base_url:'https://my-gateway.example/v1'}),'');
  const native={...wrong,adapter:'volcengine_asr' as const,base_url:'https://openspeech.bytedance.com',paths:{}};
  assert.equal(speechConfigurationIssue(native,{model:'volc.bigasr.auc_turbo'}),'');
  assert.equal(speechConfigurationIssue(native,{model:'volc.seedasr.auc'}),'');
  assert.equal(speechConfigurationIssue({...native,base_url:'https://openspeech.bytedance.com/api/v3'}),'');
});

test('callback and connection secret saves use their own page references',()=>{
 const base=fixture(),draft=structuredClone(base);
 draft.protocol_compatibilities=[{id:'jobs',name:'jobs',driver:'generic.http_job',version:1,task:{callback:{public_base_url:'https://public.example',secret_ref:'PARTNER_MODEL_CALLBACK',signature_header:'signature',timestamp_header:'timestamp',canonical:'{{timestamp}}.{{body}}'}}}];
 assert.deepEqual(catalogPageSecretReferences(base,draft,'protocols'),['PARTNER_MODEL_CALLBACK']);
 assert.deepEqual(catalogPageSecretReferences(base,draft,'apis'),['PARTNER_MODEL_TEST']);
 assert.deepEqual(catalogPageSecretReferences(base,draft,'models'),[]);
 const changed=structuredClone(draft);changed.protocol_compatibilities![0].task!.callback!.secret_ref='PARTNER_MODEL_CALLBACK_NEXT';
 assert.deepEqual(catalogPageSecretReferences(draft,changed,'protocols'),['PARTNER_MODEL_CALLBACK','PARTNER_MODEL_CALLBACK_NEXT']);
});


test('discarding a synchronized editor keeps remote updates and unrelated page drafts',()=>{
 const base=withPreset(fixture()),outside=structuredClone(base),edited=structuredClone(base),remote=structuredClone(base);
 outside.endpoints[0].name='Other unsaved connection';edited.endpoints[0].name='Other unsaved connection';
 edited.models[0].name='Current editor change';remote.models[1].name='Remote model update';remote.revision=2;
 const next=synchronizeCatalogEditor(base,outside,edited,remote);
 assert.equal(next.outside.models[0].name,'原模型');assert.equal(next.outside.models[1].name,'Remote model update');
 assert.equal(next.outside.endpoints[0].name,'Other unsaved connection');
 assert.equal(next.edited.models[0].name,'Current editor change');assert.equal(next.edited.models[1].name,'Remote model update');
 assert.equal(next.outside.revision,2);
});

test('synchronizing while adding never publishes an unsaved item into the outside list',()=>{
 const base=fixture(),edited=withPreset(base),remote=structuredClone(base);remote.models[0].name='Remote updated';remote.revision=2;
 const before=JSON.stringify(base),next=synchronizeCatalogEditor(base,base,edited,remote);
 assert.equal(next.outside.models.length,1);assert.equal(next.outside.endpoints.length,1);
 assert.equal(next.edited.models.length,2);
 assert.equal(next.edited.models[0].name,'Remote updated');assert.equal(JSON.stringify(base),before);
});

test('billing credentials stay in the connection save scope',()=>{
 const base=fixture(),draft=structuredClone(base);
 draft.endpoints[0].billing={provider:'ark',quota:true,access_ref:'PARTNER_BILLING_AK',key_ref:'PARTNER_BILLING_SK'};
 assert.deepEqual(catalogPageSecretReferences(base,draft,'apis'),['PARTNER_MODEL_TEST','PARTNER_BILLING_AK','PARTNER_BILLING_SK']);
 assert.deepEqual(catalogPageSecretReferences(base,draft,'models'),[]);
 draft.endpoints[0].billing={provider:'deepseek',quota:true};
 assert.deepEqual(catalogPageSecretReferences(base,draft,'apis'),['PARTNER_MODEL_TEST']);
});
