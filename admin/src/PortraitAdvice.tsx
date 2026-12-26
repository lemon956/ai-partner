import {useEffect,useState} from 'react';
import {RefreshCw,Smartphone} from 'lucide-react';
import {recommend,type Phone,type SceneStats} from '../../frontend/src/avatar/performance';
import {api} from './api';

const key=(p:Phone)=>JSON.stringify([p.platform,p.model,p.ram_mib]);
const memory=(bytes:number)=>(bytes/1048576).toLocaleString('zh-CN',{maximumFractionDigits:1});

// 根据模型解析出的资源开销和已登记的设备信息生成建议，区分模型可加载与手机能流畅运行。
export function PortraitAdvice({stats}:{stats?:SceneStats}){
  const [phones,setPhones]=useState<Phone[]>([]);
  const [selection,select]=useState('');
  const [refresh,reload]=useState(0);
  const [state,setState]=useState<'loading'|'ok'|'failed'>('loading');
  useEffect(()=>{
    const request=new AbortController();
    setState('loading');
    api<Phone[]>('/admin/portrait-devices','GET',undefined,request.signal).then(data=>{
      if(request.signal.aborted)return;
      setPhones(data);
      setState('ok');
    }).catch(()=>{if(!request.signal.aborted)setState('failed')});
    return ()=>request.abort();
  },[refresh]);
  if(!stats)return null;
  const manual=/^(4|6|8|12|16)$/.test(selection);
  const selected=manual?undefined:phones.find(p=>key(p)===selection)??phones[0];
  const value=selected?key(selected):manual?selection:'8';
  const advice=recommend(stats,selected??{ram_mib:Number(value)*1024,max_texture:0});
  return <section className="pa-advice" aria-label="手机适配建议">
    <div className="pa-device">
      <strong><Smartphone size={17}/>手机适配建议</strong>
      <select aria-label="目标手机" value={value} onChange={e=>select(e.target.value)}>
        {phones.length>0&&<optgroup label="已同步的手机">{phones.map(p=><option key={key(p)} value={key(p)}>
          {p.model} · {p.platform} · {(p.ram_mib/1024).toFixed(1)} GiB
        </option>)}</optgroup>}
        <optgroup label="按内存估算">{[4,6,8,12,16].map(gb=><option key={gb} value={gb}>通用 · {gb} GiB 内存</option>)}</optgroup>
      </select>
      <button type="button" aria-label="刷新手机配置" title="刷新手机配置" disabled={state==='loading'}
        onClick={()=>{select('');reload(n=>n+1)}}><RefreshCw size={16}/></button>
    </div>
    <div className="pa-decision" data-warn={advice.high||advice.near} role="status">
      <b>{advice.title}</b><span>{advice.detail}</span>
    </div>
    <div className="pa-metrics">
      <div><small>渲染贴图</small><b>{stats.images.length} 张{stats.maxEdge?' · 最大 '+stats.maxEdge+' px':''}</b></div>
      <div><small>三角面 / 绘制批次</small><b>{stats.triangles.toLocaleString()} / {stats.draws}</b></div>
      <div><small>资源估算 / 建议预算</small><b>{advice.estimate} / {advice.budget} MiB</b></div>
    </div>
    <small>{state==='failed'?'手机配置读取失败，可刷新重试或按内存估算。':selected?
      '系统可见内存 '+selected.ram_mib.toLocaleString()+' MiB'+(selected.max_texture?' · 贴图上限 '+selected.max_texture+' px':' · 贴图上限未知'):
      '在手机「通话形象」中同步本机配置后，点刷新即可按机型评估。'}</small>
    <details><summary>估算依据</summary>
      <small>渲染贴图按 RGBA 估算为 {memory(stats.textureBytes)} MiB，计入多级缩略图后再加上网格和表情数据 {memory(stats.geometryBytes)} MiB。预算按系统内存分档，结合贴图边长、面数与绘制批次给出建议。实际帧率和峰值内存请在手机上验证。建议不影响上传，也不会修改文件。</small>
    </details>
  </section>;
}
