import assert from 'node:assert/strict'
import {readFile} from 'node:fs/promises'
import {after, test} from 'node:test'
import {fileURLToPath} from 'node:url'
import {createServer} from 'vite'
import {zipSync,strToU8} from 'fflate'
import {GLTFLoader} from 'three/examples/jsm/loaders/GLTFLoader.js'

// Run the shared renderer's import and pose code without a network listener,
// browser, microphone or GPU. Model samples below are generated in memory.
const vite=await createServer({
  root:fileURLToPath(new URL('../',import.meta.url)),configFile:false,
  server:{middlewareMode:true,watch:null,hmr:false,ws:false},optimizeDeps:{noDiscovery:true}
})
after(()=>vite.close())
const {importModel}=await vite.ssrLoadModule('/src/avatar/importModel.ts')
const {vrmControls}=await vite.ssrLoadModule('/src/avatar/vrm.ts')
const {rig}=await vite.ssrLoadModule('/src/avatar/renderer.ts')
const parse=bytes=>importModel(bytes.buffer.slice(bytes.byteOffset,bytes.byteOffset+bytes.byteLength),new GLTFLoader())
const json=x=>strToU8(JSON.stringify(x))
const positions=new Uint8Array(new Float32Array([0,0,0,1,0,0,0,1,0]).buffer)
function triangle(uri){
  return {
    asset:{version:'2.0'},scene:0,scenes:[{nodes:[0]}],nodes:[{mesh:0}],
    meshes:[{primitives:[{attributes:{POSITION:0}}]}],
    buffers:[{uri,byteLength:positions.length}],bufferViews:[{buffer:0,byteLength:positions.length}],
    accessors:[{bufferView:0,componentType:5126,count:3,type:'VEC3',min:[0,0,0],max:[1,1,0]}]
  }
}
// 直接检查随包发布的模型，防止美术资源替换后丢失嘴型、头部和发辫所需的控制节点。
test('the bundled Sprout GLB retains mouth, head and ponytail controls',async()=>{
  const {scene}=await parse(await readFile(new URL('../src/avatar/sprout.glb',import.meta.url)))
  assert.ok(rig(scene,true).lipSync)
  const head=scene.getObjectByName('Head')
  for(const side of ['Left','Right']) assert.ok(head.getObjectByName('Tail'+side))
})
test('a static OBJ can begin with an optional material reference',async()=>{
  const {scene}=await parse(strToU8('mtllib skin.mtl\nv 0 0 0\nv 1 0 0\nv 0 1 0\nusemtl skin\nf 1 2 3'))
  assert.equal(scene.children[0].geometry.attributes.position.count,3)
  assert.equal(rig(scene,false).lipSync,false)
})
test('glTF in ZIP resolves relative paths without extracting files',async()=>{
  const gltf=triangle('../data/body%20mesh.bin')
  const {scene}=await parse(zipSync({'model/scene.gltf':json(gltf),'data/body mesh.bin':positions}))
  assert.equal(scene.children[0].geometry.attributes.position.count,3)
  await assert.rejects(parse(json(gltf)),/配套资源/)
})
test('missing, external, ambiguous and out-of-range resources are rejected',async()=>{
  for(const path of ['https://example.invalid/file.bin','file:///test','/test','%2e%2e/test','missing.bin']){
    await assert.rejects(parse(json(triangle(path))),/相对路径|配套资源/)
  }
  const gltf=triangle('geo.bin')
  gltf.bufferViews[0].byteOffset=1
  await assert.rejects(parse(zipSync({'scene.gltf':json(gltf),'geo.bin':positions})),/缓冲区/)
  await assert.rejects(parse(zipSync({'a.gltf':json(gltf),'b.glb':positions})),/只放一个/)
  await assert.rejects(parse(zipSync({'../bad.gltf':json(gltf)})),/配套资源/)
})
for(const legacy of [false,true])test('VRM '+(legacy?'0.x':'1.0')+' maps unnamed mouth and blink targets by index and weight',async()=>{
  const gltf=triangle('data:application/octet-stream;base64,'+Buffer.from(positions).toString('base64'))
  gltf.meshes[0].primitives[0].targets=[{POSITION:0},{POSITION:0}]
  const preset=(index,weight)=>({morphTargetBinds:[{node:0,index,weight}]})
  const group=(presetName,index,weight)=>({presetName,binds:[{mesh:0,index,weight}]})
  gltf.extensions=legacy
    ?{VRM:{blendShapeMaster:{blendShapeGroups:[group('a',1,60),group('blink',0,80)]}}}
    :{VRMC_vrm:{expressions:{preset:{aa:preset(1,.6),blink:preset(0,.8)}}}}
  gltf.extensionsUsed=Object.keys(gltf.extensions)
  const {scene,parser}=await parse(json(gltf))
  const controls=rig(scene,false,vrmControls(scene,parser))
  assert.equal(controls.lipSync,true)
  controls.pose(3.31,.5,0,false,5000,.03)
  assert.deepEqual(scene.children[0].morphTargetInfluences,[.8,.3])
  controls.pose(0,0,0,false,6000,.03)
  assert.deepEqual(scene.children[0].morphTargetInfluences,[0,0])
})

