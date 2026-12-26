import {useEffect,useState} from 'react';
import {messageAudio,type Message} from './api';
export default function MessageAudio({message}:{message:Message}){
 const [url,setURL]=useState(''),[error,setError]=useState(''),[loading,setLoading]=useState(false),[attempt,setAttempt]=useState(0);
 // 用户点击播放后才下载音频，切换消息或卸载组件时终止请求并释放浏览器临时地址。
 useEffect(()=>{if(!attempt)return;const controller=new AbortController();let objectURL='';setLoading(true);
 void messageAudio(message.id,controller.signal).then(blob=>{objectURL=URL.createObjectURL(blob);setURL(objectURL);}).catch(e=>{if(!controller.signal.aborted)setError((e as Error).message);}).finally(()=>{if(!controller.signal.aborted)setLoading(false);});
 return()=>{controller.abort();if(objectURL)URL.revokeObjectURL(objectURL);};},[message.id,attempt]);
 return <div className="voice-message">{url?<audio controls src={url} preload="metadata" aria-label="播放语音消息"/>:<button className="button secondary" disabled={loading} onClick={()=>{setError('');setAttempt(n=>n+1);}}>{loading?'正在读取…':message.audio?.duration_ms?`▷ 语音 ${Math.ceil(message.audio.duration_ms/1000)}秒`:'▷ 语音回复'}</button>}{error&&<p role="alert">{error}</p>}{message.role==='user'&&<small>转写文字</small>}{message.audio?.transcript_only&&message.content&&<details><summary>查看语音文字</summary><p>{message.content}</p></details>}</div>;
}
