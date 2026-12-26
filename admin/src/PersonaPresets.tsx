import {useState} from 'react';
import {personaPresets} from './persona-presets';
// 预设用于快速填入可编辑的风格描述，最终对话采用保存到机器人配置中的内容。
export default function PersonaPresets({value,changed}:{value:string;changed:(value:string)=>void}){
 const [selected,setSelected]=useState<string>(personaPresets.find(p=>p.prompt===value)?.id||personaPresets[0].id);
 const [previous,setPrevious]=useState<string|null>(null),preset=personaPresets.find(p=>p.id===selected)!;
 return <div className="persona-presets"><h3>陪聊风格</h3><div className="persona-genders">{([{id:'female',label:'女性风格',symbol:'♀'},{id:'male',label:'男性风格',symbol:'♂'}] as const).map(group=><section className={'persona-gender '+group.id} key={group.id} aria-label={group.label}><h4><span aria-hidden="true">{group.symbol}</span>{group.label}<small>4 种</small></h4><div className="persona-options">{personaPresets.filter(p=>p.gender===group.id).map(p=><button key={p.id} type="button" aria-pressed={p.id===selected} onClick={()=>setSelected(p.id)}><strong>{p.name}</strong><span>{p.tag}</span></button>)}</div></section>)}</div>
  <div className="persona-preview" aria-live="polite"><strong>{preset.name}</strong><p>{preset.description}</p><details><summary>表达习惯</summary><p>{preset.prompt}</p></details><div className="catalog-actions"><button type="button" className="button secondary" disabled={value===preset.prompt} onClick={()=>{setPrevious(value);changed(preset.prompt);}}>应用到草稿</button>{previous!==null&&<button type="button" className="text-button" onClick={()=>{changed(previous);setPrevious(null);}}>恢复原风格</button>}</div><small>保存后生效 · 可继续编辑 · TTS 音色独立设置</small></div>
 </div>;
}