const {joints,features,upperBody}=await vite.ssrLoadModule('/src/avatar/anatomy.ts')
const {Group,Bone,Mesh,Box3,Vector3}=await import('three')
test('upper body uses the hips even with arms extended; framing overrides work for static meshes',()=>{
  const box=new Box3(new Vector3(-1,0,-.1),new Vector3(1,2,.1))
  const hips=new Bone();hips.name='mixamorigHips';hips.position.y=1.1
  const bones=joints(hips)
  const auto=upperBody(box,bones,false)
  assert.equal(auto.full,true)
  assert.ok(Math.abs(auto.center.y-auto.height/2-1.1)<1e-6)
  assert.equal(upperBody(box,bones,false,'bust').full,false)
  assert.equal(upperBody(box,new Map(),false,'full').full,true)
  assert.equal(upperBody(box,bones,true).full,false)
  const thigh=new Bone();thigh.name='leg_joint_L_1'
  assert.equal(upperBody(box,joints(thigh),false).full,true)
})
test('report reflects active VRM and fallback controls, finger segments count only once',()=>{
  const root=new Group()
  const names=['head','neck','spine','chest','leftShoulder','leftUpperArm','leftLowerArm','leftHand','leftIndexProximal','leftIndexDistal','leftMiddleIntermediate']
  const vrm={bones:new Map(names.map(name=>[name,new Bone()])),bindings:new Map()}
  const wrist=new Bone();wrist.name='mixamorigRightHand';root.add(wrist)
  const looseMesh=new Mesh();looseMesh.name='RightUpperArm';root.add(looseMesh)
  const bones=joints(root,vrm)
  const rows=features(bones,rig(root,false,vrm,bones),vrm)
  const find=prefix=>rows.find(r=>r.name.startsWith(prefix))
  assert.ok(find('头部').active)
  assert.equal(find('躯干').kind,'standard')
  assert.equal(find('左手腕').active,true)
  assert.equal(find('左手指').evidence,'VRM 绑定 · 2/5')
  assert.equal(find('右手腕').kind,'named')
  assert.equal(find('右臂').kind,'none')
})

test('the shipped Sprout moves both arms, torso, fingers and face; reduced motion restores joints exactly',async()=>{
  const {scene}=await parse(await readFile(new URL('../src/avatar/sprout.glb',import.meta.url)))
  const bones=joints(scene),call=rig(scene,true,undefined,bones)
  const report=features(bones,call)
  assert.equal(report.length,12)
  assert.ok(report.every(item=>item.active))
  assert.equal(report.filter(row=>row.evidence.endsWith('5/5')).length,2)
  const rest=new Map()
  for(const key of call.driven){
    for(const node of bones.get(key).segments)rest.set(node,node.quaternion.clone())
  }
  const moved=new Set()
  let frame=0
  function tick(phase,n){
    for(let i=0;i<n;i++){
      const t=++frame/24
      call.pose(t,phase==='speaking'?.64:0,phase==='hearing'?.1:0,false,t*1000,1/24,phase)
      for(const [node,q] of rest)if(node.quaternion.angleTo(q)>.002)moved.add(node)
    }
  }
  const angle=name=>{
    const node=bones.get(name).node
    return rest.get(node).angleTo(node.quaternion)
  }
  tick('hearing',24)
  assert.ok(angle('neck')>.01 && angle('spine')>.015)
  tick('thinking',24)
  tick('speaking',27)
  assert.ok(angle('rightLowerArm')>.75 && angle('leftLowerArm')<.4)
  tick('speaking',51)
  assert.ok(angle('leftLowerArm')>.75 && angle('rightLowerArm')<.4)
  for(const node of rest.keys())assert.ok(moved.has(node),node.name)
  tick('hearing',1)
  assert.ok(angle('leftLowerArm')>.55,'no sudden drop on interruption')
  tick('hearing',36)
  assert.ok(angle('leftLowerArm')<.1)
  call.greet(frame*1000/24)
  tick('ready',14)
  assert.ok(angle('rightHand')>1)
  call.pose(0,0,0,true,frame*1000/24,1/24,'ready')
  for(const [node,q] of rest)assert.deepEqual(node.quaternion.toArray(),q.toArray())
})

