const fs = require('node:fs')
const { resolve, dirname } = require('node:path')
const tsc = process.env.PARTNER_TEST_TSC
const ts = tsc ? require(resolve(dirname(fs.realpathSync(tsc)),'../lib/typescript.js'))
  : require(require.resolve('typescript',{paths:[resolve(__dirname,'../../frontend')]}))
const { test } = require('node:test')
const assert = require('node:assert/strict')
const wire = require('../../.build/hmos/test-js/core/Wire.js')
// Exercise SDK-facing ArkTS methods with in-memory stand-ins for HarmonyOS services.
function loadCore(name, mocks) {
  assert.ok(['Call','Device','Media'].includes(name))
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
    generation:1,conversation:'chat',bottom:()=>events.push('map')})
  return {state,events,chat,trigger:()=>chat.handlePrompt(tool,'chat','request',1)}
}
test('a live chat requests sharing once and replaces approval with the receipt without a second tap',async()=>{
  const {chat,events,state,trigger}=chatApproval(true)
  await Promise.all([trigger(),trigger()])
  assert.deepEqual(events,['分享一次','map'])
  assert.equal(chat.tools[0].result.status,'located')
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
