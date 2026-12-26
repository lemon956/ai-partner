import {useState,type ReactNode} from 'react';
import {api} from './api';
import {localPresets,hostedPresets,createMCPConnection,connectionSaved,type MCPConnection} from './mcp-presets';
type MCPTool={name:string;description:string};
export default function MCPSettings({value,saved,pendingSecrets,changed,secretField,blocked}:{value:MCPConnection[];saved:MCPConnection[];pendingSecrets:string[];changed:(v:MCPConnection[])=>void;secretField:(name:string,label:string)=>ReactNode;blocked:boolean}){
 const [busy,setBusy]=useState(''),[error,setError]=useState('');
 const [discovered,setDiscovered]=useState<Record<string,{url:string;key:string;tools:MCPTool[];truncated:boolean}>>({});
 const update=(i:number,patch:Partial<MCPConnection>)=>changed(value.map((c,j)=>i===j?{...c,...patch}:c));
 // 通过已配置连接发现服务提供的工具，再决定允许模型调用哪些工具。
 async function discover(c:MCPConnection){
  setBusy(c.id);setError('');
  try{const result=await api<{tools:MCPTool[];truncated:boolean}>('/admin/mcp/discover','POST',{id:c.id,url:c.url,api_key_env:c.api_key_env});setDiscovered(v=>({...v,[c.id]:{url:c.url,key:c.api_key_env,...result}}));}
  catch(e){setError((e as Error).message);}finally{setBusy('');}
 }
 const external=value.filter(c=>!localPresets.some(p=>p.url===c.url));
 return <div className="mcp-settings">
  <h3>本地 MCP</h3>
  <p className="hint">无需账号或密钥。开启需要的工具，保存后生效。聊天中使用还需开启本页下方的自动调用开关。</p>
  <div className="mcp-presets mcp-local">{localPresets.map(p=>{
   const i=value.findIndex(c=>c.url===p.url),c=value[i];
   const names=Object.keys(p.tools),single=names.length===1;
   const enabled=!!c?.enabled&&(!single||c.allowed_tools.includes(names[0]));
   const result=c&&discovered[c.id]?.url===c.url?discovered[c.id]:undefined;
   const canCheck=c&&connectionSaved(c,saved,pendingSecrets);
   return <article key={p.id} className={enabled?'is-enabled':''}>
    <div className="mcp-preset-title"><strong>{p.name}</strong><span>{p.mode}</span></div>
    <p>{p.description}</p>
    {p.id==='playwright'&&<details><summary>启动本地浏览器</summary><p>{p.setup}</p><code>docker compose --profile playwright up -d playwright</code></details>}
    <label className="admin-checkbox"><input type="checkbox" checked={enabled} disabled={blocked||(!c&&value.length>=10)}
      onChange={e=>{setError('');if(c)update(i,{enabled:e.target.checked,...(single&&e.target.checked?{allowed_tools:names}:{})});else changed([...value,{...createMCPConnection(p.id,value),enabled:true}]);}}/>
      启用 {p.name}</label>
    {c&&<>{!single&&<div className="mcp-local-tools">{Object.entries(p.tools).map(([name,label])=>
      <label key={name} className="admin-checkbox"><input type="checkbox" checked={c.allowed_tools.includes(name)} disabled={blocked}
        onChange={e=>update(i,{allowed_tools:e.target.checked?[...c.allowed_tools,name]:c.allowed_tools.filter(n=>n!==name)})}/>{label}</label>)}</div>}
     {!single&&c.enabled&&!c.allowed_tools.length&&<p className="hint">至少选一项工具才能调用。</p>}
     <div className="mcp-local-actions"><button className="text-button" type="button" disabled={blocked||!!busy||!canCheck} onClick={()=>void discover(c)}>{busy===c.id?'检查中…':canCheck?'检查连接':'保存后可检查'}</button>
     <button type="button" className="text-button" disabled={blocked||!!busy} onClick={()=>changed(value.filter((_,j)=>j!==i))}>移除</button></div>
     {result&&<small role="status">{result.tools.length?'已连接 · '+result.tools.length+' 项工具':'暂未发现支持的工具'}</small>}
    </>}
   </article>
  })}</div>
  <details className="advanced-fields"><summary>第三方服务与开源项目</summary>
  <div className="mcp-presets">{hostedPresets.map(p=><article key={p.id}><div className="mcp-preset-title"><strong>{p.name}</strong><span>{p.category}</span></div><p>{p.description}</p><small>{p.mode}</small><p className="hint">{p.cost}</p><details><summary>连接说明</summary><p>{p.setup}</p><a href={p.source} target="_blank" rel="noreferrer">开源项目与部署文档</a></details><button type="button" className="button secondary" disabled={blocked||value.length>=10} onClick={()=>{setError('');changed([...value,createMCPConnection(p.id,value)]);}}>添加 {p.name}</button></article>)}</div>
  </details>
  {error&&<p className="form-error" role="alert">{error}</p>}
  <h3>外部连接 <small>（{external.length} 个 · 共使用 {value.length}/10 个连接）</small></h3>
  {value.map((c,i)=>{
   if(!external.includes(c))return null;
   const result=discovered[c.id],current=result&&result.url===c.url&&result.key===c.api_key_env?result:null,canDiscover=connectionSaved(c,saved,pendingSecrets)&&!!c.url;
   const missing=c.allowed_tools.filter(name=>current&&!current.tools.some(t=>t.name===name));
   return <fieldset className="mcp-connection" key={i}><legend>{c.id||'新连接'}</legend><div className="two-columns"><label>连接名称（唯一标识）<input value={c.id} onChange={e=>update(i,{id:e.target.value})}/></label><label>服务地址（Streamable HTTP）<input placeholder="https://你的服务/mcp" value={c.url} onChange={e=>update(i,{url:e.target.value})}/></label></div>
    {c.id.startsWith('playwright')&&!c.url&&<p className="hint">这里保留了原有自定义连接。如需本地浏览器，可直接启用上方的 Playwright。</p>}
    {c.api_key_env?secretField(c.api_key_env,'MCP 服务令牌'): <button type="button" className="text-button" onClick={()=>update(i,{api_key_env:'PARTNER_TOOL_MCP_'+(c.id||'CUSTOM').replace(/[^a-z0-9_]/gi,'_').toUpperCase()+'_KEY'})}>此服务需要 Bearer 令牌</button>}
    <div className="mcp-discovery-action"><button type="button" className="button secondary" disabled={blocked||!!busy||!canDiscover} onClick={()=>void discover(c)}>{busy===c.id?'正在连接…':'读取工具列表'}</button><span className="hint">{canDiscover?'仅读取工具目录，不执行工具。':'先保存连接地址和令牌，再读取工具。'}</span></div>
    {current&&<div className="mcp-tool-list"><p>选择允许助手使用的工具（已选择 {c.allowed_tools.length}/50 项）</p>{current.tools.map(t=><label className="admin-checkbox" key={t.name}><input type="checkbox" disabled={c.allowed_tools.length>=50&&!c.allowed_tools.includes(t.name)} checked={c.allowed_tools.includes(t.name)} onChange={e=>update(i,{allowed_tools:e.target.checked?[...c.allowed_tools,t.name]:c.allowed_tools.filter(v=>v!==t.name)})}/><span><strong>{t.name}</strong><small>{t.description}</small></span></label>)}{!current.tools.length&&<p className="hint">该服务暂未提供工具。</p>}{current.truncated&&<p className="hint">工具较多，仅展示前 200 项；其他工具可在高级配置中手动填写。</p>}{missing.length>0&&<p className="hint">已有选择未出现在本次列表中：{missing.join('、')}。可在高级配置中检查。</p>}</div>}
    <details className="advanced-fields"><summary>高级：密钥引用与工具名称</summary><label>密钥保存名称<input value={c.api_key_env} onChange={e=>update(i,{api_key_env:e.target.value})}/><span className="hint">这是配置文件中的引用名，实际令牌填写在上方。</span></label><label>允许的工具（每行一个原始名称）<textarea rows={3} value={c.allowed_tools.join('\n')} onChange={e=>update(i,{allowed_tools:[...new Set(e.target.value.split('\n').map(s=>s.trim()).filter(Boolean))]})}/></label></details>
    <label className="admin-checkbox"><input type="checkbox" checked={c.enabled} onChange={e=>update(i,{enabled:e.target.checked})}/><span><strong>启用此连接</strong><small>{c.allowed_tools.length?'保存后开放已选择的工具。':'尚未选择工具，即使启用也不会开放任何工具。'}</small></span></label><button type="button" className="text-button" onClick={()=>changed(value.filter((_,j)=>j!==i))}>移除连接</button></fieldset>;
  })}
  <button type="button" className="button secondary" disabled={blocked||value.length>=10} onClick={()=>{let n=1;while(value.some(c=>c.id==='mcp-'+n))n++;changed([...value,{id:'mcp-'+n,url:'',api_key_env:'',enabled:false,allowed_tools:[]}]);}}>添加自定义 MCP</button>
 </div>;
}