test('recognizes common non-VRM bone aliases and respects explicit VRM assignments',()=>{
  const root=new Group()
  const names={
    'mixamorig:Spine2':'upperChest','mixamorigLeftForeArm':'leftLowerArm',
    'mixamorigRightHandPinky2':'rightFingerlittle','DEF-upper_arm.L':'leftUpperArm',
    'DEF-spine.004':'neck','DEF-spine002':'chest','DEF-f_index.01.R':'rightFingerindex',
    'clavicle_r':'rightShoulder','lowerarm_r':'rightLowerArm','thumb_01_l':'leftFingerthumb',
    '左手首':'leftHand','右腕':'rightUpperArm','左中指２':'leftFingermiddle','Head':'head'
  }
  for(const name of Object.keys(names)){const node=new Bone();node.name=name;root.add(node)}
  const bones=joints(root)
  for(const [name,key] of Object.entries(names))assert.equal(bones.get(key)?.node.name,name)
  const explicit=new Bone()
  assert.equal(joints(root,{bones:new Map([['head',explicit]])}).get('head').node,explicit)
})

test('Sprout retains her hand proportions relative to the head, excluding hair and sleeves',async()=>{
  const {scene}=await parse(await readFile(new URL('../src/avatar/sprout.glb',import.meta.url)))
  scene.updateMatrixWorld(true)
  const face=scene.getObjectByName('FaceSurface')
  const headHeight=new Box3().setFromBufferAttribute(face.geometry.attributes.position)
    .getSize(new Vector3()).y*face.getWorldScale(new Vector3()).y
  for(const side of ['Right','Left']){
    const hand=scene.getObjectByName(side+'HandSurface')
    const wrist=scene.getObjectByName(side+'Hand')
    const axis=new Vector3(0,-1,0).transformDirection(wrist.matrixWorld)
    const origin=wrist.getWorldPosition(new Vector3()),point=new Vector3()
    let length=0
    for(let i=0;i<hand.geometry.attributes.position.count;i++){
      hand.getVertexPosition(i,point).applyMatrix4(hand.matrixWorld).sub(origin)
      length=Math.max(length,point.dot(axis))
    }
    // Character-specific art direction, independent of the camera or the GLB's units.
    assert.ok(length/headHeight>.60 && length/headHeight<.71,side+' hand to head ratio')
  }
})

