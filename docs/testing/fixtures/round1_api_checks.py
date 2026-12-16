#!/usr/bin/env python3
"""First-round checks against the opt-in, synthetic localhost browser fixture."""
import base64
import argparse
import copy
import datetime as dt
import http.cookiejar
import json
import os
from pathlib import Path
import time
import urllib.error
import urllib.parse
import urllib.request

ROOT = Path(__file__).resolve().parents[3]
RUNTIME = Path('/tmp/partner-round1-20261202')
OUT = ROOT / 'docs/testing/evidence/round1-20261202'


def main():
    global RUNTIME, OUT
    parser=argparse.ArgumentParser(description=__doc__)
    parser.add_argument('--fixture-dir',default=str(RUNTIME))
    parser.add_argument('--output-dir',default=str(OUT))
    args=parser.parse_args()
    RUNTIME=Path(args.fixture_dir).resolve();OUT=Path(args.output_dir).resolve()
    assert str(RUNTIME).startswith('/tmp/partner-round1-')
    assert OUT.is_relative_to(ROOT/'docs/testing/evidence')
    entries = json.loads((RUNTIME / 'browser-fixtures.json').read_text())
    a, b = entries
    assert all(urllib.parse.urlparse(x['url']).hostname == '127.0.0.1' and x['owner_fixture'].startswith('round1-browser-') for x in entries)
    records = []

    def call(method, path, value=None, *, token=a['owner_fixture'], server=a['url'], headers=None, raw=None):
        body = raw if raw is not None else json.dumps(value, ensure_ascii=False).encode() if value is not None else None
        req = urllib.request.Request(server + path, data=body, method=method, headers={'Content-Type':'application/json', **({'Authorization':'Bearer '+token} if token else {}), **(headers or {})})
        try:
            response = urllib.request.urlopen(req, timeout=65)
        except urllib.error.HTTPError as e:
            response = e
        with response:
            data = response.read()
            try: result = json.loads(data)
            except (ValueError, UnicodeError): result = data.decode(errors='replace')
            return response.status, result, dict(response.headers)

    def expect(method, path, value=None, status=200, **kwargs):
        code, result, headers = call(method, path, value, **kwargs)
        assert code == status, (method, path, code, str(result)[:400], status)
        return result, headers

    def check(cid, point, action):
        started = time.monotonic()
        try:
            actual = action()
            records.append({'case':cid,'point':point,'status':'passed','actual':actual,'seconds':round(time.monotonic()-started,3)})
        except Exception as e:
            records.append({'case':cid,'point':point,'status':'failed','actual':str(e),'seconds':round(time.monotonic()-started,3)})
        print(cid, point, records[-1]['status'], flush=True)

    def anonymous():
        results={}
        for path in ['/api/conversations','/api/memories','/api/admin/catalog','/api/settings','/api/reminders']:
            expect('GET',path,status=401,token='');results[path]=401
        return results
    check('AUTH-01','anonymous_private_APIs',anonymous)

    def sessions():
        expect('POST','/api/auth/session',{'mode':'device'},status=401,token='wrong-test-token')
        device,_=expect('POST','/api/auth/session',{'mode':'device'})
        token=device['token'];expect('GET','/api/settings',token=token)
        expect('GET','/api/settings',status=401,token=token,server=b['url'])
        bridge,_=expect('POST','/api/auth/bridge',token=token)
        expect('GET','/api/settings',status=401,token=bridge['ticket'])
        _,headers=expect('POST','/api/auth/session',{'mode':'browser'},token=bridge['ticket'])
        cookie=headers.get('Set-Cookie','');assert 'HttpOnly' in cookie and 'SameSite=Strict' in cookie
        expect('POST','/api/auth/session',{'mode':'browser'},token=bridge['ticket'],status=401)
        expect('DELETE','/api/auth/session',status=204,token=token)
        expect('GET','/api/settings',status=401,token=token)
        return {'wrong_token_rejected':True,'device_revoked':True,'other_backend_rejected':True,'bridge_single_use':True,'cookie_httponly_samesite':True}
    check('AUTH-02 AUTH-06 AUTH-07 AUTH-09','credential_lifecycle',sessions)

    def catalog():
        original,_=expect('GET','/api/admin/catalog');draft=copy.deepcopy(original)
        endpoint=copy.deepcopy(draft['endpoints'][0]);endpoint['id']='round1-shared-api';endpoint['name']='TEST-MAP共享API';draft['endpoints'].append(endpoint)
        template=next(m for m in draft['models'] if m['id']=='default')
        for name in ['chat','memory']:
            model=copy.deepcopy(template);model.update(id='round1-'+name,endpoint_id=endpoint['id'],name='TEST-MAP-'+name,model='round1-'+name);draft['models'].append(model)
        draft['bindings']['chat']['model_id']='round1-chat';draft['bindings']['memory']['model_id']='round1-memory'
        saved,_=expect('PUT','/api/admin/catalog',draft)
        try:
            assert len([m for m in saved['models'] if m['endpoint_id']==endpoint['id']])==2
            expect('PUT','/api/admin/catalog',draft,status=409)
            broken=copy.deepcopy(saved);broken['bindings']['chat']['model_id']='stt';expect('PUT','/api/admin/catalog',broken,status=422)
            disabled=copy.deepcopy(saved);next(m for m in disabled['models'] if m['id']=='round1-chat')['enabled']=False;expect('PUT','/api/admin/catalog',disabled,status=422)
            deleted=copy.deepcopy(saved);deleted['models']=[m for m in deleted['models'] if m['id']!='round1-chat'];expect('PUT','/api/admin/catalog',deleted,status=422)
            after,_=expect('GET','/api/admin/catalog');assert after['revision']==saved['revision']
            return {'shared_endpoint_models':2,'stale_revision':409,'wrong_capability':422,'disable_bound':422,'delete_bound':422,'invalid_batch_not_committed':True}
        finally:
            current,_=expect('GET','/api/admin/catalog');original['revision']=current['revision'];expect('PUT','/api/admin/catalog',original)
    check('MODEL-01 MODEL-02 MODEL-04 MODEL-05','catalog_transaction_and_capabilities',catalog)

    def config_roundtrip():
        snap,_=expect('GET','/api/admin/config');payload={k:copy.deepcopy(snap[k]) for k in ['revision','settings','runtime']};payload['secrets']={};payload['settings']['user_name']='TEST-MAP-API-20261202'
        saved,_=expect('PUT','/api/admin/config',payload);assert saved['settings']['user_name']=='TEST-MAP-API-20261202'
        expect('PUT','/api/admin/config',payload,status=409)
        after,_=expect('GET','/api/admin/config');assert after['settings']['user_name']=='TEST-MAP-API-20261202'
        path=Path(a['config_file']);assert path.stat().st_mode&0o777==0o600
        return {'persisted_name':after['settings']['user_name'],'stale_revision':409,'mode':'0600'}
    check('CFG-01 CFG-04 CFG-08','config_save_revision_permissions',config_roundtrip)

    def invalid_reload():
        path=Path(a['config_file']);raw=path.read_bytes();before,_=expect('GET','/api/admin/config')
        try:
            path.write_text('settings: [invalid: yaml\n')
            expect('POST','/api/admin/config/reload',{'revision':before['revision']},status=422)
            active,_=expect('GET','/api/settings');assert active['user_name']==before['settings']['user_name']
            return {'invalid_yaml_rejected':True,'active_snapshot_preserved':True}
        finally:
            path.write_bytes(raw);current,_=expect('GET','/api/admin/config');expect('POST','/api/admin/config/reload',{'revision':current['revision']})
    check('CFG-03','invalid_file_does_not_partially_apply',invalid_reload)

    def write_failure():
        snap,_=expect('GET','/api/admin/config');payload={k:copy.deepcopy(snap[k]) for k in ['revision','settings','runtime']};payload['secrets']={};payload['settings']['user_name']='SHOULD-NOT-SAVE'
        path=Path(a['config_file']);old=path.read_bytes();mode=path.parent.stat().st_mode&0o777
        try:
            path.parent.chmod(0o500);code,result,_=call('PUT','/api/admin/config',payload);assert code>=400,(code,result)
        finally:path.parent.chmod(mode)
        assert path.read_bytes()==old
        active,_=expect('GET','/api/admin/config');assert active['settings']['user_name']==snap['settings']['user_name']
        return {'save_failed':True,'disk_and_active_snapshot_unchanged':True}
    check('CFG-05','unwritable_directory_rollback',write_failure)

    def exports():
        for path in ['/api/admin/config/export','/api/export']:
            result,_=expect('GET',path);text=json.dumps(result,ensure_ascii=False) if not isinstance(result,str) else result
            assert 'round1-synthetic-key' not in text and a['owner_fixture'] not in text
        return {'yaml_and_business_exports_redacted':True}
    check('CFG-08 SEC-03','export_redaction',exports)

    def chat_validation():
        c,_=expect('POST','/api/conversations',{},status=201)
        for text in ['', '   ']:expect('POST',f'/api/conversations/{c["id"]}/messages',{'content':text},status=422)
        messages,_=expect('GET',f'/api/conversations/{c["id"]}/messages');assert len(messages)==0
        expect('DELETE','/api/conversations/'+c['id'],status=204)
        return {'empty_and_whitespace_rejected':True,'persisted_messages':0}
    check('CHAT-06','empty_input_never_persisted',chat_validation)

    def images():
        c,_=expect('POST','/api/conversations',{},status=201)
        image={'name':'TEST-MAP-red.png','content_type':'image/png','data':base64.b64encode((RUNTIME/'assets/red.png').read_bytes()).decode()}
        try:
            for n in [1,4]:
                result,_=expect('POST',f'/api/conversations/{c["id"]}/messages',{'content':'','images':[image]*n});assert '"status":"completed"' in result
            expect('POST',f'/api/conversations/{c["id"]}/messages',{'content':'','images':[image]*5},status=422)
            for bad in [{'name':'bad.jpg','content_type':'image/jpeg','data':image['data']},{'name':'remote','content_type':'image/png','data':'https://example.invalid/image.png'}]:
                expect('POST',f'/api/conversations/{c["id"]}/messages',{'content':'','images':[bad]},status=422)
            messages,_=expect('GET',f'/api/conversations/{c["id"]}/messages');assert len(messages)==4 and len(messages[0]['images'])==1 and len(messages[2]['images'])==4
            return {'image_only_1_and_4':True,'5_rejected':True,'mime_mismatch_and_remote_url_rejected':True,'messages_persisted':4}
        finally:expect('DELETE','/api/conversations/'+c['id'],status=204)
    check('MEDIA-01 MEDIA-03 MEDIA-04 MEDIA-06','image_HTTP_and_storage',images)

    def image_generation():
        c,_=expect('POST','/api/conversations',{},status=201)
        try:
            result,_=expect('POST',f'/api/conversations/{c["id"]}/messages',{'content':'TEST-MAP画蓝色圆形','mode':'image'});assert 'event: image' in result
            history,_=expect('GET',f'/api/conversations/{c["id"]}/messages');assert len(history)==2 and len(history[1]['images'])==1
            return {'image_event':True,'assistant_image_persisted':True}
        finally:expect('DELETE','/api/conversations/'+c['id'],status=204)
    check('MEDIA-07 MEDIA-08','image_output_HTTP',image_generation)

    def content_types():
        code,body,_=call('POST','/api/memories',{'content':'TEST-MAP wrong-content-type','kind':'fact'},headers={'Content-Type':'text/plain'})
        if code in (200,201):expect('DELETE','/api/memories/'+body['id'],status=204)
        assert code>=400,('unsupported Content-Type accepted',code)
        return {'unsupported_content_type_rejected':True}
    check('SEC-06','unsupported_JSON_content_type',content_types)

    def huge():
        expect('POST','/api/memories',status=422,raw=b' '*((256<<10)+1))
        for path in ['/api/conversations/no-such-test-id/messages','/api/memories/no-such-test-id/recalls']:
            code,_,_=call('GET',path);assert code in (200,404,422)
        return {'oversized_JSON_rejected':True,'invalid_ids_do_not_return_500':True}
    check('SEC-05 SEC-06','large_and_invalid_inputs',huge)

    OUT.mkdir(parents=True,exist_ok=True);(OUT/'api-checks.json').write_text(json.dumps({'at':dt.datetime.now(dt.timezone(dt.timedelta(hours=8))).isoformat(),'scope':'isolated HTTP APIs and synthetic data only','checks':records},ensure_ascii=False,indent=2)+'\n')
    print(json.dumps({'passed':sum(c['status']=='passed' for c in records),'failed':sum(c['status']=='failed' for c in records)}))


if __name__=='__main__':main()
