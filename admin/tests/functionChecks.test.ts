import {test} from 'node:test';
import assert from 'node:assert/strict';
import {runFunctionChecks,type FunctionCheck,type FunctionCheckRow} from '../src/functionChecks.ts';
const item=(role:string,extra:Partial<FunctionCheck>={}):FunctionCheck=>({role,name:role,state:'pending',detail:'test',...extra});
// 一键检查按功能概览的用途列表运行，单项失败后仍要继续处理其他项目。
test('batch verifies overview purposes only and continues after a failed purpose',async()=>{
 const calls:string[]=[],rows:FunctionCheckRow[]=[];
 const request=async<T>(path:string)=>{calls.push(path);if(path.includes('chat'))throw new Error('HTTP 400');return {ok:true,detail:'passed'} as T;};
 await runFunctionChecks([item('chat'),item('video',{state:'unconfigured'}),item('stt',{sample:'audio'}),item('memory')],request,{},new AbortController().signal,r=>rows.push(r));
 assert.deepEqual(calls,['/admin/purposes/chat/verify','/admin/purposes/memory/verify']);
 assert.deepEqual(rows.filter(r=>r.state!=='running').map(r=>r.state),['failed','unconfigured','needs_sample','passed']);
});
test('samples follow matching purpose and stale result cannot pass',async()=>{
 const audio={name:'sample.wav',content_type:'audio/wav',data:'fake'},video={name:'clip.mp4',content_type:'video/mp4',data:'fake'};const bodies:unknown[]=[],rows:FunctionCheckRow[]=[];
 const request=async<T>(path:string,method?:string,body?:unknown)=>{bodies.push(body);return {ok:true,stale:true,detail:'changed'} as T;};
 await runFunctionChecks([item('stt',{sample:'audio',verification_key:'old'}),item('video_understanding',{sample:'video'})],request,{audio,video},new AbortController().signal,r=>rows.push(r));
 assert.deepEqual(bodies,[{verification_key:'old',audio},{verification_key:undefined,videos:[video]}]);assert.equal(rows.at(-1)?.state,'stale');
});
test('stop prevents all later purpose calls',async()=>{
 const abort=new AbortController(),rows:FunctionCheckRow[]=[];let count=0;
 const request=async<T>()=>{count++;abort.abort();throw new Error('aborted');};
 await runFunctionChecks([item('chat'),item('video')],request,{},abort.signal,r=>rows.push(r));
 assert.equal(count,1);assert.equal(rows.at(-1)?.state,'cancelled');
});

import {overviewStatus,storedRows,type CheckReport} from '../src/functionChecks.ts';
test('old checks remain visible without making a stale binding healthy',()=>{
 const status={state:'unverified',configured:true,reason:'',action:'',checked_at:'2026-01-01'};
 const last={role:'chat',ok:true,scope:'purpose_sample',stale:false,checked_at:'2026-01-01',steps:[],detail:''};
 const report:CheckReport={statuses:{chat:status,memory:status,tools:status,summary:{...status,state:'disabled'}},
   history:{chat:last,memory:{...last,ok:false},tools:{...last,stale:true},summary:last}};
 const restored=overviewStatus(report);
 assert.equal(restored.chat.state,'available');
 assert.match(restored.chat.reason,/建议复测/);
 assert.equal(restored.memory.state,'failed');
 assert.equal(restored.tools.state,'unverified');
 assert.equal(restored.summary.state,'disabled');
 assert.equal(report.statuses.chat.state,'unverified');
 report.history.chat.checked_at='2026-01-02';
 assert.equal(overviewStatus(report).chat.state,'unverified');
});
test('restoring a partial test batch makes no new calls and retains skipped checks',async()=>{
 const rows=storedRows({id:'run',started_at:'2026-01-01',items:{chat:{state:'passed'},tools:{state:'pending'},stt:{state:'needs_sample'}}});
 assert.deepEqual(rows.map(r=>r.state),['passed','unfinished','needs_sample']);
 const request=async<T>(_p:string,_m?:string,body?:unknown)=>{assert.deepEqual(body,{verification_key:'test',batch_id:'run'});return {ok:true} as T;};
 const result:FunctionCheckRow[]=[];
 await runFunctionChecks([item('chat',{verification_key:'test'})],request,{},new AbortController().signal,row=>result.push(row),'run');
 assert.equal(result.at(-1)?.state,'passed');
});
