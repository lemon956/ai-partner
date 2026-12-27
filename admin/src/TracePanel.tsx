import {decisionText} from './memory-decisions.ts';
import {useEffect,useMemo,useState} from 'react'
import {Activity,Check,ChevronLeft,ChevronRight,Copy,RefreshCw,Search} from 'lucide-react'
import {api} from './api'
import {clockText,elapsed,statusNames,timeline,traceNames,type TraceItem,type TraceSpan} from './trace-view'
import './traces.css'

type List={items:TraceItem[];more:boolean}
type Detail={trace:TraceItem;spans:TraceSpan[]}
const labels:Record<string,string>={
 purpose:'用途',model_id:'模型编号',model:'实际模型',provider:'供应商连接',router:'路由',rule:'命中规则',strategy:'策略',selection:'选择依据',classifier:'分类结果',
 attempts:'尝试次数',skipped:'跳过候选',number:'序号',reason:'结果',retry:'同模型重试',candidates:'候选数',selected:'选中数',messages:'消息数',memories:'引入记忆',
 input_tokens:'输入 Token',output_tokens:'输出 Token',tokens:'合计 Token',cached_tokens:'缓存 Token',cost:'预估费用',currency:'币种',units:'用量',usage_id:'用量记录',
 files:'文件',chars:'字符',images:'图片',queued:'记忆已排队',bytes:'音频字节',calls:'调用数',native:'原生工具协议',notice:'有操作提示',tool:'工具',source:'渠道',
 runtime:'运行环境',page:'读取状态',engines:'上游引擎',hits:'结果数',http:'HTTP 状态码',run_id:'执行编号',job:'任务类型',job_id:'任务编号',task_id:'任务编号',
 facts:'逐条处理',operations:'操作数',result:'执行结果',vector_index:'已有向量',dimensions:'向量维度',first_text_ms:'首段文字 (ms)',first_audio_ms:'首段音频 (ms)',acked:'已确认字节'
}
const terms:Record<string,string>={
 restart:'服务重启',priority:'按优先级',latency:'低延迟优先',cost:'低成本优先',balanced:'均衡',unified:'统一召回',adaptive:'自适应',classic:'经典',contextual:'上下文增强',
 chat:'日常对话',information:'信息提取',memory:'记忆提取',intent:'信息提取与意图判断',periodic:'周期提取',explicit:'主动更新',embedding:'向量化',summary:'会话摘要',tools:'工具规划',
 ok:'成功',success:'成功',completed:'已完成',failed:'失败',pending:'待处理',submitted:'已提交',unconfirmed:'回执未确认',interrupted:'已打断',cancelled:'已取消',empty:'没有结果',
 unavailable:'服务不可用',rate_limit:'触发限流',timeout:'超时',invalid:'响应无效',rejected:'请求被拒绝',requests:'请求次数'
}
function display(value:unknown):string{
 if(typeof value==='boolean')return value?'是':'否'
 if(Array.isArray(value))return value.join('、')
 if(value && typeof value==='object')return Object.entries(value).map(([k,v])=>(terms[k]||k)+' '+String(v)).join(' · ')
 return terms[String(value)]||String(value)
}
function attribute(key:string,value:unknown){
 if(key==='facts'&&Array.isArray(value))return decisionText(value)
 if(['model','model_id','provider','tool','router','source'].includes(key))return String(value)
 return display(value)
}
function hint(s:TraceSpan){
 const a=s.attrs
 return [a.http?'HTTP '+a.http:'',a.source||a.model||a.tool||a.model_id||a.job||a.purpose||a.strategy,
 a.tokens!=null?String(a.tokens)+' Token':a.hits!=null?String(a.hits)+' 条':a.calls!=null?String(a.calls)+' 次':a.reason&&a.reason!=='success'&&a.reason!=='ok'?a.reason:''].filter(Boolean).map(display).join(' · ')
}
function Badge({state}:{state:string}){
 return <span className={'tr-state tr-'+state}><i/>{statusNames[state]||state}</span>
}
// 用共同时间轴绘制请求及其子阶段，重叠区间表示并行执行，不能把全部阶段耗时直接相加。
function Waterfall({trace,spans}:Detail){
 const [short,setShort]=useState(false),[copied,setCopied]=useState(''),[issues,setIssues]=useState(false)
 const {rows,extent}=useMemo(()=>timeline(trace,spans,short),[trace,spans,short])
 const hasTail=spans.some(s=>Date.parse(s.started_at)+s.duration_us/1000>Date.parse(trace.started_at)+trace.duration_us/1000+1)
 const visible=rows.filter(row=>!issues||['failed','timeout','cancelled'].includes(row.span.state))
 async function copy(){
   try{await navigator.clipboard.writeText(trace.id);setCopied('已复制')}
   catch{setCopied('请选中编号复制')}
   setTimeout(()=>setCopied(''),2200)
 }
 return <div className="tr-detail">
  <div className="tr-top"><h3>{traceNames[trace.kind]||trace.kind} <Badge state={trace.state}/></h3><time>{clockText(trace.started_at)}</time></div>
  <div className="tr-id">Trace ID <code>{trace.id}</code><button type="button" onClick={()=>void copy()} aria-label="复制链路编号">{copied==='已复制'?<Check size={15}/>:<Copy size={15}/>}</button><span role="status">{copied}</span></div>
  <dl className="tr-stats">
    <div><dt>请求耗时</dt><dd>{elapsed(trace.duration_us)}</dd></div><div><dt>执行节点</dt><dd>{trace.spans}</dd></div>
    <div><dt>异常节点</dt><dd className={trace.issues?'tr-failed':''}>{trace.issues}</dd></div>
    <div><dt>已上报 Token</dt><dd>{trace.tokens?.toLocaleString()??'—'}</dd></div>
  </dl>
  <div className="tr-switch"><strong>执行时间线</strong>
    {hasTail&&<button type="button" aria-pressed={short} onClick={()=>setShort(!short)}>仅请求期间</button>}
    <button type="button" aria-pressed={issues} onClick={()=>setIssues(!issues)}>只看异常和中断</button>
  </div>
  <div className="tr-grid tr-axis"><span>节点 · 点击展开</span><div><span>0</span><span>{elapsed(extent/2)}</span><span>{elapsed(extent)}</span></div><span>耗时</span></div>
  <div className="tr-waterfall">
  {visible.map(({span:s,depth,offset})=>{
    const info=hint(s)
    return <details key={s.id} className={'tr-step tr-'+s.state}>
      <summary className="tr-grid">
        <span className="tr-name" style={{paddingInlineStart:Math.min(depth,5)*11}}><ChevronRight size={14}/><span><strong>{traceNames[s.kind]||s.kind}</strong>{info&&<small title={info}>{info}</small>}</span></span>
        <span className="tr-track" aria-hidden="true"><i style={{left:Math.min(99,100*offset/extent)+'%',width:100*Math.min(s.duration_us,extent-offset)/extent+'%'}}/></span>
        <span className="tr-duration">{elapsed(s.duration_us)}<small>{statusNames[s.state]}</small></span>
      </summary>
      <dl className="tr-attrs">
       <div><dt>开始偏移</dt><dd>{offset?elapsed(offset):'0 ms'}</dd></div>
       {Object.entries(s.attrs).filter(([k,v])=>v!==''&&v!==null&&!(k==='rule'&&!v)).map(([k,v])=><div key={k}><dt>{labels[k]||k}</dt><dd>{attribute(k,v)}</dd></div>)}
       <div><dt>Span ID</dt><dd>{s.id}</dd></div><div><dt>父节点</dt><dd>{s.parent}</dd></div>
      </dl>
    </details>
  })}
  {!visible.length&&<p className="tr-empty">{issues?'当前范围没有异常或中断':'暂无节点记录'}</p>}
  </div>
 </div>
}

