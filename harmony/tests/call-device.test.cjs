const fs = require('node:fs')
const { resolve, dirname } = require('node:path')
const tsc = process.env.PARTNER_TEST_TSC
const ts = tsc ? require(resolve(dirname(fs.realpathSync(tsc)),'../lib/typescript.js'))
  : require(require.resolve('typescript',{paths:[resolve(__dirname,'../../frontend')]}))
const { test } = require('node:test')
const assert = require('node:assert/strict')
const wire = require('../../.build/hmos/test-js/core/Wire.js')
// 首次渲染要能从本机偏好确定颜色，避免主题依赖尚未初始化的组件状态。
test('first render resolves local colors without relying on a component getter',()=>{
  const pages=resolve(__dirname,'../entry/src/main/ets/pages')
  const theme=fs.readFileSync(resolve(pages,'Theme.ets'),'utf8')
  const code=ts.transpileModule(theme,{compilerOptions:{target:ts.ScriptTarget.ES2021,module:ts.ModuleKind.CommonJS}}).outputText
  const palette={}
  new Function('exports','$r',code)(palette,key=>key)
  const normal=palette.colorsFor(false), sky=palette.colorsFor(true)
  assert.equal(normal.canvas,'app.color.canvas')
  assert.equal(sky.canvas,'app.color.sky_canvas')
  // The ArkUI compiler removed "get colors()" but kept reads of this.colors in initialRender.
  for (const name of fs.readdirSync(pages).filter(n=>n.endsWith('.ets'))) {
    const view=fs.readFileSync(resolve(pages,name),'utf8')
    assert.doesNotMatch(view,/\bthis\.colors\./,name)
    for (const [,role] of view.matchAll(/colorsFor\(this\.skyTheme\)\.(\w+)/g)) {
      for (const colors of [normal,sky]) assert.match(colors[role],/^app\.color\./,name+' '+role)
    }
  }
})
// Exercise SDK-facing ArkTS methods with in-memory stand-ins for HarmonyOS services.
function loadCore(name, mocks) {
  assert.ok(['Call','Device','Media','Portrait','Api','Drafts'].includes(name))
  const source=fs.readFileSync(resolve(__dirname,'../entry/src/main/ets/core/'+name+'.ets'),'utf8')
  const code=ts.transpileModule(source,{compilerOptions:{target:ts.ScriptTarget.ES2021,module:ts.ModuleKind.CommonJS,esModuleInterop:true}}).outputText
  const out={}
  const resolveImport=(id)=>id==='./Wire' ? wire : mocks[id]||{}
  new Function('exports','require','canIUse',code)(out,resolveImport,()=>true)
  return out
}
function fixture() {
  const state={accepted:true, enable:true, enabled:false, notifications:0, scheduled:[],claims:0, receipts:[], cancelled:[], mutate:false,receiptFail:false}
  const values=new Map()
  const store={device:'phone',put:(k,v)=>values.set(k,v),get:(k,v)=>values.get(k)??v,enabled:(k,v)=>values.has(k)?values.get(k)==='1':v}
  const alarm={status:'pending',device_id:'phone',conversation_id:'call',source_message_id:'turn',action_id:'alarm',permission:'clock',action:'device.create_alarm',parameters:{hour:7,label:'起床',minute:0,weekdays:[1,2,7]}}
  const api={base:'https://fixture.invalid',get:async(path,method,body)=>{
    if(path.endsWith('/claim')){
      state.claims++
      return {action:{...alarm,status:'claimed',parameters:{minute:0,weekdays:[1,2,7],hour:state.mutate?8:7,label:'起床'}},claim_token:'claim',scheduled_receipt:true}
    }
    assert.equal(body.claim_token,'claim')
    state.receipts.push(body.status)
    if(state.receiptFail)throw Error('network')
    return {...alarm,status:body.status}
  }}
  const {Device}=loadCore('Device',{
    '@kit.AbilityKit':{abilityAccessCtrl:{createAtManager:()=>({checkAccessTokenSync:()=>0})}},
    '@kit.NotificationKit':{notificationManager:{isNotificationEnabledSync:()=>state.enabled, requestEnableNotification:async()=>{state.notifications++; state.enabled=state.enable}}},
    '@ohos.reminderAgentManager':{ReminderType:{REMINDER_TYPE_ALARM:2},publishReminder:async data=>{state.scheduled.push(data);return 42},cancelReminder:async id=>state.cancelled.push(id)},
    './Calendar':{Calendars:class{device=''}},
    './Api':{message:e=>e.message}
  })
  const device=new Device({applicationInfo:{accessTokenId:1}},store,api)
  device.ctxPrompt=async()=>state.accepted
  return {device,state,act:()=>device.action(alarm,false,()=>{})}
}
test('notification denial leaves claim usable, retry publishes correct alarm, acknowledgement and local cancel',async()=>{
  const {device,state,act}=fixture()
  state.enable=false
  await assert.rejects(act(),/系统未授权/)
  assert.equal(state.claims,0)
  state.enable=true
  await act()
  assert.equal(state.claims,1);assert.equal(state.scheduled.length,1)
  assert.deepEqual(state.scheduled[0].daysOfWeek,[7,1,6])
  assert.equal(state.scheduled[0].hour,7);assert.equal(state.scheduled[0].minute,0)
  assert.deepEqual(state.receipts,['scheduled'])
  assert.equal(device.clocks()[0].id,'42')
  await device.cancelClock('42')
  assert.deepEqual(state.cancelled,[42]);assert.equal(device.clocks().length,0)
})
test('cancel does not request notification access or claim, concurrent tap never publishes twice',async()=>{
  const {state,act}=fixture()
  state.accepted=false
  await assert.rejects(act(),/取消/)
  assert.equal(state.notifications,0);assert.equal(state.claims,0)
  state.accepted=true
  const attempts=await Promise.allSettled([act(),act()])
  assert.equal(attempts.filter(x=>x.status==='fulfilled').length,1)
  assert.equal(state.scheduled.length,1)
})
test('changed hour fails before scheduling and reports failure',async()=>{
  const {state,act}=fixture()
  state.mutate=true
  const result=await act()
  assert.match(result.local_error,/操作内容变化/)
  assert.equal(state.scheduled.length,0)
  assert.deepEqual(state.receipts,['failed'])
})
test('local receipt is retained when server unavailable after scheduling',async()=>{
  const {device,state,act}=fixture()
  state.receiptFail=true
  await assert.rejects(act(),/系统已接收/)
  assert.equal(device.clocks().length,1)
  assert.equal(state.scheduled.length,1)
})
test('portrait reports and separate camera track survive in-call updates',async()=>{
  const {device,state}=fixture()
  const {Call}=loadCore('Call',{'@kit.AudioKit':{audio:{getAudioManager:()=>({getRoutingManager:()=>({isCommunicationDeviceActiveSync:()=>false})}),CommunicationDeviceType:{SPEAKER:1}}},'./Media':{Player:class{}},'./Audio':{Recorder:class{},SpeakerOutput:class{},Speaker:class{}}})
  const sent=[]
  const call=new Call(device,{},()=>{})
  call.socket={send:async packet=>sent.push(JSON.parse(packet))}
  call.listen=async()=>{}
  call.setPortrait('whole')
  assert.equal(sent.length,0)
  call.receive({type:'session.ready',data:{portrait_update:true}})
  call.setPortrait('locked')
  assert.deepEqual(sent.filter(e=>e.type==='session.portrait').map(e=>e.view),['whole','locked'])
  call.speaking=true
  const actions=['wave','smile','turn','shot_whole'].map(name=>({name,start_ms:0,duration_ms:2000}))
  call.chatEvent('avatar.actions',{actions})
  assert.deepEqual(JSON.parse(call.portraitActions),actions)
})
test('real call context code deduplicates updates and transmits the fresh notification state',async()=>{
  const {device,state}=fixture()
  const {Call}=loadCore('Call',{'@kit.AudioKit':{audio:{getAudioManager:()=>({getRoutingManager:()=>({isCommunicationDeviceActiveSync:()=>false})}),CommunicationDeviceType:{SPEAKER:1}}},'./Media':{Player:class{}},'./Audio':{Recorder:class{},SpeakerOutput:class{},Speaker:class{}}})
  const sent=[],warnings=[]
  const call=new Call(device,{},(e,data)=>warnings.push(data))
  call.socket={send:async packet=>sent.push(JSON.parse(packet))}
  call.listen=async()=>{}
  call.lastContext=JSON.stringify(device.snapshot())
  call.receive({type:'session.ready',data:{context_update:true}})
  await device.grant('notifications')
  call.refreshContext();call.refreshContext()
  assert.equal(sent.length,1);assert.equal(sent[0].type,'session.context')
  assert.equal(sent[0].client_context.permissions.notifications.state,'granted')
  await device.grant('notifications',false)
  call.refreshContext()
  assert.equal(sent[1].client_context.permissions.notifications.state,'disabled')
  call.contextUpdates=false
  state.enabled=true
  await device.grant('notifications')
  call.refreshContext()
  assert.equal(sent.length,2);assert.match(warnings[0].message,/更新后端/)
})

