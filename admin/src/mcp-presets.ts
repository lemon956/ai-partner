import type {ToolSettings} from './api';
export type MCPConnection=ToolSettings['mcp'][number];
export const mcpPresets=[
 {id:'calculator',name:'计算器',category:'四则运算',description:'计算带小数、括号的表达式。',url:'builtin://calculator',key:'',mode:'内置',setup:'由栖伴直接计算，无需网络。',tools:{calculate:'计算表达式'}},
 {id:'time',name:'时区与日期',category:'时间换算',description:'换算不同时区的时间、计算日期间隔。',url:'builtin://time',key:'',mode:'内置',setup:'使用服务器内置的时区数据，支持夏令时。',tools:{convert_time:'跨时区换算',days_between:'计算相隔天数'}},
 {id:'playwright',name:'Playwright',category:'读取网页',description:'用隔离浏览器打开指定的公开网页并提取可读内容。',url:'builtin://playwright',key:'',mode:'本机浏览器',setup:'Docker 部署时先启动本地浏览器。直接运行 Go 服务时，需安装 Chrome 和 playwright-mcp。读取网页需要能访问目标网站。',tools:{browser_navigate:'打开网页并读取快照'}},
 {id:'context7',name:'Context7',category:'文档查询',description:'查询软件与开发工具的最新文档，适合技术话题。',url:'https://mcp.context7.com/mcp',key:'PARTNER_TOOL_CONTEXT7_KEY',mode:'官方托管',setup:'在 Context7 创建 API Key，填入本连接的令牌栏，以 Bearer 方式连接。',cost:'开源项目，官方托管服务的额度与费用按供应商规则。',source:'https://github.com/upstash/context7'},
 {id:'github',name:'GitHub',category:'仓库与动态',description:'查询仓库、Issue 和发布信息，默认使用只读入口。',url:'https://api.githubcopilot.com/mcp/readonly',key:'PARTNER_TOOL_GITHUB_KEY',mode:'官方托管 · 只读',setup:'填写具有所需读取权限的 GitHub PAT。可将 URL 改为自建兼容服务。',cost:'开源项目；托管服务的账户要求与 API 限额按 GitHub 规则。',source:'https://github.com/github/github-mcp-server'},
] as const;
export const localPresets = mcpPresets.filter(p=>'tools' in p);
export const hostedPresets = mcpPresets.filter(p=>'source' in p);
// 自定义连接与内置预设共用十个名额。读取工具目录之前，默认不开放任何工具。
export function createCustomMCP(existing:MCPConnection[]):MCPConnection {
 if(existing.length>=10)throw new Error('外部工具连接最多 10 个');
 let n=1;
 while(existing.some(c=>c.id==='mcp-'+n))n++;
 return {id:'mcp-'+n,url:'',api_key_env:'',enabled:false,allowed_tools:[]};
}

export function mcpSecretName(id:string) {
 return 'PARTNER_TOOL_MCP_'+(id||'CUSTOM').replace(/[^a-z0-9_]/gi,'_').toUpperCase()+'_KEY';
}

// 从预设生成独立的 MCP 连接配置，供用户确认地址、认证和工具权限。
export function createMCPConnection(presetID:string,existing:MCPConnection[]):MCPConnection{
 if(existing.length>=10)throw new Error('外部工具连接最多 10 个');
 const preset=mcpPresets.find(p=>p.id===presetID);
 if(!preset)throw new Error('未知的 MCP 预设');
 let id:string=preset.id,n=2;
 while(existing.some(c=>c.id===id))id=preset.id+'-'+n++;
 return {id,url:preset.url,api_key_env:preset.key,enabled:false,allowed_tools:("tools" in preset?Object.keys(preset.tools):[])};
}
export function connectionSaved(connection:MCPConnection,saved:MCPConnection[],pendingSecrets:string[]){
 return !pendingSecrets.includes(connection.api_key_env)&&saved.some(c=>c.id===connection.id&&c.url===connection.url&&c.api_key_env===connection.api_key_env);
}
