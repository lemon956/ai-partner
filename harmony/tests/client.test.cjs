const { test } = require('node:test')
const assert = require('node:assert/strict')
const { safeSharedURI, cleanBase, assertPath, wav, join, StreamEvents, applyMessage, hasMessageAudio, showMessageText } = require('../../.build/hmos/test-js/core/Wire.js')
const { tiles, Point, mapBase, maxZoom } = require('../../.build/hmos/test-js/core/MapMath.js')
const { revealFraction, closeAfterDrag } = require('../../.build/hmos/test-js/pages/DrawerMotion.js')
const { level, VoiceMeter } = require('../../.build/hmos/test-js/core/Signal.js')
const { companionDayText } = require('../../.build/hmos/test-js/core/ProfileSummary.js')
const { readFileSync } = require('node:fs')
const { resolve } = require('node:path')
const file = name => JSON.parse(readFileSync(resolve(__dirname, '../entry/src/main', name),'utf8'))

test('个人主页按本地自然日展示相伴天数，未聊天或日期异常时隐藏', () => {
  const today = new Date(2026, 2, 9, 0, 1)
  assert.equal(companionDayText(today.toISOString(), today), '相伴第 1 天')
  assert.equal(companionDayText(new Date(2026, 2, 8, 23, 59).toISOString(), today), '相伴第 2 天')
  assert.equal(companionDayText(new Date(2026, 2, 7, 23, 59).toISOString(), today), '相伴第 3 天')
  for (const value of ['', 'unknown', '2027-01-01T00:00:00.000000+00:00']) {
    assert.equal(companionDayText(value, today), '')
  }
})

