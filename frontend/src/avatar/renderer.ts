import {actionNames,type ActionSample} from './actions';
import * as THREE from 'three';
import {GLTFLoader} from 'three/examples/jsm/loaders/GLTFLoader.js';
import {callShot,type CallBounds,type Shot} from './shot';
import {sceneStats} from './performance';
import {importModel} from './importModel';
import {director,type Scope,type CameraChoice,type PerformanceSample} from './director';
import {manualCamera} from './manual';
import {joints,features,upperBody,portraitScope} from './anatomy';
import {faceTargets} from './expressions';
import {bodyMotion,relaxArms} from './motion';
import {vrmControls} from './vrm';

// 切换模型时主动释放几何体、材质和纹理，避免多次预览持续占用显存。
function release(root:THREE.Object3D) {
  const textures = new Set<THREE.Texture>();
  root.traverse(node => {
    if (!(node instanceof THREE.Mesh || node instanceof THREE.Line || node instanceof THREE.Points)) return;
    node.geometry.dispose();
    if (node instanceof THREE.SkinnedMesh) node.skeleton?.dispose();
    for (const material of [node.material].flat()) {
      for (const value of Object.values(material)) if (value instanceof THREE.Texture) textures.add(value);
      material.dispose();
    }
  });
  for (const texture of textures) { texture.dispose(); texture.image?.close?.(); }
}