function locationFixture(){
  const state={current:true, authorized:false, allow:true, grants:0, claims:0, reads:0, receipts:[]}
  const request={action:'device.get_location',permission:'location',status:'pending',action_id:'loc',
    source_message_id:'request',conversation_id:'chat',device_id:'phone',parameters:{}}
  const store={device:'phone',get:()=>'',put:()=>{},enabled:(_key,initial)=>initial}
  const api={get:async(path,method,body)=>{
    if(path.endsWith('/claim')){
      state.claims++
      assert.equal(body.client_context.permissions.location.state,'granted')
      return {action:{...request,status:'claimed'},claim_token:'token'}
    }
    state.receipts.push(body)
    return {...request,status:body.status,location:body.location}
  }}
  const {Device}=loadCore('Device',{
    '@kit.AbilityKit':{abilityAccessCtrl:{createAtManager:()=>({
      checkAccessTokenSync:()=>state.authorized?0:-1,
      requestPermissionsFromUser:async()=>{state.grants++;state.authorized=state.allow}
    })}},
    '@kit.LocationKit':{geoLocationManager:{LocationRequestPriority:{FIRST_FIX:1},
      getCurrentLocation:async()=>{
        state.reads++
        if(state.leave)state.current=false
        return {latitude:12,longitude:34,accuracy:20,timeStamp:Date.now()}
      }}},
    '@kit.NotificationKit':{notificationManager:{isNotificationEnabledSync:()=>false}},
    './Calendar':{Calendars:class{device=''}},'./Api':{message:e=>e.message}
  })
  const device=new Device({applicationInfo:{accessTokenId:1}},store,api)
  return {device,request,state,act:(cancel=false)=>device.action(request,cancel,()=>{},()=>state.current)}
}
test('one affirmative location action continues through the system prompt straight to the map receipt',async()=>{
  for(const already of [false,true]){
    const {act,state}=locationFixture()
    state.authorized=already
    const result=await act()
    assert.equal(result.status,'located')
    assert.equal(result.location.accuracy_meters,20)
    assert.deepEqual([state.grants,state.claims,state.reads,state.receipts.length],[already?0:1,1,1,1])
  }
})
test('cancelling or denying location never reads or sends coordinates',async()=>{
  const {act,state}=locationFixture()
  await act(true)
  assert.equal(state.grants,0)
  assert.equal(state.receipts[0].status,'cancelled')
  assert.equal(state.receipts[0].location,undefined)
  state.allow=false
  await assert.rejects(act(),/尚未授权/)
  assert.deepEqual([state.claims,state.reads,state.receipts.length],[0,0,1])
})
test('leaving the chat during a fix suppresses the position even after a successful system grant',async()=>{
  const {act,state}=locationFixture()
  state.leave=true
  const reply=await act()
  assert.equal(reply.status,'failed')
  assert.equal(state.receipts[0].location,undefined)
  await assert.rejects(act(),/操作已失效/)
  assert.equal(state.reads,1)
})
test('metadata probes share the playback request, support seeking and release native extractors',async()=>{
  const bytes=Uint8Array.of(73,68,51,4,0,1,2,3).buffer
  let read=0, released=0
  const api={raw:async path=>{assert.equal(path,'/messages/demo/audio');read++;return bytes}}
  const {VoiceClips}=loadCore('Media',{'@kit.MediaKit':{media:{createAVMetadataExtractor:async()=>({
    async fetchMetadata(){
      const target=new ArrayBuffer(4)
      const src=this.dataSrc
      assert.equal(src.fileSize,8)
      assert.equal(src.callback(target,4,0),4)
      assert.deepEqual([...new Uint8Array(target)],[73,68,51,4])
      assert.equal(src.callback(target,4,6),2)
      assert.equal(src.callback(target,1),-1)
      assert.equal(src.callback(target,8,2),4)
      assert.deepEqual([...new Uint8Array(target)],[51,4,0,1])
      return {duration:'8860'}
    },async release(){released++}
  })}}})
  const clips=new VoiceClips()
  const [duration,playback]=await Promise.all([clips.duration(api,'demo'),clips.read(api,'demo')])
  assert.equal(playback,bytes)
  assert.equal(duration,8860)
  assert.equal(await clips.duration(api,'demo'),8860)
  assert.deepEqual([read,released],[1,1])
})
test('a failed metadata probe does not discard playable audio or leak extractors',async()=>{
  let released=false, requests=0
  const {VoiceClips}=loadCore('Media',{'@kit.MediaKit':{media:{createAVMetadataExtractor:async()=>({
    async fetchMetadata(){throw Error('metadata unavailable')},async release(){released=true}
  })}}})
  const api={raw:async()=>{requests++;return new ArrayBuffer(1024)}}
  const clips=new VoiceClips()
  await assert.rejects(clips.duration(api,'message'),/metadata unavailable/)
  assert.equal(released,true)
  assert.equal((await clips.read(api,'message')).byteLength,1024)
  assert.equal(requests,1)
})