test('Sprout has two continuous skinned hands with correct palm orientation and cuff overlap',async()=>{
  const {scene}=await parse(await readFile(new URL('../src/avatar/sprout.glb',import.meta.url)))
  const call=rig(scene,true)
  const hands=['Right','Left'].map(side=>{
    const mesh=scene.getObjectByName(side+'HandSurface')
    assert.ok(mesh.isSkinnedMesh)
    assert.equal(mesh.frustumCulled,false,'a hand resting below the crop must remain drawable')
    const {index,attributes}=mesh.geometry
    const edges=new Map(),neighbors=Array.from({length:attributes.position.count},()=>[])
    for(let i=0;i<index.count;i++){
      const a=index.getX(i),b=index.getX(i%3===2?i-2:i+1)
      neighbors[a].push(b)
      const key=Math.min(a,b)*neighbors.length+Math.max(a,b)
      edges.set(key,(edges.get(key)??0)+1)
    }
    assert.ok([...edges.values()].every(n=>n===2),'wrist, palm and fingers have no open seams')
    const seen=new Set(),queue=[0]
    while(queue.length){
      const v=queue.pop()
      if(!seen.has(v)){seen.add(v);queue.push(...neighbors[v])}
    }
    assert.equal(seen.size,neighbors.length,'all five fingers share one surface')
    const initial=neighbors.map((_,i)=>new Vector3().fromBufferAttribute(attributes.position,i))
    const lengths=neighbors.flatMap((adjacent,a)=>adjacent.filter(b=>a<b).map(b=>[a,b,initial[a].distanceTo(initial[b])]))
    return {side,mesh,lengths,points:initial,wrist:scene.getObjectByName(side+'Hand'),elbow:scene.getObjectByName(side+'LowerArm')}
  })
  for(let i=1;i<=132;i++){
    const time=i/24
    if(i===118)call.greet(time*1000)
    call.pose(time,i<=96?.6:0,0,false,time*1000,1/24,i<=96?'speaking':'ready')
    if(![1,16,27,78,109,132].includes(i))continue
    scene.updateMatrixWorld(true)
    for(const {side,mesh,wrist,elbow,points,lengths} of hands){
      const intoSleeve=elbow.matrixWorld.clone().invert().multiply(mesh.matrixWorld)
      let inside=0
      for(let v=0;v<mesh.geometry.attributes.position.count;v++){
        const point=mesh.getVertexPosition(v,points[v]).applyMatrix4(intoSleeve)
        if(point.y > -1.08 && Math.hypot(point.x,point.z)<.16)inside++
      }
      assert.ok(inside>0,side+' wrist connects to sleeve')
      // Catch discontinuous weights in the thumb/index web when the fingers curl.
      for(const [a,b,rest] of lengths){
        if(rest<.001)continue
        const stretch=points[a].distanceTo(points[b])/rest
        assert.ok(stretch>.6 && stretch<1.5,side+' finger web deformation')
      }
      if((side==='Right' && [27,132].includes(i)) || (side==='Left' && i===78)){
        const fingerX=digit=>scene.getObjectByName(side+digit+'Distal').getWorldPosition(new Vector3()).x
        const palm=new Vector3(0,0,1).transformDirection(wrist.matrixWorld)
        assert.ok(palm.z>.45,'raised palm faces the caller')
        assert.ok((fingerX('Thumb')-fingerX('Little'))*(side==='Right'?1:-1)>.12)
      }
    }
  }
})

const {relaxArms}=await vite.ssrLoadModule('/src/avatar/motion.ts')
test('a rotated Mixamo T-pose lowers its arms and bends towards the camera; bent arms retain their rest pose',()=>{
  const root=new Group(),arm=new Bone(),elbow=new Bone(),wrist=new Bone()
  arm.name='mixamorigLeftArm';elbow.name='mixamorigLeftForeArm';wrist.name='mixamorigLeftHand'
  root.rotation.z=Math.PI/2
  root.add(arm);arm.add(elbow);elbow.add(wrist)
  elbow.position.y=-1;wrist.position.z=1
  const bones=joints(root)
  relaxArms(bones)
  assert.equal(arm.rotation.z,0)
  wrist.position.set(0,-1,0)
  relaxArms(bones)
  const start=wrist.getWorldPosition(new Vector3())
  assert.ok(start.y < -1.8)
  const call=rig(root,false,undefined,bones)
  for(let i=1;i<=28;i++)call.pose(i/24,.5,0,false,i*1000/24,1/24,'speaking')
  assert.ok(wrist.getWorldPosition(new Vector3()).z>start.z)
})

const {faceTargets}=await vite.ssrLoadModule('/src/avatar/expressions.ts')
test('ARKit, VRChat, Oculus and MMD shapes are alternatives, not cumulative deformations',()=>{
  const names={jawOpen:0,viseme_aa:1,'vrc.v_aa':2,あ:3,eyeBlinkLeft:4,eyeBlinkRight:5,まばたき:6}
  for(let i=0;i<4;i++){
    const targets=faceTargets(names,new Set(Array.from({length:i},(_,n)=>n)))
    assert.equal(targets.mouth.index,i)
    assert.deepEqual(targets.eyes.map(t=>t.index),[4,5])
  }
  assert.deepEqual(faceTargets(names,new Set([5])).eyes.map(t=>t.index),[6])
  assert.equal(faceTargets({smile:0},new Set()).mouth,undefined)
})