// 绑定可用骨骼和表情后再创建每帧驱动逻辑，导入模型缺失部分能力时保留其他可用动作。
export function rig(root: THREE.Object3D, builtin:boolean, vrm?:ReturnType<typeof vrmControls>,bones=joints(root,vrm)) {
  const head = bones.get('head')?.node;
  root.updateMatrixWorld(true);
  const body=bodyMotion(bones,builtin);
  const joints=['TailLeft','TailRight'];
  const pendulums = builtin ? joints.map((name,i)=>({
    joint:head?.getObjectByName(name), side:i===0 ? -1 : 1, angle:0, speed:0
  })) : [];
  const shapes: Array<(open:number,blink:number,wink:number,smile:number)=>void> = [];
  let mouth=false,hasBlink=false,canWink=false,canSmile=false;
  const faceSources=['',''];
  root.traverse(node=>{
    if (!(node instanceof THREE.Mesh)) return;
    // 独立的手部网格在初始姿势下可能位于画面外，静态包围球无法反映挥手后的实际顶点位置。
    // A separate hand mesh may be outside the waist-up crop at rest. Three's
    // cached first-frame sphere does not follow the vertices when it rises.
    if(node instanceof THREE.SkinnedMesh && body.driven.size)node.frustumCulled=false;
    const weights=node.morphTargetInfluences;
    if (!weights) return;
    const bound=vrm?.bindings.get(node)??[];
    for(const {index,scale,drive,left} of bound) {
      if(drive==='mouth') mouth=true;
      if(drive==='blink'){hasBlink=true;if(left)canWink=true}
      if(drive==='smile')canSmile=true;
      shapes.push((open,blink,wink,smile)=>{
        const value=drive==='mouth'?open:drive==='smile'?smile*(1-open):left?Math.max(blink,wink):blink;
        weights[index]=value*scale;
      });
    }
    const dictionary=node.morphTargetDictionary??{};
    const targets=faceTargets(dictionary,new Set(bound.map(item=>item.index)));
    if(targets.mouth&&!bound.some(item=>item.drive==='mouth')){
      const {index,source}=targets.mouth;
      faceSources[0]=source;mouth=true;
      shapes.push(open=>{weights[index]=open});
    }
    if(!bound.some(item=>item.drive==='blink')){
      for(const eye of targets.eyes){
        if(eye.left)canWink=true;
        hasBlink=true;faceSources[1]=eye.source;
        shapes.push((_,blink,wink)=>{weights[eye.index]=eye.left?Math.max(wink,blink):blink});
      }
    }
    if(!bound.some(item=>item.drive==='smile')){
      for(const [name,index] of Object.entries(dictionary)){
        if(!/^mouthSmile(Left|Right|_L|_R)?$/i.test(name) || bound.some(item=>item.index===index) || index===targets.mouth?.index)continue;
        canSmile=true;
        shapes.push((open,_,__,smile)=>{weights[index]=smile*(1-open)});
      }
    }
  });
  let tapped=-Infinity,heardAt=-Infinity,nodAt=-Infinity,previousPhase='';

  const trunk=['spine','chest','upperChest'].some(name=>body.driven.has(name));
  const allowed:Record<ActionSample['name'],boolean>={
    nod:!!head,shake:!!head,tilt:!!head,lean:trunk,bow:trunk,
    wave:['rightUpperArm','rightLowerArm','rightHand'].every(name=>body.driven.has(name)),
    turn:trunk,smile:canSmile,wink:canWink
  };
  const actions=(Object.keys(actionNames) as ActionSample['name'][]).filter(name=>allowed[name]);
  return {lipSync:mouth,blink:hasBlink,actions,faceSources,driven:body.driven, greet(now:number) {
    if (builtin && now-tapped>=1000) tapped=now;
  }, pose(t:number,open:number,tilt:number,still:boolean,now:number,dt:number,phase='ready',action?:ActionSample) {
    // 只在一段真实发言结束时触发一次回应动作，连续的语音分片不应重复触发，口型仍由播放进度控制。
    // One short, local gesture. Playback continues to own the mouth.
    // Acknowledge the end of an actual utterance once. Idle listening, startup
    // and repeated TTS chunks must not retrigger it.
    if (still) tapped=heardAt=nodAt=-Infinity;
    if (!still && phase!==previousPhase) {
      if (phase==='hearing')heardAt=now;
      if (previousPhase==='hearing' && ['transcribing','thinking','speaking'].includes(phase)
          && Number.isFinite(heardAt) && now-heardAt>=300 && now-nodAt>3000)nodAt=now;
    }
    previousPhase=phase;
    if(still || phase!=='speaking' || (action && !allowed[action.name]))action=undefined;
    const cue=(name:ActionSample['name'])=>action?.name===name?action.weight:0;
    const acknowledgement=Math.sin(Math.PI*Math.min(1,(now-nodAt)/620))**2;
    const age=(now-tapped)/1000;
    const wave=(delay:number,duration:number)=>age>delay && age<delay+duration
      ? Math.sin(Math.PI*(age-delay)/duration)**2 : 0;
    const lean=wave(0,1.12);
    const wink=age<.55?THREE.MathUtils.smoothstep(age,.07,.22)*(1-THREE.MathUtils.smoothstep(age,.35,.55)):0;
    // Fast close, slightly slower release. Both eyelids use the GLB morph targets.
    const since=t%4.65-3.31;
    const blink=still || age<.75 || cue('wink')>0 ? 0 : 1-THREE.MathUtils.smoothstep(Math.abs(since),.019,since < 0 ? .105 : .16);
    for(const update of shapes) update(open,blink,Math.max(wink,cue('wink')),Math.max(lean,cue('smile')));
    const greeting=action?.name==='wave'?action:age>=0 && age<1.55?{progress:age/1.55,duration:1550}:undefined;
    body.update(t,open,phase,still,dt,greeting,.115*cue('lean')+.19*cue('bow'),cue('turn'));
    if (body.head) {
      const nod=still?0:.018*Math.sin(t*1.6)+open*.018+.085*wave(.12,.67)+.082*acknowledgement+.17*cue('nod')+.13*cue('bow')-.052*cue('lean');
      const yaw=still?0:-.19*cue('turn')+.035*Math.sin(t*.87)+.22*cue('shake')*Math.sin((action?.progress??0)*Math.PI*2);
      const roll=still?0:tilt*(builtin ? .64 : 1)+.014*Math.sin(t)+.098*lean+.165*cue('tilt');
      if(!still)body.head.rotate(nod,yaw,roll);
      for (const swing of pendulums) {
        if (!swing.joint) continue;
        if (still) {
          swing.speed=swing.angle=0;
        } else {
          // 用小步长更新阻尼摆动，在较低帧率的手机上也能保持头发随动稳定。
          // Damped pendulums settle toward vertical as the head tilts.
          // Substeps keep the response consistent on slower phone WebViews.
          const target=-.88*roll+swing.side*(.026*lean+.006*Math.sin(t*1.6+swing.side));
          const frequency=11+swing.side*.5;
          const steps=Math.max(1,Math.ceil(dt*120)), step=dt/steps;
          for (let i=0;i<steps;i++) {
            swing.speed+=step*(frequency*frequency*(target-swing.angle)-1.25*frequency*swing.speed);
            swing.angle+=step*swing.speed;
          }
        }
        swing.joint.rotation.z=swing.angle;
      }
    }
  }};
}

