import type {AdminConfig, Settings, RuntimeSettings} from '../../shared/contracts.ts';
export type ConfigDraft={settings:Settings;runtime:RuntimeSettings};
export type ToolSection='search'|'maps'|'notifications'|'mcp'|'events'|'advanced';
export const draftOf=(v:Pick<AdminConfig,'settings'|'runtime'>):ConfigDraft=>structuredClone({settings:v.settings,runtime:v.runtime});
const equal=(a:unknown,b:unknown)=>JSON.stringify(a)===JSON.stringify(b);
const object=(v:unknown):v is Record<string,unknown>=>!!v&&typeof v==='object'&&!Array.isArray(v);
const copy=<T>(v:T):T=>v===undefined?v:structuredClone(v);
// 对比编辑起点、本地修改和新版本，只有双方同时改动同一字段且结果不同才需要用户处理。
/** Only genuinely concurrent edits to the same field require a choice. Arrays stay atomic. */
export function mergeDraft<T>(base:T,local:T,remote:T,path=''):{value:T;conflicts:string[]}{
 if(equal(local,base))return {value:copy(remote),conflicts:[]};
 if(equal(remote,base)||equal(local,remote))return {value:copy(local),conflicts:[]};
 if(object(base)&&object(local)&&object(remote)){
  const value:Record<string,unknown>={},conflicts:string[]=[];
  for(const key of new Set([...Object.keys(base),...Object.keys(local),...Object.keys(remote)])){
   const r=mergeDraft(base[key],local[key],remote[key],path?path+'.'+key:key);if(r.value!==undefined)value[key]=r.value;conflicts.push(...r.conflicts);
  }
  return {value:value as T,conflicts};
 }
 return {value:copy(local),conflicts:[path]};
}
export function at(value:unknown,path:string):unknown{return path.split('.').reduce<unknown>((v,key)=>object(v)?v[key]:undefined,value);}
export function put<T>(value:T,path:string,replacement:unknown):T{
 const next=copy(value),keys=path.split('.');let cursor=next as Record<string,unknown>;
 for(const key of keys.slice(0,-1)){if(!object(cursor[key]))cursor[key]={};cursor=cursor[key] as Record<string,unknown>;}
 if(replacement===undefined)delete cursor[keys.at(-1)!];else cursor[keys.at(-1)!]=copy(replacement);return next;
}
// 按字段路径投影出此次可保存的草稿，其余页面继续以原始值参与合并。
export function projectDraft(base:ConfigDraft,local:ConfigDraft,paths:string[]):ConfigDraft{return paths.reduce((v,path)=>put(v,path,at(local,path)),copy(base));}
export function scopeChanged(base:ConfigDraft,local:ConfigDraft,paths:string[]):boolean{return paths.some(path=>!equal(at(base,path),at(local,path)));}
// 明确每个配置页负责的字段范围，新增设置项时需检查它能否被相关页面正确保存。
export function scopePaths(tab:string,tool:ToolSection='search'):string[]{
 switch(tab){
  case 'profile':return ['settings.user_name'];
  case 'companion':return ['settings.robots','settings.persona','settings.followup'];
  case 'voice':return ['settings.voice'];case 'memory':return ['settings.memory'];case 'usage':return ['settings.usage'];
  case 'access':return ['runtime.server.access','runtime.server.gateway'];
  case 'system':return ['runtime.server.address','runtime.server.frontend_dir','runtime.server.admin_dir','runtime.server.allowed_origins','runtime.database','runtime.security'];
  case 'tools':
   if(tool==='maps')return ['settings.tools.maps'];
   return ['settings.tools.enabled',...({search:['settings.tools.search'],notifications:['settings.tools.notifications'],mcp:['settings.tools.mcp'],events:['settings.tools.event_sources'],advanced:['settings.tools.timezone','settings.tools.max_calls','settings.tools.timeout_seconds','settings.tools.catch_up_seconds']}[tool])];
  default:return [];
 }
}
// 只提取当前范围引用的密钥，避免在保存无关设置时提交敏感输入。
export function scopeSecrets(draft:ConfigDraft,tab:string,tool:ToolSection):string[]{
 const t=draft.settings.tools;
 if(tab==='system')return [draft.runtime.database.password_env,draft.runtime.security.access_token_env];
 if(tab!=='tools')return [];
 if(tool==='maps')return ['PARTNER_TOOL_TIANDITU_KEY'];
 return ({search:[t.search.api_key_env],notifications:[t.notifications.webhook_key_env,t.notifications.push_private_key_env],mcp:t.mcp.map(v=>v.api_key_env),events:t.event_sources.map(v=>v.api_key_env),advanced:[]}[tool]).filter(Boolean);
}
/** Secret values are write-only: existing keys need explicit review after a revision changes. */
export function secretConflicts(base:AdminConfig,remote:AdminConfig,changes:Record<string,string|null>):string[]{
 if(base.revision===remote.revision)return [];
 return Object.keys(changes).filter(name=>base.secrets.some(v=>v.name===name&&v.configured)||remote.secrets.some(v=>v.name===name&&v.configured)).map(name=>'secrets.'+name);
}
const labels:Record<string,string>={'settings.tools':'工具设置','settings.tools.enabled':'聊天中自动调用工具','settings.tools.maps':'地图服务','settings.tools.search':'联网与浏览器','settings.tools.search.enabled':'允许联网','settings.tools.search.strategy':'搜索策略','settings.tools.search.engine':'搜索引擎','settings.tools.search.browser':'浏览器环境','settings.tools.search.cdp_url':'远程浏览器地址','settings.tools.search.interactions':'页面操作与截图','settings.tools.search.read_mode':'网页读取','settings.tools.search.mcp_tool':'MCP 搜索工具','settings.tools.search.skip_api':'搜索服务开关','settings.tools.search.disable_fallback':'搜索降级','settings.tools.search.base_url':'搜索服务地址','settings.tools.search.api_key_env':'搜索密钥保存名称','settings.tools.notifications':'通知渠道','settings.tools.mcp':'外部工具连接','settings.tools.event_sources':'事件来源','settings.memory':'记忆设置','settings.voice':'通话设置','settings.robots':'机器人配置','settings.persona':'通用交流原则','settings.user_name':'用户称呼','settings.companion_name':'助手名称','settings.usage':'费用规则','runtime.server.gateway':'网关设置','runtime.server.access':'设备引导','runtime.database':'数据库连接'};
export function fieldLabel(path:string):string{if(path.startsWith('secrets.'))return '待保存的服务密钥';if(labels[path])return labels[path];const prefix=Object.keys(labels).filter(v=>path.startsWith(v+'.')).sort((a,b)=>b.length-a.length)[0];return prefix?labels[prefix]:path;}
// 用保存回执更新基准，并将此次提交范围以外的本地修改重新叠加到新版本。
/** A scoped save must not silently acknowledge conflicts in another page's draft. */
export function rebaseCommitted(base:AdminConfig,local:ConfigDraft,saved:AdminConfig,remainingSecrets:Record<string,string|null>){
 const merged=mergeDraft(draftOf(base),local,draftOf(saved));
 let baseline=draftOf(saved);
 for(const path of merged.conflicts)baseline=put(baseline,path,at(base,path));
 const unresolved=[...merged.conflicts,...secretConflicts(base,saved,remainingSecrets)];
 return {draft:merged.value,base:unresolved.length?{...saved,...baseline,revision:base.revision,secrets:base.secrets}:saved};
}
