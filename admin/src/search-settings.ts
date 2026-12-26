import type {ToolSettings} from '../../shared/contracts.ts';
export const SEARCH_SECRET='PARTNER_TOOL_SEARCH_KEY';
// 切换搜索服务时同步整理地址和密钥引用，避免保留上一家服务特有的请求参数。
export function selectSearchService(value:ToolSettings['search'],provider:ToolSettings['search']['provider']):ToolSettings['search']{
 const next={...value,provider,skip_api:false};
 // An official Tavily endpoint and its Bearer token never carry over to a new service.
 if(value.provider==='tavily'&&provider!=='tavily'){
  next.base_url='';next.path='/search';next.api_key_env='';
 }
 if(provider==='tavily'){
  if(!next.base_url.trim())next.base_url='https://api.tavily.com';
  if(!next.api_key_env.trim())next.api_key_env=SEARCH_SECRET;
 }
 if(!next.path?.trim())next.path='/search';
 return next;
}
type Search=ToolSettings['search'];
export const engines={bing:'Bing',so360:'360 搜索',baidu:'百度',duckduckgo:'DuckDuckGo'};
export const runtimes={auto:'自动检测',local:'本机 Chrome / Edge',docker:'Docker 无头浏览器',remote:'远程 CDP'};
export const providers={tavily:'Tavily',searxng:'SearXNG',compatible:'通用搜索接口'};
export const strategies={
 auto:'自动选择',free_first:'免费优先',performance:'性能优先',browser_only:'仅浏览器',api_only:'仅 API'
};
export const strategyHint={
 auto:'优先使用已配置的搜索服务。没有可用接口时直接使用浏览器。',
 free_first:'自建 SearXNG 和浏览器优先。允许降级时，后续接口可能计费。',
 performance:'搜索 API 优先。有备用来源时，最多等待 5 秒再切换。',
 browser_only:'仅通过搜索引擎网页检索，不向搜索 API 或 MCP 发送查询。',
 api_only:'仅调用已配置的搜索 API。网页正文只通过 HTTP 读取。'
};
export function searchMCPOptions(connections:ToolSettings['mcp']){
 return connections.filter(c=>c.enabled&&!c.url.startsWith('builtin:')).flatMap(c=>c.allowed_tools.filter(t=>/search/i.test(t)).map(t=>'mcp.'+c.id+'.'+t));
}
// 根据当前配置预览搜索尝试顺序，实际使用的服务以工具调用回执为准。
export function searchRoute(v:Search,mcp:string[],keyReady:boolean){
 const names={
  api:(!v.skip_api&&v.base_url.trim()&&(v.api_key_env?keyReady:v.provider!=='tavily'))?providers[v.provider]:'',
  browser:engines[v.engine||'bing']+' · 浏览器',
  mcp:v.mcp_tool&&mcp.includes(v.mcp_tool)?v.mcp_tool:''
 };
 const order:Record<keyof typeof strategies,(keyof typeof names)[]>={
  auto:['api','mcp','browser'],performance:['api','browser','mcp'],
  free_first:v.provider==='searxng'?['api','browser','mcp']:['browser','api','mcp'],
  api_only:['api'],browser_only:['browser']
 };
 const route=order[v.strategy||'auto'].map(k=>names[k]).filter(Boolean);
 return v.disable_fallback?route.slice(0,1):route;
}
