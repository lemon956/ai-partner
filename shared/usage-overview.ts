import type {UsageGroup} from './usage.ts';

export function money(value:number, currency:string, precise=false) {
  const symbol=currency==='CNY'?'¥':currency==='USD'?'US$':currency+' ';
  const digits=precise||Math.abs(value)<0.001?6:4;
  if(value>0&&value<0.000001)return '< '+symbol+'0.000001';
  return symbol+value.toLocaleString('zh-CN',{minimumFractionDigits:2,maximumFractionDigits:digits});
}

function empty(key:string) {
  return {key,requests:0,failed:0,tokens:0,withTokens:0,withCost:0,input:0,output:0,cached:0,
    knownInput:0,knownOutput:0,knownCached:0,amounts:new Map<string,number>()};
}
export type UsageLine=ReturnType<typeof empty>;

// The API returns a row per currency, plus one for calls without a price.
// Merge counts by group, but never add different currencies or historical estimates.
// 按字段累计有效样本数。输入、输出、缓存和费用可能各自只有部分请求提供数据。
function accumulate(line:UsageLine,g:UsageGroup) {
  line.requests+=g.requests;
  line.failed+=g.failed;
  line.tokens+=g.total_tokens;
  line.withTokens+=g.requests-g.unknown_tokens;
  line.input+=g.input_tokens;
  line.output+=g.output_tokens;
  line.cached+=g.cached_tokens;
  line.knownInput+=g.requests-(g.unknown_input??g.unknown_tokens);
  line.knownOutput+=g.requests-(g.unknown_output??g.unknown_tokens);
  line.knownCached+=g.requests-(g.unknown_cached??g.unknown_tokens);
  if(g.currency&&g.requests>g.unknown_cost){
    line.withCost+=g.requests-g.unknown_cost;
    line.amounts.set(g.currency,(line.amounts.get(g.currency)??0)+g.estimated_cost);
  }
}

// 总计使用完整聚合结果，列表按分组键合并不同币种，避免用截断后的明细反推总量。
export function usageOverview(totals:UsageGroup[],groups:UsageGroup[],byDay=false) {
  const total=empty('');
  for(const g of totals)accumulate(total,g);
  const grouped=new Map<string,UsageLine>();
  for(const g of groups){
    const row=grouped.get(g.key)??empty(g.key);
    accumulate(row,g);
    grouped.set(g.key,row);
  }
  const rows=[...grouped.values()].sort((a,b)=>byDay?b.key.localeCompare(a.key):b.requests-a.requests||a.key.localeCompare(b.key,'zh-CN'));
  return {total,rows};
}