// 装饰和人物使用相同视口，音量指示只读取助手播报，为手机字幕保留空间。
// Static accents share the same viewport as the model. The meter only
// samples assistant playback, never the microphone, and uses free space
// between a short half-body model and the native captions.
function callAccents(canvas:HTMLCanvasElement){
  const shadow=document.createElement('div'),wave=document.createElement('div');
  shadow.hidden=wave.hidden=true;
  shadow.className='portrait-shadow';
  wave.className='portrait-signal';
  wave.setAttribute('aria-hidden','true');
  const bars=Array.from({length:23},()=>wave.appendChild(document.createElement('i')));
  canvas.before(shadow);
  canvas.after(wave);
  const samples=new Array<number>(bars.length).fill(0);
  let space=false,last=-Infinity;
  return {
    layout(end:number,feet:number){
      const floor=Math.max(55,Math.min(84,end));
      canvas.parentElement?.style.setProperty('--floor',Math.round(floor)+'%');
      space=end<66;
      shadow.hidden=feet<=0 || feet>82;
      if(!shadow.hidden)shadow.style.top=feet+'%';
    },
    meter(now:number,level:number,on:boolean){
      const visible=space && on;
      if(!visible){
        if(!wave.hidden){wave.hidden=true;samples.fill(0)}
        return;
      }
      if(now-last<60 && !wave.hidden)return;
      last=now;
      wave.hidden=false;
      samples.pop();
      samples.unshift(Math.min(1,level*2.2));
      bars.forEach((bar,i)=>{
        const taper=Math.sin(Math.PI*(i+1)/(bars.length+1));
        bar.style.transform='scaleY('+(.12+taper*samples[i]*.88)+')';
      });
    },
    dispose(){
      shadow.remove();wave.remove();
      canvas.parentElement?.style.removeProperty('--floor');
    }
  };
}