// Run the page's actual non-UI approval methods without constructing ArkUI widgets.
test('drawer pages open once after dismissal and go back to chat with motion on or off',()=>{
  const page=name=>fs.readFileSync(resolve(__dirname,'../entry/src/main/ets/pages/'+name+'.ets'),'utf8')
  const chat=page('Chat'), index=page('Index')
  const dismiss=chat.slice(chat.indexOf('  private dismissDrawer('),chat.indexOf('  private async historyAction('))
  const routes=index.slice(index.indexOf('  private openPage('),index.indexOf('  onBackPress()'))
  const source='export class Drawer {\n'+dismiss+routes+'\n}'
  const {outputText}=ts.transpileModule(source,{compilerOptions:{target:ts.ScriptTarget.ES2021,module:ts.ModuleKind.CommonJS}})
  const out={}
  new Function('exports','Curve',outputText)(out,{EaseIn:1})
  for (const motion of [true,false]) for (const route of ['home','more']) {
    const names=[]
    let finish
    const store={enabled:()=>motion}
    const view=Object.assign(new out.Drawer(),{
      layer:'drawer',alive:true,reveal:1,historyRevision:0,store,device:{store},
      paths:{size:()=>names.length,getAllPathName:()=>names,pushPathByName:name=>names.push(name),pop:()=>names.pop()},
      settings:name=>view.openPage(name),
      getUIContext:()=>({animateTo:(opts,apply)=>{apply();finish=opts.onFinish}})
    })
    view.dismissDrawer(route)
    if (motion) {
      view.dismissDrawer('duplicate')
      assert.deepEqual(names,[])
      finish()
    }
    assert.equal(view.layer,'')
    assert.deepEqual(names,[route])
    if (route==='more') for (const nested of ['memory','agenda','app','voice','privacy']) {
      view.openPage(nested)
      assert.deepEqual(names,['more',nested])
      view.goBack()
      assert.deepEqual(names,['more'])
    }
    view.goBack()
    assert.deepEqual(names,[])
    view.layer='drawer'
    view.dismissDrawer()
    if (motion) finish()
    assert.deepEqual(names,[])
  }
})
function chatApproval(accept){
  const {device,request,state}=locationFixture()
  const page=fs.readFileSync(resolve(__dirname,'../entry/src/main/ets/pages/Chat.ets'),'utf8')
  const methods=page.slice(page.indexOf('  private async handlePrompt('),page.indexOf('  private async contactChoice('))
  const source='export class Chat {\n'+methods+'\n}'
  const {outputText}=ts.transpileModule(source,{compilerOptions:{target:ts.ScriptTarget.ES2021,module:ts.ModuleKind.CommonJS}})
  const out={}
  const events=[]
  const confirm=async(_title,_detail,action)=>{events.push(action);return accept}
  new Function('exports','confirm','livePermission','obj','str','toast',outputText)(out,confirm,wire.livePermission,wire.obj,wire.str,()=>{})
  const tool={state:'succeeded',name:'device.get_location',result:{...request,expires_at:new Date(Date.now()+120000).toISOString()}}
  const chat=Object.assign(new out.Chat(),{device,tools:[tool],onChat:()=>true,active:true,alive:true,
    generation:1,conversation:'chat',poll:async()=>{state.receiptChecks=(state.receiptChecks||0)+1},bottom:()=>events.push('map')})
  return {state,events,chat,trigger:()=>chat.handlePrompt(tool,'chat','request',1)}
}
test('a live chat requests sharing once and replaces approval with the receipt without a second tap',async()=>{
  const {chat,events,state,trigger}=chatApproval(true)
  await Promise.all([trigger(),trigger()])
  assert.deepEqual(events,['分享一次','map'])
  assert.equal(chat.tools[0].result.status,'located')
  assert.equal(state.receiptChecks,1)
  assert.equal(chat.locating,'')
  assert.equal(state.grants,1)
  assert.equal(state.claims,1)
})
test('declined live dialog and a changed conversation cannot open a system prompt or get a fix',async()=>{
  const first=chatApproval(false)
  await first.trigger()
  assert.equal(first.chat.tools[0].result.status,'cancelled')
  assert.equal(first.state.grants,0)
  assert.equal(first.state.reads,0)
  const stale=chatApproval(true)
  const task=stale.trigger()
  stale.chat.conversation='another'
  await task
  assert.equal(stale.state.grants,0)
  assert.equal(stale.state.reads,0)
})

