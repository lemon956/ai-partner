import * as THREE from 'three';
import type {Joints} from './anatomy';

const position=(node:THREE.Object3D)=>node.getWorldPosition(new THREE.Vector3());
const orientation=(node:THREE.Object3D)=>node.getWorldQuaternion(new THREE.Quaternion());
function descendant(parent:THREE.Object3D,child:THREE.Object3D){
  for(let node=child.parent;node;node=node.parent)if(node===parent)return true;
  return false;
}

// 对直臂的标准静止姿势做一次自然放松，保留作者已经弯曲的肘部，跳过不连通的骨骼。
// Establish a relaxed rest pose once for straight A/T arms, on any supported rig.
// Never rotate a disconnected joint or straighten an authored bent elbow.
export function relaxArms(bones:Joints){
  for(const side of ['left','right']){
    const arm=bones.get(side+'UpperArm')?.node,elbow=bones.get(side+'LowerArm')?.node,wrist=bones.get(side+'Hand')?.node;
    if(!arm?.parent || !elbow || !descendant(arm,elbow))continue;
    const direction=position(elbow).sub(position(arm)).normalize();
    if(Math.abs(direction.x)<.62 || direction.y>.16)continue;
    // Allow a gentle bend (common on A poses), but preserve deliberately posed arms.
    if(wrist && (!descendant(elbow,wrist) || position(wrist).sub(position(elbow)).normalize().dot(direction)<.78))continue;
    const down=new THREE.Vector3(Math.sign(direction.x)*.2,-1,.06).normalize();
    const parent=orientation(arm.parent).invert();
    arm.quaternion.premultiply(new THREE.Quaternion().setFromUnitVectors(direction.applyQuaternion(parent),down.applyQuaternion(parent)));
    arm.updateMatrixWorld(true);
  }
}

// 从原始绑定姿态记录旋转基准，每帧相对基准求值，防止长期播放后逐渐偏离原位。
// Capture bind-space axes once, before the preview's user rotation is applied.
// All offsets are relative to the original pose. No cumulative joint drift.
function motor(node:THREE.Object3D){
  const rest=node.quaternion.clone(),world=orientation(node),inverse=world.clone().invert();
  const q=new THREE.Quaternion(),e=new THREE.Euler();
  return {
    reset:()=>node.quaternion.copy(rest),
    blend(target:THREE.Quaternion,weight:number){
      q.copy(rest).multiply(inverse).multiply(target).multiply(world);
      node.quaternion.slerp(q,weight);
    },
    rotate(x:number,y:number,z:number){
      q.setFromEuler(e.set(x,y,z,'YXZ'));
      node.quaternion.copy(rest).multiply(inverse).multiply(q).multiply(world);
    },
    local(x:number,y:number,z:number){
      node.quaternion.copy(rest).multiply(q.setFromEuler(e.set(x,y,z,'YXZ')));
    },
    wrist(pitch:number,twist:number,sway:number){
      // 先在前臂坐标系中屈腕和转掌，再沿掌面方向摆动，避免手掌绕错误轴翻转。
      // Bend in the forearm frame before twisting the palm, then wave in the palm plane.
      node.quaternion.setFromAxisAngle(xAxis,pitch).multiply(rest).multiply(q.setFromEuler(e.set(0,twist,sway)));
    }
  };
}

const xAxis=new THREE.Vector3(1,0,0);

// 根据手指和前臂方向推算手掌朝向。单独弯曲肘关节往往只会让镜头看到掌缘。
// Build a palm frame in model space once. A typical VRM in a relaxed pose
// has the thumb pointing forwards and the palm facing the thigh. Bending the
// elbow alone would show the edge of the hand to the camera.
function greetingPose(bones:Joints){
  const bone=(key:string)=>bones.get('right'+key)?.node;
  const arm=bone('UpperArm'),elbow=bone('LowerArm'),wrist=bone('Hand');
  const index=bone('Fingerindex'),little=bone('Fingerlittle');
  if(!arm||!elbow||!wrist||!index||!little||!descendant(arm,elbow)||!descendant(elbow,wrist)
    ||!descendant(wrist,index)||!descendant(wrist,little))return;
  const upper=position(elbow).sub(position(arm)).normalize();
  const fore=position(wrist).sub(position(elbow)).normalize();
  if(fore.y>-.72 || upper.y>-.6)return;
  const palm=position(index).lerp(position(little),.5).sub(position(wrist)).normalize();
  const across=position(index).sub(position(little)).normalize();
  const inverseFrame=(up:THREE.Vector3)=>{
    const normal=new THREE.Vector3().crossVectors(across,up);
    if(normal.lengthSq()<.1)return;
    normal.normalize();
    return new THREE.Quaternion().setFromRotationMatrix(
      new THREE.Matrix4().makeBasis(new THREE.Vector3().crossVectors(up,normal),up,normal)
    ).invert();
  };
  const lowerFrame=inverseFrame(fore),handFrame=inverseFrame(palm);
  if(!lowerFrame || !handFrame)return;

  // Bend the elbow towards the caller and put the turn of the palm in the
  // forearm. The wrist then only has to make a small, delayed side-to-side arc.
  const raise=new THREE.Quaternion().setFromUnitVectors(upper,new THREE.Vector3(-.40,-.83,.38).normalize());
  const invRaise=raise.clone().invert();
  const lower=new THREE.Quaternion(),hand=new THREE.Quaternion(),e=new THREE.Euler();
  const lowerDelta=new THREE.Quaternion(),wristDelta=new THREE.Quaternion();
  return (sweep:number,follow:number)=>{
    lower.setFromEuler(e.set(.60,.08,.25+.135*sweep,'ZXY')).multiply(lowerFrame);
    hand.setFromEuler(e.set(.18,.10+.055*follow,.17+.125*sweep+.245*follow,'ZXY')).multiply(handFrame);
    lowerDelta.copy(invRaise).multiply(lower);
    wristDelta.copy(lower).invert().multiply(hand);
    return {raise,lowerDelta,wristDelta};
  };
}

