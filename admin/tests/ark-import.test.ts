import {test} from 'node:test';
import assert from 'node:assert/strict';
import {arkImportRequest,planArkImport,type ArkDiscovery,type ArkCandidate} from '../src/ark-import.ts';
import {rebaseCatalog} from '../src/catalog-draft.ts';
import type {ModelCatalog} from '../../shared/contracts.ts';

const candidate=(id:string,addable=true,already_added=false):ArkCandidate=>({
  id,name:id,addable,already_added,domain:'LLM',status:'Available',capabilities:['chat'],
  context_window:0,max_output_tokens:0,reason:'',permission:'unknown'
});
const report:ArkDiscovery={
  discovery_id:'try-1',endpoint_id:'ark-1',endpoint_name:'火山方舟',new_endpoint:true,
  revision:1,truncated:false,models:[candidate('a'),candidate('b',false,true),candidate('c',false),candidate('d')]
};
test('one click selects all compatible new models, never a silent subset',()=>{
  assert.deepEqual(planArkImport(report,2),{ids:['a','d'],existing:1,hint:''});
  assert.match(planArkImport(report,1).hint,/勾选/);
  assert.match(planArkImport(report,0).hint,/已满/);
  assert.match(planArkImport({...report,truncated:true},4).hint,/超过/);
  assert.match(planArkImport({...report,models:[candidate('a',false,true)]},2).hint,/已添加/);
  assert.match(planArkImport({...report,models:[]},2).hint,/未变更/);
});
test('only a fresh connection carries the entered key on import',()=>{
  const base={discovery_id:'try-1',revision:1,ids:['a']};
  assert.deepEqual(arkImportRequest(report,['a'],' example '),{...base,api_key:'example'});
  assert.deepEqual(arkImportRequest({...report,new_endpoint:false},['a'],'example'),base);
  assert.deepEqual(arkImportRequest({...report,new_endpoint:undefined},['a'],''),base);
});
test('importing a new Ark connection preserves other service edits and bindings',()=>{
  const base={revision:1,endpoints:[{id:'old',name:'before'}],models:[{id:'old-model'}],bindings:{chat:{model_id:'old-model'}}} as unknown as ModelCatalog;
  const local=structuredClone(base);
  local.endpoints[0].name='draft';
  const remote=structuredClone(base);
  remote.revision++;
  remote.endpoints.push({...remote.endpoints[0],id:'ark-1',name:'火山方舟'});
  remote.models.push({...remote.models[0],id:'a',endpoint_id:'ark-1'});
  const {draft,conflicts}=rebaseCatalog(base,local,remote);
  assert.deepEqual(conflicts,[]);
  assert.deepEqual(draft.endpoints.map(e=>e.name),['draft','火山方舟']);
  assert.equal(draft.models[1].endpoint_id,'ark-1');
  assert.deepEqual(draft.bindings,base.bindings);
});
