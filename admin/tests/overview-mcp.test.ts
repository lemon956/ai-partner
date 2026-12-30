import {test} from 'node:test';
import assert from 'node:assert/strict';
import {overviewIssues,overviewGroupLabel,overviewTarget} from '../src/overview.ts';
import {createMCPConnection,connectionSaved,createCustomMCP,mcpSecretName} from '../src/mcp-presets.ts';
import type {CapabilityStatus} from '../../shared/usage.ts';
const status=(state:string,model_id=''):CapabilityStatus=>({state,model_id,reason:'',action:'',configured:state==='available'||state==='unverified'});
// 未使用的可选能力不应被列为当前必须修复的故障，概览优先显示需要用户行动的问题。
test('overview focuses on actionable failures without treating unused capabilities as required',()=>{
 const issues=overviewIssues({chat:status('unconfigured'),memory:status('disabled'),stt:status('unconfigured'),image:status('unconfigured'),tools:status('disabled'),tts:status('failed','voice'),realtime:status('failed'),model_planner:status('failed','old')});
 assert.deepEqual(issues.map(i=>i.role),['chat','tts']);
 assert.equal(overviewTarget('tts',status('needs_key','voice')),'apis');
 assert.equal(overviewTarget('chat',status('unconfigured')),'bindings');
 assert.equal(overviewTarget('memory',status('disabled','memory')),'memory');
});
test('overview never describes untested or partial configurations as passing',()=>{
 assert.equal(overviewGroupLabel([{role:'chat',status:status('unverified','chat')}]),'配置就绪');
 assert.equal(overviewGroupLabel([{role:'memory',status:status('available','memory')},{role:'embedding',status:status('unconfigured')}]),'部分已配置');
 assert.equal(overviewGroupLabel([{role:'stt',status:status('failed','voice')}]),'待处理');
});
test('MCP presets preserve existing connections and start with no execution permission',()=>{
 const first=createMCPConnection('github',[]);const before=structuredClone(first);
 const second=createMCPConnection('github',[first]);
 assert.equal(first.enabled,false);assert.deepEqual(first.allowed_tools,[]);assert.equal(first.url,'https://api.githubcopilot.com/mcp/readonly');
 assert.equal(second.id,'github-2');assert.deepEqual(first,before);
 for(const [name,tools] of Object.entries({playwright:['browser_navigate'],calculator:['calculate'],time:['convert_time','days_between']})){
  const c=createMCPConnection(name,[]);assert.equal(c.url,'builtin://'+name);assert.equal(c.api_key_env,'');assert.equal(c.enabled,false);assert.deepEqual(c.allowed_tools,tools);
 }
 assert.throws(()=>createMCPConnection('missing',[]));
 assert.throws(()=>createMCPConnection('github',Array(10).fill(first)));
});
test('discovery uses saved connection credentials and is blocked for pending edits',()=>{
 const c=createMCPConnection('context7',[]);
 assert.equal(connectionSaved(c,[c],[]),true);
 assert.equal(connectionSaved({...c,url:'https://other.invalid/mcp'},[c],[]),false);
 assert.equal(connectionSaved(c,[c],[c.api_key_env]),false);
 assert.equal(connectionSaved(c,[],[]),false);
 assert.equal(connectionSaved({...c,enabled:true,allowed_tools:['docs']},[c],[]),true);
});

test('自定义 MCP 与预设共用名额和唯一标识，保存前不开放工具读取',()=>{
 const local=createMCPConnection('time',[]);
 const first=createCustomMCP([local]);
 const second=createCustomMCP([local,first]);
 assert.equal(first.id,'mcp-1');
 assert.deepEqual(second,{id:'mcp-2',url:'',enabled:false,allowed_tools:[],api_key_env:''});
 assert.throws(()=>createCustomMCP(Array(10).fill(local)),/最多 10/);
 const draft={...first,url:'https://example.com/mcp',api_key_env:mcpSecretName(first.id)};
 assert.equal(draft.api_key_env,'PARTNER_TOOL_MCP_MCP_1_KEY');
 assert.equal(connectionSaved(draft,[first],[]),false);
 assert.equal(connectionSaved(draft,[draft],[draft.api_key_env]),false);
 assert.equal(connectionSaved(draft,[draft],[]),true);
});
