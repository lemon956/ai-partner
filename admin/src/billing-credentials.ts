import type {BillingSource,ModelEndpoint} from '../../shared/contracts.ts';

export function ownBillingRefs(id:string,provider:string){
 const suffix=Array.from(id).reduce((v,c)=>Math.imul(v^c.charCodeAt(0),16777619)>>>0,2166136261).toString(16).toUpperCase();
 const prefix='PARTNER_BILLING_'+provider.toUpperCase()+'_'+id.toUpperCase().replace(/[^A-Z0-9]/g,'_').slice(0,42)+'_'+suffix;
 return {key_ref:prefix+'_KEY',access_ref:provider==='ark'?prefix+'_AK':undefined};
}
export function sameBillingRefs(a:BillingSource|undefined,b:BillingSource){
 return !!a?.key_ref&&a.provider===b.provider&&a.key_ref===b.key_ref&&a.access_ref===b.access_ref;
}

// Pick one label per pair, preferring the service that originally created it.
// Never copy quota preferences, inference credentials or credential values.
// 汇集可以复用的凭据选项，按引用去重，界面无需读取实际密钥值。
export function billingOptions(endpoints:ModelEndpoint[],provider:string,configured:(ref:string)=>boolean){
 const options=new Map<string,ModelEndpoint>();
 for(const service of endpoints){
  const b=service.billing;
  if(b?.provider!==provider||!b.key_ref||!configured(b.key_ref))continue;
  if(provider==='ark'&&(!b.access_ref||!configured(b.access_ref)))continue;
  const pair=JSON.stringify([b.access_ref,b.key_ref]);
  if(!options.has(pair)||b.key_ref===ownBillingRefs(service.id,provider).key_ref)options.set(pair,service);
 }
 return [...options.values()];
}