// 地址处理同时覆盖局域网、HTTPS、IPv6 和网关前缀，保证后续接口请求使用相同的服务根路径。
test('LAN, TLS, IPv6 and gateway prefixes survive normalization', () => {
  assert.equal(cleanBase(' 192.168.0.100:8000 '), 'http://192.168.0.100:8000')
  assert.equal(cleanBase('https://example.org/prefix/api/'), 'https://example.org/prefix')
  assert.equal(cleanBase('https://[::1]:443'), 'https://[::1]:443')
})
test('reject malformed addresses and user info before authorizing', () => {
  for (const s of ['', 'http://999.2.3.4', 'https://a:0', 'https://a:65536', 'http://me:pw@host', 'https://a/?t=x',
                  'https://foo#bar','file:///var/tmp/x','http://host/../path','http://a\\other','https://a/ a']) {
    assert.throws(()=>cleanBase(s), Error, s)
  }
})
test('bearer request paths cannot supply a host, fragment or traversal', () => {
  for (const path of ['//bad.example','https://bad.example','/../admin','/%2fsecret','/x#test']) assert.throws(()=>assertPath(path))
  assert.doesNotThrow(()=>assertPath('/memories?q='+encodeURIComponent('想喝茶，偶尔喝咖啡。')))
})
test('incoming files must have an external file provider and a safe path', () => {
  const bundle = file('../../../AppScope/app.json5').app.bundleName
  for (const uri of ['file://media/Photo/42/IMG_2.jpg','file://docs/storage/test%20file.pdf']) assert.equal(safeSharedURI(uri,bundle),true)
  for (const uri of ['file:///data/app/a','file://'+bundle+'/cache/token','file://docs/%2e%2e/key',
    'https://example.org','file://docs/abc%00.jpg','file://docs/%']) assert.equal(safeSharedURI(uri,bundle),false)
  assert.equal(safeSharedURI('file://EXAMPLE.CUSTOM.APP/cache/token','example.custom.app'),false)
  assert.equal(safeSharedURI('file://docs/storage/test.pdf',''),false)
})
test('query punctuation is not treated as a traversal path', () => {
  assert.doesNotThrow(()=>assertPath('/memories?q=lost..and..found'))
  assert.throws(()=>cleanBase('https://bad..host/path'))
})
test('SSE survives byte-split UTF-8, CRLF, comments, multiple events per chunk', () => {
  const events=[]
  const input=new StreamEvents((e,x)=>events.push([e,x]))
  const decoder=new TextDecoder()
  const bytes=Buffer.from(': ping\r\n\r\nevent: delta\r\ndata: {"text":"你好🍃"}\r\n\r\n')
  for (const byte of bytes) input.feed(decoder.decode(new Uint8Array([byte]), {stream:true}))
  input.feed('event: delta\ndata: {"text":\ndata: "呀"}\n\nevent: done\ndata: {}\n\n')
  assert.deepEqual(events,[['delta',{text:'你好🍃'}],['delta',{text:'呀'}],['done',{}]])
})
test('chat replay, late audio, images, attachments and capability reports', () => {
  const start={user:{id:'a',role:'user'},assistant:{id:'b',role:'assistant',content:''}}
  let msgs=applyMessage([], 'start', start)
  msgs=applyMessage(msgs,'start',start)
  assert.equal(msgs.length,2)
  for (const [e,v] of [['delta',{text:'早安'}],['image',{image:{data:'AQ=='}}],
    ['attachment',{attachment:{id:'f'}}],['audio',{audio:{duration_ms:2210}}],
    ['audio',{assistant_id:'elsewhere',audio:{duration_ms:0}}],['capability_diagnosis',{reports:[{name:'视频'}]}],['done',{status:'completed'}]]) {
    msgs=applyMessage(msgs,e,v)
  }
  const reply=msgs[1]
  assert.equal(reply.content,'早安')
  assert.equal(reply.audio.duration_ms,2210)
  assert.equal(reply.images[0].data,'AQ==')
  assert.equal(reply.attachments[0].id,'f')
  assert.equal(reply.capability_diagnostics[0].name,'视频')
  assert.equal(reply.status,'completed')
})
test('a voice-only SSE reply shows the player and keeps its transcript collapsed', () => {
  const start = {assistant:{id:'reply',role:'assistant',content:'',status:'streaming'}}
  let rows = applyMessage([], 'start', start)
  assert.equal(hasMessageAudio(rows[0]), false)
  rows = applyMessage(rows, 'audio', {assistant_id:'reply',transcript:'喵呜',
    audio:{content_type:'audio/mpeg',duration_ms:0,transcript_only:true}})
  assert.equal(hasMessageAudio(rows[0]), true)
  const [reply] = applyMessage(rows, 'done', {status:'completed'})
  assert.equal(reply.content, '喵呜')
  assert.equal(hasMessageAudio(reply), true)
  assert.equal(showMessageText(reply, false), false)
  assert.equal(showMessageText(reply, true), true)
  assert.equal(showMessageText(reply, false), false)
})
test('history keeps playable voice bars for users and assistants with or without the transcript flag', () => {
  for (const audio of [{transcript_only:true,content_type:'audio/mpeg'}, {transcript_only:false}, {duration_ms:1500}]) {
    for (const role of ['user','assistant']) {
      const row = {role,content:'语音转写',audio}
      assert.equal(hasMessageAudio(row), true)
      assert.equal(showMessageText(row, false), false)
      assert.equal(showMessageText(row, true), true)
    }
  }
  const text = {role:'assistant',content:'普通文字'}
  assert.equal(hasMessageAudio(text), false)
  assert.equal(showMessageText(text, false), true)
  assert.equal(showMessageText({audio:{transcript_only:true}}, true), false)
})
test('PCM voice message matches the canonical 60-second Go contract', () => {
  const joined=join([new Uint8Array([1,2]), new Uint8Array([3,4])])
  assert.equal(Buffer.from(wav(joined)).subarray(44).toString('hex'),'01020304')
  const buf=Buffer.from(wav(new Uint8Array(60*32000)))
  assert.equal(buf.length,1920044)
  for (const [index, label] of [[0,'RIFF'],[8,'WAVE'],[12,'fmt '],[36,'data']]) assert.equal(buf.toString('ascii',index,index+4),label)
  assert.equal(buf.readUInt32LE(4),buf.length-8)
  assert.equal(buf.readUInt32LE(24),16000)
  assert.equal(buf.readUInt16LE(22),1)
  assert.equal(buf.readUInt16LE(34),16)
  assert.equal(buf.readUInt32LE(40),buf.length-44)
  assert.ok(buf.toString('base64').length<=2560060)
})
test('map requests keep credentials with the Tianditu proxy only', () => {
  const options={tianditu:true,xyz_attribution:'Self',xyz_base_url:'http://192.168.0.2:9010/tiles'}
  for(let i=0;i<8;i++){
    const paths=tiles(i,options,5,0.75,0.25,240,124)
    assert.equal(paths.length,4)
    assert.equal(paths[0].path.startsWith('/maps/tianditu/'),i===2 || i===3)
    if (i===6) assert.ok(paths[0].path.endsWith('/5/7/23.jpg'))
    if (i===7) assert.equal(paths[0].path,'http://192.168.0.2:9010/tiles/5/23/7.png')
  }
  assert.equal(mapBase(2,{}),'')
  assert.equal(maxZoom(6,{}),15)
  assert.equal(mapBase(7,{xyz_base_url:'https://example.org/maps'}),'')
  for(const bad of ['http://public.example','http://10.0.0.1.evil.org','http://192.168.0.1@outside.example','http://172.32.10.1','https://user@outside.example']) {
    assert.equal(mapBase(7,{...options,xyz_base_url:bad}),'')
  }
})
test('tiles remain bounded near poles and wrap across the antimeridian', () => {
  assert.equal(new Point(0,0).x(),.5)
  assert.equal(new Point(0,0).y(),.5)
  assert.throws(()=>new Point(91,0))
  assert.throws(()=>new Point(0,Infinity))
  const polar=new Point(90,180)
  const paths=tiles(0,{},3,polar.x(),polar.y(),390,832)
  assert.ok(paths.length>0)
  assert.ok(paths.every(tile=>/\/3\/[07]\/[01]\.png$/.test(tile.path)))
})
test('only user-initiated system pickers and foreground sensor grants', () => {
  const {module:m}=file('module.json5')
  const perms=m.requestPermissions.map(p=>p.name.split('.').pop())
  assert.ok(perms.includes('VIBRATE'))
  for(const key of ['READ_CONTACTS','CAMERA','READ_MEDIA','LOCATION_IN_BACKGROUND']) assert.equal(perms.includes(key),false)
  for(const p of m.requestPermissions) if (p.usedScene) assert.equal(p.usedScene.when,'inuse')
  assert.equal(m.extensionAbilities[0].exported,false)
  const incoming=m.abilities[0].skills.find(s=>s.actions.includes('ohos.want.action.sendData'))
  const types=incoming.uris.map(r=>r.utd)
  for(const key of ['image','audio','video','file','text']) assert.ok(types.includes('general.'+key))
})
test('capture and playback RMS use only the current frame and leave the samples intact',()=>{
  for (const rate of [16000,24000]) {
    const samples=new Int16Array(rate/25+2)
    samples[0]=samples[samples.length-1]=32767
    const frame=new Uint8Array(samples.buffer,2,samples.length*2-4)
    assert.equal(level(frame),0)
    for (let i=1;i<=rate/25;i++) samples[i]=Math.round(4096*Math.sin(2*Math.PI*i*500/rate))
    const original=frame.slice()
    assert.ok(Math.abs(level(frame)-0.125/Math.sqrt(2))<0.00001)
    assert.deepEqual(frame,original)
  }
})
test('the meter ignores the noise floor and invalid readings, and consumes only the latest interval',()=>{
  const meter=new VoiceMeter()
  for (const x of [NaN,Infinity,-1,0,0.003,0.004]) meter.push(x)
  assert.equal(meter.take(),0)
  meter.push(0.054)
  meter.push(0.015)
  assert.equal(meter.take(),0.5)
  assert.equal(meter.take(),0)
  meter.push(1)
  assert.equal(meter.take(),1)
})
test('turn changes, mute and interruption invalidate the previous waveform',()=>{
  const meter=new VoiceMeter()
  const before=meter.epoch
  meter.push(0.12)
  meter.reset()
  assert.equal(meter.take(),0)
  assert.notEqual(before,meter.epoch)
  meter.push(0.02)
  assert.ok(meter.take()>0)
})
test('drawer progress is bounded and follows the width of the visible panel',()=>{
  for(const width of [275,320,360]) {
    assert.equal(revealFraction(0,width),1)
    assert.equal(revealFraction(40,width),1)
    assert.equal(revealFraction(-width/2,width),0.5)
    assert.equal(revealFraction(-width-40,width),0)
  }
})
test('drawer settles after a short pull, closes on a deliberate flick and respects reversal',()=>{
  assert.equal(closeAfterDrag(-65,-100,320),false)
  assert.equal(closeAfterDrag(-4,-1100,320),false)
  assert.equal(closeAfterDrag(-40,-1000,320),true)
  assert.equal(closeAfterDrag(-130,0,320),true)
  assert.equal(closeAfterDrag(-130,700,320),false)
})
for (const theme of ['base','dark']) test(theme+' theme contrast on canvas, bubbles and switches',()=>{
  const luminosity = Object.fromEntries(file('resources/'+theme+'/element/color.json').color.map(c=>{
    const components=c.value.slice(1).match(/../g).map(n=>parseInt(n,16)/255).map(x=>x<=0.04045?x/12.92:((x+.055)/1.055)**2.4)
    return [c.name,components[0]*.2126+components[1]*.7152+components[2]*.0722]
  }))
  for (const [fg,bg] of [['ink','canvas'],['ink','tint'],['ink','surface'],['ink','sent_bubble'],['accent','sent_bubble'],['muted','surface'],['muted','canvas'],['accent','tint'],['accent','surface'],['primary_action','surface'],['ink','control_surface'],['muted','control_surface'],['danger','canvas']]) {
    const [hi,lo]=[luminosity[fg],luminosity[bg]].sort((a,b)=>b-a)
    assert.ok((hi+.05)/(lo+.05)>=4.5,fg+' on '+bg)
  }
  for (const [fg,bg] of [['ink','canvas'],['ink','surface'],['muted','canvas'],['muted','surface'],['accent','tint'],['sent_ink','sent_bubble'],['primary_action','surface'],['leaf','pinned']]) {
    const [hi,lo]=[luminosity['sky_'+fg],luminosity['sky_'+bg]].sort((a,b)=>b-a)
    assert.ok((hi+.05)/(lo+.05)>=4.5,'sky '+fg+' on '+bg)
  }
  for (const track of ['switch_off','accent']) for (const bg of ['canvas','surface']) {
    const [hi,lo]=[luminosity[track],luminosity[bg]].sort((a,b)=>b-a)
    assert.ok((hi+.05)/(lo+.05)>=3,track+' against '+bg)
  }
})
test('only fresh, matching permission and single location tools may start a native prompt',()=>{
  const {livePermission}=require('../../.build/hmos/test-js/core/Wire.js')
  const result={status:'permission_required',device_id:'mine',conversation_id:'chat',source_message_id:'turn',permission:'calendar'}
  const tool={name:'device.request_permission',state:'succeeded',result}
  const request=()=>livePermission(tool,'mine','chat','turn')
  assert.equal(request(),'calendar')
  for(const [d,c,m] of [['other','chat','turn'],['mine','call','turn'],['mine','chat','old'],['mine','chat','']]) assert.equal(livePermission(tool,d,c,m),'')
  tool.state='failed'
  assert.equal(request(),'')
  tool.state='succeeded'
  tool.name='device.get_location'
  Object.assign(result,{status:'pending',action:tool.name,action_id:'fix',permission:'location',expires_at:new Date(Date.now()+60000).toISOString()})
  assert.equal(request(),'location')
  result.expires_at=new Date(Date.now()-1000).toISOString()
  assert.equal(request(),'')
})
test('native voice tickets stay out of URLs and legacy gateways preserve base paths',()=>{
  const {VoiceEndpoint}=require('../../.build/hmos/test-js/core/Wire.js')
  const lan=new VoiceEndpoint('http://192.168.0.100:8000','pv_mock',true)
  assert.equal(lan.url,'ws://192.168.0.100:8000/api/voice/realtime')
  assert.equal(lan.headers['X-Partner-Voice-Ticket'],'pv_mock')
  const origin=new VoiceEndpoint('https://[::1]:8443/gateway/api','pv+test',false)
  assert.equal(origin.url,'wss://[::1]:8443/gateway/api/voice/realtime?ticket=pv%2Btest')
  assert.deepEqual(origin.headers,{})
  for (const invalid of ['', 'a\r\nb']) assert.throws(()=>new VoiceEndpoint('http://localhost:8000',invalid,true))
})

