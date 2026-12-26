import {Fragment,useState} from 'react';
import {ChevronDown} from 'lucide-react';
import {tokenDisplay,type UsageReport} from '../../shared/usage.ts';
import {money,usageOverview,type UsageLine} from '../../shared/usage-overview.ts';

const dimensions:Record<string,string>={model:'模型',provider:'供应商',conversation:'对话',purpose:'用途',day:'日期'};
const count=tokenDisplay;

function Amounts({line}:{line:UsageLine}){
  if(!line.amounts.size)return <span className="usage-na" aria-label="暂无金额">—</span>;
  return <>{Array.from(line.amounts,([currency,n])=>
    <span className="usage-money" key={currency} title={money(n,currency,true)}>{money(n,currency)}</span>
  )}</>;
}

function ExpandedRow({row}:{row:UsageLine}){
  return <dl className="usage-expanded">
    <div><dt>输入 Token</dt><dd>{row.knownInput?count(row.input):'—'}</dd></div>
    <div><dt>输出 Token</dt><dd>{row.knownOutput?count(row.output):'—'}</dd></div>
    <div><dt>输入缓存命中</dt><dd>{row.knownCached?count(row.cached):'—'}</dd></div>
    <div><dt>失败或中断</dt><dd>{count(row.failed)} 次</dd></div>
    <div><dt>有 Token 记录</dt><dd>{count(row.withTokens)} 次</dd></div>
    <div><dt>有费用记录</dt><dd>{count(row.withCost)} 次</dd></div>
  </dl>
}

// 根据相同筛选下的总计和分组构造摘要，展示金额时保留币种，零费用与缺失计价分开处理。
export default function UsageOverview({report,group,label}:{
  report:UsageReport;group:string;label:(key:string)=>string;
}){
  const [expanded,setExpanded]=useState<string|null>(null);
  const {total,rows}=usageOverview(report.totals,report.groups,group==='day');
  if(!total.requests)return <p className="usage-empty">当前筛选范围内没有调用记录</p>;
  const peak=Math.max(1,...rows.map(row=>row.requests));
  return <>
    <section className="usage-figures" aria-label="用量概览">
      <div><span>调用次数</span><strong>{count(total.requests)}</strong>
        <small>{total.failed?count(total.failed)+' 次失败或中断':'无失败或中断'}</small>
      </div>
      <div><span>Token 用量</span><strong>{total.withTokens?count(total.tokens):'—'}</strong>
        <small>{count(total.withTokens)} 次调用有记录</small>
      </div>
      <div className="usage-cost">
        <span>费用小计</span>
        <strong><Amounts line={total}/></strong>
        <small>{total.withCost===total.requests?'全部调用均有金额':total.withCost?'来自 '+count(total.withCost)+' 次调用':'暂无可核算的费用'}</small>
      </div>
    </section>
    <div className="usage-breakdown">
      <table>
        <thead><tr><th>{dimensions[group]}{group==='day'&&<small> · {report.timezone}</small>}</th><th>调用次数</th><th>Token 用量</th><th>费用小计</th></tr></thead>
        <tbody>{rows.map(row=>{
          const open=expanded===row.key;
          return <Fragment key={row.key}>
            <tr className="usage-data" onClick={()=>setExpanded(open?null:row.key)}>
              <th scope="row"><button type="button" aria-expanded={open}>
                <ChevronDown size={15} aria-hidden="true"/><span>{label(row.key)}</span>
              </button></th>
              <td><span className="usage-frequency"><span aria-hidden="true"><i style={{width:row.requests/peak*100+'%'}}/></span>{count(row.requests)}</span></td>
              <td>{row.withTokens?count(row.tokens):'—'}</td><td><Amounts line={row}/></td>
            </tr>
            {open&&<tr><td colSpan={4}><ExpandedRow row={row}/></td></tr>}
          </Fragment>
        })}</tbody>
      </table>
      {report.groups.length>=report.group_limit&&<small>仅展示前 {report.group_limit} 项，筛选后可查看其他记录。</small>}
    </div>
  </>;
}
