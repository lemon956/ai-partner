import {test} from 'node:test';
import assert from 'node:assert/strict';
import type {AdminConfig,ModelCatalog,ModelProfile} from '../../shared/contracts.ts';
import {rebaseCatalog} from '../src/catalog-draft.ts';
import {draftOf,rebaseCommitted} from '../src/config-draft.ts';
import {blankBiography,type CompanionBiography} from '../../shared/biography.ts';
import {biographyDraftID,hasBiographyEdits} from '../src/biography-draft.ts';
// 模型批量导入只更新已选项目，同时保留其他服务和模型尚未提交的编辑内容。
test('bulk discovered model imports keep local model and endpoint drafts without changing bindings',()=>{
 const base={revision:1,endpoints:[{id:'ark',name:'Ark'}],models:[{id:'existing',name:'Original'}],bindings:{chat:{model_id:'existing'},memory:{model_id:'existing'}}} as unknown as ModelCatalog;
 const local=structuredClone(base);local.models[0].name='Unsaved model name';local.endpoints[0].name='Unsaved connection name';
 const remote=structuredClone(base);remote.revision=2;remote.models.push({id:'imported',name:'New model'} as ModelProfile);
 const r=rebaseCatalog(base,local,remote);assert.deepEqual(r.conflicts,[]);assert.equal(r.draft.models[0].name,'Unsaved model name');assert.equal(r.draft.endpoints[0].name,'Unsaved connection name');assert.equal(r.draft.models[1].id,'imported');assert.deepEqual(r.draft.bindings,base.bindings);assert.equal(r.base.models[0].name,'Original');
});
test('biography commits keep unrelated personality edits and adopt the single active biography',()=>{
 const base={revision:'one',settings:{persona:'Original',companion_name:'Name',biographies:{profiles:[],active_id:''}},runtime:{server:{}},secrets:[]} as unknown as AdminConfig;
 const local=draftOf(base);local.settings.persona='Unsaved personality';
 const remote=structuredClone(base);remote.revision='two';remote.settings.biographies={profiles:[],active_id:'reviewed-one'};
 const r=rebaseCommitted(base,local,remote,{});assert.equal(r.draft.settings.persona,'Unsaved personality');assert.equal(r.draft.settings.biographies?.active_id,'reviewed-one');assert.equal(r.base.revision,'two');
});
test('opening a saved biography does not mark it dirty, while real edits and new drafts do',()=>{
 const saved:CompanionBiography={id:'saved',title:'方案',content:{...blankBiography(),name:'角色',traits:['温和']},reviewed:true,created_at:'',updated_at:''};
 const draft={id:saved.id,title:saved.title,content:structuredClone(saved.content),original:structuredClone(saved)};
 assert.equal(hasBiographyEdits(draft,saved),false);
 draft.content.traits=['温和',''];assert.equal(hasBiographyEdits(draft,saved),false);
 draft.content.name='新角色';assert.equal(hasBiographyEdits(draft,saved),true);
 assert.equal(hasBiographyEdits(draft,undefined),true);
 assert.equal(hasBiographyEdits(undefined,saved),false);
 assert.match(biographyDraftID(),/^bio-[a-f0-9]{32}$/);
 assert.notEqual(biographyDraftID(),biographyDraftID());
});
