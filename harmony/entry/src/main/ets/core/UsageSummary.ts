import { Obj, num, str } from './Wire'

export function usageSymbol(code: string): string {
  return code==='CNY' ? '¥' : code==='USD' ? 'US$' : code+' '
}

export function usageMoney(amount: number, code: string): string {
  const symbol=usageSymbol(code)
  if (amount>0 && amount<0.000001) return '< '+symbol+'0.000001'
  const parts=amount.toFixed(Math.abs(amount)<0.001?6:4).split('.')
  return symbol+parts[0]+'.'+parts[1].replace(/0+$/,'').padEnd(2,'0')
}

export function usageCount(n: number | undefined): string {
  return n===undefined ? '—' : n.toLocaleString('zh-CN')
}

// 同一分组的调用量合并统计。费用只累计有记录的金额，不按今天的价格回填旧调用。
export class UsageLine {
  key: string
  requests: number=0
  tokens?: number
  input?: number
  output?: number
  priced: number=0
  amounts: Map<string,number>=new Map<string,number>()

  constructor(key: string='') { this.key=key }

  private accumulate(row: Obj, value: number | undefined, field: string, missing: string): number | undefined {
    if (typeof row[field]!=='number' || num(row,'requests')<=num(row,missing,num(row,'unknown_tokens'))) return value
    return (value??0)+num(row,field)
  }

  add(row: Obj): void {
    this.requests+=num(row,'requests')
    this.tokens=this.accumulate(row,this.tokens,'total_tokens','unknown_tokens')
    this.input=this.accumulate(row,this.input,'input_tokens','unknown_input')
    this.output=this.accumulate(row,this.output,'output_tokens','unknown_output')
    const code=str(row,'currency').trim().toUpperCase()
    const known=num(row,'requests')-num(row,'unknown_cost')
    const amount=num(row,'estimated_cost',NaN)
    if (code && known>0 && Number.isFinite(amount)) {
      this.priced+=known
      this.amounts.set(code,(this.amounts.get(code)??0)+amount)
    }
  }

  value(metric: string): number | undefined {
    if (metric==='requests') return this.requests
    if (metric==='tokens') return this.tokens
    return this.amounts.get(metric)
  }

  display(metric: string): string {
    const value=this.value(metric)
    if (value===undefined) return '—'
    return this.amounts.has(metric)?usageMoney(value,metric):usageCount(value)
  }

  fees(): string {
    const values: string[]=[]
    this.amounts.forEach((amount:number,code:string)=>{ values.push(usageMoney(amount,code)) })
    return values.join('\n') || '—'
  }

  metrics(): string[] {
    const result: string[]=[]
    if (this.tokens!==undefined) result.push('tokens')
    this.amounts.forEach((_amount:number,code:string)=>{ result.push(code) })
    result.push('requests')
    return result
  }

  metricName(metric: string): string {
    if (metric==='requests') return '调用次数'
    if (metric==='tokens') return 'Token'
    return this.amounts.size>1?'费用 '+usageSymbol(metric).trim():'费用'
  }
}

// 总计独立聚合，不能用有条数上限的明细推算。
export function usageTotal(rows: Obj[]): UsageLine {
  const total=new UsageLine()
  rows.forEach((row:Obj)=>total.add(row))
  return total
}

export function usageGroups(rows: Obj[]): UsageLine[] {
  const lines=new Map<string,UsageLine>()
  for (const row of rows) {
    const key=str(row,'key')
    const line=lines.get(key)??new UsageLine(key)
    line.add(row)
    lines.set(key,line)
  }
  return Array.from(lines.values())
}

export interface UsageBar {
  key: string
  date: string
  label: string
  ratio: number
}

// 每个指标独立计算纵轴上限。缺少计量与实际为零都不画柱体，但标签仍有区别。
export function usageBars(days: UsageLine[], metric: string): UsageBar[] {
  const peak=days.reduce((max:number,day:UsageLine)=>Math.max(max,day.value(metric)??0),0)
  return days.map((day:UsageLine):UsageBar=>{
    const ratio=peak>0?Math.max(0,day.value(metric)??0)/peak:0
    const label=day.display(metric)
    return { key:metric+'|'+day.key+'|'+label+'|'+ratio, date:day.key.slice(5,10), label, ratio }
  })
}
