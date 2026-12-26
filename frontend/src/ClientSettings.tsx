import {useState} from 'react';
import {enablePush,disablePush} from './push';
import type {ClientPreferences} from '../../shared/client-preferences.ts';
import './client-settings.css';
// 客户端页面只负责当前浏览器的行为偏好与设备功能，服务端模型和网关在管理后台维护。
export default function ClientSettings({value,changed,error,connected}:{value:ClientPreferences;changed:(patch:Partial<ClientPreferences>)=>void;error:string;connected:boolean}){
 const [pushBusy,setPushBusy]=useState(false),[pushMessage,setPushMessage]=useState('');
 async function push(enable:boolean){setPushBusy(true);try{await (enable?enablePush():disablePush());setPushMessage(enable?'此浏览器已订阅关心与费用通知':'此浏览器已停用推送');}catch(e){setPushMessage((e as Error).message);}finally{setPushBusy(false);}}
 return <div className="client-settings"><div className="page-intro"><p className="eyebrow">THIS DEVICE</p><h1>客户端设置</h1><p>只影响当前浏览器，保存到本机，不修改助手模型、人格或服务器策略。</p></div>{error&&<p role="alert" className="form-error">{error}</p>}
  <section>
    <h2 id="theme-title">外观</h2>
    <div className="theme-choices" role="radiogroup" aria-labelledby="theme-title">
      {([['charcoal','炭黑'],['sky','晴空与草地']] as const).map(([theme,title])=>
        <label key={theme} className="theme-choice" data-swatch={theme}>
          <span aria-hidden="true" />
          {title}
          <input type="radio" name="client-theme" checked={value.theme===theme} onChange={()=>changed({theme})}/>
        </label>
      )}
    </div>
    {value.theme==='sky' && <label className="client-switch">
      <span>云景与草地背景</span>
      <input type="checkbox" checked={value.scenery} onChange={e=>changed({scenery:e.target.checked})}/>
    </label>}
  </section>
  <section><h2>显示与输入</h2><label>聊天文字大小<select value={value.fontSize} onChange={e=>changed({fontSize:Number(e.target.value)})}>{[14,16,18,20,22,24].map(n=><option key={n} value={n}>{n} px</option>)}</select></label><label>发送快捷键<select value={value.sendShortcut} onChange={e=>changed({sendShortcut:e.target.value as ClientPreferences['sendShortcut']})}><option value="enter">Enter发送，Shift + Enter换行</option><option value="ctrl_enter">Ctrl / ⌘ + Enter发送，Enter换行</option></select></label>{([['autoScroll','回复时自动滚动'],['notificationBanners','显示站内通知横幅'],['liveCaptions','显示通话实时字幕'],['bargeIn','允许本机说话打断助手']] as const).map(([key,label])=><label className="client-switch" key={key}><span>{label}</span><input type="checkbox" checked={value[key]} onChange={e=>changed({[key]:e.target.checked})}/></label>)}<p className="hint">通话打断还受服务端策略控制，关闭后仅停止本机快速语音打断。</p></section><section><h2>浏览器消息通知</h2><p>用于生活事件关心与费用提示；日程提醒由系统日历执行。</p><div className="button-row"><button className="button secondary" disabled={!connected||pushBusy} onClick={()=>void push(true)}>订阅浏览器通知</button><button className="button secondary" disabled={!connected||pushBusy} onClick={()=>void push(false)}>停用浏览器通知</button></div>{pushMessage&&<p role="status">{pushMessage}</p>}</section><section><h2>服务连接</h2><p>当前地址：<strong>{location.origin}</strong></p><p>{connected?'已连接个人后端':'后端尚未连接'}。PC网页由该服务提供；切换后端可直接打开另一服务的网页地址。</p></section><section><h2>服务管理</h2><p>模型、密钥、记忆策略、工具及服务器配置由独立后台管理。</p><a className="button secondary" href="/admin/" target="_blank" rel="noreferrer">打开独立管理后台</a></section></div>;
}
