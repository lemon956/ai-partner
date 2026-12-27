export type TraceItem={
 id:string;root:string;kind:string;state:string;started_at:string;duration_us:number;
 spans:number;issues:number;running:number;tokens:number|null;
}
export type TraceSpan=Pick<TraceItem,'id'|'kind'|'state'|'started_at'|'duration_us'>&{
 parent:string;attrs:Record<string,unknown>
}
export const traceNames:Record<string,string>={
 calendar_create:'创建日程',calendar_update:'修改日程',calendar_cancel:'取消日程',calendar_retry:'重新同步',calendar_claim:'日历命令领取',calendar_receipt:'日历同步回执',video:'视频创作',video_delivery:'视频交付',
 chat:'聊天',voice:'实时通话',opening:'通话开场',audio_message:'语音消息',image:'图片创作',manual_tool:'手动工具',transcribe:'录音转写',speech:'消息朗读',
 receive:'消息入库',save:'保存回复',context:'构建上下文',recall:'记忆召回',lexical:'关键词检索',vector:'向量检索',rerank:'记忆重排',
 memory_job:'后台记忆任务',extract:'记忆整理',summary:'会话摘要',memory_write:'更新记忆',intent:'信息提取与意图判断',
 agent:'工具流程',tool:'工具执行',plan:'工具规划',search:'搜索尝试',tool_ack:'回送工具结果',route:'模型路由',attempt:'模型尝试',decision:'评估候选',
 reply:'生成回复',model:'模型调用',voice_turn:'通话轮次',stream_tts:'流式合成',stream_asr:'流式识别',asr:'语音识别',tts:'语音合成',
 attachments:'附件处理',model_task:'异步模型任务',callback:'任务回调',device_receipt:'设备回执'
}
export const statusNames:Record<string,string>={ok:'成功',running:'进行中',failed:'失败',cancelled:'已中断',timeout:'超时'}
export function elapsed(us:number){
 if(us<1000)return '<1 ms'
 if(us<1e6)return Math.round(us/1000)+' ms'
 if(us<60e6)return (us/1e6).toFixed(2)+' s'
 return Math.floor(us/60e6)+'分'+Math.floor(us%60e6/1e6)+'秒'
}
export function clockText(value:string){
 const t=new Date(value)
 return [t.getMonth()+1,t.getDate()].map(n=>String(n).padStart(2,'0')).join('/')+'  '+t.toTimeString().slice(0,8)
}
// Preserve sub-millisecond PostgreSQL timestamps when aligning concurrent spans.
function microseconds(iso:string){
 return Date.parse(iso)*1000+Number((iso.match(/\.(\d+)/)?.[1]||'').padEnd(6,'0').slice(3,6))
}
// 通过父节点标识重建阶段层次，再计算各节点相对整次请求的起点和宽度。
export function timeline(trace:TraceItem,spans:TraceSpan[],onlyRequest:boolean){
 const start=microseconds(trace.started_at)
 const children=new Map<string,TraceSpan[]>()
 const ids=new Set(spans.map(span=>span.id))
 for(const span of spans){
   const key=ids.has(span.parent)?span.parent:trace.root
   if(!children.has(key))children.set(key,[])
   children.get(key)!.push(span)
 }
 const rows:{span:TraceSpan;depth:number;offset:number}[]=[]
 let extent=Math.max(1,trace.duration_us)
 function visit(parent:string,depth:number){
   for(const span of children.get(parent)||[]){
     const offset=Math.max(0,microseconds(span.started_at)-start)
     if(onlyRequest && offset>trace.duration_us)continue
     if(!onlyRequest)extent=Math.max(extent,offset+span.duration_us)
     rows.push({span,depth,offset})
     visit(span.id,depth+1)
   }
 }
 visit(trace.root,0)
 return {rows,extent}
}