// 组装场景、相机、灯光和渲染循环，返回加载及销毁入口，供网页与移动端共用。
export function createPortrait(canvas: HTMLCanvasElement, state:()=>{phase:string;level:number;angle:number;zoom:number;still:boolean;shot?:CameraChoice}&PerformanceSample, lost:()=>void) {
  const renderer = new THREE.WebGLRenderer({canvas,alpha:true,antialias:true,powerPreference:'low-power'});
  renderer.setPixelRatio(Math.min(window.devicePixelRatio,1.8));
  const scene=new THREE.Scene(),camera=new THREE.OrthographicCamera(-1,1,1,-1,.01,50);
  camera.position.z=8;
  scene.add(new THREE.HemisphereLight(0xfff4ea,0xffdddb,1.75));
  for(const [color,intensity,x,y,z] of [[0xfff1df,1.86,-4,6,5],[0xd7f8ff,.7,4,2,4],[0xffe3ab,3,1,4,-3]]) {
    const key=new THREE.DirectionalLight(color,intensity);
    key.position.set(x,y,z);scene.add(key);
  }
  const pivot=new THREE.Group();scene.add(pivot);
  const manager=new THREE.LoadingManager();
  manager.setURLModifier(url=>{
    if (!url.startsWith('blob:')) throw Error('不允许加载外部资源。');
    return url;
  });
  const loader=new GLTFLoader(manager);
  let pose:ReturnType<typeof rig> | undefined, current:THREE.Object3D|undefined;
  let serial=0,closed=false,raf=0,last=-1000,elapsed=0,open=0,tilt=0,width=0,height=0;
  let previousAngle=NaN,previousZoom=NaN,framedWidth=2,portraitScale=1,bustHeight=0;
  let scope:Scope='bust',direct=director();
  const manual=manualCamera(canvas);
  const room=callAccents(canvas);
  let previousShot:Shot|undefined,neckFraction=0,measuredBust=0;
  let bounds:CallBounds,extendBelowWaist=false,lastX=0;
  let lastScale=0,lastY=0,framing=false;
  // 每帧读取最新通话状态，更新动作、相机及画面，避免为每个音频包重新创建场景。
  function draw(now:number) {
    if (closed) return;
    raf=requestAnimationFrame(draw);
    if (!current || !pose || now-last<32) return;
    const dt=Math.min(.08,(now-last)/1000);
    last=now;
    const w=canvas.clientWidth,h=canvas.clientHeight;
    if(!w||!h||document.hidden) return;
    const frame=state();
    const {phase,level,angle,zoom,still,shot:choice,action}=frame;
    const user=choice==='manual';
    manual.enable(user);
    const shot=choice?direct(scope,choice,frame,now,phase==='speaking',still):undefined;
    if(shot!==previousShot && canvas.parentElement)canvas.parentElement.dataset.shot=shot??'';
    const resized=width!==w || height!==h;
    if(resized) {
      width=w;height=h;renderer.setSize(w,h,false);
      camera.left=-w/h;camera.right=w/h;camera.updateProjectionMatrix();
    }
    const speaking=phase==='speaking';
    if(still && !user && !resized && previousShot===shot && !framing && angle===previousAngle && zoom===previousZoom && !speaking && open<.001 && tilt===0 && elapsed===0)return;
    elapsed=still?0:elapsed+dt;
    open+=((speaking?level:0)-open)*(1-Math.exp(-dt*22));
    const targetTilt=phase==='hearing' ? .105 : phase==='thinking' ? -.115 : 0;
    tilt=still?0:tilt+(targetTilt-tilt)*(1-Math.exp(-dt*4));
    pose.pose(elapsed,open,tilt,still,now,dt,phase,action);
    room.meter(now,open,speaking && !still && !user && shot==='bust' && h>=620);
    pivot.rotation.y=angle*Math.PI/180;
    // 按真实轮廓与屏幕宽高比计算构图，为头发、肩膀和挥手预留边距。
    // Fit the actual silhouette instead of reserving a square. Leave a little
    // space above the hair and let the sweater taper into the bottom fade.
    const fit=Math.min(portraitScale,1.91*w/(h*framedWidth));
    // For a head-only mesh, frame the actual outline rather than inventing a torso.
    const framingShot=shot && scope==='head'?'whole':shot;
    const cameraShot=framingShot?manual.transform(callShot(w,h,neckFraction,measuredBust,zoom,framingShot,bounds,pivot.rotation.y),w/h):undefined;
    const scale=cameraShot?.scale??zoom*fit;
    const offset=cameraShot?.y??((zoom-1)*fit+Math.max(0,fit-1))*-.91;
    const blend=!user && !still && !resized && shot && previousShot && lastScale?1-Math.exp(-dt*8):1;
    lastScale+=(scale-lastScale)*blend;
    lastY+=(offset-lastY)*blend;
    let x=cameraShot?.x??0;
    // Keep the face and raised hand balanced, without pushing the far
    // shoulder or ponytail past the other edge of a narrow display.
    if(choice==='auto' && !still && action?.name==='wave' && shot==='bust'){
      const room=.96*w/h-bounds.width*scale/2-x;
      x+=action.weight*Math.max(0,Math.min(.05*w/h,room));
    }
    lastX+=(x-lastX)*blend;
    framing=Math.abs(lastScale-scale)+Math.abs(lastY-offset)+Math.abs(lastX-x)>.0001;
    pivot.position.set(lastX,lastY+.008*Math.sin(elapsed*2.1),0);
    pivot.scale.setScalar(lastScale);
    if(user || resized || zoom!==previousZoom || previousShot!==shot || framing || angle!==previousAngle) {
      // Let clothing continue under the captions on a full-body asset.
      let height=shot?measuredBust:bustHeight;
      if(shot==='bust' && extendBelowWaist)height=Math.min(measuredBust*1.65,2*bounds.height-measuredBust);
      const end=Math.min(100,50*(1-lastY+height*lastScale/2));
      const feet=50*(1-lastY+(bounds.height-measuredBust/2)*lastScale);
      room.layout(shot && !user && scope==='bust'?end:100,
        shot==='whole' && scope==='whole'?feet:0);
      const fade=Math.min(shot?12:15,7.5*height*lastScale);
      const mask=framingShot!=='whole' && (shot || bustHeight) ? `linear-gradient(#000 ${end-fade}%,transparent ${end}%)` : '';
      canvas.style.maskImage=mask;
      canvas.style.setProperty('-webkit-mask-image',mask);
    }
    previousShot=shot;
    previousAngle=angle;previousZoom=zoom;
    renderer.render(scene,camera);
  }
  function onLost(e:Event){e.preventDefault();cancelAnimationFrame(raf);lost()}
  function greet(){if(!state().still && state().shot!=='manual')pose?.greet(performance.now())}
  function keyboard(e:KeyboardEvent){
    if(canvas.getAttribute('role')==='button' && (e.key==='Enter'||e.key===' ')){e.preventDefault();greet()}
  }
  canvas.addEventListener('click',greet);
  canvas.addEventListener('keydown',keyboard);
  canvas.addEventListener('webglcontextlost',onLost);
  return {
    maxTexture:renderer.capabilities.maxTextureSize,
    // 异步加载新模型并测量可见范围，加载完成时仍需确认当前渲染器和模型选择有效。
    async load(data:ArrayBuffer,builtin:boolean,frame='') {
      const token=++serial;
      const {scene:model,scenes,parser}=await importModel(data,loader);
      if (closed || token!==serial) { scenes.forEach(release);return; }
      try {
        model.traverse(node=>{if (node instanceof THREE.Light) node.visible=false});
        const stats=sceneStats(model);
        const vrm=builtin ? undefined : vrmControls(model,parser);
        model.updateMatrixWorld(true);
        const bones=joints(model,vrm);
        if(!builtin)relaxArms(bones);
        model.updateMatrixWorld(true);
        const box=new THREE.Box3().setFromObject(model,!!vrm || bones.has('leftUpperArm') || bones.has('rightUpperArm')),size=box.getSize(new THREE.Vector3());
        scope=portraitScope(box,bones,builtin,frame);
        const {center,height,factor,full}=upperBody(box,bones,builtin,scope==='whole'?'full':'bust');
        direct=director();
        manual.enable(false);
        if (!Number.isFinite(factor) || factor<=0 || !Number.isFinite(size.x+size.y+size.z) || box.isEmpty()) throw Error('没有可显示的角色。');
        const next=rig(model,builtin,vrm,bones);
        // Reserve the swept area of the ponytail tips, even in narrow portraits.
        framedWidth=full ? .01 : Math.max(.001,Math.max(size.x,size.z)*factor)*(builtin?1.1:1);
        portraitScale=builtin?1.067:1;
        bustHeight=builtin||full?height*factor:0;
        const neck=bones.get('neck')?.node.getWorldPosition(new THREE.Vector3());
        neckFraction=neck?(box.max.y-neck.y)/height:0;
        measuredBust=height*factor;
        extendBelowWaist=full;
        const anchored=neck && Math.abs(neck.x-center.x)<size.x*.4;
        bounds={height:size.y*factor,width:size.x*factor,depth:size.z*factor,
          neckX:anchored?(neck.x-center.x)*factor:0,neckZ:anchored?(neck.z-center.z)*factor:0,
          waveRadius:next.actions.includes('wave')?measuredBust*(builtin ? .505 : .465):0};
        previousZoom=NaN;previousShot=undefined;lastScale=0;
        model.position.sub(center);
        const fit=new THREE.Group();
        fit.add(model);fit.scale.setScalar(factor);
        canvas.setAttribute('role',builtin?'button':'img');
        canvas.tabIndex=builtin?0:-1;
        if(builtin)canvas.setAttribute('aria-label','轻点小芽，眨眼挥手打招呼');
        canvas.style.cursor=builtin?'pointer':'default';
        if (current) {pivot.remove(current);release(current)}
        pose=next;current=fit;pivot.add(fit);
        if(!raf) raf=requestAnimationFrame(draw);
        return {lipSync:pose.lipSync,motion:pose.driven.size>0||pose.blink||pose.actions.length>0,actions:pose.actions,features:features(bones,pose,vrm),format:vrm?.format??(parser?'glTF 2.0':'OBJ'),
          triangles:stats.triangles,stats,full,scope};
      } catch(e){scenes.forEach(release);throw e}
    },
    dispose(){
      closed=true;serial++;cancelAnimationFrame(raf);manual.dispose();room.dispose();
      canvas.removeEventListener('click',greet);
      canvas.removeEventListener('keydown',keyboard);
      canvas.removeEventListener('webglcontextlost',onLost);
      if (current) release(current);
      renderer.dispose();
    }
  };
}
