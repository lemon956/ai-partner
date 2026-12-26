import {useEffect,useState,type ReactNode} from 'react';
import {ArrowRight,Globe2,Monitor,Plug,RefreshCw} from 'lucide-react';
import {api,type ToolSettings} from './api';
import {engines,providers,runtimes,strategies,strategyHint,searchMCPOptions,searchRoute,selectSearchService,SEARCH_SECRET} from './search-settings';

type Search=ToolSettings['search'];
type Props={
 value:Search; saved:Search; toolsEnabled:boolean; connections:ToolSettings['mcp']; keyReady:boolean;
 changed:(value:Search)=>void; blocked:boolean; secretField:(name:string,label:string)=>ReactNode;
};
function options(values:Record<string,string>){
 return Object.entries(values).map(([id,name])=><option value={id} key={id}>{name}</option>);
}

// 分别管理搜索来源与网页读取方式。搜索返回候选链接，浏览器能力用于打开页面或参与备用搜索。
export default function WebSettings({value:v,saved,toolsEnabled,connections,keyReady,changed,blocked,secretField}:Props){
 const [testing,setTesting]=useState(false);
 const [check,setCheck]=useState<{text:string;ok:boolean;key:string}>();
 const set=(patch:Partial<Search>)=>changed({...v,...patch});
 const mode=v.strategy||'auto',apiOnly=mode==='api_only',browserOnly=mode==='browser_only';
 const mcp=searchMCPOptions(connections);
 const route=searchRoute(v,mcp,keyReady);
 const browserKey=(s:Search)=>JSON.stringify([s.browser||'auto',s.cdp_url||'']);
 const dirty=browserKey(v)!==browserKey(saved);
 const tavily=v.provider==='tavily';
 const usesAPI=!v.skip_api&&!!v.base_url.trim();
 const missing=usesAPI&&(!v.api_key_env?tavily:!keyReady);
 const savedKey=browserKey(saved);
 useEffect(()=>{
  if(testing)return;
  const controller=new AbortController();
  api<{runtime:keyof typeof runtimes;ok:boolean;checked_at:string}|null>('/admin/browser/check','GET',undefined,controller.signal)
    .then(row=>{
     if(controller.signal.aborted||!row)return;
     setCheck(cur=>cur?.key===savedKey?cur:{key:savedKey,ok:row.ok,
       text:(row.ok?runtimes[row.runtime]+' 上次通过':'上次检查未通过')+' · '+new Date(row.checked_at).toLocaleString()});
    }).catch(()=>{});
  return ()=>controller.abort();
 },[savedKey,testing]);
 // 调用后台测试当前浏览器接入状态，便于定位运行环境和连接配置问题。
 async function test(){
  setTesting(true); setCheck(undefined);
  const key=browserKey(saved);
  try{
   const result=await api<{runtime:keyof typeof runtimes}>('/admin/browser/check','POST',{});
   setCheck({ok:true,key,text:runtimes[result.runtime]+' 已就绪'});
  }catch(e){setCheck({ok:false,key,text:(e as Error).message})}
  finally{setTesting(false)}
 }
 return <div className="web-settings">
  <section className="web-route">
   <div className="web-row">
    <h3><Globe2 size={19}/>联网与浏览器</h3>
    <label className="admin-checkbox"><input type="checkbox" checked={v.enabled} onChange={e=>set({enabled:e.target.checked})}/>允许联网</label>
   </div>
   {!v.enabled?<p>联网搜索、网页读取和页面操作已关闭。</p>:<>
    <div className="web-flow" aria-label="搜索顺序">
     <span>搜索顺序</span>
     {route.length?route.map((name,i)=><span className="web-node" key={name}>{i>0&&<ArrowRight size={15}/>}<strong>{name}</strong></span>):<span>请配置可用的搜索 API</span>}
    </div>
    {!toolsEnabled&&<small>聊天自动调用已关闭，可在本页底部开启。</small>}
   </>}
  </section>
  <div className="two-columns">
   <label>搜索策略<select value={mode} onChange={e=>set({strategy:e.target.value as Search['strategy']})}>{options(strategies)}</select><span className="hint">{strategyHint[mode]}</span></label>
   <label>最多返回结果数<input type="number" min={1} max={10} value={v.max_results||''} onChange={e=>set({max_results:Number(e.target.value)})}/></label>
  </div>
  {!apiOnly&&!browserOnly&&<label className="admin-checkbox"><input type="checkbox" checked={!v.disable_fallback} onChange={e=>set({disable_fallback:!e.target.checked})}/><span>失败时切换到下一个来源<small>服务失败或无有效结果时，将同一查询发送给下一项。</small></span></label>}
  {!apiOnly&&<section className="web-runtime">
   <div className="web-row"><h3><Monitor size={18}/>浏览器</h3>
    <button className="text-button" type="button" disabled={blocked||testing||dirty} onClick={()=>void test()}><RefreshCw size={15}/>{testing?'检查中…':dirty?'保存后可检查':'检查浏览器'}</button>
   </div>
   {check&&check.key===browserKey(v)&&!dirty&&<span role="status" className={check.ok?'web-ok':'form-error'}>{check.text}</span>}
   <div className="two-columns">
    <label>默认搜索引擎<select value={v.engine||'bing'} onChange={e=>set({engine:e.target.value as Search['engine']})}>{options(engines)}</select></label>
    <label>运行环境<select value={v.browser||'auto'} onChange={e=>set({browser:e.target.value as Search['browser']})}>{options(runtimes)}</select></label>
   </div>
   {v.browser==='remote'&&<label>远程 CDP 地址<input value={v.cdp_url||''} placeholder="http://browser:9222" onChange={e=>set({cdp_url:e.target.value})}/><span className="hint">仅连接专用浏览器。不要填写密钥，不要将调试端口公开到互联网。</span></label>}
   {(!v.browser||v.browser==='auto'||v.browser==='docker')&&<details className="web-help"><summary>Docker 部署如何启用浏览器</summary>
    <code>sudo docker compose --profile browser up -d browser</code>
    <span className="hint">主服务升级后运行一次即可。浏览器独立运行，无需安装 Playwright MCP。</span></details>}
   <label>网页读取<select value={v.read_mode||'auto'} onChange={e=>set({read_mode:e.target.value as Search['read_mode']})}>
    <option value="auto">自动 · 先提取正文，内容不足时渲染</option><option value="http">仅 HTTP 提取</option><option value="browser">始终使用浏览器</option></select>
   </label>
   <label className="admin-checkbox"><input type="checkbox" checked={!!v.interactions} onChange={e=>set({interactions:e.target.checked})}/><span>允许页面操作与截图<small>仅在明确要求时点击链接、展开内容、填写搜索框、滚动或截图。使用独立临时会话。</small></span></label>
  </section>}
  {!browserOnly&&<details className="web-provider" key={apiOnly?'required':'optional'} open={apiOnly||undefined}>
   <summary><span><Plug size={18}/>搜索服务 {apiOnly?'':'· 可选'}</span><small>{usesAPI?providers[v.provider]+(missing?' · 缺少密钥':''):v.mcp_tool?'MCP':'未配置'}</small></summary>
   <div className="web-provider-fields">
    <p className="hint">选择服务后填写连接信息。浏览器搜索无需 API Key。</p>
    <div className="service-choices" aria-label="搜索服务">{(Object.keys(providers) as (keyof typeof providers)[]).map(id=><button type="button" key={id} aria-pressed={v.provider===id&&!v.skip_api} onClick={()=>changed(selectSearchService(v,id))}><strong>{providers[id]}</strong><span>{{tavily:'使用 API Key',searxng:'自建 JSON 服务',compatible:'自定义网关'}[id]}</span></button>)}</div>
    {(!apiOnly||v.skip_api)&&v.base_url&&<label className="admin-checkbox"><input type="checkbox" checked={!v.skip_api} onChange={e=>set({skip_api:!e.target.checked})}/>使用此搜索服务</label>}
    {!tavily&&<label>搜索服务地址<input type="url" placeholder="https://你的搜索服务" value={v.base_url} onChange={e=>set({base_url:e.target.value})}/></label>}
    {v.api_key_env?secretField(v.api_key_env,tavily?'Tavily API Key':'搜索服务 API Key'):<button className="text-button" type="button" onClick={()=>set({api_key_env:SEARCH_SECRET})}>{tavily?'填写 Tavily API Key':'我的服务需要 API Key'}</button>}
    <details className="advanced-fields"><summary>高级连接设置</summary>
     {tavily&&<label>搜索服务地址<input value={v.base_url} placeholder="https://api.tavily.com" onChange={e=>set({base_url:e.target.value})}/></label>}
     <label>请求路径<input placeholder="/search" value={v.path||''} onChange={e=>set({path:e.target.value})}/></label>
     <label>密钥保存名称<input placeholder={SEARCH_SECRET} value={v.api_key_env} onChange={e=>set({api_key_env:e.target.value})}/></label>
    </details>
    {!apiOnly&&<label>MCP 搜索工具<select value={v.mcp_tool||''} onChange={e=>set({mcp_tool:e.target.value})}>
     <option value="">不使用</option>{mcp.map(id=><option key={id}>{id}</option>)}{v.mcp_tool&&!mcp.includes(v.mcp_tool)&&<option value={v.mcp_tool}>已失效 · {v.mcp_tool}</option>}
    </select><span className="hint">仅选择接受 query、返回带链接 results 的只读搜索工具。请先在 MCP 工具中授权并保存。</span></label>}
   </div>
  </details>}
 </div>
}
