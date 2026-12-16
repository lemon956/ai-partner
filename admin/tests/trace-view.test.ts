import {test} from 'node:test'
import assert from 'node:assert/strict'
import {timeline,elapsed,type TraceItem,type TraceSpan} from '../src/trace-view.ts'

const root:TraceItem={id:'trace',root:'parent',kind:'chat',started_at:'2026-12-16T08:00:00.000500Z',duration_us:1500,state:'ok',spans:4,issues:0,tokens:null,running:0}
function span(id:string,parent:string,t:string):TraceSpan {
 return {id,parent,kind:'tool',started_at:'2026-12-16T08:00:00.'+t+'Z',state:'ok',duration_us:500,attrs:{}}
}
test('并行节点按父节点分组，后台任务不拉长主请求耗时',()=>{
 const spans=[span('a','parent','000520'),span('b','parent','000530'),span('c','a','000540'),span('worker','parent','731000')]
 const all=timeline(root,spans,false)
 assert.deepEqual(all.rows.map(x=>[x.span.id,x.depth,x.offset]),[['a',0,20],['c',1,40],['b',0,30],['worker',0,730500]])
 assert.equal(all.extent,731000)
 const compact=timeline(root,spans,true)
 assert.equal(compact.extent,1500)
 assert.equal(compact.rows.length,3)
})
test('计时显示以及缺少父节点时仍可定位可用记录',()=>{
 const partial=timeline(root,[span('child','missing','001000')],false)
 assert.equal(partial.rows[0].depth,0)
 assert.equal(elapsed(100),'<1 ms')
 assert.equal(elapsed(23500),'24 ms')
 assert.equal(elapsed(1850100),'1.85 s')
 assert.equal(elapsed(66600000),'1分6秒')
})
