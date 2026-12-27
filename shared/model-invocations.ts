import definitions from '../backend/internal/companion/protocols/purpose_invocations.json' with {type:'json'};
import type {InvocationMode,ModelRole,ModelOperation,ModelProfile,ModelBinding,ModelEndpoint,ModelCatalog,ProtocolDefinition} from './contracts.ts';
import {invocationDefinitions,modelRoleDefinitions,modelRoleOrder} from './model-framework.ts';

export type RoleInvocationRules=Partial<Record<ModelRole,InvocationMode[]>>;
export const roleInvocationDefaults=definitions as Record<ModelRole,InvocationMode[]>;
export const invocationModes=Object.keys(invocationDefinitions) as InvocationMode[];
export const declaredModes=(op:ModelOperation):InvocationMode[]=>op.invocations??[op.invocation];
export const choiceID=(operation:string,mode:InvocationMode)=>`${operation}:${mode}`;
// 先核对业务用途允许的调用方式，再检查具体协议声明，避免只看能力名称就允许绑定。
export function purposeModeIssue(role:ModelRole,mode:InvocationMode,rules?:RoleInvocationRules):string{
 if((rules?.[role]??roleInvocationDefaults[role]).includes(mode))return '';
 const reason=role==='realtime_stt'?'需要持续输入音频并接收临时字幕与定稿':role==='realtime_tts'?'需要增量输入文字并持续接收音频':'当前用途没有对应的执行流程';
 return `${modelRoleDefinitions[role].name}用途不支持${invocationDefinitions[mode]?.name||mode}：${reason}。`;
}
export function protocolModeIssue(op:ModelOperation,mode:InvocationMode,protocol?:ProtocolDefinition):string{
 if(!protocol)return '协议兼容配置未注册，请先选择已安装的协议。';
 if(protocol.version!==op.adapter_version)return '协议兼容配置版本不一致，请先确认模型配置版本。';
 if(!protocol.capabilities.includes(op.capability)||!protocol.invocations.includes(mode)||!(protocol.capability_invocations?.[op.capability]??protocol.invocations).includes(mode))return `此协议未实现该能力的${invocationDefinitions[mode]?.name||mode}。`;
 if(mode==='async_callback'&&!protocol.task?.callback)return '请先在协议兼容配置中填写回调地址与验签参数。';
 return '';
}
export function toggleDeclaredMode(op:ModelOperation,mode:InvocationMode,checked:boolean):ModelOperation{
 const selected=new Set(declaredModes(op));if(checked)selected.add(mode);else selected.delete(mode);
 const invocations=invocationModes.filter(m=>selected.has(m));
 return {...op,invocations,invocation:invocations.includes(op.invocation)?op.invocation:invocations[0]??op.invocation};
}
// 获取用途的实际绑定，统一处理旧配置兼容和明确选择的操作。
export function effectiveBinding(catalog:Pick<ModelCatalog,'bindings'>,role:ModelRole):ModelBinding{
 const binding=catalog.bindings[role]??{model_id:''};
 if(binding.router_id||binding.mode==='off')return binding;
 if(!binding.model_id&&role==='tools')return effectiveBinding(catalog,'chat');
 if(!binding.model_id&&(role==='summary'||role==='information'))return effectiveBinding(catalog,'memory');
 return binding;
}
export function bindingOperation(model:ModelProfile,role:ModelRole,binding:ModelBinding):[string,ModelOperation]|undefined{
 const entries=Object.entries(model.operations||{});const capability=modelRoleDefinitions[role].capability;
 if(binding.operation)return entries.find(([id])=>id===binding.operation);
 const matches=entries.filter(([,op])=>op.capability===capability&&(!binding.invocation||declaredModes(op).includes(binding.invocation)));
 return matches.find(([id])=>id===capability)??(matches.length===1?matches[0]:undefined);
}
export type InvocationChoice={id:string;mode:InvocationMode;operation?:string;label:string;description:string;reason:string};
// 枚举当前模型可用于指定角色的协议操作，供模型下拉框与保存前校验共同使用。
export function bindingInvocationChoices(role:ModelRole,model:ModelProfile,endpoints:ModelEndpoint[],protocols:ProtocolDefinition[],rules?:RoleInvocationRules):InvocationChoice[]{
 const capability=modelRoleDefinitions[role].capability;
 const entries=Object.entries(model.operations||{}).filter(([,op])=>op.capability===capability);
 return invocationModes.flatMap(mode=>{
  const base={mode,label:invocationDefinitions[mode].name,description:invocationDefinitions[mode].description};
  const purposeIssue=purposeModeIssue(role,mode,rules);
  if(purposeIssue)return [{...base,id:`unsupported:${mode}`,reason:purposeIssue}];
  const declared=entries.filter(([,op])=>declaredModes(op).includes(mode));
  if(!declared.length){const protocolReasons=entries.map(([,op])=>protocolModeIssue(op,mode,protocols.find(p=>p.id===op.protocol_adapter)));return [{...base,id:`unavailable:${mode}`,reason:!entries.length?`此模型没有配置${modelRoleDefinitions[role].name}所需的能力。`:protocolReasons.every(Boolean)?protocolReasons[0]:`此模型尚未勾选${base.label}，请先在模型配置中启用。`}];}
  return declared.map(([id,op])=>{
   const protocol=protocols.find(p=>p.id===op.protocol_adapter);const endpoint=endpoints.find(e=>e.id===(op.connection_ref||model.endpoint_id));
   const reason=!model.enabled?'所选模型已停用。':protocolModeIssue(op,mode,protocol)||(!endpoint?'服务连接不存在。':!endpoint.enabled?'服务连接已停用。':'');
   return {...base,id:choiceID(id,mode),operation:id,description:`${protocol?.name||op.protocol_adapter} · 配置 ${id}${endpoint?' · '+endpoint.name:''}`,reason};
  });
 });
}
export function selectedBindingChoice(role:ModelRole,model:ModelProfile,binding:ModelBinding):string{
 const selected=bindingOperation(model,role,binding);return selected?choiceID(selected[0],binding.invocation??selected[1].invocation):'';
}
export function bindModel(role:ModelRole,model:ModelProfile|undefined,binding:ModelBinding,endpoints:ModelEndpoint[],protocols:ProtocolDefinition[],rules?:RoleInvocationRules):ModelBinding{
 const result={...binding,router_id:undefined,model_id:model?.id||'',operation:undefined,invocation:undefined};if(!model)return result;
 const available=bindingInvocationChoices(role,model,endpoints,protocols,rules).filter(c=>!c.reason);
 const sameMode=available.filter(c=>c.mode===binding.invocation);
 const defaultMode=available.filter(c=>model.operations?.[c.operation||'']?.invocation===c.mode);
 const candidates=sameMode.length?sameMode:defaultMode.length?defaultMode:available;
 const exact=candidates.find(c=>c.operation===binding.operation)??(candidates.length===1?candidates[0]:candidates.find(c=>c.operation===modelRoleDefinitions[role].capability));
 return exact?{...result,operation:exact.operation,invocation:exact.mode}:result;
}
export function routerChoices(catalog:ModelCatalog,role:ModelRole,rules?:RoleInvocationRules){
 return (catalog.routers||[]).filter(r=>r.enabled&&r.active).flatMap(router=>{
  const config=router.versions?.find(v=>v.version===router.active);
  return (config?.operations||[]).filter(o=>o.capability===modelRoleDefinitions[role].capability&&(!o.purposes?.length||o.purposes.includes(role))&&!purposeModeIssue(role,o.invocation,rules))
   .map(operation=>({router,operation,value:'route:'+router.id+':'+operation.id}));
 });
}
// 保存整份目录前复核各用途引用，修改模型操作也可能让原有的用途绑定失效。
export function catalogBindingsIssue(catalog:ModelCatalog,protocols:ProtocolDefinition[],rules?:RoleInvocationRules):string{
 for(const role of modelRoleOrder){
 const own=catalog.bindings[role];
 if(own?.mode==='off')continue;
 // 继承的调用方式由实际绑定的长期记忆用途校验，错误提示指向可修改的位置。
 if(role==='information'&&!own?.mode&&!own?.model_id&&!own?.router_id)continue;
 if((own?.mode==='fixed'||own?.mode==='prefer')&&!own.model_id&&!own.router_id)return modelRoleDefinitions[role].name+'需要选择模型。';
 if(own?.mode==='prefer'&&own.router_id)return '首选后降级需要使用普通模型。';
 if(catalog.global_routing?.enabled && !own?.router_id && !own?.model_id && role!=='embedding')continue;
 const binding=effectiveBinding(catalog,role);
 if(binding.router_id){
  const selected = routerChoices(catalog,role,rules).find(v=>v.router.id===binding.router_id&&v.operation.id===binding.operation&&v.operation.invocation===binding.invocation);
  if(!selected||binding.model_id)return modelRoleDefinitions[role].name+'：路由未发布、已停用或操作不兼容，请先调整功能模型或跟随关系。';
  continue;
 }
 if(!binding.model_id)continue;const model=catalog.models.find(m=>m.id===binding.model_id);if(!model)return `${modelRoleDefinitions[role].name}：所选模型不存在。`;if(!model.operations)continue;
  // Pausing preserves an existing binding. Check that it will work when
  // resumed, while keeping paused models out of the new selection list.
  const id=selectedBindingChoice(role,model,binding);const choice=bindingInvocationChoices(role,{...model,enabled:true},catalog.endpoints,protocols,rules).find(c=>c.id===id);
  if(!choice||choice.reason)return `${modelRoleDefinitions[role].name}：${choice?.reason||'原绑定的调用方式已取消或不兼容，请重新选择。'}`;
 }
 return '';
}
export function modelInvocationUsers(catalog:ModelCatalog,modelID:string):Record<string,Partial<Record<InvocationMode,string[]>>>{
 const out:Record<string,Partial<Record<InvocationMode,string[]>>>={};const model=catalog.models.find(m=>m.id===modelID);if(!model)return out;
 for(const role of modelRoleOrder){const binding=effectiveBinding(catalog,role);if(binding.model_id!==modelID)continue;const entry=bindingOperation(model,role,binding);if(!entry)continue;const mode=binding.invocation??entry[1].invocation;((out[entry[0]]??={})[mode]??=[]).push(modelRoleDefinitions[role].name);}
 return out;
}