test('phone budgets never block imports with many embedded images',async()=>{
  const {prepareModel}=await vite.ssrLoadModule('/src/avatar/importModel.ts')
  const def=triangle('data:application/octet-stream;base64,'+Buffer.from(positions).toString('base64'))
  const png=Buffer.from('iVBORw0KGgoAAAANSUhEUgAAAAEAAAABCAQAAAC1HAwCAAAAC0lEQVR42mNk+A8AAQUBAScY42YAAAAASUVORK5CYII=','base64')
  // Synthetic headers for the pre-decode checks. No images are decoded here.
  png.writeUInt32BE(1024,16)
  png.writeUInt32BE(1024,20)
  const image=()=>({uri:'data:image/png;base64,'+png.toString('base64')})
  def.images=Array.from({length:30},image)
  assert.ok(prepareModel(json(def).buffer).data.byteLength>0)
  def.images=Array.from({length:129},image)
  assert.throws(()=>prepareModel(json(def).buffer),/512 MiB/)
  png.writeUInt32BE(8193,16)
  def.images=[image()]
  assert.throws(()=>prepareModel(json(def).buffer),/8192/)
  def.images=[{uri:'https://example.org/avatar.png'}]
  assert.throws(()=>prepareModel(json(def).buffer))
})

test('recommendations use rendered maps once, model geometry and reported hardware',async()=>{
  const {sceneStats,recommend}=await vite.ssrLoadModule('/src/avatar/performance.ts')
  const {Mesh,MeshBasicMaterial,Texture,Group,PlaneGeometry}=await import('three')
  const group=new Group()
  const map=new Texture({width:4096,height:4096})
  const plane=new PlaneGeometry()
  for (let i=0;i<3;i++) {
    const mesh=new Mesh(plane,new MeshBasicMaterial({map:i===0?map:i===1?map.clone():new Texture({width:8192,height:8192})}))
    mesh.visible=i!==2
    group.add(mesh)
  }
  const stats=sceneStats(group)
  assert.equal(stats.textureBytes,64*1024*1024)
  assert.equal(stats.images.length,1)
  assert.equal(stats.draws,2)
  assert.equal(stats.triangles,4)
  assert.equal(stats.geometryBytes,plane.attributes.position.array.byteLength+plane.attributes.uv.array.byteLength+plane.attributes.normal.array.byteLength+plane.index.array.byteLength)
  const large={ram_mib:12288,max_texture:8192}
  assert.equal(recommend(stats,large).high,false)
  assert.match(recommend(stats,{...large,max_texture:2048}).detail,/本机上限 2048/)
  assert.match(recommend(stats,{ram_mib:4096,max_texture:0}).detail,/2048 px/)
  assert.match(recommend({...stats,triangles:900000},large).detail,/三角面/)
  assert.match(recommend({...stats,draws:380},large).detail,/批次/)
  assert.equal(recommend(stats,large).estimate,86)
})

const {callShot}=await vite.ssrLoadModule('/src/avatar/shot.ts')
test('call camera fits the arc of the hand, angled outlines and the entire imported model above captions',()=>{
  const bounds={height:4.38,width:1.57,depth:1.27,neckX:-.08,neckZ:.06,waveRadius:.9}
  for(const [w,h] of [[320,640],[400,796],[390,844],[840,380],[1080,750]]){
    for(const angle of [0,.79,1.57,3.14]){
      for(const zoom of [.8,1,1.16]){
        const halfWidth=(Math.abs(Math.cos(angle))*bounds.width+Math.abs(Math.sin(angle))*bounds.depth)/2
        for(const shot of ['bust','whole']){
          const {scale,x,y,top}=callShot(w,h,.417,1.88,zoom,shot,bounds,angle)
          assert.ok(halfWidth*scale+Math.abs(x)<=.941*w/h)
          assert.ok(bounds.waveRadius*scale<=.941*w/h)
          assert.ok(Math.abs((1-y-.94*scale)/2-top)<1e-5)
          if(shot==='whole'){
            assert.equal(Math.abs(x),0)
            assert.ok(top+bounds.height*scale/2 <= (w/h>1.2?.821:.746))
          }
        }
      }
    }
    const [whole,bust,near]=['whole','bust','near'].map(s=>callShot(w,h,.417,1.88,1,s,bounds))
    assert.ok(whole.scale<bust.scale && bust.scale<near.scale)
    assert.ok(Number.isFinite(callShot(w,h,NaN,1.88,1,'near',bounds).scale))
  }
})