test('alarm and timer claims compare values, not JSONB key order, with the original device and turn',()=>{
  const {matchesClaim}=require('../../.build/hmos/test-js/core/Wire.js')
  const preview={status:'pending',action_id:'alarm',device_id:'phone',conversation_id:'call',source_message_id:'turn',
    action:'device.create_alarm',permission:'clock',parameters:{hour:7,label:'起床',minute:0,weekdays:[2,3,4]}}
  const claim={...preview,status:'claimed',parameters:{weekdays:[2,3,4],minute:0,hour:7,label:'起床'}}
  assert.equal(matchesClaim(preview,claim),true)
  for(const field of ['action_id','device_id','conversation_id','source_message_id','permission','status','action'])
    assert.equal(matchesClaim(preview,{...claim,[field]:'other'}),false)
  for(const change of [{hour:8},{minute:'0'},{weekdays:[2,3]},{label:'工作'},{seconds:1}]){
    assert.equal(matchesClaim(preview,{...claim,parameters:{...claim.parameters,...change}}),false)
  }
  for(const malformed of [undefined,[],null,{},''])assert.equal(matchesClaim(preview,{...claim,parameters:malformed}),false)
  const timer={...preview,action:'device.start_timer',parameters:{label:'休息',seconds:60}}
  assert.equal(matchesClaim(timer,{...timer,status:'claimed',parameters:{seconds:60,label:'休息'}}),true)
  const location={...preview,action:'device.get_location',permission:'location',parameters:{}}
  assert.equal(matchesClaim(location,{...location,status:'claimed',parameters:{}}),true)
})

