import {maxModelBytes} from './model';

export type Portrait = {
  mode: 'builtin' | 'import' | 'off';
  file?: File;
  asset?: string;
  frame?: string;
  angle: number;
  zoom: number;
};
export const initial: Portrait={mode:'builtin',angle:0,zoom:1};

// Per browser origin and companion. Saving a replacement is one atomic write.
// 浏览器单独保存大型模型二进制资源，轻量选择信息与模型内容分别管理。
export function portraitStore(key: string, value?: Portrait): Promise<Portrait> {
  return new Promise((resolve,reject)=>{
    const open = indexedDB.open('partner-call-avatars',1);
    open.onupgradeneeded=()=>open.result.createObjectStore('portraits');
    open.onerror=()=>reject(open.error);
    open.onblocked=()=>reject(Error('本地存储暂时不可用。'));
    open.onsuccess=()=>{
      const db=open.result;
      try {
        const tx=db.transaction('portraits',value?'readwrite':'readonly');
        const store=tx.objectStore('portraits');
        const req=value ? store.put(value,key) : store.get(key);
        tx.oncomplete=()=>{
          const stored:Portrait=value??req.result??initial;
          // Retired presets fall back to Sprout without discarding a saved file.
          if (!['builtin','off','import'].includes(stored.mode) || (stored.mode==='import' && !stored.file)) {
            resolve({...initial,file:stored.file});
          } else resolve(stored);
        };
        tx.onabort=()=>reject(tx.error);
      } catch(e) { reject(e) }
      finally { db.close() }
    };
  });
}

// Legacy local imports and the standalone preview never become upload sources.
export const cacheKey=(bot:string,preview:boolean)=>preview?bot:'synchronized:'+bot;
type Metadata={frame?:string;id:string;name:string;size:number};
// 核对后台绑定的形象与本地版本，只有资源需要更新时才重新下载。
export async function syncPortrait(bot:string,stored:Portrait,signal:AbortSignal):Promise<Portrait>{
  const base='/api/companions/'+encodeURIComponent(bot)+'/portrait';
  const request=async(path:string)=>{
    const token=sessionStorage.getItem('partner-access-token');
    const response=await fetch(path,{signal,redirect:'error',credentials:'same-origin',cache:'no-store',
      headers:token?{Authorization:'Bearer '+token}:{}});
    if(!response.ok)throw Error('通话形象同步失败');
    return response;
  };
  const meta:Metadata=await (await request(base)).json();
  const off=stored.mode==='off';
  if(meta.id==='')return stored.file?{...initial,mode:off?'off':'builtin'}:stored;
  if(!/^[a-f0-9]{64}$/.test(meta.id)||!Number.isInteger(meta.size)||meta.size<=0||meta.size>maxModelBytes)throw Error('形象信息异常');
  if(stored.asset===meta.id && stored.file?.size===meta.size){
    return stored.frame===meta.frame?stored:{...stored,frame:meta.frame,angle:0,zoom:1};
  }
  const response=await request(base+'/'+meta.id);
  if(Number(response.headers.get('Content-Length'))>maxModelBytes)throw Error('形象文件过大');
  const bytes=await response.arrayBuffer();
  if(bytes.byteLength!==meta.size)throw Error('形象文件不完整');
  if(globalThis.crypto?.subtle){
    const digest=new Uint8Array(await crypto.subtle.digest('SHA-256',bytes));
    if(Array.from(digest,b=>b.toString(16).padStart(2,'0')).join('')!==meta.id)throw Error('形象文件校验失败');
  }
  return {...initial,asset:meta.id,frame:meta.frame,mode:off?'off':'import',file:new File([bytes],meta.name)};
}
