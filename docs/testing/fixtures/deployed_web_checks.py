#!/usr/bin/env python3
"""Checks only the separately named Web acceptance stack and synthetic fixture."""
import argparse
import base64
import copy
import datetime as dt
import json
import os
from pathlib import Path
import time
import urllib.error
import urllib.request

ROOT = Path(__file__).resolve().parents[3]
RUN = Path('/tmp/partner-round1-20261203-deployed')
OUT = ROOT / 'docs/testing/evidence/web-continuation-20261203'
ENV = dict(line.split('=', 1) for line in (ROOT / '.env.web-test').read_text().splitlines() if '=' in line and not line.startswith('#'))
BASE = 'http://127.0.0.1:' + ENV.get('PARTNER_TEST_HTTP_PORT', '18080')
SNAPSHOT = RUN / 'deployed-before.json'


def call(method, path, value=None, *, token=None, base=BASE, raw=None, mime='application/json'):
    body = raw if raw is not None else json.dumps(value, ensure_ascii=False).encode() if value is not None else None
    headers = {'Content-Type': mime}
    if token is not False:
        headers['Authorization'] = 'Bearer ' + (token or ENV['PARTNER_TEST_ACCESS_TOKEN'])
    req = urllib.request.Request(base + path, method=method, data=body, headers=headers)
    try:
        response = urllib.request.urlopen(req, timeout=35)
    except urllib.error.HTTPError as error:
        response = error
    with response:
        content = response.read()
        try:
            result = json.loads(content)
        except (ValueError, UnicodeError):
            result = content.decode(errors='replace')
        return response.status, result, dict(response.headers)


def expect(method, path, value=None, status=200, **kwargs):
    code, data, headers = call(method, path, value, **kwargs)
    assert code == status, (method, path, code, str(data)[:200])
    return data, headers


def write_private(path, value):
    fd = os.open(path, os.O_WRONLY | os.O_CREAT | os.O_EXCL, 0o600)
    with os.fdopen(fd, 'w') as stream:
        json.dump(value, stream, ensure_ascii=False, indent=2)


def setup():
    assert not SNAPSHOT.exists(), 'A previous setup must be cleaned up first'
    config, _ = expect('GET', '/api/admin/config')
    catalog, _ = expect('GET', '/api/admin/catalog')
    for path in ['/api/conversations', '/api/memories', '/api/reminders']:
        data, _ = expect('GET', path)
        assert data == [], 'Only a new empty acceptance stack may be configured automatically'
    write_private(SNAPSHOT, {'config': config, 'catalog': catalog})
    fixture = json.loads((RUN / 'browser-fixtures.json').read_text())[0]
    candidate, _ = expect('GET', '/api/admin/catalog', base=fixture['url'], token=fixture['owner_fixture'])
    candidate['revision'] = catalog['revision']
    for endpoint in candidate['endpoints']:
        endpoint['api_key_env'] = ''
        endpoint['name'] = 'TEST-MAP 本机合成 API'
    for profile in candidate['models']:
        profile['name'] = 'TEST-MAP ' + profile['name']
    saved, _ = expect('PUT', '/api/admin/catalog', candidate)
    # Verify the actual container can reach the bridge-bound synthetic provider.
    result, _ = expect('POST', '/api/admin/models/default/test?capability=chat', {'text': 'TEST-MAP部署探测'})
    assert result['ok'] and 'TEST-MAP部署探测' in result['text']
    print(json.dumps({'setup': 'ready', 'catalog_revision': saved['revision'], 'models': len(saved['models']), 'container_to_synthetic_provider': 'passed'}, ensure_ascii=False))


def bridge():
    result, _ = expect('POST', '/api/auth/bridge', {})
    print(result['ticket'])  # One-use, short-lived login ticket; never the owner token.


