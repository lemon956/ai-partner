import {test} from 'node:test';import assert from 'node:assert/strict';
import {mergeDraft,projectDraft,scopePaths,scopeSecrets,secretConflicts,type ConfigDraft} from '../src/config-draft.ts';
import {selectSearchService} from '../src/search-settings.ts';
import type {AdminConfig} from '../../shared/contracts.ts';
// 保存地图时只允许提交该区域的字段和专用凭据，借此验证跨页草稿不会被一起写回。
test('map settings only save map options and the dedicated server key',()=>{
 const base={settings:{tools:{enabled:false,search:{provider:'searxng'},maps:{tianditu_enabled:false}}}} as unknown as ConfigDraft;
 const local=structuredClone(base);
 local.settings.tools.enabled=true;local.settings.tools.search.provider='tavily';local.settings.tools.maps!.tianditu_enabled=true;
 const saved=projectDraft(base,local,scopePaths('tools','maps'));
 assert.equal(saved.settings.tools.maps!.tianditu_enabled,true);
 assert.equal(saved.settings.tools.enabled,false);
 assert.equal(saved.settings.tools.search.provider,'searxng');
 assert.deepEqual(scopeSecrets(local,'tools','maps'),['PARTNER_TOOL_TIANDITU_KEY']);
});
test('a search draft survives an unrelated saved change with its other values intact',()=>{
 const base={tools:{enabled:false,search:{provider:'searxng',enabled:false,base_url:''}},persona:'原风格'};
 const local=structuredClone(base);local.tools.enabled=true;local.tools.search={provider:'tavily',enabled:true,base_url:'https://api.tavily.com'};
 const remote=structuredClone(base);remote.tools.enabled=true;remote.persona='新保存的风格';
 const r=mergeDraft(base,local,remote);assert.deepEqual(r.conflicts,[]);assert.equal(r.value.persona,remote.persona);assert.equal(r.value.tools.search.provider,'tavily');assert.equal(r.value.tools.enabled,true);
});
test('same-field edits require a choice and keep the local draft',()=>{
 const r=mergeDraft({search:{base_url:'old'}},{search:{base_url:'local'}},{search:{base_url:'remote'}});
 assert.deepEqual(r.conflicts,['search.base_url']);assert.equal(r.value.search.base_url,'local');
});
test('search-only save cannot persist another page draft or reset an external setting',()=>{
 const base={settings:{tools:{enabled:true,search:{provider:'searxng'},notifications:{quiet_start:''}},persona:'original'},runtime:{server:{address:'same'}}} as unknown as ConfigDraft;
 const local=structuredClone(base);local.settings.persona='unsaved';local.settings.tools.search.provider='tavily';local.settings.tools.notifications.quiet_start='22:00';
 const scoped=projectDraft(base,local,scopePaths('tools','search'));
 assert.equal(scoped.settings.persona,'original');assert.equal(scoped.settings.tools.search.provider,'tavily');assert.equal(scoped.settings.tools.notifications.quiet_start,'');
 const remote=structuredClone(base);remote.settings.persona='other admin';const merged=mergeDraft(base,scoped,remote);assert.equal(merged.value.settings.persona,'other admin');
 // The unrelated local draft remains after adopting the successful scoped save.
 const after=mergeDraft(base,local,merged.value);assert.equal(after.value.settings.persona,'unsaved');assert.equal(after.value.settings.tools.notifications.quiet_start,'22:00');
});
test('new search key can merge across unrelated revisions; existing keys require review',()=>{
 const before={revision:'one',secrets:[]} as unknown as AdminConfig;const after={revision:'two',secrets:[]} as unknown as AdminConfig;
 const changes={PARTNER_TOOL_SEARCH_KEY:'synthetic-key'};assert.deepEqual(secretConflicts(before,after,changes),[]);
 after.secrets=[{name:'PARTNER_TOOL_SEARCH_KEY',configured:true,source:'file'}];assert.equal(secretConflicts(before,after,changes).length,1);
});
test('Tavily selection supplies useful defaults while preserving custom gateways',()=>{
 const search={enabled:false,provider:'searxng' as const,base_url:'',api_key_env:'',max_results:5};
 const chosen=selectSearchService(search,'tavily');assert.equal(chosen.base_url,'https://api.tavily.com');assert.equal(chosen.api_key_env,'PARTNER_TOOL_SEARCH_KEY');assert.equal(chosen.path,'/search');assert.equal(chosen.enabled,false);
 assert.equal(selectSearchService({...search,base_url:'https://custom.example',api_key_env:'PARTNER_TOOL_CUSTOM'},'tavily').base_url,'https://custom.example');
});
import {rebaseCommitted,draftOf} from '../src/config-draft.ts';
test('saving search keeps an unresolved concurrent personality edit for explicit review',()=>{
 const base={revision:'one',secrets:[],settings:{persona:'old',tools:{search:{provider:'searxng'}}},runtime:{}} as unknown as AdminConfig;
 const local=draftOf(base);local.settings.persona='my unsaved style';local.settings.tools.search.provider='tavily';
 const committed=structuredClone(base);committed.revision='two';committed.settings.persona='external style';committed.settings.tools.search.provider='tavily';
 const next=rebaseCommitted(base,local,committed,{});
 assert.equal(next.draft.settings.persona,'my unsaved style');assert.equal(next.base.settings.persona,'old');
 assert.equal(next.base.settings.tools.search.provider,'tavily');
 assert.deepEqual(mergeDraft(draftOf(next.base),next.draft,draftOf(committed)).conflicts,['settings.persona']);
});
test('robot configuration saves independently from unreviewed biography edits and model settings',()=>{
 const base={settings:{robots:[{id:'a',name:'青岚',enabled:true,biography_id:'bio-a',persona:''}],biographies:{profiles:[],active_id:''},user_name:'我',persona:'共享原则',tools:{enabled:true}},runtime:{}} as unknown as ConfigDraft;
 const draft=structuredClone(base);draft.settings.robots!.push({id:'b',name:'北屿',enabled:true,biography_id:'',persona:'轻松'});draft.settings.tools.enabled=false;
 const projected=projectDraft(base,draft,scopePaths('companion'));
 assert.equal(projected.settings.robots!.length,2);assert.equal(projected.settings.tools.enabled,true);assert.deepEqual(projected.settings.biographies,base.settings.biographies);
});
test('saving a biography preserves an independent robot enablement and binding draft',()=>{
 const base={revision:'one',secrets:[],settings:{robots:[{id:'a',name:'青岚',enabled:true,biography_id:'',persona:''}],biographies:{profiles:[],active_id:''}},runtime:{}} as unknown as AdminConfig;
 const local=draftOf(base);local.settings.robots![0].biography_id='new-bio';local.settings.robots![0].name='青岚的新名字';
 const committed=structuredClone(base);committed.revision='two';committed.settings.biographies!.profiles=[{id:'new-bio',title:'已审核档案',reviewed:true,content:{name:'青岚'}} as never];
 const result=rebaseCommitted(base,local,committed,{});
 assert.equal(result.draft.settings.robots![0].biography_id,'new-bio');assert.equal(result.draft.settings.robots![0].name,'青岚的新名字');assert.equal(result.draft.settings.biographies!.profiles.length,1);
});
test('personal name and robot settings have separate save scopes',()=>{
 const base={settings:{user_name:'林初', persona:'原风格'}} as unknown as ConfigDraft;
 const local=structuredClone(base);local.settings.user_name='南风';local.settings.persona='新风格';
 assert.deepEqual(projectDraft(base,local,scopePaths('profile')).settings,{user_name:'南风',persona:'原风格'});
 assert.equal(projectDraft(base,local,scopePaths('companion')).settings.user_name,'林初');
 const mobile=structuredClone(base);mobile.settings.user_name='青禾';
 assert.deepEqual(mergeDraft(base,local,mobile).conflicts,['settings.user_name']);
});
test('a robot nickname saves separately from the default name and other robots',()=>{
 const base={settings:{user_name:'青禾',robots:[{id:'a',name:'林栖'},{id:'b',name:'小芽'}]}} as unknown as ConfigDraft;
 const draft=structuredClone(base);
 draft.settings.user_name='未保存的默认称呼';
 draft.settings.robots![0].user_name='小禾';
 const saved=projectDraft(base,draft,scopePaths('companion'));
 assert.equal(saved.settings.user_name,'青禾');
 assert.equal(saved.settings.robots![0].user_name,'小禾');
 assert.equal(saved.settings.robots![1].user_name,undefined);
 assert.equal(projectDraft(base,draft,scopePaths('profile')).settings.robots![0].user_name,undefined);
});
