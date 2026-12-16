import {useEffect,useState,type FormEvent} from 'react';
import {LogOut,ShieldCheck} from 'lucide-react';
import AdminPanel from './AdminPanel';
import {api,adminLogin,adminLogout} from './api';

export default function App(){
 const [ready,setReady]=useState(false),[loading,setLoading]=useState(true),[token,setToken]=useState(''),[error,setError]=useState(''),[busy,setBusy]=useState(false);
 async function check(){setLoading(true);try{await api('/admin/catalog');setReady(true);setError('');}catch(e){setReady(false);if((e as {status?:number}).status!==401&&(e as {status?:number}).status!==403)setError((e as Error).message);}finally{setLoading(false);}}
 useEffect(()=>{void check();},[]);
 async function login(event:FormEvent){event.preventDefault();setBusy(true);setError('');try{await adminLogin(token.trim());setToken('');await check();}catch(e){setError((e as Error).message);}finally{setBusy(false);}}
 async function logout(){setBusy(true);setError('');try{await adminLogout();setReady(false);}catch(e){setError((e as Error).message);}finally{setBusy(false);}}
 return <div className="admin-app"><header className="admin-app-header"><a className="admin-app-brand" href="/admin/"><ShieldCheck size={23}/><strong>栖伴 · 服务管理后台</strong></a><div><a href="/" target="_blank" rel="noreferrer">打开聊天客户端</a>{ready&&<button className="text-button" disabled={busy} onClick={()=>void logout()}><LogOut size={16}/>退出管理登录</button>}</div></header><main className="admin-app-main">{loading?<p role="status">正在验证管理登录…</p>:ready?<>{error&&<p role="alert" className="form-error">{error}</p>}<AdminPanel saved={()=>{}}/></>:<section className="admin-login"><ShieldCheck size={30}/><h1>登录服务管理后台</h1><p>管理模型、密钥、记忆策略、工具和服务器。管理登录与聊天客户端分别保存，客户端登录不授予配置权限。</p><form className="stack" onSubmit={e=>void login(e)}><label>个人管理访问令牌<input type="password" autoComplete="current-password" value={token} maxLength={4096} disabled={busy} onChange={e=>setToken(e.target.value)} required/></label>{error&&<p role="alert" className="form-error">{error}</p>}<button className="button primary" disabled={busy||!token.trim()}>{busy?'正在验证…':'登录管理后台'}</button></form></section>}</main></div>;
}
