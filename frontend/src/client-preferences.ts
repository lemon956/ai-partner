import {useEffect,useState} from 'react';
import {CLIENT_PREFERENCES_KEY,normalizeClientPreferences,type ClientPreferences} from '../../shared/client-preferences.ts';
function read(){try{return normalizeClientPreferences(JSON.parse(localStorage.getItem(CLIENT_PREFERENCES_KEY)||'null'));}catch{return normalizeClientPreferences(null);}}
// 加载本机偏好并在修改后写回浏览器存储，同一服务的其他设备可保留自己的主题和交互习惯。
export function useClientPreferences(){
 const [value,setValue]=useState(read),[error,setError]=useState('');
 useEffect(()=>{const changed=(event:StorageEvent)=>{if(event.key===null||event.key===CLIENT_PREFERENCES_KEY)setValue(read());};window.addEventListener('storage',changed);return()=>window.removeEventListener('storage',changed);},[]);
 function save(patch:Partial<ClientPreferences>){const next=normalizeClientPreferences({...value,...patch});try{localStorage.setItem(CLIENT_PREFERENCES_KEY,JSON.stringify(next));setValue(next);setError('');}catch{setError('浏览器无法保存本地设置，请检查存储权限。');}}
 return{value,save,error};
}