test('location confirmation and completed previews only attach to the matching assistant in each segment',()=>{
  const {replyActions}=require('../../.build/hmos/test-js/core/Wire.js')
  const pair=(turn,chat)=>[{role:'user',id:turn,conversation_id:chat},{role:'assistant',id:'reply-'+turn,conversation_id:chat}]
  const messages=pair('a','archive')
  const location={device_id:'phone',conversation_id:'archive',source_message_id:'a',action:'device.get_location',
    action_id:'place',status:'pending',permission:'location',expires_at:new Date(10000).toISOString()}
  const permission={...location,action_id:undefined,status:'permission_required'}
  const runs=[{name:'device.request_permission',state:'succeeded',result:permission},
    {name:location.action,state:'succeeded',result:location}]
  const visible=(index,now=5000)=>replyActions(messages,index,runs,'phone',now)
  assert.deepEqual(visible(0),[])
  assert.deepEqual(visible(1),[location])
  runs.shift()
  assert.deepEqual(visible(1,10000),[])
  messages.push(...pair('b','current'))
  assert.deepEqual(visible(1),[])
  location.status='located'
  location.location={latitude:1,longitude:2}
  assert.deepEqual(visible(0),[])
  assert.deepEqual(visible(1,12000),[location])
  assert.deepEqual(visible(3),[])
  const map={...location,conversation_id:'current',source_message_id:'b',action:'device.open_map',action_id:'map',
    permission:'maps',status:'opened',parameters:{query:'博物馆'}}
  runs.push({name:map.action,state:'succeeded',result:map})
  assert.deepEqual(visible(2),[])
  assert.deepEqual(visible(3),[map])
  assert.deepEqual(replyActions(messages,3,runs,'other phone',5000),[])
  map.status='cancelled'
  assert.deepEqual(visible(3),[])
  location.conversation_id='current'
  assert.deepEqual(visible(1),[])
})
test('stale and unrelated tools cannot leave an approval on another reply',()=>{
  const {replyActions}=require('../../.build/hmos/test-js/core/Wire.js')
  const request={role:'user',id:'ask',conversation_id:'chat'}
  const reply={role:'assistant',id:'answer',conversation_id:'chat'}
  const permission={device_id:'phone',conversation_id:'chat',source_message_id:'ask',permission:'calendar',status:'permission_required'}
  const run={state:'succeeded',name:'device.request_permission',result:permission}
  const visible=(messages)=>replyActions(messages,messages.length-1,[run],'phone',Date.now())
  assert.deepEqual(visible([request,reply]),[permission])
  assert.deepEqual(visible([request,{...reply,conversation_id:'other'}]),[])
  assert.deepEqual(visible([request,reply,reply]),[])
  assert.deepEqual(visible([request,{...request,id:'next'},reply]),[])
  run.state='failed'
  assert.deepEqual(visible([request,reply]),[])
})