test('a sustained wave moves the elbow, then the hand, and fits in a narrow portrait',async()=>{
  const {scene}=await parse(await readFile(new URL('../src/avatar/sprout.glb',import.meta.url)))
  const bones=joints(scene),actor=rig(scene,true,undefined,bones)
  scene.updateMatrixWorld(true)
  const box=new Box3().setFromObject(scene,true)
  const {center,height,factor}=upperBody(box,bones,true)
  const neck=bones.get('neck').node.getWorldPosition(new Vector3())
  const size=box.getSize(new Vector3()).multiplyScalar(factor)
  const frame=callShot(390,844,.53,height*factor,1,'bust',{
    width:size.x,depth:size.z,height:size.y,neckX:(neck.x-center.x)*factor,neckZ:0,waveRadius:height*factor*.505
  })
  const samples={elbow:[],wrist:[],finger:[]}
  for(let i=0;i<=60;i++){
    const t=i/30
    actor.pose(t,.25,0,false,t*1000,1/30,'speaking',sampleAction([{name:'wave',start_ms:0,duration_ms:2000}],t*1000))
    scene.updateMatrixWorld(true)
    const hand=bones.get('rightHand').node
    const point=node=>node.getWorldPosition(new Vector3())
    const fingertip=point(bones.get('rightFingermiddle').segments.at(-1))
    if(i>=19&&i<=42){
      samples.elbow.push(point(bones.get('rightLowerArm').node).x)
      samples.wrist.push(point(hand).x)
      samples.finger.push(fingertip.x)
      assert.ok(new Vector3(0,0,1).transformDirection(hand.matrixWorld).z>.5)
    }
    const mesh=scene.getObjectByName('RightHandSurface'),v=new Vector3()
    for(let n=0;n<mesh.geometry.attributes.position.count;n+=10){
      mesh.getVertexPosition(n,v).applyMatrix4(mesh.matrixWorld)
      assert.ok(Math.abs((v.x-center.x)*factor*frame.scale+frame.x)<390/844,'hand crosses side of frame')
    }
  }
  const range=a=>Math.max(...a)-Math.min(...a)
  assert.ok(range(samples.elbow)>.02)
  assert.ok(range(samples.wrist)>range(samples.elbow))
  assert.ok(range(samples.finger)>range(samples.wrist)*2)
})

test('imported right palm turns to face the camera in a wave and recovers its original pose',()=>{
  const root=new Group()
  function joint(parent,name,x,y,z){
    const node=new Bone();node.name=name;node.position.set(x,y,z);parent.add(node);return node
  }
  const arm=joint(root,'RightUpperArm',-.1,1.3,0)
  const elbow=joint(arm,'RightLowerArm',-.04,-.22,.01)
  const hand=joint(elbow,'RightHand',-.04,-.2,.01)
  const index=joint(hand,'RightHandIndex1',-.01,-.06,.02)
  const pinky=joint(hand,'RightHandPinky1',-.01,-.06,-.02)
  const actor=rig(root,false),point=node=>node.getWorldPosition(new Vector3())
  const rest=point(hand)
  assert.ok(actor.actions.includes('wave'))
  for(let i=0;i<=60;i++){
    const t=i/30
    actor.pose(t,.2,0,false,t*1000,1/30,'speaking',sampleAction([{name:'wave',start_ms:0,duration_ms:2000}],t*1000))
    if(i>=19&&i<=42){
      const up=point(index).lerp(point(pinky),.5).sub(point(hand))
      const normal=point(index).sub(point(pinky)).cross(up).normalize()
      assert.ok(normal.z>.8,'palm facing viewer')
      assert.ok(up.y>0 && point(hand).y>point(elbow).y)
    }
  }
  actor.pose(2.1,0,0,true,2100,1/30,'ready')
  assert.ok(rest.distanceTo(point(hand))<1e-6)
})

test('a natural end of speech elicits one short nod, idle turns do not',async()=>{
  const model=await readFile(new URL('../src/avatar/sprout.glb',import.meta.url))
  const a=(await parse(model)).scene,b=(await parse(model)).scene
  const gestures=[rig(a,true),rig(b,true)]
  function compare(now,phase){
    gestures.forEach((g,i)=>g.pose(now/1000,0,0,false,now,1/30,i&&phase==='hearing'?'ready':phase))
    return a.getObjectByName('Head').quaternion.angleTo(b.getObjectByName('Head').quaternion)
  }
  compare(0,'hearing')
  assert.ok(compare(700,'thinking')<.001)
  assert.ok(compare(1010,'thinking')>.07)
  assert.ok(compare(1400,'speaking')<.001)
  assert.ok(compare(1710,'speaking')<.001)
})

