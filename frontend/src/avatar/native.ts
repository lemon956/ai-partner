// Offline surface. The host sends the model, poses and optionally RAM in MiB.
// The phone name and connection credentials never enter this page.
import {recommend,type SceneStats} from './performance';
import {isCameraChoice,readPlan,samplePlan,type CameraChoice,type Scope} from './director';
import {createPortrait} from './renderer';

const canvas = document.querySelector('canvas')!;
let result='loading', sampleAt=0, level=0, phase='ready',angle=0,zoom=1,still=false;
let port: MessagePort | undefined;
let shot:CameraChoice|undefined,scope:Scope='head';
let script='', playedMS=-1, actions=readPlan([]);
// 接收原生端选择的景别，过滤无效选项与重复设置，随后切换到通话画面样式。
function frame(value:string|null){
  if(!isCameraChoice(value))return;
  if(shot===value)return;
  shot=value;
  document.body.classList.add('portrait-live');
}
function status(value:string){result=value;port?.postMessage(value)}
const viewer=createPortrait(canvas,()=>({
  phase, angle, zoom, still, shot, ...samplePlan(actions,playedMS), level:performance.now()-sampleAt<200?level:0
}),()=>status('failed'));
let ram=0,stats:SceneStats|undefined;
function advice(memory:number){
  if(!stats || !Number.isFinite(memory) || memory<512)return '';
  const a=recommend(stats,{ram_mib:memory,max_texture:viewer.maxTexture});
  return a.title+' · 资源估算 '+a.estimate+' MiB。'+a.detail;
}
function pose(next:string,sound:number,rotation:number,scale:number,reduce:boolean,at=-1,plan=''){
  if(plan!==script){script=plan;actions=readPlan(plan)}
  playedMS=next==='speaking'?at:-1;
  phase=next;level=sound;sampleAt=performance.now();angle=rotation;zoom=scale;still=reduce;
}
// 根据原生端提供的资源加载形象，再将可用范围、加载结果和设备建议回传给宿主。
async function show(data:ArrayBuffer,mode:string) {
  const builtin=mode==='builtin';
  try {
    const info=await viewer.load(data,builtin,mode);
    stats=info?.stats;
    scope=info?.scope??'head';
    if(shot)port?.postMessage('scope:'+scope);
    status(info?.lipSync?'animated':info?.motion?'articulated':'static');
    if(ram)port?.postMessage('advice:'+advice(ram));
  }catch(e){
    if (e instanceof Error && /^[\u4e00-\u9fa5]/.test(e.message)) status('error:'+e.message);
    else status('failed');
  }
}
if (canvas.dataset.bridge==='port') {
  // HarmonyOS ships a single local HTML file. No URL, JS proxy or file access.
  window.addEventListener('message',event=>{
    if(port || !event.ports[0] || !['builtin','custom','full','bust'].includes(event.data))return;
    port=event.ports[0];
    let received=false;
    port.onmessage=({data})=>{
      if (!received && data instanceof ArrayBuffer) {
        received=true;
        void show(data,event.data);
      } else if(typeof data==='string'){
        const p=JSON.parse(data);
        if(p.shot){frame(p.shot);if(!p.phase)return}
        if('ram' in p){
          ram=p.ram;
          port?.postMessage('limit:'+viewer.maxTexture);
          return;
        }
        pose(p.phase,p.level,p.angle,p.zoom,p.still,p.playedMS,p.actions);
      }
    };
    port.postMessage('ready');
  });
} else {
  Object.assign(window,{portraitShot:frame,portraitScope:()=>scope,portraitState:()=>result,portraitAdvice:advice,portraitTextureLimit:viewer.maxTexture,pose});
  frame(new URLSearchParams(location.search).get('shot'));
  fetch('/model.glb').then(response=>response.arrayBuffer())
    .then(data=>show(data,location.search.slice(1).split('&')[0]))
    .catch(()=>status('failed'));
}
window.addEventListener('pagehide',()=>{port?.close();viewer.dispose()},{once:true});
