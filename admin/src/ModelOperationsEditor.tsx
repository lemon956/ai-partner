import {useEffect,useState} from 'react';
import {Plus,Trash2} from 'lucide-react';
import type {Capability,InvocationMode,ModelEndpoint,ModelOperation,ModelProfile,ProtocolDefinition,ServiceOptions} from './api';
import {capabilityKind,kindNames,blankOperation,selectOperationProtocol} from './model-operations';
import {at,put} from './config-draft';
import {capabilityDefinitions} from '../../shared/model-framework.ts';
import {invocationDefinitions} from '../../shared/model-framework.ts';
import {declaredModes,invocationModes,protocolModeIssue,toggleDeclaredMode} from '../../shared/model-invocations.ts';
import {UnavailableHint} from './InvocationSelect';

// 模型可按能力定义不同协议和调用方式。编辑时同步校验参数类型、媒体格式与执行限制。
export default function ModelOperationsEditor({model,endpoints,options,names,changed,invalid,inUse={}}:{model:ModelProfile;endpoints:ModelEndpoint[];options:ServiceOptions|null;names:Record<Capability,string>;changed:(patch:Partial<ModelProfile>)=>void;invalid:(message:string)=>void;inUse?:Record<string,Partial<Record<InvocationMode,string[]>>>}){
 const [selected,setSelected]=useState('');
 const [errors,setErrors]=useState<Record<string,string>>({});
 useEffect(()=>{invalid(Object.values(errors).find(Boolean)||'');},[errors,invalid]);
 useEffect(()=>()=>invalid(''),[invalid]);
 const invalidJSON=(key:string)=>(message:string)=>setErrors(current=>({...current,[key]:message}));
 const protocols=options?.adapters||[];
 const entries=Object.entries(model.operations||{});
 const active=entries.find(([id])=>id===selected)||entries[0];
 const update=(id:string,op:ModelOperation)=>{
  const operations={...model.operations,[id]:op};changed({operations,capabilities:[...new Set(Object.values(operations).map(op=>op.capability))]});
 };
 const protocol=active&&protocols.find(p=>p.id===active[1].protocol_adapter);
 const add=(cap:Capability)=>{let id=cap as string;let n=2;while(model.operations?.[id])id=`${cap}-${n++}`;update(id,blankOperation(cap,model.endpoint_id));setSelected(id);};
 const changeProtocol=(id:string,old:ModelOperation,p:ProtocolDefinition)=>update(id,selectOperationProtocol(old,p));
 return <section className="model-operation-editor" aria-label="模型协议与操作">
  <label>模型类型<select value={model.kind||'composite'} onChange={e=>changed({kind:e.target.value as ModelProfile['kind']})}>{Object.entries(kindNames).map(([kind,name])=><option key={kind} value={kind}>{name}</option>)}</select></label>
  <p className="hint">先配置模型能力与协议，再勾选模型实际提供的调用方式。用途绑定从已勾选且兼容的方式中选择；勾选只代表你的配置声明，可在下方分别测试。</p>
  {!protocols.length?<p className="form-error" role="alert">后端未提供协议目录，请部署新版后端后再编辑。</p>:<>
  <div className="operation-add"><label>添加能力操作<select aria-label="添加能力操作" value="" onChange={e=>{if(e.target.value)add(e.target.value as Capability);}}><option value="">选择要添加的能力</option>{(Object.keys(names)as Capability[]).filter(c=>model.kind==='composite'||!model.kind||capabilityKind(c)===model.kind).map(c=><option key={c} value={c}>{names[c]}</option>)}</select></label><Plus size={18}/></div>
  <nav className="catalog-nav" aria-label="模型操作">{entries.map(([id,op])=><button key={id} type="button" aria-pressed={id===active?.[0]} onClick={()=>setSelected(id)}>{names[op.capability]} · {id}</button>)}</nav>
  {!active&&<p className="form-error" role="alert">请至少添加一个模型操作。</p>}
  {active&&(()=>{const [id,op]=active;return <div className="operation-fields" key={id}>
   <div className="catalog-row"><strong>操作标识：{id}</strong><button type="button" className="text-button danger" disabled={entries.length===1} onClick={()=>{const operations={...model.operations};delete operations[id];const billing_targets={...model.billing_targets};delete billing_targets[id];changed({operations,billing_targets:Object.keys(billing_targets).length?billing_targets:undefined,capabilities:[...new Set(Object.values(operations).map(op=>op.capability))]});}}><Trash2 size={15}/>移除此操作</button></div>
   <p className="hint">{capabilityDefinitions[op.capability].description}</p><label>服务连接<select value={op.connection_ref||model.endpoint_id} onChange={e=>update(id,{...op,connection_ref:e.target.value})}>{endpoints.map(e=><option key={e.id} value={e.id}>{e.name}{e.enabled?'':'（停用）'}</option>)}</select></label>
   <label>协议兼容配置<select value={op.protocol_adapter} onChange={e=>{const p=protocols.find(p=>p.id===e.target.value);if(p)changeProtocol(id,op,p);}}>{!protocol&&<option value={op.protocol_adapter} disabled>{op.protocol_adapter?'未注册：'+op.protocol_adapter:'请选择兼容配置'}</option>}{protocols.filter(p=>p.capabilities.includes(op.capability)).map(p=><option key={p.id} value={p.id}>{p.name} · v{p.version}</option>)}</select></label>
   {protocol?.description&&<p className="hint">{protocol.description}</p>}
   <fieldset className="invocation-modes"><legend>模型提供的调用方式（可多选）</legend>{invocationModes.map(mode=>{const checked=declaredModes(op).includes(mode);const users=inUse[id]?.[mode]||[];const reason=protocolModeIssue(op,mode,protocol)||(checked&&users.length?`${users.join('、')}正在使用此调用方式，请先在用途绑定中改用其他方式并保存。`:'');return <UnavailableHint key={mode} reason={reason}><label className="invocation-mode"><input type="checkbox" checked={checked} disabled={!!reason&&(!checked||users.length>0)} onChange={e=>update(id,toggleDeclaredMode(op,mode,e.target.checked))}/><span>{invocationDefinitions[mode].name}<small>{invocationDefinitions[mode].description}</small></span></label></UnavailableHint>;})}</fieldset>
   {!declaredModes(op).length&&<p className="form-error" role="alert">请至少勾选一种调用方式。</p>}
   {declaredModes(op).length>1&&<label>默认调用方式<select value={op.invocation} onChange={e=>update(id,{...op,invocation:e.target.value as InvocationMode})}>{declaredModes(op).map(mode=><option key={mode} value={mode}>{invocationDefinitions[mode]?.name||mode}</option>)}</select><span className="hint">用途没有单独指定方式时使用此默认值；已保存的明确绑定保持不变。</span></label>}
   <p className="catalog-binding-detail">{protocol?.transport} · {protocol?.framing} · 兼容配置版本 {op.adapter_version} · 驱动 {protocol?.driver||protocol?.id}</p>{protocol&&protocol.version!==op.adapter_version&&<button type="button" className="button secondary" onClick={()=>update(id,{...op,adapter_version:protocol.version})}>确认更新为兼容配置版本 {protocol.version}</button>}
   {op.capability==='chat'&&['openai.chat_completions','openai.responses'].includes(protocol?.driver||protocol?.id||'')&&
     <label className="catalog-check">
       <input type="checkbox" checked={op.parameters.generation?.structured_output==='json_schema'}
         onChange={e=>update(id,{...op,parameters:{...op.parameters,generation:{...op.parameters.generation,structured_output:e.target.checked?'json_schema':undefined}}})}/>
       记忆任务使用严格 JSON Schema
       <span className="hint">仅在模型支持严格结构化输出时开启。未开启时使用 JSON 模式与本地校验。</span>
     </label>}
   {protocol?.native_tools&&op.capability==='chat'&&<label className="catalog-check"><input type="checkbox" checked={op.parameters.generation?.native_tools===true} onChange={e=>update(id,{...op,parameters:{...op.parameters,generation:{...op.parameters.generation,native_tools:e.target.checked}}})}/>工具规划使用原生函数协议<span className="hint">启用后接收工具参数增量并回送实际执行结果；仍经过允许列表和写操作校验。</span></label>}
   <div className="two-columns">{protocol?.fields?.filter(f=>!f.capabilities||f.capabilities.includes(op.capability)).map(f=><label key={f.path}>{f.label}{f.required?' *':''}{f.type==='boolean'?<input type="checkbox" checked={at(op,f.path)===true} onChange={e=>update(id,put(op,f.path,e.target.checked))}/>:f.type==='json'?<OperationJSON key={f.path} invalid={invalidJSON(id+f.path)} value={at(op,f.path)} changed={value=>update(id,put(op,f.path,value))}/>:f.type==='select'?<select value={String(at(op,f.path)??'')} onChange={e=>update(id,put(op,f.path,e.target.value))}>{f.options?.map(v=><option key={v} value={v}>{v||'使用默认'}</option>)}</select>:<input placeholder={String(at(protocol?.defaults||{},f.path)??'')} type={f.type==='number'?'number':'text'} min={f.min} max={f.max} step={f.step||1} value={String(at(op,f.path)??'')} onChange={e=>update(id,put(op,f.path,f.type==='number'?(e.target.value===''?undefined:Number(e.target.value)):e.target.value))}/>}</label>)}</div>
   {!!protocol?.input_sources?.length&&<label>媒体输入方式<select value={op.media?.input_source||protocol.input_sources[0]} onChange={e=>update(id,{...op,media:{...op.media,input_source:e.target.value}})}>{protocol.input_sources.map(source=><option key={source} value={source}>{({upload:'上传文件',inline:'内联图片或数据',stream:'连续音频流',accessible_url:'供应商可访问的 URL'}as Record<string,string>)[source]||source}</option>)}</select></label>}
   {declaredModes(op).some(mode=>['async_poll','async_callback'].includes(mode))&&op.capability==='stt'&&<div className="catalog-warning"><p>URL 输入需要使用服务方可访问的地址，可按公网或内网部署环境配置暂存。也可在能力测试里直接提交音频 URL。任务状态与结果保存在数据库，页面或服务重启后可按任务 ID 继续查询。</p><label>媒体暂存根地址<input type="url" value={op.media?.public_base_url||''} placeholder="https://服务方可访问的地址" onChange={e=>update(id,{...op,media:{...op.media,public_base_url:e.target.value}})}/></label></div>}
   {protocol?.transport==='websocket'&&<p className="hint">供应商的采样率和声道数由兼容配置声明；PCM 驱动会与客户端音频格式转换。</p>}
   <details className="advanced-fields"><summary>操作路径、扩展参数与执行策略</summary><label>完整参数 JSON<OperationJSON key={id+':parameters'} value={op.parameters} invalid={invalidJSON(id+':parameters')} changed={value=>update(id,{...op,parameters:value as ModelOperation['parameters']})}/></label><label>媒体参数 JSON<OperationJSON key={id+':media'} value={op.media} invalid={invalidJSON(id+':media')} changed={value=>update(id,{...op,media:value as ModelOperation['media']})}/></label><p className="hint">路径留空使用协议默认值。此处只影响当前操作，不改变其他模型。</p>{Object.entries(protocol?.paths||{}).map(([key,path])=><label key={key}>{key} 路径<input value={op.paths?.[key]||''} placeholder={path} onChange={e=>update(id,{...op,paths:{...op.paths,[key]:e.target.value}})}/></label>)}<label>超时上限（秒，0 使用默认）<input type="number" min={0} value={op.execution?.timeout_seconds||0} onChange={e=>update(id,{...op,execution:{...op.execution,timeout_seconds:Number(e.target.value)}})}/></label>{declaredModes(op).includes('async_poll')&&<label>查询间隔（毫秒，0 使用默认）<input type="number" min={0} value={op.execution?.poll_interval_ms||0} onChange={e=>update(id,{...op,execution:{...op.execution,poll_interval_ms:Number(e.target.value)}})}/></label>}</details>
  </div>})()}
  </>}
 </section>;
}

// 复杂参数以 JSON 文本编辑，解析有效后再写入结构化配置，保留未完成输入供用户继续修改。
function OperationJSON({value,changed,invalid}:{value:unknown;changed:(value:unknown)=>void;invalid:(message:string)=>void}){const [text,setText]=useState(()=>JSON.stringify(value??{},null,2)),[error,setError]=useState('');const serialized=JSON.stringify(value??{},null,2);useEffect(()=>{if(!error)setText(serialized);},[serialized]);useEffect(()=>()=>invalid(''),[]);return <><textarea value={text} onChange={e=>{setText(e.target.value);try{const parsed=JSON.parse(e.target.value);if(!parsed||typeof parsed!=='object'||Array.isArray(parsed))throw new Error();changed(parsed);setError('');invalid('');}catch{setError('JSON 格式无效，请填写对象');invalid('模型参数 JSON 格式无效');}}}/>{error&&<span className="form-error">{error}</span>}</>;}
