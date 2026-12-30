import {ChevronDown,ListChecks,Plus,Trash2} from 'lucide-react';
import {useRef,useState,type ReactNode} from 'react';
import {api} from './api';
import {localPresets,hostedPresets,createMCPConnection,connectionSaved,createCustomMCP,mcpSecretName,type MCPConnection} from './mcp-presets';
type MCPTool={name:string;description:string};
export default function MCPSettings({value,saved,pendingSecrets,changed,secretField,blocked}:{value:MCPConnection[];saved:MCPConnection[];pendingSecrets:string[];changed:(v:MCPConnection[])=>void;secretField:(name:string,label:string)=>ReactNode;blocked:boolean}){
 const [busy,setBusy]=useState(''),[error,setError]=useState<{id:string;message:string}>();
 const [showPresets,setShowPresets]=useState(false);
 const [expanded,setExpanded]=useState<number|null>(null);
 const firstInput=useRef<HTMLInputElement>(null);
 const [discovered,setDiscovered]=useState<Record<string,{url:string;key:string;tools:MCPTool[];truncated:boolean}>>({});
 function clearResult(id:string){
  setError(undefined);
  setDiscovered(prev=>{const next={...prev};delete next[id];return next;});
 }
 function update(i:number,patch:Partial<MCPConnection>){
  if('id' in patch||'url' in patch||'api_key_env' in patch)clearResult(value[i].id);
  changed(value.map((c,j)=>i===j?{...c,...patch}:c));
 }
 // 通过已配置连接发现服务提供的工具，再决定允许模型调用哪些工具。
 async function discover(c:MCPConnection){
  setBusy(c.id);setError(undefined);
  try{const result=await api<{tools:MCPTool[];truncated:boolean}>('/admin/mcp/discover','POST',{id:c.id,url:c.url,api_key_env:c.api_key_env});setDiscovered(v=>({...v,[c.id]:{url:c.url,key:c.api_key_env,...result}}));}
  catch(e){setError({id:c.id,message:(e as Error).message});}finally{setBusy('');}
 }
 const external=value.filter(c=>!localPresets.some(p=>p.url===c.url));
 const cannotAdd=blocked||value.length>=10;
 // 按外部列表的顺序展开新连接，避免增删本地预设后跳到错误的表单。
 function addConnection(preset?:string){
  if(cannotAdd)return;
  const connection=preset?createMCPConnection(preset,value):createCustomMCP(value);
  clearResult(connection.id);
  setShowPresets(false);
  setExpanded(external.length);
  changed([...value,connection]);
  requestAnimationFrame(()=>{
    firstInput.current?.focus({preventScroll:true});
    firstInput.current?.select();
    firstInput.current?.scrollIntoView({block:'center'});
  });
 }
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
      onChange={e=>{setError(undefined);if(c)update(i,{enabled:e.target.checked,...(single&&e.target.checked?{allowed_tools:names}:{})});else changed([...value,{...createMCPConnection(p.id,value),enabled:true}]);}}/>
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
  {error&&!external.some(c=>c.id===error.id)&&<p className="form-error" role="alert">{error.message}</p>}
  <section className="mcp-external" aria-label="外部 MCP">
    <div className="mcp-toolbar">
      <div><h3>外部 MCP</h3><small>已添加 {external.length} 个 · 本地与外部共用 {value.length}/10 个连接</small></div>
      <div className="mcp-buttons">
        <button type="button" className="button secondary" aria-expanded={showPresets} aria-controls="mcp-hosted" onClick={()=>setShowPresets(!showPresets)}>
          从预设添加<ChevronDown size={16} aria-hidden="true"/>
        </button>
        <button type="button" className="button primary" disabled={cannotAdd} onClick={()=>addConnection()}>
          <Plus size={17} aria-hidden="true"/>添加自定义 MCP
        </button>
      </div>
    </div>
    {value.length>=10&&<p className="hint">连接已达上限，移除不用的连接后可继续添加。</p>}
    <div id="mcp-hosted" hidden={!showPresets}>
      <div className="mcp-presets">{hostedPresets.map(p=>
        <article key={p.id}>
          <div className="mcp-preset-title"><strong>{p.name}</strong><span>{p.category}</span></div>
          <p>{p.description}</p><small>{p.mode}</small><p className="hint">{p.cost}</p>
          <details><summary>连接说明</summary><p>{p.setup}</p><a href={p.source} target="_blank" rel="noreferrer">开源项目与部署文档</a></details>
          <button type="button" className="button secondary" disabled={cannotAdd} onClick={()=>addConnection(p.id)}>添加 {p.name}</button>
        </article>
      )}</div>
    </div>
    {!external.length&&<p className="mcp-empty">可接入支持 Streamable HTTP 的服务，也可以从预设中选择 Context7 或 GitHub。</p>}
    {external.map((c,n)=>{
      const i=value.indexOf(c), open=expanded===n;
      const result=discovered[c.id];
      const canDiscover=!!c.url.trim()&&connectionSaved(c,saved,pendingSecrets);
      const current=canDiscover&&result?.url===c.url&&result.key===c.api_key_env?result:null;
      const missing=c.allowed_tools.filter(name=>current&&!current.tools.some(t=>t.name===name));
      const idError=!/^[a-zA-Z0-9_-]{1,64}$/.test(c.id)?'请使用 1 到 64 位字母、数字、下划线或短横线。':
        value.some((item,j)=>i!==j&&item.id===c.id)?'连接标识已存在，请换一个。':'';
      const patch=(change:Partial<MCPConnection>)=>update(i,change);
      const name=c.id||'新连接';
      return <section key={n} className="mcp-connection" aria-label={name}>
        <div className="mcp-summary">
          <button type="button" className="mcp-expand" aria-expanded={open} aria-controls={'mcp-body-'+n} onClick={()=>setExpanded(open?null:n)}>
            <ChevronDown size={17} aria-hidden="true"/>
            <span><strong>{name}</strong><small>{idError||(!c.url?'待填写服务地址':!canDiscover?'请先保存连接':c.allowed_tools.length+' 项工具已授权')}</small></span>
          </button>
          <label className="mcp-enable"><input type="checkbox" role="switch" aria-label={'启用连接 '+name}
            disabled={blocked} checked={c.enabled} onChange={e=>patch({enabled:e.target.checked})}/>{c.enabled?'已启用':'已停用'}</label>
        </div>
        <div id={'mcp-body-'+n} className="mcp-body" hidden={!open}>
          <div className="mcp-fields">
            <label>连接标识<input ref={open?firstInput:null} maxLength={64} autoComplete="off" aria-invalid={!!idError} value={c.id}
              onChange={e=>patch({id:e.target.value})}/>{idError&&<small className="form-error">{idError}</small>}</label>
            <label>服务地址 · Streamable HTTP<input type="url" placeholder="https://example.com/mcp" value={c.url}
              onChange={e=>patch({url:e.target.value})}/></label>
          </div>
          {c.id.startsWith('playwright')&&!c.url&&<p className="hint">使用内置 Playwright 时，可直接在上方「本地 MCP」启用。</p>}
          <label className="admin-checkbox mcp-auth"><input type="checkbox" checked={!!c.api_key_env} disabled={blocked}
            onChange={e=>patch({api_key_env:e.target.checked?(saved.find(s=>s.id===c.id)?.api_key_env||mcpSecretName(c.id)) : ''})}/>
            使用 Bearer 令牌</label>
          {c.api_key_env&&secretField(c.api_key_env,'MCP 服务令牌')}
          <div className="mcp-discovery-action">
            <div><strong>工具授权</strong><small>{canDiscover
              ?'仅勾选允许助手使用的工具，保存后生效。'
              :'填写地址和所需令牌，先在右上角保存，再读取工具列表。'}</small></div>
            <button type="button" className="button secondary" disabled={blocked||!!busy||!canDiscover||!!idError} onClick={()=>void discover(c)}>
              <ListChecks size={16} aria-hidden="true"/>{busy===c.id?'正在读取…':'读取工具列表'}
            </button>
          </div>
          {error&&error.id===c.id&&<p className="form-error" role="alert">{error.message}</p>}
          {current?<div className="mcp-tool-list">
            <p role="status">已选择 {c.allowed_tools.length} / 50 项</p>
            {current.tools.map(t=>{
              const selected=c.allowed_tools.includes(t.name);
              return <label className="admin-checkbox" key={t.name}>
                <input type="checkbox" disabled={blocked||(!selected&&c.allowed_tools.length>=50)} checked={selected}
                  onChange={e=>patch({allowed_tools:e.target.checked?[...c.allowed_tools,t.name]:c.allowed_tools.filter(v=>v!==t.name)})}/>
                <span><strong>{t.name}</strong><small>{t.description}</small></span>
              </label>;
            })}
            {!current.tools.length&&<p className="hint">该服务暂未提供工具。</p>}
            {current.truncated&&<p className="hint">仅展示前 200 项，其余工具可在高级设置中填写。</p>}
            {!!missing.length&&<p className="hint">本次未发现 {missing.join('、')}，请在高级设置核对。</p>}
          </div>:!!c.allowed_tools.length&&<p className="mcp-selected">{c.allowed_tools.join(' · ')}</p>}
          {c.enabled&&!c.allowed_tools.length&&<p className="hint">还没有授权工具，助手暂时无法调用此连接。</p>}
          <details className="mcp-advanced">
            <summary>高级设置</summary>
            <label>密钥引用名<input value={c.api_key_env} placeholder="无需令牌时留空" onChange={e=>patch({api_key_env:e.target.value})}/><small>这里只填写配置引用，实际令牌填在上方。</small></label>
            <ToolNames names={c.allowed_tools} change={names=>patch({allowed_tools:names})}/>
          </details>
          <div className="mcp-remove"><button type="button" disabled={blocked||!!busy} onClick={()=>{
              setExpanded(null);clearResult(c.id);changed(value.filter((_,j)=>j!==i));
            }}><Trash2 size={15} aria-hidden="true"/>移除连接</button></div>
        </div>
      </section>;
    })}
  </section>
 </div>;
}

// 输入时保留空行和末尾换行，保存到草稿的始终是去重后的名称列表。
function ToolNames({names,change}:{names:string[];change:(names:string[])=>void}) {
 const [editing,setEditing]=useState<string>();
 return <label>允许的工具（每行一个原始名称）
    <textarea rows={3} value={editing??names.join('\n')} onBlur={()=>setEditing(undefined)}
      onChange={event=>{
        const text=event.target.value;
        setEditing(text);
        change([...new Set(text.split('\n').map(s=>s.trim()).filter(Boolean))]);
      }}/>
 </label>;
}
