import {useEffect,useState} from 'react';
import type {ModelEndpoint} from './api';
// 将额外连接参数按键值对编辑，区分仍在输入的临时行与已经加入配置的字段。
export default function ConnectionParameters({headers,query,changed,pendingChanged}:{headers:Record<string,string>;query:Record<string,string>;changed:(patch:Partial<ModelEndpoint>)=>void;pendingChanged?:(pending:boolean)=>void}){
 const [key,setKey]=useState(''),[value,setValue]=useState(''),[target,setTarget]=useState<'headers'|'query'>('headers'),[error,setError]=useState('');
 useEffect(()=>{pendingChanged?.(!!(key||value));},[key,value,pendingChanged]);
 useEffect(()=>()=>pendingChanged?.(false),[pendingChanged]);
 const add=()=>{const values=target==='headers'?headers:query;if(!key.trim()||Object.keys(values).some(k=>k.toLowerCase()===key.trim().toLowerCase())){setError('参数名称不能为空或重复');return;}changed({[target]:{...values,[key.trim()]:value}});setKey('');setValue('');setError('');};
 return <details className="advanced-fields"><summary>自定义 Header 与查询参数</summary><p className="hint">用于版本号、组织或区域等普通参数。API Key 请使用上方的鉴权引用。适配器仍负责生成协议必需的字段。</p>
 {(['headers','query'] as const).map(type=><div key={type}><strong>{type==='headers'?'HTTP Headers':'URL 查询参数'}</strong>{Object.entries(type==='headers'?headers:query).map(([k,v])=><div className="catalog-row" key={k}><label>{k}<input aria-label={`${type} ${k}`} value={v} onChange={e=>changed({[type]:{...(type==='headers'?headers:query),[k]:e.target.value}})}/></label><button type="button" className="text-button danger" onClick={()=>{const rest={...(type==='headers'?headers:query)};delete rest[k];changed({[type]:rest});}}>移除</button></div>)}</div>)}
 <label>参数位置<select value={target} onChange={e=>setTarget(e.target.value as typeof target)}><option value="headers">Header</option><option value="query">查询参数</option></select></label><div className="two-columns"><label>名称<input value={key} maxLength={128} onChange={e=>setKey(e.target.value)}/></label><label>值<input value={value} maxLength={2048} onChange={e=>setValue(e.target.value)}/></label></div><button type="button" className="button secondary" onClick={add}>添加参数</button>{error&&<p className="form-error" role="alert">{error}</p>}
 </details>;
}