test('only assistant playback drives the portrait, independently of the waveform and mute',async()=>{
  const {device}=fixture()
  const signal=require('../../.build/hmos/test-js/core/Signal.js')
  const wave=new signal.VoiceMeter(),face=new signal.VoiceMeter()
  const {Call}=loadCore('Call',{'./Signal':signal,
    '@kit.AudioKit':{audio:{getAudioManager:()=>({getRoutingManager:()=>({isCommunicationDeviceActiveSync:()=>false})}),CommunicationDeviceType:{SPEAKER:1}}},
    './Media':{Player:class{stop(){}}},'./Audio':{Recorder:class{},SpeakerOutput:class{},Speaker:class{}}})
  let play, capture, phase
  const call=new Call(device,{},(event,data)=>{if(event==='phase')phase=data.text},wave,face)
  call.out={start:async fn=>{play=fn},empty:true,clear(){}}
  call.socket={send:async()=>{}}
  call.mic={start:async fn=>{capture=fn}}
  await call.listen()
  capture(new Uint8Array(new Int16Array(640).fill(5000).buffer))
  assert.ok(wave.take()>0)
  assert.equal(face.take(),0)
  call.receive({type:'response.start',turn_id:1})
  assert.equal(phase,'正在想')
  play(.054)
  assert.equal(wave.take(),.5)
  assert.equal(face.take(),.5)
  call.mute(true)
  assert.equal(phase,'正在想')
  play(.08)
  call.interrupt()
  assert.equal(face.take(),0)
  assert.equal(phase,'已静音')
  play(.099)
  assert.equal(face.take(),0)
})

