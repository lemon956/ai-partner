import type {ModelTask} from './contracts.ts';
export async function awaitModelTask(initial:ModelTask,read:(id:string)=>Promise<ModelTask>,signal:AbortSignal):Promise<string>{
 let task=initial;
 for(;;){
  signal.throwIfAborted();
  if(task.state==='succeeded'){if(!task.text?.trim())throw new Error('识别任务完成，但未识别到文字');return task.text;}
  if(['failed','canceled','timed_out'].includes(task.state))throw new Error(task.error||'识别任务未完成');
  if(!['pending','submitting','submitted'].includes(task.state)||!/^[a-f0-9]{32}$/.test(task.id))throw new Error('后端返回无效的识别任务');
  await new Promise<void>((resolve,reject)=>{
   const cancel=()=>{clearTimeout(timer);reject(signal.reason||new DOMException('操作已取消','AbortError'));};
   const timer=setTimeout(()=>{signal.removeEventListener('abort',cancel);resolve();},Math.max(250,Math.min(task.next_poll_ms||1500,60000)));
   signal.addEventListener('abort',cancel,{once:true});if(signal.aborted)cancel();
  });
  task=await read(task.id);
 }
}