test('operation receipt targets only the original turn and never overwrites newer text',()=>{
  const {applyReceipts}=require('../../.build/hmos/test-js/core/Wire.js')
  let msgs=applyMessage([], 'start',{user:{id:'u',role:'user'},assistant:{id:'a',role:'assistant'}})
  msgs=applyMessage(msgs,'activity',{title:'打开地图',phase:'running'})
  assert.equal(msgs[1].activity.phase,'running')
  msgs=applyMessage(msgs,'operation',{assistant_id:'a',operation:{title:'打开地图',phase:'approval'}})
  msgs=applyMessage(msgs,'done',{status:'completed'})
  assert.equal(msgs[1].activity,undefined)
  assert.equal(msgs[1].operation.phase,'approval')
  msgs=applyMessage(msgs,'start',{user:{id:'u2',role:'user'},assistant:{id:'next',role:'assistant',content:'新的回复'}})
  msgs=applyReceipts(msgs,[{id:'a',operation:{title:'打开地图',phase:'listening'}}])
  assert.equal(msgs[1].operation.phase,'listening')
  msgs=applyReceipts(msgs,[{id:'a',content:'已打开地图。',status:'completed'},{id:'next',content:'旧内容'}])
  assert.equal(msgs[1].operation,undefined)
  assert.equal(msgs[1].content,'已打开地图。')
  assert.equal(msgs[3].content,'新的回复')
  assert.equal(msgs.length,4)
})