const {actionNames,readActions,sampleAction}=await vite.ssrLoadModule('/src/avatar/actions.ts')
test('action clock follows audio offsets, stops on interruption and skips invalid cues',()=>{
  const valid={name:'nod',start_ms:200,duration_ms:1200}
  const plan=readActions(JSON.stringify([valid,{...valid,name:'wave'}, {...valid,name:'bow',start_ms:1400}]))
  assert.equal(plan.length,2)
  assert.equal(sampleAction(plan,199),undefined)
  assert.equal(sampleAction(plan,200).weight,0)
  assert.equal(sampleAction(plan,800).weight,1)
  assert.equal(sampleAction(plan,1400).name,'bow')
  for(const offset of [-1,NaN,2600,5000])assert.equal(sampleAction(plan,offset),undefined)
  for(const value of ['bad',null,Array(4).fill(valid),[{...valid,name:'constructor'}],
      [{...valid,duration_ms:3001}],[{...valid,start_ms:2.5}],[{...valid,name:'run'}]])assert.deepEqual(readActions(value),[])
})
test('all fixed actions animate Sprout independently of mouth opening and respect reduced motion',async()=>{
  const data=await readFile(new URL('../src/avatar/sprout.glb',import.meta.url))
  const scenes=await Promise.all([parse(data),parse(data)])
  const models=scenes.map(({scene})=>{
    const bones=joints(scene),actor=rig(scene,true,undefined,bones)
    const face=key=>{
      let value=0
      scene.traverse(n=>{if(n.morphTargetDictionary?.[key]!=null)value=Math.max(value,n.morphTargetInfluences[n.morphTargetDictionary[key]])})
      return value
    }
    return {bones,actor,face}
  })
  const [base,live]=models
  assert.deepEqual(live.actor.actions,Object.keys(actionNames))
  const diff=key=>base.bones.get(key).node.quaternion.angleTo(live.bones.get(key).node.quaternion)
  for(const [name,bone] of Object.entries({nod:'head',tilt:'head',shake:'head',lean:'spine',bow:'spine',turn:'spine',smile:null,wink:null,wave:'rightHand'})){
    const sample=sampleAction([{name,start_ms:0,duration_ms:1400}],name==='shake'?350:700)
    for(const still of [false,true]){
      for(let i=0;i<12;i++)models.forEach(({actor},n)=>actor.pose(1,.22,0,still,1000,1/30,'speaking',n?sample:undefined))
      if(bone)assert.ok(still?diff(bone)<.001:diff(bone)>.02,name)
      if(name==='wink')assert.equal(live.face('eyeBlinkLeft'),still?0:1)
      if(name==='smile')assert.equal(live.face('mouthSmile'),still?0:.78)
      assert.equal(live.face('jawOpen'),.22)
    }
  }
})

test('browser audio clock excludes startup and packet gaps and restarts after interruption',async t=>{
  const {browserPCMPlayer}=await vite.ssrLoadModule('/@fs/'+fileURLToPath(new URL('../../shared/voice/browser.ts',import.meta.url)))
  let audio
  class FakeAudio {
    constructor(){audio=this;this.currentTime=0;this.state='running'}
    get audioWorklet(){return {}}
    resume(){return Promise.resolve()}
    close(){return Promise.resolve()}
    createBuffer(_,count,rate){return {duration:count/rate,getChannelData(){return new Float32Array(count)}}}
    createBufferSource(){return {connect(){},start(){},stop(){},disconnect(){}}}
  }
  for(const [key,value] of Object.entries({window:{location:{protocol:'https:'},isSecureContext:true},
      navigator:{mediaDevices:{getUserMedia(){}}},AudioWorkletNode:class{},AudioContext:FakeAudio})){
    const before=Object.getOwnPropertyDescriptor(globalThis,key)
    Object.defineProperty(globalThis,key,{configurable:true,value})
    t.after(()=>{if(before)Object.defineProperty(globalThis,key,before);else delete globalThis[key]})
  }
  const meter={current:()=>0},player=browserPCMPlayer(meter)
  const first=player.write(new ArrayBuffer(4800),24000)
  const second=player.write(new ArrayBuffer(4800),24000)
  await Promise.resolve()
  assert.equal(meter.position(),-1)
  audio.currentTime=.21
  assert.equal(Math.round(meter.position()),150)
  audio.currentTime=2
  assert.equal(meter.position(),-1)
  const third=player.write(new ArrayBuffer(4800),24000)
  await Promise.resolve()
  audio.currentTime=2.1
  assert.equal(Math.round(meter.position()),240)
  player.clear()
  await Promise.all([first,second,third])
  assert.equal(meter.position(),-1)
  const next=player.write(new ArrayBuffer(4800),24000)
  await Promise.resolve()
  audio.currentTime=2.18
  assert.equal(Math.round(meter.position()),20)
  player.stop()
  await next
})

