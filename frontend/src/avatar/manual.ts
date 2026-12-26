// Pan and pinch in viewport fractions. Only the manual mode captures pointers.
// Keep the transform local to this portrait; never transmit touch coordinates.
// 将用户拖动、缩放与重置操作转换成独立的取景参数，避免直接修改模型的原始骨骼姿势。
export function manualCamera(canvas:HTMLCanvasElement) {
  let enabled=false,scale=1,x=0,y=0;
  const pointers=new Map<number,{x:number;y:number}>();
  const clamp=(v:number,min:number,max:number)=>Math.max(min,Math.min(max,v));
  const pad=document.createElement('div');
  pad.className='portrait-camera-pad';
  pad.setAttribute('role','group');
  pad.setAttribute('aria-label','手动镜头');
  const button=(label:string,icon:string,click:()=>void)=>{
    const b=document.createElement('button');
    b.type='button';b.textContent=icon;b.title=label;b.setAttribute('aria-label',label);
    b.onclick=click;pad.append(b);
    return b;
  };
  function move(dx:number,dy:number,factor=1,cx=.5,cy=.35){
    const next=clamp(scale*factor,.6,3.5), ratio=next/scale;
    x=clamp(x+dx+(cx-.5-x)*(1-ratio),-.36,.36);
    y=clamp(y+dy+(cy-.35-y)*(1-ratio),-.36*next,.27*next);
    scale=next;
  }
  function reset(){x=y=0;scale=1}
  const toggle=button('展开手动镜头控件','↔',()=>{
    const expanded=pad.classList.toggle('expanded');
    toggle.setAttribute('aria-expanded',String(expanded));
    toggle.title=expanded?'收起手动镜头控件':'展开手动镜头控件';
    toggle.setAttribute('aria-label',toggle.title);
    toggle.textContent=expanded?'×':'↔';
  });
  toggle.setAttribute('aria-expanded','false');
  button('缩小','−',()=>move(0,0,1/1.15));
  button('放大','＋',()=>move(0,0,1.15));
  button('复位','↺',reset);
  button('向左移','←',()=>move(-.06,0));
  button('向上移','↑',()=>move(0,-.06));
  button('向下移','↓',()=>move(0,.06));
  button('向右移','→',()=>move(.06,0));
  function center(){
    const [a,b]=pointers.values();
    return b?{x:(a.x+b.x)/2,y:(a.y+b.y)/2,d:Math.hypot(a.x-b.x,a.y-b.y)}:{...a,d:0};
  }
  const down=(e:PointerEvent)=>{
    if(!enabled || e.button!==0 || pointers.size>=2)return;
    canvas.setPointerCapture(e.pointerId);
    pointers.set(e.pointerId,{x:e.clientX,y:e.clientY});
  };
  const drag=(e:PointerEvent)=>{
    if(!pointers.has(e.pointerId))return;
    const old=center(),r=canvas.getBoundingClientRect();
    pointers.set(e.pointerId,{x:e.clientX,y:e.clientY});
    const next=center();
    if(r.width&&r.height)move((next.x-old.x)/r.width,(next.y-old.y)/r.height,
      old.d>4?next.d/old.d:1,(old.x-r.left)/r.width,(old.y-r.top)/r.height);
  };
  const up=(e:PointerEvent)=>pointers.delete(e.pointerId);
  const wheel=(e:WheelEvent)=>{
    if(!enabled || e.ctrlKey)return;
    e.preventDefault();
    const r=canvas.getBoundingClientRect();
    move(0,0,Math.exp(-clamp(e.deltaY,-100,100)*.002),(e.clientX-r.left)/r.width,(e.clientY-r.top)/r.height);
  };
  const events=new AbortController();
  const options={signal:events.signal};
  canvas.addEventListener('pointerdown',down,options);
  canvas.addEventListener('pointermove',drag,options);
  for(const type of ['pointerup','pointercancel','lostpointercapture'] as const)canvas.addEventListener(type,up,options);
  canvas.addEventListener('wheel',wheel,{...options,passive:false});
  function enable(value:boolean){
    if(enabled===value)return;
    enabled=value;
    canvas.classList.toggle('portrait-drag',value);
    if(value)canvas.after(pad);
    else {
      pad.remove();
      pointers.clear();
      reset();
      if(pad.classList.contains('expanded'))toggle.click();
    }
  }
  return {
    enable,
    transform(frame:{x:number;y:number;scale:number},aspect:number){
      if(!enabled)return frame;
      return {scale:frame.scale*scale,x:frame.x*scale+2*x*aspect,y:.3+(frame.y-.3)*scale-2*y};
    },
    // 退出预览时移除手势监听，重新进入时不会重复响应同一次触摸。
    dispose(){enable(false);events.abort()}
  };
}
