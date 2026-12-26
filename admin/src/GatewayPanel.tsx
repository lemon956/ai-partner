import {useEffect,useState} from 'react';
import {ArrowRight,Check,Cloud,Download,Globe,Network,RefreshCw,Send,Shield,Terminal} from 'lucide-react';
import {api,type GatewayOptions} from './api';
import './gateway.css';
type GatewayState={configured:boolean;reachable:boolean;http_port:number;https_port:number;applied:{options:GatewayOptions;applied_at:string;hash:string}|null};
export const defaultGateway:GatewayOptions={mode:'http',host:'',upstream:'partner:8000',http_port:8080,https_port:9443,redirect_http:true};
export default function GatewayPanel({value,changed,revision,dirty,blocked,applied}:{value:GatewayOptions;changed:(g:GatewayOptions)=>void;revision:string;dirty:boolean;blocked:boolean;applied:()=>void}){
 const [state,setState]=useState<GatewayState|null>(null),[busy,setBusy]=useState(''),[error,setError]=useState(''),[message,setMessage]=useState(''),[preview,setPreview]=useState<{caddyfile:string;public_url:string}|null>(null);
 const g={...defaultGateway,...value};
 const set=(patch:Partial<GatewayOptions>)=>{setMessage('');setPreview(null);changed({...g,...patch});};
 // 读取服务端当前入口、网关执行状态和回执，页面草稿和已应用配置需要分开显示。
 async function load(){try{setState(await api<GatewayState>('/admin/gateway'));}catch(e){setError((e as Error).message);}}
 useEffect(()=>{void load();},[]);
 const mismatch=!!state&&(g.http_port!==state.http_port||g.https_port!==state.https_port);
 const same=!!state?.applied&&JSON.stringify(state.applied.options)===JSON.stringify(g);
 // 分派预览、应用与下载操作，反馈中区分配置已生成和网关已实际生效。
 async function action(kind:'preview'|'apply'|'bundle'){
  setBusy(kind);setError('');setMessage('');
  try{
   if(kind==='preview')setPreview(await api<{caddyfile:string;public_url:string}>('/admin/gateway/preview','POST',g));
   if(kind==='apply'){const result=await api<{message:string}>('/admin/gateway/apply','POST',{revision});setMessage(result.message);applied();await load();}
   if(kind==='bundle'){const r=await fetch('/api/admin/gateway/bundle',{method:'POST',credentials:'same-origin',headers:{'Content-Type':'application/json','X-Partner-Client':'admin'},body:JSON.stringify(g)});if(!r.ok){const e=await r.json();throw new Error(e.detail||'部署包生成失败');}const url=URL.createObjectURL(await r.blob()),a=document.createElement('a');a.href=url;a.download='partner-gateway.zip';a.click();setTimeout(()=>URL.revokeObjectURL(url),1000);setMessage('部署包已生成，不含密钥。');}
  }catch(e){setError((e as Error).message);}finally{setBusy('');}
 }
 const publishReason=dirty?'请先保存本页设置':mismatch?'请先更新网关端口映射':!state?.reachable?'请先启动内置网关':'';
 return <div className="gateway-panel"><div className="gateway-status"><span className={'gateway-indicator '+(state?.reachable?'online':'')}/><strong>{state?.reachable?'网关已连接':'网关待连接'}</strong><span>{same&&!dirty?'已发布':state?.applied?'有待发布配置':'尚未发布'}</span><button type="button" className="text-button" onClick={()=>void load()} aria-label="刷新网关状态"><RefreshCw size={15}/></button></div>
  <div className="gateway-flow" aria-label="网关访问链路"><div><Globe size={23}/><span>客户端</span></div><ArrowRight size={18}/><div className="gateway-flow-center"><Shield size={23}/><span>Caddy 网关</span></div><ArrowRight size={18}/><div><Network size={23}/><span>后端服务</span></div></div>
  <div className="gateway-modes" role="group" aria-label="网关模式">{([{id:'http',name:'HTTP 网关',label:'局域网 / 普通转发',icon:Network},{id:'local_ca',name:'局域网 HTTPS',label:'本地证书',icon:Shield},{id:'public_https',name:'公网 HTTPS',label:'域名证书',icon:Cloud}] as const).map(m=><button type="button" key={m.id} aria-pressed={g.mode===m.id} onClick={()=>set({mode:m.id})}><m.icon size={22}/><strong>{m.name}</strong><span>{m.label}</span>{g.mode===m.id&&<Check size={14}/>}</button>)}</div>
  <div className="two-columns"><label>{g.mode==='public_https'?'公网域名':'域名或 IP'}<input value={g.host} placeholder={g.mode==='public_https'?'partner.example.com':'192.168.1.15'} onChange={e=>set({host:e.target.value})}/><span className="hint">不含协议、端口或路径；HTTP 可留空匹配全部主机。</span></label><label>转发到<input value={g.upstream} placeholder="partner:8000" onChange={e=>set({upstream:e.target.value})}/><span className="hint">内置部署保留 partner:8000。</span></label></div>
  <div className="two-columns"><label>对外 HTTP 端口<input type="number" min={1} max={65535} value={g.http_port} onChange={e=>set({http_port:Number(e.target.value)})}/></label><label>对外 HTTPS 端口<input type="number" min={1} max={65535} value={g.https_port} onChange={e=>set({https_port:Number(e.target.value)})}/></label></div>
  {g.mode!=='http'&&<label className="admin-checkbox"><input type="checkbox" checked={g.redirect_http} onChange={e=>set({redirect_http:e.target.checked})}/><span>HTTP 自动跳转 HTTPS</span></label>}
  {g.mode==='public_https'&&<p className="hint">域名需指向本服务器，证书验证的公网 80 / 443 流量需到达网关。</p>}
  {mismatch&&<p className="gateway-notice">当前端口映射：HTTP {state?.http_port} / HTTPS {state?.https_port}。修改后需先更新部署映射。</p>}
  {error&&<p className="form-error" role="alert">{error}</p>}{message&&<p className="gateway-notice" role="status">{message}</p>}
  <div className="gateway-actions"><button type="button" className="button secondary" disabled={blocked||!!busy} onClick={()=>void action('preview')}>预览配置</button><button type="button" className="button secondary" disabled={blocked||!!busy} onClick={()=>void action('bundle')}><Download size={15}/>导出部署包</button><button type="button" className="button primary" disabled={blocked||!!busy||!!publishReason} title={publishReason} onClick={()=>void action('apply')}><Send size={15}/>{busy==='apply'?'发布中…':'发布到网关'}</button></div>{publishReason&&<p className="hint">{publishReason}</p>}
  {preview&&<div className="gateway-preview">{preview.public_url&&<a href={preview.public_url} target="_blank" rel="noreferrer">{preview.public_url}</a>}<pre>{preview.caddyfile}</pre></div>}
  {state?.applied&&<div className="gateway-applied"><Check size={15}/><span>最近发布：{new Date(state.applied.applied_at).toLocaleString()}</span></div>}
  <details className="advanced-fields" open={!!state&&!state.reachable}><summary><Terminal size={15}/>首次启动与端口映射</summary><p>先在服务器启动网关，后续域名、证书模式和转发规则可在此保存并发布。</p><code>sudo docker compose --profile gateway up -d --build partner gateway</code><p>端口映射由 .env 的 PARTNER_GATEWAY_HTTP_PORT / PARTNER_GATEWAY_HTTPS_PORT 控制；默认 8080 / 9443。下载的部署包包含配置与部署参数。</p><small>发布由网关校验；失败恢复原配置。HTTPS 证书与外部入口仍需实际验证。</small></details>
 </div>;
}
