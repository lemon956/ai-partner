import ConvertFBX from '../../frontend/src/avatar/fbx.worker?worker';

// 把 FBX 转换交给工作线程，主界面可继续响应用户。取消、失败或完成后都需要释放线程。
export function fbxToGlb(bytes:ArrayBuffer,signal:AbortSignal):Promise<ArrayBuffer>{
  return new Promise((resolve,reject)=>{
    signal.throwIfAborted();
    const worker=new ConvertFBX();
    const timer=setTimeout(()=>fail('模型转换超时，请简化 FBX 或改用 GLB。'),25000);
    function stop(){
      clearTimeout(timer);
      signal.removeEventListener('abort',cancel);
      worker.terminate();
    }
    function fail(message:string){stop();reject(Error(message))}
    function cancel(){fail('已取消转换')}
    worker.onmessage=({data})=>{
      if(data.data instanceof ArrayBuffer){stop();resolve(data.data)}
      else fail(data.error||'模型转换未完成。');
    };
    worker.onerror=()=>fail('无法在浏览器中转换 FBX，请升级浏览器或导入 GLB。');
    signal.addEventListener('abort',cancel,{once:true});
    worker.postMessage(bytes,[bytes]);
  });
}
