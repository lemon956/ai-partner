import type {PurposeCheckResult} from '../../shared/usage.ts';
export type FunctionCheck = {role:string;name:string;state:string;detail:string;verification_key?:string;sample?:'audio'|'video'};
export type FunctionCheckRow = FunctionCheck & {result?:PurposeCheckResult};
export type TestMedia = {name:string;content_type:string;data:string};
// Batch only the purpose checks already present in the configuration overview.
export async function runFunctionChecks(items:FunctionCheck[],request:<T>(path:string,method?:string,body?:unknown,signal?:AbortSignal)=>Promise<T>,samples:{audio?:TestMedia;video?:TestMedia},signal:AbortSignal,update:(row:FunctionCheckRow)=>void,batchId?:string) {
 for(const item of items){
  if(signal.aborted)break;
  if(item.state!=='pending'){update(item);continue;}
  if(item.sample&&!samples[item.sample]){update({...item,state:'needs_sample',detail:item.sample==='audio'?'请在录音用途详情中提供测试录音':'请在视频理解详情中提供测试视频'});continue;}
  update({...item,state:'running'});
  try{
   const body={...(batchId?{batch_id:batchId}:{}),verification_key:item.verification_key,...(item.sample==='audio'?{audio:samples.audio}:{}),...(item.sample==='video'?{videos:[samples.video]}:{})};
   const result=await request<PurposeCheckResult>(`/admin/purposes/${encodeURIComponent(item.role)}/verify`,'POST',body,signal);
   if(signal.aborted){update({...item,state:'cancelled',detail:'等待已停止，未取得最终结果'});break;}
   update({...item,state:result.stale?'stale':result.ok?'passed':'failed',detail:result.detail,result});
  }catch(e){
   update({...item,state:signal.aborted?'cancelled':'failed',detail:signal.aborted?'测试已停止':(e as Error).message});
   if(signal.aborted)break;
  }
 }
}

export type SavedBatch = {id:string;started_at:string;items:Record<string,{state:string;verification_key?:string}>};
export type CheckReport = {
 statuses:Record<string,import('../../shared/usage.ts').CapabilityStatus>;
 history:Record<string,PurposeCheckResult>;
 batch?:SavedBatch;
};

// An older result remains useful to the owner. Never promote it to a current
// runtime health check or use it to certify a changed configuration.
export function overviewStatus(report:CheckReport){
 return Object.fromEntries(Object.entries(report.statuses).map(([role,s])=>{
  const last=report.history[role];
  if(!last||last.stale||s.state!=='unverified'||!s.checked_at||!s.configured||
    Date.parse(s.checked_at)!==Date.parse(last.checked_at))return [role,s];
  return [role,{...s,state:last.ok?'available':'failed',reason:'上次验证已超过 24 小时，建议复测。',action:''}];
 }));
}
export function storedRows(batch:SavedBatch):FunctionCheckRow[]{
 return Object.entries(batch.items).map(([role,item])=>({
  role,name:role,state:item.state==='pending'?'unfinished':item.state,
  verification_key:item.verification_key,detail:''
 }));
}
