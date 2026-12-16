import {modelRoleDefinitions,modelRoleOrder} from './model-framework.ts';
export type UsagePrice={model_id:string;currency:string;input_per_million:number;output_per_million:number;cached_per_million:number;unit?:string;unit_price:number};
export type UsageLimit={id:string;period:'day'|'month';scope:'all'|'model'|'provider';target:string;tokens:number;cost:number;currency:string};
export type UsagePolicy={prices:UsagePrice[];limits:UsageLimit[]};
export type FollowupPolicy={enabled:boolean;after_hours:number;expiry_days:number;max_per_day:number;cooldown_hours:number};
export type UsageGroup={key:string;currency:string;requests:number;failed:number;input_tokens:number;output_tokens:number;cached_tokens:number;total_tokens:number;unknown_tokens:number;unknown_cost:number;estimated_cost:number};
export type UsageCall={id:string;conversation_id:string;purpose:string;model_id:string;model:string;provider:string;started_at:string;duration_ms:number;status:string;input_tokens:number|null;output_tokens:number|null;cached_tokens:number|null;total_tokens:number|null;units:Record<string,number>;currency:string;estimated_cost:number|null};
export type UsageReport={from:string;to:string;timezone:string;groups:UsageGroup[];totals:UsageGroup[];calls:UsageCall[];group_limit:number;call_limit:number};
export type CapabilityStatus={verification_key?:string;state:string;reason:string;action:string;model_name?:string;model_id?:string;configured:boolean;checked_at?:string;scope?:string};
export type CapabilityReport={statuses:Record<string,CapabilityStatus>;configured:Record<string,boolean>};
export type LifeEvent={id:string;conversation_id:string;content:string;occurred_at:string|null;followup_at:string|null;followup_sent_at:string|null;followup_enabled:boolean;status:'open'|'resolved'|'cancelled';version:number};
export const capabilityStateNames:Record<string,string>={unconfigured:'未配置',disabled:'已关闭',unsupported:'不支持',needs_key:'缺少密钥',unverified:'待验证',available:'用途验证通过',failed:'用途验证失败'};
export const usagePurposeNames:Record<string,string>={...Object.fromEntries(modelRoleOrder.map(role=>[role,modelRoleDefinitions[role].name])),router_classifier:'路由分类',model_planner:'历史模型规划',biography:'人物生平生成',diagnostic:'模型调用测试',purpose_validation:'用途验证',reply_planning:'回复形式规划'};
export const lifeEventStates:Record<string,string>={open:'待跟进',resolved:'已完成',cancelled:'已取消'};
export function tokenDisplay(value:number|null|undefined){return value==null?'未知':value.toLocaleString('zh-CN');}
export function costDisplay(value:number|null|undefined,currency:string){return value==null?'未知':`${currency||'未设置币种'} ${value.toFixed(6)}`;}

export type PurposeCheckResult={role:string;ok:boolean;stale:boolean;scope:string;detail:string;steps:string[];checked_at:string;text?:string;images?:import('./contracts').ImageInput[];audio?:{name:string;content_type:string;data:string}};