def verify():
    records = []

    def check(identity, action):
        started = time.monotonic()
        try:
            actual = action()
            record = {'id': identity, 'status': 'passed', 'actual': actual}
        except Exception as error:
            record = {'id': identity, 'status': 'failed', 'actual': str(error)}
        record['seconds'] = round(time.monotonic() - started, 3)
        records.append(record)
        print(identity, record['status'], flush=True)

    def auth():
        result = {}
        for path in ['/api/conversations', '/api/memories', '/api/admin/catalog', '/api/settings', '/api/reminders']:
            expect('GET', path, status=401, token=False)
            result[path] = 401
        return result
    check('AUTH-01 deployed anonymous boundaries', auth)

    def diagnostic():
        before, _ = expect('GET', '/api/conversations')
        result = {}
        for role in ['chat', 'vision', 'image', 'stt', 'tts', 'embedding', 'rerank']:
            model = 'default' if role == 'chat' else role
            body = {'text': 'TEST-MAP部署诊断'} if role in ['chat', 'vision', 'image', 'tts'] else {}
            if role == 'embedding':
                body = {'inputs': ['TEST-MAP甲', 'TEST-MAP乙', 'TEST-MAP丙']}
            value, headers = expect('POST', f'/api/admin/models/{model}/test?capability={role}', body)
            assert value['ok'] and value['model_id'] == model
            if role in ['chat', 'vision', 'stt']:
                assert value['text']
            if role == 'image':
                assert base64.b64decode(value['images'][0]['data']).startswith(b'\x89PNG')
            if role == 'tts':
                assert base64.b64decode(value['audio']['data']).startswith(b'RIFF')
            if role == 'embedding':
                assert value['dimensions'] == 3 and len(value['vectors']) == 3
            if role == 'rerank':
                assert len(value['results']) == 2 and value['results'][0]['relevance_score'] == .9
            assert 'no-store' in headers.get('Cache-Control', '')
            result[role] = {'model': value['model'], 'scope': value['scope'], 'validated_output': True}
        after, _ = expect('GET', '/api/conversations')
        assert before == after
        return {'outputs': result, 'no_chat_writes': True}
    check('MODEL-07..13 deployed diagnostic outputs', diagnostic)

    def mime():
        for kind in ['text/plain', 'multipart/form-data', '']:
            expect('POST', '/api/memories', {'content': 'TEST-MAP-MIME', 'kind': 'fact'}, mime=kind, status=415)
        expect('POST', '/api/memories', raw=b'{bad', status=422)
        return {'unsupported_types': 415, 'invalid_json': 422}
    check('SEC-06 deployed MIME and malformed JSON', mime)

    def chat_memory():
        conversation, _ = expect('POST', '/api/conversations', {}, status=201)
        identity = conversation['id']
        output, _ = expect('POST', f'/api/conversations/{identity}/messages', {'content': 'TEST-MAP-CONT 以后终端命令都用 fish'})
        assert 'event: delta' in output and '"status":"completed"' in output, 'delta/completed stream events missing'
        history, _ = expect('GET', f'/api/conversations/{identity}/messages')
        job_id = history[0].get('memory_job_id')
        assert job_id, 'semantic memory job not attached to the user message'
        deadline = time.monotonic() + 15
        while time.monotonic() < deadline:
            memories, _ = expect('GET', '/api/memories')
            found = [m for m in memories if 'fish' in m['content']]
            job, _ = expect('GET', '/api/memory-jobs/' + job_id)
            if found and job['state'] == 'completed':
                break
            time.sleep(.25)
        assert found and job['state'] == 'completed', 'explicit memory job did not complete'
        assert len(history) == 2 and all(m['status'] == 'completed' for m in history)
        expect('POST', f'/api/conversations/{identity}/messages', {'content': 'TEST-MAP-CONT R1-429'})
        failed, _ = expect('GET', f'/api/conversations/{identity}/messages')
        assert failed[-1]['status'] == 'failed'
        response, _ = expect('POST', f'/api/conversations/{identity}/messages', {'content': 'TEST-MAP-CONT 限流后恢复'})
        assert '"status":"completed"' in response
        return {'conversation': identity, 'explicit_memory_committed': True, 'messages_persisted': len(history), '429_failed_message_and_next_turn_recovery': True}
    check('CHAT-01 CHAT-09 MEM-01 deployed chat and memory', chat_memory)

    def image_output():
        conversation, _ = expect('POST', '/api/conversations', {}, status=201)
        stream, _ = expect('POST', f'/api/conversations/{conversation["id"]}/messages', {'content': 'TEST-MAP-CONT画蓝色圆形', 'mode': 'image'})
        assert 'event: image' in stream
        history, _ = expect('GET', f'/api/conversations/{conversation["id"]}/messages')
        assert len(history) == 2 and len(history[-1]['images']) == 1
        return {'conversation': conversation['id'], 'image_event_and_history': True}
    check('MEDIA-07 MEDIA-08 deployed generated image persistence', image_output)

    def config_roundtrip():
        original, _ = expect('GET', '/api/admin/config')
        payload = {key: copy.deepcopy(original[key]) for key in ['revision', 'settings', 'runtime']}
        payload['secrets'] = {}
        marker = 'TEST-MAP-CONT-' + str(time.time_ns())
        payload['settings']['user_name'] = marker
        saved, _ = expect('PUT', '/api/admin/config', payload)
        expect('PUT', '/api/admin/config', payload, status=409)
        reloaded, _ = expect('POST', '/api/admin/config/reload', {'revision': saved['revision']})
        assert reloaded['settings']['user_name'] == marker
        return {'saved_and_reloaded': True, 'stale_revision': 409}
    check('CFG-01 CFG-04 deployed config save reload revision', config_roundtrip)
    OUT.mkdir(exist_ok=True)
    (OUT / 'deployed-api-checks.json').write_text(json.dumps({'at': dt.datetime.now(dt.timezone(dt.timedelta(hours=8))).isoformat(), 'scope': 'actual acceptance containers, synthetic local model, not real model semantics', 'checks': records}, ensure_ascii=False, indent=2) + '\n')
    assert all(item['status'] == 'passed' for item in records), 'See per-check evidence'


