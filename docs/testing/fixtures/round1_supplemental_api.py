#!/usr/bin/env python3
"""Additional real HTTP traffic to explicitly isolated localhost fixtures."""
from concurrent.futures import ThreadPoolExecutor
import datetime as dt
import io
import json
from pathlib import Path
import time
import urllib.error
import urllib.request
import wave

ROOT=Path(__file__).resolve().parents[3]
RUN=Path('/tmp/partner-round1-20261202')
OUT=ROOT/'docs/testing/evidence/round1-20261202/supplemental-api.json'
FIX=json.loads((RUN/'browser-fixtures.json').read_text())[0]
assert FIX['url'].startswith('http://127.0.0.1:') and FIX['owner_fixture']=='round1-browser-a'
records=[]

def req(method,path,value=None,raw=None,content_type='application/json',stream=False):
    request=urllib.request.Request(FIX['url']+path,method=method,data=raw if raw is not None else None if value is None else json.dumps(value).encode(),headers={'Authorization':'Bearer '+FIX['owner_fixture'],'Content-Type':content_type})
    try:response=urllib.request.urlopen(request,timeout=65)
    except urllib.error.HTTPError as e:response=e
    if stream:return response
    with response:
        body=response.read()
        if response.headers.get('Content-Type','').startswith('application/json'):body=json.loads(body)
        return response.status,body

def check(cid,fn):
    at=time.monotonic()
    try:actual=fn();status='passed'
    except Exception as e:actual=str(e);status='failed'
    records.append({'case':cid,'status':status,'actual':actual,'seconds':round(time.monotonic()-at,3)})
    OUT.write_text(json.dumps(records,ensure_ascii=False,indent=2)+'\n');print(cid,status,flush=True)

def concurrency():
    code,c=req('POST','/api/conversations',{});assert code==201
    path=f'/api/conversations/{c["id"]}/messages'
    first=req('POST',path,{'content':'TEST-MAP R1-SLOW concurrent'},stream=True)
    try:
        while b'TEST-MAP' not in first.readline():pass
        code,body=req('POST',path,{'content':'TEST-MAP duplicate'});assert code==409,(code,body)
    finally:first.close()
    for _ in range(50):
        code,body=req('POST',path,{'content':'TEST-MAP concurrent recovery'})
        if code!=409:break
        time.sleep(.1)
    assert code==200
    messages=req('GET',path)[1]
    assert len(messages)==4 and messages[1]['status']=='interrupted' and messages[3]['status']=='completed'
    req('DELETE','/api/conversations/'+c['id'])
    timings=[]
    def turn(i):
        at=time.monotonic();code,c=req('POST','/api/conversations',{});assert code==201
        path=f'/api/conversations/{c["id"]}/messages'
        try:
            code,body=req('POST',path,{'content':f'TEST-MAP parallel-{i}'});assert code==200 and b'completed' in body
            messages=req('GET',path)[1];assert len(messages)==2 and messages[1]['content'].endswith(f'parallel-{i}')
            return time.monotonic()-at
        finally:req('DELETE','/api/conversations/'+c['id'])
    with ThreadPoolExecutor(max_workers=8) as pool:timings=list(pool.map(turn,range(32)))
    return {'same_conversation':409,'cancel_persisted_and_lock_released':True,'independent_turns':len(timings),'failures':0,'max_seconds':round(max(timings),3),'median_seconds':round(sorted(timings)[len(timings)//2],3),'synthetic_provider':True}

def timeout():
    code,c=req('POST','/api/conversations',{});assert code==201
    path=f'/api/conversations/{c["id"]}/messages';at=time.monotonic()
    try:
        code,body=req('POST',path,{'content':'TEST-MAP R1-TIMEOUT'})
        elapsed=time.monotonic()-at
        assert 44<=elapsed<49,(elapsed,code)
        assert code==200 and '超时' in body.decode()
        messages=req('GET',path)[1];assert messages[1]['status']=='failed'
        assert req('POST',path,{'content':'TEST-MAP timeout recovery'})[0]==200
        return {'configured_header_timeout_seconds':45,'elapsed_seconds':round(elapsed,3),'SSE_error_and_failed_message':True,'new_turn_completed':True}
    finally:req('DELETE','/api/conversations/'+c['id'])

def audio():
    before=req('GET','/api/export')[1]
    boundary='round1syntheticboundary'
    audio=(RUN/'assets/speech.wav').read_bytes()
    raw=(f'--{boundary}\r\nContent-Disposition: form-data; name="file"; filename="TEST-MAP-speech.wav"\r\nContent-Type: audio/wav\r\n\r\n'.encode()+audio+f'\r\n--{boundary}--\r\n'.encode())
    code,transcript=req('POST','/api/voice/transcriptions',raw=raw,content_type='multipart/form-data; boundary='+boundary)
    assert code==200 and transcript['text']=='TEST-MAP测试甲'
    code,body=req('POST','/api/voice/speech',{'text':'TEST-MAP语音合成'})
    assert code==200
    with wave.open(io.BytesIO(body)) as w:
        frames=w.getnframes();rate=w.getframerate();assert frames>0 and rate>0
    after=req('GET','/api/export')[1]
    assert before['conversations']==after['conversations']
    return {'file_STT':transcript['text'],'TTS_WAV_frames':frames,'sample_rate':rate,'no_extra_chat_messages':True,'not_verified':'浏览器文件选择器、真实语音识别准确率和音质'}

def clock():
    output={}
    for zone in ['Asia/Shanghai','America/New_York']:
        code,body=req('POST','/api/tools/execute',{'name':'clock.now','arguments':{'timezone':zone},'idempotency_key':'TEST-MAP-clock-'+zone})
        assert code==200,(code,body)
        output[zone]=body
    return output

if __name__=='__main__':
    for cid,fn in [('CHAT-05 OPS-09',concurrency),('MEDIA-09 MEDIA-10 MEDIA-12 SEC-07',audio),('TOOL-05',clock),('CHAT-10',timeout)]:check(cid,fn)