export type WaveTime={progress:number;duration:number};
// 挥手依次带动肩、前臂和手腕，手指随抬手展开，后续摆动幅度逐渐减小。
// The shoulder starts the lift, the fingers open on the way up, then the
// wrist follows the forearm through one or two progressively softer sweeps.
function waveMotion({progress:p,duration}:WaveTime){
  const smooth=THREE.MathUtils.smoothstep;
  const lift=smooth(p,0,.27)*(1-smooth(p,.72,1));
  const open=smooth(p,.06,.32)*(1-smooth(p,.69,.97));
  const arc=(delay:number)=>{
    const u=THREE.MathUtils.clamp((p-.21-delay)/.55,0,1);
    const cycles=duration<1350?1:2;
    const phase=u+.027*Math.sin(Math.PI*u);
    return Math.sin(phase*cycles*2*Math.PI)*(1-.22*u)*smooth(u,0,.1)*(1-smooth(u,.9,1));
  };
  return {lift,open,sweep:arc(0),follow:arc(.042)};
}

export function bodyMotion(bones:Joints,builtin:boolean){
  const driven=new Set<string>(),motors:ReturnType<typeof motor>[]=[];
  function bind(name:string){
    const joint=bones.get(name);
    if(!joint)return;
    const move=motor(joint.node);
    motors.push(move);
    driven.add(name);
    return move;
  }
  const head=bind('head'),neck=bind('neck');
  const trunk=['spine','chest','upperChest'].map(bind).filter(m=>m!==undefined);
  const arms=['left','right'].map(side=>{
    const s=side==='left'?1:-1;
    const shoulder=bind(side+'Shoulder'),upper=bind(side+'UpperArm');
    const forearm=bind(side+'LowerArm'),hand=bind(side+'Hand');
    const elbow=bones.get(side+'LowerArm')?.node,wrist=bones.get(side+'Hand')?.node;
    const direction=elbow&&wrist&&descendant(elbow,wrist)?position(wrist).sub(position(elbow)).normalize():undefined;
    // 对已经弯曲或绑定方式特殊的手臂降低动作幅度，尽量保留原有造型。
    // Unusual or already flexed arms get small, non-destructive beats.
    const relaxed=direction && direction.y<-.78;
    const palm=bones.get(side+'Fingerindex')?.node;
    const pinky=bones.get(side+'Fingerlittle')?.node;
    const fingers=['thumb','index','middle','ring','little'].flatMap((digit,i)=>{
      const key=side+'Finger'+digit,joint=bones.get(key);
      if(!joint)return [];
      driven.add(key);
      return joint.segments.map((node,j)=>{
        const move=motor(node);
        motors.push(move);
        return {move,digit:i,segment:j};
      });
    });
    // Approximate the finger flexion axis by the width of the hand in rest space.
    const axis=palm && pinky?position(pinky).sub(position(palm)).normalize().multiplyScalar(s):new THREE.Vector3(1,0,0);
    const out=palm && wrist?new THREE.Vector3().crossVectors(axis,position(palm).sub(position(wrist))).normalize():new THREE.Vector3();
    return {s,shoulder,upper,forearm,hand,relaxed,fingers,axis,out,gesture:0};
  });
  const importedWave=builtin?undefined:greetingPose(bones);
  let sweep=0,follow=0,opening=0;
  let speaking=0,attention=0,thought=0,energy=0,phrase=0,previous=false,lead=1,greeting=0;
  const ease=(from:number,to:number,dt:number,speed:number)=>from+(to-from)*(1-Math.exp(-dt*speed));
  return {driven,head,update(t:number,level:number,phase:string,still:boolean,dt:number,wave:WaveTime|undefined,bend=0,turn=0){
    if(still){
      for(const m of motors)m.reset();
      for(const arm of arms)arm.gesture=0;
      speaking=attention=thought=energy=phrase=greeting=opening=sweep=follow=0;previous=false;
      return;
    }
    const talking=phase==='speaking';
    if(talking&&!previous){phrase=0;lead=-lead}
    previous=talking;
    if(talking)phrase+=dt;
    speaking=ease(speaking,talking?1:0,dt,5.4);
    attention=ease(attention,phase==='hearing'?1:0,dt,4.2);
    thought=ease(thought,phase==='thinking'?1:0,dt,3.4);
    energy=ease(energy,talking?level:0,dt,5);
    const motion=wave && waveMotion(wave);
    greeting=ease(greeting,motion?.lift??0,dt,21);
    opening=ease(opening,motion?.open??0,dt,22);
    sweep=ease(sweep,motion?.sweep??0,dt,29);
    follow=ease(follow,motion?.follow??0,dt,28);
    const breath=Math.sin(t*1.59),drift=Math.sin(t*.8);
    const beat=Math.sin(phrase*4.1)*speaking;
    const lean=.012*breath+.064*attention-.032*thought+.021*energy+.028*greeting+bend;
    const sway=.012*drift+.035*thought-.024*attention+.016*beat-.028*greeting+.009*sweep;
    for(const m of trunk)m.rotate(lean/trunk.length,(.019*drift+.031*beat+.49*turn)/trunk.length,sway/trunk.length);
    neck?.rotate(.011*breath+.022*energy,-.035*thought,.023*attention-.024*thought);
    for(const arm of arms){
      const {s,shoulder,upper,forearm,hand,relaxed,fingers,axis,out}=arm;
      const side=s===lead?0:Math.PI;
      const pulse=Math.max(0,Math.cos(phrase*1.48-1.58+side))**2;
      // 短时间打断再开始可能改变主动作手，从两臂各自的当前位置平滑过渡。
      // A very quick interruption and restart can change the leading hand.
      // Ease from the last position of each arm instead of jumping sides.
      const hello=s===-1?greeting:0;
      arm.gesture=ease(arm.gesture,speaking*(.14+pulse*(.72+.24*energy)),dt,12);
      const gesture=arm.gesture*(1-hello);
      const lift=Math.min(1,gesture+hello+.18*thought*(s===1?1:0));
      const shrug=.022*breath+.036*attention+.09*lift+.012*hello*sweep;
      shoulder?.rotate(.014*attention,-s*.025*lift,s*shrug);
      // Leave room between the waving fingertips and Sprout's earring.
      upper?.rotate(-.025*breath-.08*attention-.19*lift,-s*.076*lift,s*(.018+.046*lift+.29*hello+.025*hello*sweep));
      if(builtin){
        // The original cardigan has bent elbows. Retain their authored rest angle.
        forearm?.local(-1.03*lift-.085*energy-.054*attention-.405*hello,-s*(.23*gesture-.29*hello),s*(.06*gesture-.13*hello*sweep));
        hand?.wrist(-.505*lift+.23*hello,-s*(1.69*gesture+1.81*hello),s*(-.265*gesture+.30*hello*follow));
      }else{
        forearm?.rotate(-(relaxed?1.94:.16)*lift-.035*attention,-s*.18*lift,-s*(.048*gesture+.11*hello*sweep));
        hand?.rotate(-.085*lift,s*.12*gesture,s*(.078*lift+.23*hello*follow));
        if(importedWave && hello>.001){
          const target=importedWave(sweep,follow);
          upper?.blend(target.raise,hello);
          forearm?.blend(target.lowerDelta,hello);
          hand?.blend(target.wristDelta,hello);
        }
      }
      for(const {move,digit,segment} of fingers){
        const spread=s===-1?opening:0;
        const bend=(.04+.013*digit+.088*lift+.045*energy+.018*Math.sin(t*2+digit))*(segment===1?1.25:1)*(1-.74*spread)+spread*.012*(1+Math.sin(follow*2+digit*.7));
        if(builtin){
          // Oppose the thumb. Keep the index relaxed and close the shorter fingers a little more.
          const curl=(bend*.55+.017*digit+.073*(1-lift))*(1-.53*spread);
          if(digit===0)move.local(-.37*curl,-s*.14*(1-hello),-s*.065*(1-hello));
          else move.local(-curl,0,segment===0?s*(digit-2.25)*(.016-.051*spread):0);
        }
        else {
          const fan=segment===0 && digit>0 ? (digit-2.4)*.06*spread : 0;
          move.rotate(out.x*fan-axis.x*bend,out.y*fan-axis.y*bend,out.z*fan-axis.z*bend);
        }
      }
    }
  }};
}
