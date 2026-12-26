import {lazy,Suspense,useState} from 'react';
import {Plus,MessageCircle,Power} from 'lucide-react';
import type {RobotProfile} from '../../shared/contracts';
import type {BiographyLibrary} from '../../shared/biography';
import PersonaPresets from './PersonaPresets';
import './companion-library.css';
const PortraitPanel=lazy(()=>import('./PortraitPanel'));
// 每个机器人单独维护启用状态、称呼和人物档案引用，个人长期记忆的共享范围由记忆设置控制。
export default function RobotPanel({robots,library,changed,defaultName}:{robots:RobotProfile[];defaultName:string;library:BiographyLibrary;changed:(value:RobotProfile[])=>void}){
 const [selected,setSelected]=useState(robots[0]?.id||'');
 const current=robots.find(r=>r.id===selected)||robots[0];
 const update=(patch:Partial<RobotProfile>)=>changed(robots.map(r=>r.id===current.id?{...r,...patch}:r));
 return <div className="robot-manager"><div className="admin-section-heading"><div><h2>机器人管理</h2><p>独立名字与交流风格，绑定人物档案；启用后出现在客户端侧栏。</p></div><button type="button" className="button secondary" disabled={robots.length>=24} onClick={()=>{const id='robot_'+crypto.randomUUID().replaceAll('-','').slice(0,20);changed([...robots,{id,name:'新机器人',enabled:true,biography_id:'',persona:''}]);setSelected(id);}}><Plus size={16}/>添加机器人</button></div>
 <div className="robot-workspace"><nav className="robot-list" aria-label="机器人列表">{robots.map(r=><button type="button" key={r.id} aria-pressed={r.id===current?.id} onClick={()=>setSelected(r.id)}><span className="bio-avatar">{r.name.slice(0,1)||<MessageCircle size={20}/>}</span><span><strong>{r.name||'未命名机器人'}</strong><small>{r.enabled?'已启用':'已停用'}{r.biography_id?' · 已绑定档案':' · 未绑定档案'}</small></span><Power size={16}/></button>)}</nav>
 {current&&<section className="robot-editor" aria-label="机器人配置"><div className="robot-editor-heading"><h3>{current.name}</h3><label className="admin-checkbox"><input type="checkbox" checked={current.enabled} onChange={e=>update({enabled:e.target.checked})}/><span>启用此机器人</span></label></div>
 <div className="two-columns"><label>机器人名称<input maxLength={48} required value={current.name} onChange={e=>update({name:e.target.value})}/></label><label>绑定人物档案<select value={current.biography_id} onChange={e=>update({biography_id:e.target.value})}><option value="">不使用人物档案</option>{library.profiles.filter(p=>p.reviewed).map(p=><option key={p.id} value={p.id}>{p.content.name} · {p.title}</option>)}</select></label></div>
 <label className="robot-user-name">专属称呼<input value={current.user_name||''} placeholder={defaultName?'留空使用默认称呼「'+defaultName+'」':'留空跟随个人资料'} onChange={e=>update({user_name:e.target.value})} />
 <small className="hint">仅此机器人在聊天和通话中使用，最多 48 个字符。留空跟随{defaultName?'默认称呼「'+defaultName+'」':'个人资料中的默认称呼'}。</small></label>
 <Suspense fallback={<p>正在加载通话形象…</p>}><PortraitPanel key={current.id} id={current.portrait_id} frame={current.portrait_frame} selected={robots.filter(r=>r.id!==current.id).map(r=>r.portrait_id||'')} changed={(portrait_id,portrait_frame)=>update({portrait_id,portrait_frame})}/></Suspense>
 <PersonaPresets value={current.persona} changed={persona=>update({persona})}/><label>交流风格<textarea rows={6} maxLength={10000} placeholder="留空使用通用交流原则" value={current.persona} onChange={e=>update({persona:e.target.value})}/></label>
 <p className="hint">停用后保留已有聊天与通话。个人长期记忆由所有机器人共享；人物背景和会话各自独立。</p>
 </section>}</div></div>;
}
