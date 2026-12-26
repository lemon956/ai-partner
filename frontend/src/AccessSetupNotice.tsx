import {useEffect,useState} from 'react';
import type {AccessSetup} from '../../shared/contracts.ts';
import {currentBrowserRecordingBlockReason} from '../../shared/voice/recording-policy.ts';

// 根据服务端提供的入口状态展示连接引导，区别访问地址问题、证书准备状态和设备侧操作。
export default function AccessSetupNotice(){
 const [info,setInfo]=useState<AccessSetup|null>(null);
 const insecure=!!currentBrowserRecordingBlockReason();
 useEffect(()=>{if(!insecure)return;const controller=new AbortController();void fetch('/api/access/setup',{credentials:'omit',cache:'no-store',signal:controller.signal}).then(r=>r.ok?r.json():Promise.reject()).then(setInfo).catch(()=>{});return()=>controller.abort();},[insecure]);
 if(!insecure)return null;
 return <section className="voice-access-notice" aria-label="设置安全访问"><div><strong>当前 PC 通话需要安全连接</strong><p>服务器本机可使用 localhost 或 127.0.0.1 免证书访问；局域网访问请打开设置页配置 HTTPS。移动网页版暂未开放实时通话，安装证书不会开启它。</p>{info&&info.status!=='ready'&&<p>{info.message}</p>}<a href="/setup/voice" target="_blank" rel="noreferrer">设置安全访问</a>{info?.status==='ready'&&info.https_url&&<a href={info.https_url}>打开 HTTPS 入口</a>}</div>{info?.qr.setup&&<img className="voice-access-qr" src={info.qr.setup} alt="手机扫码设置安全访问"/>}</section>;
}
