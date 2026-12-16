#!/usr/bin/env python3
"""Only operates on the named /tmp round-one binaries and database cluster."""
import hashlib
import json
import os
from pathlib import Path
import signal
import subprocess
import time
import urllib.error
import urllib.request
import yaml

ROOT = Path(__file__).resolve().parents[3]
RUN = Path('/tmp/partner-round1-20261202')
OUT = ROOT / 'docs/testing/evidence/round1-20261202'
PG = RUN / 'pg-runtime/usr/lib/postgresql/17/bin'
ENV = {k:v for k,v in os.environ.items() if not k.startswith('PARTNER_') and k not in ['DATABASE_URL','PGPASSWORD','POSTGRES_PASSWORD']}
ENV['LD_LIBRARY_PATH'] = str(RUN / 'pg-runtime/dependencies')
RECORDS = []
PROCESSES = []

def request(method, path, value=None, token='round1-cli-only', port=18886):
    req = urllib.request.Request(f'http://127.0.0.1:{port}'+path, method=method,
        data=None if value is None else json.dumps(value).encode(),
        headers={'Content-Type':'application/json','Authorization':'Bearer '+token})
    try: response = urllib.request.urlopen(req, timeout=8)
    except urllib.error.HTTPError as e: response=e
    with response:
        raw=response.read()
        try: body=json.loads(raw)
        except ValueError:body=raw.decode()
        return response.status,body,dict(response.headers)

def check(cid, fn):
    at=time.monotonic()
    try: result=fn();status='passed'
    except Exception as e:result=str(e);status='failed'
    RECORDS.append({'case':cid,'status':status,'actual':result,'seconds':round(time.monotonic()-at,3)})
    (OUT/'lifecycle-checks.json').write_text(json.dumps(RECORDS,ensure_ascii=False,indent=2)+'\n')
    print(cid,status,flush=True)

def own_pid(binary):
    found=[]
    for d in Path('/proc').iterdir():
        if not d.name.isdigit():continue
        try:args=(d/'cmdline').read_bytes().split(b'\0')
        except OSError:continue
        if args[0]==str(RUN/binary).encode():found.append(int(d.name))
    assert len(found)==1,(binary,found)
    return found[0]

def stop(binary):
    pid=own_pid(binary)
    os.kill(pid,signal.SIGTERM)
    for _ in range(200):
        try:args=Path(f'/proc/{pid}/cmdline').read_bytes()
        except OSError:return
        if not args:return
        time.sleep(.05)
    raise AssertionError('own process did not stop')

def start(config='cli-partner.yaml', port=18886):
    env=ENV|{'PARTNER_CONFIG_FILE':str(RUN/config),'PARTNER_ACCESS_TOKEN':'round1-cli-only'}
    log=open(OUT/'cli-restarts.log','ab')
    p=subprocess.Popen([str(RUN/'partner')],cwd=RUN,env=env,stdout=log,stderr=log)
    PROCESSES.append(p)
    for _ in range(100):
        if p.poll() is not None:raise AssertionError('fixture backend exited')
        try:
            if request('GET','/api/health',port=port)[0]==200:return p
        except OSError:pass
        time.sleep(.1)
    raise AssertionError('fixture backend not ready')

def pg(name,*args):
    return subprocess.run([str(PG/name),*args],env=ENV,check=True,capture_output=True,text=True).stdout.strip()

def sql(text, db='partner_round1_cli'):
    assert db in ['partner_round1_cli','partner_round1_restore']
    return pg('psql','-h','127.0.0.1','-p','55447','-U','partner_test','-d',db,'-v','ON_ERROR_STOP=1','-At','-c',text)

def persisted_restart():
    _,snap,_=request('GET','/api/admin/config')
    payload={k:snap[k] for k in ['revision','settings','runtime']}
    payload['secrets']={};payload['settings']['user_name']='TEST-MAP-CLI-RESTART'
    assert request('PUT','/api/admin/config',payload)[0]==200
    code,c,_=request('POST','/api/conversations',{})
    assert code==201
    result=request('POST',f'/api/conversations/{c["id"]}/messages',{'content':'TEST-MAP-CLI普通恢复消息'})
    assert result[0]==200 and 'completed' in result[1]
    catalog=request('GET','/api/admin/catalog')[1]
    stop('partner')
    # These are crash remnants in the owned CLI database, never production data.
    sql("INSERT INTO messages(id,conversation_id,role,content,status,created_at) VALUES('round1-crash-assistant','"+c['id']+"','assistant','TEST-MAP保留的部分文本','streaming',now());")
    sql("INSERT INTO jobs(id,state,available_at,created_at,kind,job_key) VALUES('round1-running-job','running',now()+interval '1 hour',now(),'embedding','round1-running-job');")
    start()
    code,after,_=request('GET','/api/admin/config');assert code==200 and after['settings']['user_name']=='TEST-MAP-CLI-RESTART'
    assert request('GET','/api/admin/catalog')[1]==catalog
    messages=request('GET',f'/api/conversations/{c["id"]}/messages')[1]
    recovered=next(m for m in messages if m['id']=='round1-crash-assistant')
    assert recovered['status']=='interrupted' and recovered['content']=='TEST-MAP保留的部分文本'
    assert sql("SELECT state FROM jobs WHERE id='round1-running-job'")=='pending'
    assert request('POST',f'/api/conversations/{c["id"]}/messages',{'content':'TEST-MAP重启后正常发送'})[0]==200
    return {'name_persisted':True,'catalog_identical':True,'streaming_to_interrupted':True,'content_preserved':True,'running_to_pending':True,'next_turn_works':True}

