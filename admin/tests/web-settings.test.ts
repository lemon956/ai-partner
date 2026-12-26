import {test} from 'node:test';
import assert from 'node:assert/strict';
import type {AdminConfig,ToolSettings} from '../../shared/contracts.ts';
import {searchMCPOptions,searchRoute,selectSearchService} from '../src/search-settings.ts';
import {draftOf,projectDraft,rebaseCommitted,scopeChanged,scopePaths} from '../src/config-draft.ts';

const value:ToolSettings['search']={enabled:true,provider:'searxng',base_url:'',api_key_env:'',max_results:5,engine:'so360'};
// 浏览器方案可独立工作，显式指定单一搜索路径后不应静默改用其他来源。
test('browser requires no API and strict strategies do not silently switch',()=>{
 assert.deepEqual(searchRoute(value,[],false),['360 搜索 · 浏览器']);
 const api=selectSearchService(value,'tavily');
 assert.deepEqual(searchRoute(api,[],false),['360 搜索 · 浏览器']);
 assert.deepEqual(searchRoute(api,[],true),['Tavily','360 搜索 · 浏览器']);
 assert.deepEqual(searchRoute({...api,strategy:'api_only'},[],false),[]);
 assert.deepEqual(searchRoute({...api,strategy:'browser_only'},[],true),['360 搜索 · 浏览器']);
 assert.deepEqual(searchRoute({...api,strategy:'free_first'},[],true),['360 搜索 · 浏览器','Tavily']);
 assert.deepEqual(searchRoute({...api,disable_fallback:true},[],true),['Tavily']);
 assert.equal(selectSearchService(api,'searxng').api_key_env,'');
});
test('only saved, enabled, authorized search MCP tools appear',()=>{
 const connection={id:'demo',url:'https://example.org',enabled:true,api_key_env:'',allowed_tools:['web_search','send']};
 const available=searchMCPOptions([connection,{...connection,id:'other',enabled:false}]);
 assert.deepEqual(available,['mcp.demo.web_search']);
 assert.deepEqual(searchRoute({...value,mcp_tool:available[0]},available,false),[available[0],'360 搜索 · 浏览器']);
});
test('saving search adopts optional fields normalized by server and preserves other drafts',()=>{
 const base={settings:{tools:{search:value,enabled:true},persona:'original'},runtime:{},revision:'a',secrets:[]} as unknown as AdminConfig;
 const draft=draftOf(base);
 draft.settings.tools.search.interactions=true;
 draft.settings.persona='keep draft';
 const paths=scopePaths('tools','search');
 const scoped=projectDraft(draftOf(base),draft,paths);
 const updated=structuredClone(base);
 updated.settings.tools.search={interactions:true,...value};
 const merged=rebaseCommitted({...base,...scoped},draft,updated,{});
 assert(!scopeChanged(draftOf(updated),merged.draft,paths));
 assert.equal(merged.draft.settings.persona,'keep draft');
});
