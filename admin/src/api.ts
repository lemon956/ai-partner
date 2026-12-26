export * from '../../shared/contracts.ts';
export class ApiError extends Error{constructor(message:string,readonly status=0){super(message);}}
const headers={'Content-Type':'application/json','X-Partner-Client':'admin'};
// 统一管理后台请求的序列化和错误处理，业务组件只处理对应的配置与状态。
export async function api<T>(path:string,method='GET',value?:unknown,signal?:AbortSignal):Promise<T>{
 let response:Response;
 try{response=await fetch('/api'+path,{method,credentials:'same-origin',headers,signal,body:value===undefined?undefined:JSON.stringify(value)});}catch(e){if((e as Error).name==='AbortError')throw e;throw new ApiError('无法连接管理服务，请检查网络。');}
 if(response.status===401 && path!=='/admin/auth/session')window.dispatchEvent(new Event('admin-session-expired'));
 if(!response.ok){const data=await response.json().catch(()=>({}));throw new ApiError(data.detail||`请求未完成（HTTP ${response.status}）`,response.status);}
 if(response.status===204)return undefined as T;
 return response.json();
}
// 配置导出使用独立下载流程，避免把整份文件内容作为普通页面状态长期保留。
export async function downloadConfig(){const response=await fetch('/api/admin/config/export',{credentials:'same-origin',headers});if(!response.ok)throw new ApiError('配置导出失败',response.status);const url=URL.createObjectURL(await response.blob());const link=document.createElement('a');link.href=url;link.download='partner-config-without-secrets.yaml';link.click();setTimeout(()=>URL.revokeObjectURL(url),1000);}

export const adminSession=(signal?:AbortSignal)=>api<{authenticated:boolean;configured:boolean}>('/admin/auth/session','GET',undefined,signal);
export const adminLogin=(username:string,password:string)=>api('/admin/auth/session','POST',{username,password});
export const adminLogout=()=>api<void>('/admin/auth/session','DELETE');
