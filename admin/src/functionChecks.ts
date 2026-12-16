import type {PurposeCheckResult} from '../../shared/usage.ts';
export type FunctionCheck = {role:string;name:string;state:string;detail:string;verification_key?:string;sample?:'audio'|'video'};
export type FunctionCheckRow = FunctionCheck & {result?:PurposeCheckResult};
export type TestMedia = {name:string;content_type:string;data:string};
// Batch only the purpose checks already present in the configuration overview.
export async function runFunctionChecks(items:FunctionCheck[],request:<T>(path:string,method?:string,body?:unknown,signal?:AbortSignal)=>Promise<T>,samples:{audio?:TestMedia;video?:TestMedia},signal:AbortSignal,update:(row:FunctionCheckRow)=>void) {
 for(const item of items){
  if(signal.aborted)break;
  if(item.state!=='pending'){update(item);continue;}
  if(item.sample&&!samples[item.sample]){update({...item,state:'needs_sample',detail:item.sample==='audio'?'请在录音用途详情中提供测试录音':'请在视频理解详情中提供测试视频'});continue;}
  update({...item,state:'running'});
  try{
   const body={verification_key:item.verification_key,...(item.sample==='audio'?{audio:samples.audio}:{}),...(item.sample==='video'?{videos:[samples.video]}:{})};
   const result=await request<PurposeCheckResult>(`/admin/purposes/${encodeURIComponent(item.role)}/verify`,'POST',body,signal);
   if(signal.aborted){update({...item,state:'cancelled',detail:'等待已停止，未取得最终结果'});break;}
   update({...item,state:result.stale?'stale':result.ok?'passed':'failed',detail:result.detail,result});
  }catch(e){
   update({...item,state:signal.aborted?'cancelled':'failed',detail:signal.aborted?'测试已停止':(e as Error).message});
   if(signal.aborted)break;
  }
 }
}
