import {useEffect, useState, type FormEvent} from 'react';
import {ExternalLink, Eye, EyeOff, KeyRound, Leaf, LogOut, ShieldCheck, UserRound} from 'lucide-react';
import AdminPanel from './AdminPanel';
import {SaveSlot} from './SaveControl';
import {adminLogin, adminLogout, adminSession} from './api';

const secure = location.protocol === 'https:' || ['localhost','127.0.0.1','[::1]'].includes(location.hostname);
type Phase = 'loading' | 'offline' | 'setup' | 'login' | 'ready';

export default function App() {
  const [phase,setPhase] = useState<Phase>('loading');
  const [username,setUsername] = useState('');
  const [password,setPassword] = useState('');
  const [visible,setVisible] = useState(false);
  const [error,setError] = useState('');
  const [busy,setBusy] = useState(false);
  const [saveSlot,setSaveSlot] = useState<HTMLDivElement | null>(null);

  // 先查询当前管理员会话和服务状态，决定进入登录、配置引导或已认证页面。
  async function check(signal?:AbortSignal) {
    setPhase('loading');
    setError('');
    try {
      const session = await adminSession(signal);
      if (!signal?.aborted) setPhase(session.authenticated?'ready':session.configured?'login':'setup');
    } catch (e) {
      if (signal?.aborted) return;
      setPhase('offline');
      setError((e as Error).message);
    }
  }
  useEffect(()=>{
    const controller=new AbortController();
    if (secure) void check(controller.signal);
    return ()=>controller.abort();
  },[]);
  useEffect(()=>{
    if (phase!=='ready') return;
    const expired=()=>{setPhase('login');setError('管理会话已失效，请重新登录。');};
    window.addEventListener('admin-session-expired',expired);
    return ()=>window.removeEventListener('admin-session-expired',expired);
  },[phase]);

  // 提交账号和密码后由服务端签发会话，页面只维护登录阶段与失败反馈。
  async function login(event:FormEvent) {
    event.preventDefault();
    if (busy || !secure || !username.trim() || !password) return;
    setBusy(true);
    setError('');
    try {
      await adminLogin(username.trim(),password);
      setPhase('ready');
    } catch (e) {
      setError((e as Error).message);
    } finally {
      setBusy(false);
      setPassword('');
      setVisible(false);
    }
  }
  // 退出时同步结束远端会话，避免直接返回后台地址时继续使用旧登录状态。
  async function logout() {
    setBusy(true);
    setError('');
    try {
      await adminLogout();
      setPhase('login');
      setUsername('');
    } catch (e) {
      setError((e as Error).message);
    } finally { setBusy(false); }
  }
  const instructions=<>
    <p>在部署主机的项目目录打开 .env，填写管理员账号和 8 至 128 个字符的独立密码。</p>
    <code>PARTNER_ADMIN_USERNAME=admin<br/>PARTNER_ADMIN_PASSWORD=</code>
    <p>保存后重建应用容器，再刷新本页。</p>
    <code>docker compose up -d --force-recreate partner</code>
    <p>使用密码哈希或 partner.yaml 的部署，请修改原配置。更换账号或密码后，所有管理会话都会退出。</p>
  </>;
  return <div className="admin-app">
    <header className="admin-app-header">
      <a className="admin-app-brand" aria-label="栖伴 · 服务管理后台" href="/admin/"><Leaf size={23}/><strong>栖伴<span> · 服务管理后台</span></strong></a>
      <div className="admin-header-links">
        <a href="/" target="_blank" rel="noreferrer" aria-label="打开聊天客户端" title="打开聊天客户端"><ExternalLink size={17}/><span>打开聊天客户端</span></a>
        {phase==='ready'&&<button className="text-button" aria-label="退出管理登录" title="退出管理登录" disabled={busy} onClick={()=>void logout()}><LogOut size={17}/><span>退出管理登录</span></button>}
        <div className="admin-save-slot" ref={setSaveSlot}/>
      </div>
    </header>
    <main className="admin-app-main">
      {!secure?<section className="admin-login"><ShieldCheck/><h1>请使用安全连接</h1>
        <p>远程登录需要 HTTPS。也可以在部署主机上通过 localhost 或 127.0.0.1 打开管理后台。</p>
        <a href="/setup/voice">查看 HTTPS 接入方式</a></section>
      :phase==='ready'?<SaveSlot.Provider value={saveSlot}>{error&&<p role="alert" className="form-error">{error}</p>}<AdminPanel saved={()=>{}}/></SaveSlot.Provider>
      :phase==='loading'?<p role="status">正在检查管理会话…</p>
      :<section className="admin-login">
        <div className="account-icon"><ShieldCheck size={26}/></div>
        {phase==='setup'?<><h1>设置管理员账号</h1>{instructions}
          <button className="button primary" onClick={()=>void check()}>重新检查配置</button></>
        :phase==='offline'?<><h1>暂时无法登录</h1><p role="alert">{error}</p>
          <button className="button primary" onClick={()=>void check()}>重新连接</button></>
        :<>
          <h1>登录管理后台</h1>
          <form method="post" onSubmit={login}>
            <label htmlFor="account">管理员账号</label>
            <div className="account-field"><UserRound size={19}/>
              <input id="account" name="username" autoComplete="username" placeholder="输入账号" value={username} maxLength={128} disabled={busy} onChange={e=>setUsername(e.target.value)} required/>
            </div>
            <label htmlFor="password">密码</label>
            <div className="account-field"><KeyRound size={19}/>
              <input id="password" name="password" type={visible?'text':'password'} autoComplete="current-password" placeholder="输入密码" value={password} maxLength={256} disabled={busy} onChange={e=>setPassword(e.target.value)} required/>
              <button type="button" aria-label={visible?'隐藏密码':'显示密码'} onClick={()=>setVisible(!visible)}>{visible?<EyeOff size={19}/>:<Eye size={19}/>}</button>
            </div>
            {error&&<p role="alert" className="form-error">{error}</p>}
            <button type="submit" className="button primary" disabled={busy||!username.trim()||!password}>{busy?'正在登录…':'登录管理后台'}</button>
          </form>
          <details><summary>忘记账号或密码？</summary>{instructions}</details>
        </>}
      </section>}
    </main>
  </div>;
}