def config_reload():
    path=RUN/'cli-partner.yaml';doc=yaml.safe_load(path.read_text())
    catalog=request('GET','/api/admin/catalog')[1]
    doc['settings']['user_name']='TEST-MAP-FILE-RELOAD'
    path.write_text(yaml.safe_dump(doc,allow_unicode=True));path.chmod(0o600)
    snap=request('GET','/api/admin/config')[1]
    code,result,_=request('POST','/api/admin/config/reload',{'revision':snap['revision']})
    assert code==200 and result['settings']['user_name']=='TEST-MAP-FILE-RELOAD'
    assert request('GET','/api/admin/catalog')[1]==catalog
    return {'edited_file_applied':True,'catalog_not_overwritten':True}

def outage():
    session=request('POST','/api/auth/session',{'mode':'device'})[1]['token']
    before=request('GET','/api/conversations',token=session)[1]
    pg('pg_ctl','-D',str(RUN/'pgdata'),'-m','fast','-w','stop')
    try:
        code,body,headers=request('GET','/api/conversations',token=session)
        assert code==503,(code,body)
        assert '数据库' in str(body) and 'Set-Cookie' not in headers
    finally:
        pg('pg_ctl','-D',str(RUN/'pgdata'),'-l',str(RUN/'postgres.log'),'-o',f'-h 127.0.0.1 -p 55447 -k {RUN}/pg-socket -c shared_buffers=32MB -c max_connections=60','-w','start')
    for _ in range(30):
        code,after,_=request('GET','/api/conversations',token=session)
        if code==200:break
        time.sleep(.1)
    assert code==200 and before==after
    return {'outage_status':503,'credential_not_cleared':True,'same_session_recovers':True,'conversation_snapshot_preserved':True}

def backup_restore():
    at=time.monotonic()
    dump=RUN/'round1-backup.dump'
    pg('pg_dump','-h','127.0.0.1','-p','55447','-U','partner_test','-d','partner_round1_cli','-Fc','-f',str(dump))
    pg('createdb','-h','127.0.0.1','-p','55447','-U','partner_test','partner_round1_restore')
    pg('pg_restore','-h','127.0.0.1','-p','55447','-U','partner_test','-d','partner_round1_restore','--no-owner',str(dump))
    doc=yaml.safe_load((RUN/'cli-partner.yaml').read_text());doc['database']['url']=doc['database']['url'].replace('partner_round1_cli','partner_round1_restore');doc['server']['address']='127.0.0.1:18887'
    path=RUN/'restored-partner.yaml';path.write_text(yaml.safe_dump(doc,allow_unicode=True));path.chmod(0o600)
    p=start(path.name,18887)
    try:
        original=request('GET','/api/export')[1];restored=request('GET','/api/export',port=18887)[1]
        # Export includes generation time, which is expected to differ.
        original.pop('exported_at',None);restored.pop('exported_at',None)
        assert original==restored
        assert request('GET','/api/admin/config',port=18887)[1]['settings']['user_name']=='TEST-MAP-FILE-RELOAD'
    finally:p.terminate();p.wait(timeout=15)
    return {'same_host_fresh_database':True,'business_export_equal':True,'config_restored':True,'seconds':round(time.monotonic()-at,3),'not_exercised':'异机、Compose卷、系统CA信任恢复'}

def gateway_restart():
    ca=RUN/'gateway-data/caddy/pki/authorities/local/root.crt'
    fingerprint=hashlib.sha256(ca.read_bytes()).hexdigest()
    stop('caddy')
    config=RUN/'gateway.Caddyfile';raw=config.read_text()
    raw=raw.replace('\n\ttls internal','\n\tbind 127.0.0.1\n\ttls internal');config.write_text(raw)
    env=ENV|{'XDG_DATA_HOME':str(RUN/'gateway-data'),'XDG_CONFIG_HOME':str(RUN/'gateway-config'),'PARTNER_HTTPS_HOST':'127.0.0.1','PARTNER_GATEWAY_UPSTREAM':'127.0.0.1:18886'}
    log=open(OUT/'gateway-restart.log','ab')
    p=subprocess.Popen([str(RUN/'caddy'),'run','--config',str(config),'--adapter','caddyfile'],env=env,cwd=RUN,stdout=log,stderr=log);PROCESSES.append(p)
    for _ in range(50):
        try:
            data=urllib.request.urlopen('http://127.0.0.1:18885/root.crt',timeout=1).read()
            if data:break
        except OSError:time.sleep(.1)
    assert hashlib.sha256(data).hexdigest()==fingerprint
    return {'same_persistent_directory_CA_unchanged':True,'native_restart_only':True,'docker_rebuild_not_exercised':True}

if __name__=='__main__':
    for cid,fn in [('CFG-01 OPS-02 CHAT-12 OPS-03',persisted_restart),('CFG-02 CFG-10',config_reload),('AUTH-05 OPS-06',outage),('OPS-05',backup_restore),('ACCESS-04',gateway_restart)]:check(cid,fn)
    # Restarts remain available for any remaining checks and explicit teardown.
    print(json.dumps({'passed':sum(x['status']=='passed' for x in RECORDS),'failed':sum(x['status']=='failed' for x in RECORDS)}))