test('synchronized portrait stays scoped to service and bot, keeps the saved file on failed replacement',async()=>{
  const {device}=fixture()
  const files=new Map()
  let fail=false
  const fake={
    accessSync:key=>files.has(key),OpenMode:{CREATE:1,WRITE_ONLY:2,READ_ONLY:0},
    open:async fd=>({fd}),close:async()=>{},write:async(fd,bytes)=>{files.set(fd,bytes);return fail?0:bytes.byteLength},
    rename:async(a,b)=>{files.set(b,files.get(a));files.delete(a)},unlink:async k=>{files.delete(k)},
    stat:async fd=>({size:files.get(fd).byteLength}),
    read:async(fd,a)=>{new Uint8Array(a).set(new Uint8Array(files.get(fd)));return a.byteLength}
  }
  device.ctx={filesDir:'/private'}
  const {PortraitFiles}=loadCore('Portrait',{'@kit.CoreFileKit':{fileIo:fake},'./Api':{uuid:require('node:crypto').randomUUID}})
  const a=new PortraitFiles(device,'a')
  const bytes=new Uint8Array(100).fill(17).buffer
  await a.saveModel(bytes)
  await a.apply('custom',45,1.4)
  const same=new PortraitFiles(device,'a')
  assert.equal(same.mode(),'custom')
  assert.equal(same.angle(),45)
  assert.equal(same.zoom(),1.4)
  assert.equal(new PortraitFiles(device,'b').mode(),'builtin')
  device.api.base='https://other.invalid'
  assert.equal(new PortraitFiles(device,'a').mode(),'builtin')
  fail=true
  await assert.rejects(a.saveModel(new ArrayBuffer(200)),/保存失败/)
  assert.deepEqual(await same.model('custom'),bytes)
  assert.equal(files.size,1)
  a.select('off')
  assert.equal(same.mode(),'off')
  a.select('custom')
  await same.remove()
  assert.equal(a.mode(),'builtin')
  assert.equal(files.size,0)
})