const {portraitScope}=await vite.ssrLoadModule('/src/avatar/anatomy.ts')
const {director,availableShots,readPlan,samplePlan}=await vite.ssrLoadModule('/src/avatar/director.ts')
test('shot choices reflect actual geometry, including crops which retain leg bones',()=>{
  const box=new Box3(new Vector3(-.4,0,-.25),new Vector3(.4,2,.25))
  const root=new Group()
  function insert(name,y){const node=new Bone();node.name=name;node.position.y=y;root.add(node)}
  insert('Head',1.9);insert('Neck',1.7);insert('Spine',1.23);insert('Hips',.96);insert('RightFoot',.04)
  const bones=joints(root)
  assert.equal(portraitScope(box,bones,true),'bust')
  assert.equal(portraitScope(box,bones,false,'bust'),'bust')
  assert.deepEqual(availableShots(portraitScope(box,bones,false)),['close','near','bust','whole'])
  box.min.y=.95
  assert.deepEqual(availableShots(portraitScope(box,bones,false)),['close','near','bust'])
  box.min.y=1.65
  assert.deepEqual(availableShots(portraitScope(box,bones,false)),['close'])
})
test('camera cues overlap expressions, reserve the hand arc and respect playback boundaries',()=>{
  const cue={name:'shot_close',start_ms:400,duration_ms:2200}
  const smile={name:'smile',start_ms:0,duration_ms:1600}
  const plan=readPlan(JSON.stringify([smile,cue]))
  assert.equal(samplePlan(plan,399).camera,undefined)
  assert.equal(samplePlan(plan,500).camera.shot,'close')
  assert.equal(samplePlan(plan,500).action.name,'smile')
  assert.equal(samplePlan(plan,2600).camera,undefined)
  for(const name of ['bow','turn','wave']){
    assert.equal(readPlan([cue,{...smile,name}]).camera.shot,'bust')
  }
  for(const name of ['shot_constructor','shot_prototype','shot_manual',{}]){
    assert.equal(readPlan([{...cue,name}]).camera,undefined)
  }
  assert.equal(readPlan([{...cue,duration_ms:1700}]).camera,undefined)
  assert.equal(readPlan([{...cue,start_ms:-1}]).camera,undefined)
  assert.equal(readPlan([{...cue,duration_ms:12001}]).camera,undefined)
})
test('auto returns to default, respects a lock, ignores repeats, interruptions and unavailable shots',()=>{
  const command=()=>samplePlan(readPlan([{name:'shot_whole',start_ms:0,duration_ms:3000}]),150)
  const choose=director(),frame=command()
  assert.equal(choose('whole','auto',frame,0,true,false),'whole')
  assert.equal(choose('whole','auto',{buffering:true},100,true,false),'whole')
  assert.equal(choose('whole','near',frame,200,true,false),'near')
  assert.equal(choose('whole','auto',frame,500,true,false),'bust')
  assert.equal(choose('whole','auto',command(),2200,true,false),'bust')
  assert.equal(choose('whole','auto',command(),5000,true,false),'whole')
  assert.equal(choose('whole','auto',{},5500,false,false),'bust')
  assert.equal(choose('whole','auto',command(),10000,true,true),'bust')
  assert.equal(choose('whole','manual',command(),16000,true,false),'bust')
  assert.equal(choose('bust','auto',command(),20000,true,false),'bust')
  assert.equal(choose('head','auto',command(),25000,true,false),'close')
  assert.equal(choose('bust','whole',command(),28000,true,false),'bust')
})