// 列表与当前选中的链路详情分别请求，页面筛选变化后保持选择与可见范围一致。
export default function TracePanel(){
 const [status,setStatus]=useState(''),[prefix,setPrefix]=useState(''),[page,setPage]=useState(0)
 const [list,setList]=useState<List>(),[selected,setSelected]=useState(''),[data,setData]=useState<Detail>()
 const [revision,refresh]=useState(0),[error,setError]=useState(''),[detailError,setDetailError]=useState('')
 const current=list?.items.find(t=>t.id===selected)?.id||list?.items[0]?.id
 useEffect(()=>{
   const ac=new AbortController()
   setError('')
   const timer=setTimeout(()=>{
     api<List>('/admin/traces?'+new URLSearchParams({status,id:prefix,offset:String(page*30)}),'GET',undefined,ac.signal)
       .then(v=>{if(!ac.signal.aborted)setList(v)}).catch(e=>{if(!ac.signal.aborted)setError(e.message)})
   },prefix?250:0)
   return ()=>{ac.abort();clearTimeout(timer)}
 },[page,prefix,status,revision])
 useEffect(()=>{
   setDetailError('')
   if(!current)return
   const ac=new AbortController()
   api<Detail>('/admin/traces/'+current,'GET',undefined,ac.signal)
    .then(v=>{if(!ac.signal.aborted)setData(v)}).catch(e=>{if(!ac.signal.aborted)setDetailError(e.message)})
   return ()=>ac.abort()
 },[current,revision])
 function navigate(n:number){setPage(n);setSelected('');setList(undefined)}
 return <div className="tr-page">
   <div className="tr-head"><h2><Activity size={20}/>链路追踪</h2><span>最近 14 天</span>
    <button type="button" onClick={()=>refresh(n=>n+1)}><RefreshCw size={15}/>刷新</button>
   </div>
   <div className="tr-filters">
    <div><Search size={17}/><input aria-label="搜索链路编号" placeholder="输入 Trace ID 或前几位" maxLength={32} value={prefix} onChange={e=>{setPrefix(e.target.value.trim());navigate(0)}} onKeyDown={e=>{if(e.key==='Enter')e.preventDefault()}}/></div>
    <select aria-label="筛选链路状态" value={status} onChange={e=>{setStatus(e.target.value);navigate(0)}}>
     <option value="">全部状态</option><option value="issues">含异常节点</option><option value="failed">请求失败</option><option value="running">仍在执行</option><option value="cancelled">请求中断</option><option value="ok">请求成功</option>
    </select>
   </div>
   {error?<p role="alert">{error}</p>:!list?<p className="tr-empty" role="status">正在读取…</p>:!list.items.length?<div className="tr-empty"><Activity size={27}/><p>{status||prefix||page?'没有匹配的请求':'暂无链路记录，发起一次对话后刷新即可查看。'}</p>{page>0&&<button type="button" onClick={()=>navigate(0)}>回到第一页</button>}</div>:
   <div className="tr-board">
    <div className="tr-browser"><div className="tr-list">
     {list.items.map(t=><button key={t.id} type="button" aria-pressed={current===t.id} onClick={()=>setSelected(t.id)}>
       <span><strong>{traceNames[t.kind]||t.kind}</strong><Badge state={t.state}/></span>
       <span><time>{clockText(t.started_at)}</time>{elapsed(t.duration_us)}</span>
       <span><code>{t.id.slice(0,10)}</code>{t.issues>0?<em>{t.issues} 个异常节点</em>:t.running>0?'后台执行中':t.spans+' 个节点'}</span>
     </button>)}
    </div>
    <div className="tr-paging"><button type="button" aria-label="上一页" disabled={page===0} onClick={()=>navigate(page-1)}><ChevronLeft size={16}/></button>第 {page+1} 页<button type="button" aria-label="下一页" disabled={!list.more} onClick={()=>navigate(page+1)}><ChevronRight size={16}/></button></div>
    </div>
    {detailError?<p role="alert">{detailError}</p>:data?.trace.id===current&&data?<Waterfall key={current} {...data}/>:<p role="status">正在读取节点…</p>}
   </div>}
 </div>
}