def cleanup():
    before = json.loads(SNAPSHOT.read_text())
    # Setup required an empty stack; every new conversation must carry our marker.
    conversations, _ = expect('GET', '/api/conversations')
    for conversation in conversations:
        messages, _ = expect('GET', f'/api/conversations/{conversation["id"]}/messages')
        assert messages and all('TEST-MAP' in message['content'] for message in messages if message['role'] == 'user'), 'Unrecognized data; stop cleanup'
        expect('DELETE', '/api/conversations/' + conversation['id'], status=204)
    memories, _ = expect('GET', '/api/memories')
    assert memories == [], 'Unexpected manually-created memory must be handled separately'
    current, _ = expect('GET', '/api/admin/catalog')
    before['catalog']['revision'] = current['revision']
    expect('PUT', '/api/admin/catalog', before['catalog'])
    current, _ = expect('GET', '/api/admin/config')
    value = {key: copy.deepcopy(before['config'][key]) for key in ['settings', 'runtime']}
    value.update(revision=current['revision'], secrets={})
    expect('PUT', '/api/admin/config', value)
    settings, _ = expect('GET', '/api/settings')
    assert len(settings['profiles']) == 1 and settings['profiles'][0]['model'] == ''
    print(json.dumps({'restored_empty_model_catalog': True, 'restored_configuration': True, 'test_conversations_and_source_memories_removed': True}))


if __name__ == '__main__':
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument('action', choices=['setup', 'bridge', 'verify', 'cleanup'])
    parser.add_argument('--fixture-dir', type=Path, default=RUN)
    parser.add_argument('--output-dir', type=Path, default=OUT)
    args = parser.parse_args()
    assert str(args.fixture_dir.resolve()).startswith('/tmp/partner-round1-')
    assert args.output_dir.resolve().is_relative_to(ROOT / 'docs/testing/evidence')
    RUN, OUT = args.fixture_dir.resolve(), args.output_dir.resolve()
    SNAPSHOT = RUN / 'deployed-before.json'
    globals()[args.action]()
