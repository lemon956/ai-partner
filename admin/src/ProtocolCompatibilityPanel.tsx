import {useEffect,useState,useRef,type ReactNode} from 'react';
import type {ProtocolCompatibility,ProtocolDefinition} from './api';
import CatalogDialog from './CatalogDialog';
import {capabilityDefinitions,invocationDefinitions} from '../../shared/model-framework.ts';

// 编辑基于已有驱动的兼容协议，允许请求字段、响应映射和异步任务流程各自配置。
export default function ProtocolCompatibilityPanel({profiles,listedProfiles,editing,dirty,begin,close,drivers,changed,invalid,footer,busy,feedback,secretField}:{profiles:ProtocolCompatibility[];listedProfiles:ProtocolCompatibility[];editing:boolean;dirty:boolean;begin:(profiles:ProtocolCompatibility[])=>void;close:()=>void;drivers:ProtocolDefinition[];changed:(profiles:ProtocolCompatibility[])=>void;invalid:(message:string)=>void;footer:ReactNode;busy:boolean;feedback:ReactNode;secretField:(name:string,label:string)=>ReactNode}){
 const [selected,setSelected]=useState(''),[clone,setClone]=useState('openai.chat_completions');
 const [errors,setErrors]=useState<Record<string,string>>({});
 const profile=profiles.find(p=>p.id===selected);
 useEffect(()=>{invalid(Object.values(errors).find(Boolean)||'');},[errors,invalid]);
 useEffect(()=>()=>invalid(''),[invalid]);
 const update=(patch:Partial<ProtocolCompatibility>)=>{if(profile)changed(profiles.map(p=>p.id===profile.id?{...p,...patch}:p));};
 const driver=drivers.find(d=>d.id===profile?.driver);
 const add=()=>{const base=drivers.find(d=>d.id===clone)||drivers[0];if(!base)return;const entry:ProtocolCompatibility={id:`custom-${crypto.randomUUID().slice(0,8)}`,name:`${base.name} · 自定义兼容`,driver:base.id,version:1,paths:{},defaults:{},wire:{}};setErrors({});begin([...profiles,entry]);setSelected(entry.id);};
 const json=(field:'paths'|'defaults'|'fields'|'wire'|'errors'|'task'|'capability_invocations',label:string,description:string)=><JSONEditor key={`${profile!.id}:${field}`} label={label} description={description} value={profile![field]} fallback={field==='fields'?driver?.fields:undefined} changed={value=>update({[field]:value})} invalid={message=>setErrors(current=>({...current,[field]:message}))}/>;
 return <section aria-label="协议兼容配置"><p className="hint">驱动负责传输与编解码；兼容配置声明运营商的字段、路径、默认值与限制。使用相同请求格式的新运营商可以直接配置，不需修改后端。</p>
 <div className="catalog-toolbar"><label>选择驱动并建立兼容配置<select value={clone} onChange={e=>setClone(e.target.value)}>{drivers.map(d=><option key={d.id} value={d.id}>{d.name} · {d.id}</option>)}</select></label><button type="button" className="button primary" disabled={busy} onClick={add}>新增兼容配置</button></div>
 <div className="catalog-picker">{listedProfiles.map(p=><article key={p.id} className="catalog-service-card"><button type="button" className="catalog-service-open" onClick={()=>{setErrors({});begin(profiles);setSelected(p.id);}}><strong>{p.name}</strong><small>{p.id} → {p.driver}</small></button><button type="button" className="text-button" onClick={()=>{setErrors({});begin(profiles);setSelected(p.id);}}>编辑兼容配置</button><button type="button" className="text-button danger" disabled={busy} onClick={()=>changed(profiles.filter(v=>v.id!==p.id))}>从草稿移除</button></article>)}</div>
 {!listedProfiles.length&&<p className="catalog-empty">尚无自定义兼容配置。模型仍可直接使用内置方案，也可以复制驱动配置运营商差异。</p>}
 {editing&&profile&&<CatalogDialog title={`编辑兼容配置 · ${profile.name}`} description="保存后可在模型操作的兼容配置列表中选择。密钥使用连接中的引用，模板通过 {{secret}} 绑定。" busy={busy} dirty={dirty||Object.values(errors).some(Boolean)} close={()=>{close();setSelected('');setErrors({});}} footer={footer}>
  {feedback}<div className="profile-fields"><label>配置名称<input value={profile.name} onChange={e=>update({name:e.target.value})}/></label><label>配置 ID<input value={profile.id} onChange={e=>{const id=e.target.value;changed(profiles.map(p=>p.id===profile.id?{...p,id}:p));setSelected(id);}}/></label><label>传输与编解码驱动<select value={profile.driver} onChange={e=>update({driver:e.target.value})}>{drivers.map(d=><option key={d.id} value={d.id}>{d.name} · {d.id}</option>)}</select></label><label>兼容配置版本<input type="number" min={1} value={profile.version} onChange={e=>update({version:Number(e.target.value)})}/></label><p className="hint">{driver?.transport} · {driver?.framing}；版本改变后需更新引用它的模型操作。</p>
  <label>模型标识字段<select value={profile.model_field??driver?.model_field??''} onChange={e=>update({model_field:e.target.value})}><option value="">此接口不需要模型标识</option><option value="model_id">model_id</option><option value="resource_id">resource_id</option></select></label>
  <fieldset><legend>兼容能力</legend>{driver?.capabilities.map(cap=><label key={cap} className="catalog-check"><input type="checkbox" checked={(profile.capabilities||driver.capabilities).includes(cap)} onChange={e=>update({capabilities:e.target.checked?[...new Set([...(profile.capabilities||driver.capabilities),cap])]:(profile.capabilities||driver.capabilities).filter(c=>c!==cap)})}/>{capabilityDefinitions[cap].name}（{cap}）</label>)}</fieldset>
  <fieldset><legend>调用流程</legend>{driver?.invocations.map(mode=><label key={mode} className="catalog-check"><input type="checkbox" checked={(profile.invocations||driver.invocations).includes(mode)} onChange={e=>update({invocations:e.target.checked?[...new Set([...(profile.invocations||driver.invocations),mode])]:(profile.invocations||driver.invocations).filter(c=>c!==mode)})}/>{invocationDefinitions[mode].name}（{mode}）</label>)}</fieldset>
  <label>说明<textarea value={profile.description||''} onChange={e=>update({description:e.target.value})}/></label>
  {json('paths','操作路径','键为 chat、stt、query 等操作名，值为相对路径。未填写时继承驱动。')}
  {json('defaults','操作默认值','支持 parameters、media、execution。模型操作的显式填写优先，不会强制覆盖用户输入。')}
  {json('wire','请求、响应与事件兼容','支持 path、method、request、response、headers、query、multipart_fields、outgoing_events、incoming_events。gRPC 另配置 grpc.descriptor_set（Protobuf JSON）、wait_ready、finish_event、outgoing_by_type（按事件映射）、incoming_items（结果数组路径）、generate_item_ids；路径为 /包名.服务名/方法名。映射使用 JSON Pointer；不执行脚本。')}
  {driver?.invocations.includes('async_poll')&&json('task','任务提交、查询与回调兼容','支持 id_source、submit、query、cancel、callback。多模态任务结果映射到 /task_id、/state 和 /output；旧版录音任务仍使用 /text。callback 配置 public_base_url、secret_ref、signature_header、timestamp_header、event_header、canonical、incoming。签名模板支持 {{id}}、{{timestamp}}、{{body}}，以原始请求验签。')}
  {driver?.invocations.includes('async_callback')&&<fieldset><legend>任务回调验签</legend><button type="button" className="text-button" onClick={()=>update({task:{...profile.task,callback:{public_base_url:'https://your-public-host',secret_ref:'PARTNER_MODEL_CALLBACK_KEY',signature_header:'webhook-signature',timestamp_header:'webhook-timestamp',event_header:'webhook-id',algorithm:'sha256',encoding:'base64',signature_prefix:'v1,',secret_encoding:'base64',secret_prefix:'whsec_',canonical:'{{id}}.{{timestamp}}.{{body}}',tolerance_seconds:300}}})}>填入 Standard Webhooks 签名示例</button><p className="hint">地址必须可被服务方访问；路由为 /api/model-callbacks/任务ID。按服务方文档修改签名格式和结果映射。</p>{profile.task?.callback?.secret_ref&&secretField(profile.task.callback.secret_ref,'服务方回调签名密钥')}</fieldset>}
  <details className="advanced-fields"><summary>字段声明和错误解释</summary>{json('capability_invocations','各能力的调用流程','可按能力缩小驱动支持的流程，如 {"image":["request_response"]}。')}{json('fields','模型表单与校验字段','未配置时继承驱动；填写 [] 可移除提供商参数限制。每项包含 path、label、type，可选 min、max、options、required。')}{json('errors','错误码解释','按 code 或 http_status 匹配消息，只作为错误说明，不自动更换模型或运营商。')}</details>
  <p className="hint">移除配置请先关闭编辑，再使用列表中的移除按钮；保存时会检查引用完整性。</p>
  </div>
 </CatalogDialog>}
 </section>;
}
// JSON 输入暂时不完整时保留原始文本和解析提示，避免用户输入被立即重置。
function JSONEditor({label,description,value,fallback,changed,invalid}:{label:string;description:string;value:unknown;fallback?:unknown;changed:(value:unknown)=>void;invalid:(message:string)=>void}){
 const [text,setText]=useState(()=>value===undefined?'':JSON.stringify(value,null,2));
 const current=useRef(text);current.current=text;
 useEffect(()=>{let parsed:unknown;try{parsed=current.current.trim()?JSON.parse(current.current):undefined;}catch{setText(value===undefined?'':JSON.stringify(value,null,2));return;}if(JSON.stringify(parsed)!==JSON.stringify(value))setText(value===undefined?'':JSON.stringify(value,null,2));},[value]);
 return <label>{label}<textarea spellCheck={false} rows={7} value={text} placeholder={fallback?JSON.stringify(fallback,null,2):'留空继承；JSON 对象或数组'} onChange={e=>{setText(e.target.value);if(!e.target.value.trim()){changed(undefined);invalid('');return;}try{const parsed=JSON.parse(e.target.value);if(!parsed||typeof parsed!=='object')throw new Error();changed(parsed);invalid('');}catch{invalid(`${label}：请填写有效 JSON 对象或数组`);}}}/><span className="hint">{description}</span></label>;
}