test('retired portrait falls back to Sprout without deleting imported files or settings',async()=>{
  const {device}=fixture()
  let copied='',exists=true
  const fileIo={accessSync:()=>exists,unlink:async()=>{exists=false}}
  const {PortraitFiles,copyPortraitPrompt}=loadCore('Portrait',{
    '@kit.CoreFileKit':{fileIo},'./Api':{uuid:require('node:crypto').randomUUID,decode:b=>new TextDecoder().decode(b)},
    './Media':{copy:value=>copied=value}
  })
  device.ctx={filesDir:'/private',resourceManager:{getRawFileContent:async path=>new TextEncoder().encode(path)}}
  const current=new PortraitFiles(device,'a')
  await current.apply('custom',45,1.4)
  await current.apply('retired-preset',0,1)
  const restored=new PortraitFiles(device,'a')
  assert.equal(restored.mode(),'builtin')
  assert.equal(restored.exists(),true)
  assert.equal(restored.angle(),45)
  assert.equal(restored.zoom(),1.4)
  assert.equal(new TextDecoder().decode(await restored.model(restored.mode())),'portrait/sprout.glb')
  await copyPortraitPrompt(device)
  assert.equal(copied,'portrait/prompt.txt')
  await restored.remove()
  assert.equal(current.mode(),'builtin')
  assert.equal(new PortraitFiles(device,'b').mode(),'builtin')
  restored.select('builtin')
  assert.equal(new TextDecoder().decode(await restored.model(restored.mode())),'portrait/sprout.glb')
})


