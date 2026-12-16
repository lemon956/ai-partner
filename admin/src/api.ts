export * from '../../shared/contracts.ts';
export class ApiError extends Error{constructor(message:string,readonly status=0){super(message);}}
const headers={'Content-Type':'application/json','X-Partner-Client':'admin'};
export async function api<T>(path:string,method='GET',value?:unknown,signal?:AbortSignal):Promise<T>{
 let response:Response;
 try{response=await fetch('/api'+path,{method,credentials:'same-origin',headers,signal,body:value===undefined?undefined:JSON.stringify(value)});}catch(e){if((e as Error).name==='AbortError')throw e;throw new ApiError('无法连接管理服务，请检查网络。');}
 if(!response.ok){const data=await response.json().catch(()=>({}));throw new ApiError(data.detail||`请求未完成（HTTP ${response.status}）`,response.status);}
 if(response.status===204)return undefined as T;
 return response.json();
}
export async function downloadConfig(){const response=await fetch('/api/admin/config/export',{credentials:'same-origin',headers});if(!response.ok)throw new ApiError('配置导出失败',response.status);const url=URL.createObjectURL(await response.blob());const link=document.createElement('a');link.href=url;link.download='partner-config-without-secrets.yaml';link.click();setTimeout(()=>URL.revokeObjectURL(url),1000);}

async function auth(method:string,token='') {
 const response=await fetch('/api/admin/auth/session',{method,credentials:'same-origin',headers:{'Content-Type':'application/json',...(token?{Authorization:'Bearer '+token}:{})},...(method==='POST'?{body:JSON.stringify({mode:'admin'})}:{})});
 if(!response.ok){const value=await response.json().catch(()=>({}));throw new Error(value.detail||'管理登录未完成');}
}
export const adminLogin=(token:string)=>auth('POST',token);
export const adminLogout=()=>auth('DELETE');