const {usageTotal,usageGroups,usageMoney,usageBars}=require('../../.build/hmos/test-js/core/UsageSummary.js')
test('同一段日期切换 Token、费用和调用次数时，趋势柱高、标签与渲染键一同更新',()=>{
  const rows=usageGroups([
    {key:'2026-12-01',requests:2,total_tokens:800,currency:'CNY',estimated_cost:.1},
    {key:'2026-12-02',requests:4,total_tokens:200,currency:'CNY',estimated_cost:.4},
    {key:'2026-12-03',requests:8,total_tokens:400,currency:'CNY',estimated_cost:.2}
  ])
  const tokens=usageBars(rows,'tokens'), cost=usageBars(rows,'CNY'), calls=usageBars(rows,'requests')
  assert.deepEqual(tokens.map(x=>x.ratio),[1,.25,.5])
  assert.deepEqual(cost.map(x=>x.ratio),[.25,1,.5])
  assert.deepEqual(calls.map(x=>x.ratio),[.25,.5,1])
  assert.deepEqual(tokens.map(x=>x.label),['800','200','400'])
  assert.deepEqual(cost.map(x=>x.label),['¥0.10','¥0.40','¥0.20'])
  assert.deepEqual(calls.map(x=>x.label),['2','4','8'])
  assert.equal(new Set([...tokens,...cost,...calls].map(x=>x.key)).size,9)
  assert.deepEqual(usageBars(rows,'tokens'),tokens)
})
test('同一天有多币种时费用趋势分别计算，缺失报价和零费用有不同标签',()=>{
  const rows=usageGroups([
    {key:'2026-12-01',requests:4,currency:'CNY',estimated_cost:.2},
    {key:'2026-12-01',requests:2,currency:'USD',estimated_cost:0},
    {key:'2026-12-02',requests:3,currency:'CNY',estimated_cost:.1}
  ])
  assert.deepEqual(usageBars(rows,'CNY').map(x=>x.ratio),[1,.5])
  assert.deepEqual(usageBars(rows,'USD').map(x=>[x.label,x.ratio]),[['US$0.00',0],['—',0]])
  assert.deepEqual(usageBars(rows,'requests').map(x=>x.label),['6','3'])
})
test('用量按维度合并，金额缺失的调用仍计入次数和 Token',()=>{
  const missing={key:'聊天',currency:'',requests:699,total_tokens:979976,unknown_tokens:172,unknown_cost:699,estimated_cost:0}
  const priced={key:'聊天',currency:'CNY',requests:13,total_tokens:21671,unknown_tokens:3,unknown_cost:0,estimated_cost:.27237}
  const total=usageTotal([missing,priced])
  assert.equal(total.requests,712)
  assert.equal(total.tokens,1001647)
  assert.equal(total.priced,13)
  assert.equal(total.fees(),'¥0.2724')
  assert.deepEqual(total.metrics().map(m=>total.metricName(m)),['Token','费用','调用次数'])
  const grouped=usageGroups([missing,priced,{...missing,key:'其他'}])
  assert.equal(grouped.length,2)
  assert.equal(grouped[0].requests,712)
  assert.equal(grouped[0].fees(),'¥0.2724')
  assert.equal(grouped[1].fees(),'—')
  assert.deepEqual(grouped[1].metrics(),['tokens','requests'])
})
test('金额按币种分别展示，实际零费用和无记录分开处理',()=>{
  const record={key:'2026-12-01',currency:'CNY',requests:1,estimated_cost:0,total_tokens:0,unknown_tokens:1}
  const row=usageGroups([record,{...record,currency:'USD',estimated_cost:.002}])[0]
  assert.equal(row.fees(),'¥0.00\nUS$0.002')
  assert.equal(row.display('tokens'),'—')
  assert.equal(row.display('USD'),'US$0.002')
  assert.equal(row.display('requests'),'2')
  assert.equal(usageMoney(.000002,'USD'),'US$0.000002')
  assert.deepEqual(usageTotal([{...record,unknown_cost:1}]).metrics(),['requests'])
  assert.deepEqual(usageTotal([{...record,estimated_cost:null}]).metrics(),['requests'])
})
