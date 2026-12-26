import {declaredModes,protocolModeIssue} from '../../shared/model-invocations.ts';
import type {Capability,ModelEndpoint,ModelOperation,ModelProfile,ProtocolDefinition} from '../../shared/contracts.ts';
export {modelKindNames as kindNames} from '../../shared/model-framework.ts';
export const capabilityKind=(cap:Capability)=>({audio_generation:'audio_generation',video:'video',video_understanding:'generation',chat:'generation',vision:'generation',image:'image',stt:'transcription',stt_stream:'transcription',tts:'speech',tts_stream:'speech',embedding:'embedding',rerank:'rerank'} as const)[cap];
// 从协议声明生成一份操作初始值，把能力、调用方式和参数字段配套创建。
export function makeOperation(capability:Capability,protocol:ProtocolDefinition,connection_ref:string):ModelOperation{
 const modes=operationModes(protocol,capability);
 const base={capability,protocol_adapter:protocol.id,adapter_version:protocol.version,invocation:modes.includes('server_stream')&&['chat','vision'].includes(capability)?'server_stream':modes[0],connection_ref,parameters:{},media:{},execution:{}} as ModelOperation;
 let op=mergeObjects(protocol.defaults||{},base) as ModelOperation;
 // Select defaults come from the declared field contract, never a provider-name branch.
 for(const field of protocol.fields||[]){if(field.capabilities&&!field.capabilities.includes(capability))continue;if(field.type==='select'&&field.options?.length&&!field.options.includes('')){const parts=field.path.split('.');let target=op as unknown as Record<string,unknown>;for(const key of parts.slice(0,-1)){target[key]??={};target=target[key]as Record<string,unknown>;}target[parts.at(-1)!]??=field.options[0];}}
 return op;
}
export const usesConnection=(model:ModelProfile,id:string)=>model.endpoint_id===id||Object.values(model.operations||{}).some(op=>op.connection_ref===id);
export const operationModelName=(model:ModelProfile)=>Object.values(model.operations||{})[0]?.parameters.model_id||Object.values(model.operations||{})[0]?.parameters.resource_id||model.model;
// 检查已编辑的操作能否被所选协议执行，及早提示缺少标识、能力不符等问题。
export function operationsIssue(model:ModelProfile,endpoints:ModelEndpoint[],protocols:ProtocolDefinition[]):string{
 if(model.operations&&Object.keys(model.operations).length===0)return '请添加至少一个模型操作';
 for(const [id,op]of Object.entries(model.operations||{})){
  if(model.kind&&model.kind!=='composite'&&capabilityKind(op.capability)!==model.kind)return `${model.name} / ${id}：模型类型与能力不匹配，请移除不兼容操作或切换类型`;
  const p=protocols.find(p=>p.id===op.protocol_adapter);
  if(!p||p.version!==op.adapter_version)return `${model.name} / ${id}：协议适配器或版本不可用`;
  const modes=declaredModes(op);if(!modes.length)return `${model.name} / ${id}：请至少勾选一种调用方式`;
  if(new Set(modes).size!==modes.length)return `${model.name} / ${id}：调用方式重复`;
  if(!modes.includes(op.invocation))return `${model.name} / ${id}：默认调用方式必须在勾选范围内`;
  for(const mode of modes){const reason=protocolModeIssue(op,mode,p);if(reason)return `${model.name} / ${id}：${reason}`;}
  if(op.invocation==='async_callback'&&!p.task?.callback)return `${model.name} / ${id}：请先在协议兼容配置中填写回调地址与验签参数`;
  if(!endpoints.some(e=>e.id===(op.connection_ref||model.endpoint_id)))return `${model.name} / ${id}：请先保存引用的服务连接`;
 }
 return '';
}

export function mergeObjects(base:Record<string,unknown>,patch:Record<string,unknown>):Record<string,unknown>{const out=structuredClone(base);for(const [key,value]of Object.entries(patch)){if(value&&typeof value==='object'&&!Array.isArray(value)){out[key]=mergeObjects((out[key]&&typeof out[key]==='object'&&!Array.isArray(out[key])?out[key]:{})as Record<string,unknown>,value as Record<string,unknown>);}else out[key]=structuredClone(value);}return out;}
// 按能力筛出实际支持的协议，避免只靠供应商品牌推断接口兼容性。
export function compatibleProtocols(drivers:ProtocolDefinition[],profiles:import('../../shared/contracts.ts').ProtocolCompatibility[]):ProtocolDefinition[]{const byID=new Map(drivers.map(d=>[d.id,d]));for(const profile of profiles){const driver=drivers.find(d=>d.id===profile.driver);if(!driver)continue;byID.set(profile.id,{...driver,...profile,paths:{...driver.paths,...profile.paths},defaults:mergeObjects(driver.defaults||{},profile.defaults||{}),capabilities:profile.capabilities||driver.capabilities,invocations:profile.invocations||driver.invocations});}return [...byID.values()];}

export const blankOperation=(capability:Capability,connection_ref:string):ModelOperation=>({capability,protocol_adapter:'',adapter_version:1,invocation:'request_response',connection_ref,parameters:{},media:{},execution:{}});
export const selectOperationProtocol=(operation:ModelOperation,protocol:ProtocolDefinition):ModelOperation=>({...operation,protocol_adapter:protocol.id,adapter_version:protocol.version});
export const operationModes=(protocol:ProtocolDefinition,capability:Capability)=>(protocol.capability_invocations?.[capability]||protocol.invocations).filter(mode=>protocol.invocations.includes(mode));