test('portrait synchronization reuses valid content and rejects corrupt replacements',async()=>{
  const {device}=fixture()
  const files=new Map(),crypto=require('node:crypto')
  const fileIo={
    accessSync:key=>files.has(key),OpenMode:{CREATE:1,WRITE_ONLY:2,READ_ONLY:0},
    open:async fd=>({fd}),close:async()=>{},write:async(fd,bytes)=>{files.set(fd,bytes);return bytes.byteLength},
    rename:async(a,b)=>{files.set(b,files.get(a));files.delete(a)},unlink:async k=>{files.delete(k)},
    statSync:fd=>({size:files.get(fd).byteLength})
  }
  const bytes=new Uint8Array([1,2,3])
  const md=crypto.createHash('sha256').update(bytes).digest('hex')
  let id=md,count=0,frame=''
  device.api.get=async path=>{assert.equal(path,'/companions/a/portrait');return {id,frame,name:'test.glb',size:3}}
  device.api.raw=async path=>{assert.equal(path,'/companions/a/portrait/'+id);count++;return bytes.buffer}
  device.ctx={filesDir:'/local'}
  const {PortraitFiles}=loadCore('Portrait',{
    '@kit.CoreFileKit':{fileIo},'./Api':{uuid:crypto.randomUUID},
    '@kit.CryptoArchitectureKit':{cryptoFramework:{createMd:()=>{
      const hash=crypto.createHash('sha256')
      return {update:async blob=>hash.update(blob.data),digest:async()=>({data:hash.digest()})}
    }}}
  })
  const current=new PortraitFiles(device,'a')
  assert.equal(await current.sync(),true)
  assert.equal(current.mode(),'custom')
  assert.equal(await current.sync(),false)
  assert.equal(count,1)
  frame='full'
  assert.equal(await current.sync(),true)
  assert.equal(current.frame(),'full')
  assert.equal(count,1)
  id='0'.repeat(64)
  await assert.rejects(current.sync(),/校验/)
  assert.equal(current.mode(),'custom')
  assert.equal(files.size,1)
  current.select('off')
  id=''
  assert.equal(await current.sync(),true)
  assert.equal(current.mode(),'off')
  assert.equal(files.size,0)
})
test('profile photo uses an image-only picker, previews a cropped thumbnail and updates just the selected field',async()=>{
  const size={width:960,height:640}
  const calls=[],cropped=[],scaled=[],pickOptions=[]
  const pixel={getImageInfo:async()=>({size}),crop:async rect=>cropped.push(rect),scale:async(x,y)=>scaled.push([x,y]),release:async()=>{}}
  const {pick,jpegData}=loadCore('Media',{
    '@kit.MediaLibraryKit':{photoAccessHelper:{
      PhotoViewMIMETypes:{IMAGE_TYPE:1,IMAGE_VIDEO_TYPE:2},
      PhotoViewPicker:class {async select(options){pickOptions.push(options);return {photoUris:['fixture']}}}
    }},
    '@kit.ImageKit':{image:{
      createImageSource:()=>({getImageInfo:async()=>({size}),createPixelMap:async()=>pixel,release:async()=>{}}),
      createImagePacker:()=>({packToData:async()=>Uint8Array.of(1,2,3).buffer,release:async()=>{}})
    }},
    './Api':{b64:{encodeToStringSync:data=>Buffer.from(data).toString('base64')}}
  })
  const page=fs.readFileSync(resolve(__dirname,'../entry/src/main/ets/pages/Settings.ets'),'utf8')
  const methods=page.slice(page.indexOf('  private async chooseAvatar('),page.indexOf('  private displayName('))
  const code=ts.transpileModule('export class Profile {\n'+methods+'\n}',{compilerOptions:{target:ts.ScriptTarget.ES2021,module:ts.ModuleKind.CommonJS}}).outputText
  const out={}
  new Function('exports','pick','read','jpegData','str','toast','failure',code)(out,pick,async()=>new ArrayBuffer(5),jpegData,wire.str,()=>{},e=>{throw e})
  const view=Object.assign(new out.Profile(),{identity:{user_name:'林初'},busy:false,device:{allowed:()=>true,api:{
    get:async(path,method,patch)=>{calls.push({path,method,patch});return {...view.identity,...patch}}
  }}})
  await view.chooseAvatar()
  assert.deepEqual(pickOptions,[{MIMEType:1,maxSelectNumber:1}])
  assert.deepEqual(cropped,[{x:160,y:0,size:{width:640,height:640}}])
  assert.deepEqual(scaled,[[.4,.4]])
  assert.equal(view.pendingAvatar,'AQID')
  assert.equal(calls.length,0)
  await view.saveProfile({user_avatar:view.pendingAvatar})
  view.nameDraft='  青禾 '
  view.rename()
  await Promise.resolve()
  assert.equal(view.identity.user_name,'青禾')
  assert.equal(view.identity.user_avatar,'AQID')
  view.device.allowed=()=>false
  await view.saveProfile({user_avatar:'blocked'})
  assert.deepEqual(calls,[
    {path:'/me/profile',method:'PATCH',patch:{user_avatar:'AQID'}},
    {path:'/me/profile',method:'PATCH',patch:{user_name:'青禾',previous_name:'林初'}}
  ])
  await view.saveProfile({user_avatar:''})
  assert.equal(view.identity.user_avatar,'')
})
test('service manager migrates the previous login and never switches to a rejected address',async()=>{
  let ids=0
  const {Store,Api}=loadCore('Api',{
    '@kit.ArkTS':{util:{generateRandomUUID:()=>String(++ids),Base64Helper:class {}}},
    '@kit.RemoteCommunicationKit':{rcp:{createSession:()=>({close(){},cancel(){}})}}
  })
  const home='http://192.168.1.20:8000', cloud='https://example.org/partner'
  const expiry='2099-01-01T00:00:00Z'
  const data=new Map([['address',home]])
  const secrets=new Map([['session',JSON.stringify({base:home,token:'device-one',scope:'original',expires_at:expiry})]])
  const restore=()=>Object.assign(Object.create(Store.prototype),{
    get:(key,fallback='')=>data.get(key)??fallback,put:(key,v)=>data.set(key,v),
    secret:key=>secrets.get(key)||'',protect:(key,v)=>secrets.set(key,v)
  })
  const old=restore()
  assert.equal(old.restore().base,home)
  let valid=false
  Api.prototype.get=async function(path){
    if (path==='/auth/session'){
      assert.equal(this.base,cloud)
      assert.equal(this.token,'new-access-token')
      return {token:'device-two',expires_at:expiry}
    }
    assert.equal(path,'/settings')
    assert.equal(this.base,home)
    assert.equal(this.token,'device-one')
    if (!valid) throw new Error('offline')
    return {}
  }
  await old.login(cloud,'new-access-token','云端',()=>true)
  const next=restore()
  assert.equal(next.restore().token,'device-two')
  assert.deepEqual(next.services().map(item=>item.base),[cloud,home])
  assert.equal(next.savedScopes().length,2)
  assert.doesNotMatch(JSON.stringify([...data.values()]),/device-(one|two)|new-access-token/)
  assert.doesNotMatch(JSON.stringify([...secrets.values()]),/new-access-token/)
  await assert.rejects(next.select(home,()=>true),/offline/)
  assert.equal(next.restore().base,cloud)
  valid=true
  assert.equal(await next.select(home,()=>false),undefined)
  assert.equal(next.restore().base,cloud)
  const selected=await next.select(home,()=>true)
  assert.equal(selected.scope,'original')
  assert.equal(restore().restore().token,'device-one')
  next.renameService(cloud,'云端服务')
  assert.equal(next.services()[1].label,'云端服务')
  assert.throws(()=>next.forget(home),/退出/)
  next.signOut()
  assert.equal(next.restore().token,'')
  assert.equal(next.savedScopes().length,1)
  next.forget(home)
  assert.deepEqual(next.services().map(v=>v.base),[cloud])
})
test('switching services retains drafts for other saved logins only',async()=>{
  const removed=[]
  const {cleanup}=loadCore('Drafts',{'@kit.CoreFileKit':{fileIo:{
    listFile:async()=>['draft-one-model.json','draft-two-model.json','draft-old-model.json'],
    unlink:async p=>removed.push(p)
  }}})
  await cleanup('/fixtures',['one','two'])
  assert.deepEqual(removed,['/fixtures/draft-old-model.json'])
})
