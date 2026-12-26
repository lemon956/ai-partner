#!/usr/bin/env python3
"""Recreate and briefly interrupt only the partner-web-test acceptance stack.

Run from a user terminal with Docker permission. No build, volume deletion,
production configuration, or external model calls. Evidence contains no tokens.
"""
import copy
import datetime as dt
import json
from pathlib import Path
import subprocess
import time
import urllib.error
import urllib.request

ROOT = Path(__file__).resolve().parents[1]
OUT = ROOT / 'docs/testing/evidence/web-test-ops'
COMPOSE = ['docker', 'compose', '-p', 'partner-web-test', '--env-file', str(ROOT / '.env.web-test'), '-f', str(ROOT / 'deploy/testing/compose.yaml')]


# 只对独立的网页验收环境执行重建与短时中断，检查恢复情况，输出证据中不应包含登录凭据。
def main():
    env = dict(line.split('=', 1) for line in (ROOT / '.env.web-test').read_text().splitlines() if '=' in line and not line.startswith('#'))
    base = 'http://127.0.0.1:' + env.get('PARTNER_TEST_HTTP_PORT', '18080')
    owner = env['PARTNER_TEST_ACCESS_TOKEN']
    records = []
    memory_id = session = ''
    original = None
    db_stopped = False

    def compose(*args):
        result = subprocess.run([*COMPOSE, *args], cwd=ROOT, capture_output=True, text=True)
        if result.returncode:
            raise RuntimeError('Docker operation failed: ' + ' '.join(args[:4]))
        return result.stdout.strip()

    def api(method, path, value=None, token=None, expected=200):
        request = urllib.request.Request(base + '/api' + path, method=method,
            data=None if value is None else json.dumps(value).encode(),
            headers={'Content-Type': 'application/json', 'Authorization': 'Bearer ' + (token or owner)})
        try:
            response = urllib.request.urlopen(request, timeout=15)
        except urllib.error.HTTPError as error:
            response = error
        with response:
            raw = response.read()
            assert response.status == expected, (method, path, response.status, expected)
            return json.loads(raw) if raw else None

    def ready():
        deadline = time.monotonic() + 120
        while time.monotonic() < deadline:
            try:
                api('GET', '/conversations')
                return
            except (OSError, AssertionError):
                time.sleep(1)
        raise RuntimeError('Test stack did not become ready in 120 seconds')

    def record(name, value):
        records.append({'check': name, 'result': value})
        print(name + ': ' + json.dumps(value, ensure_ascii=False), flush=True)

    # Refuse to touch existing business data or containers outside the fixed
    # test project. Only our own newly created memory may be deleted below.
    for service in ['partner', 'db']:
        identity = compose('ps', '-q', service)
        assert identity and '\n' not in identity, 'Expected one test container'
        inspect = subprocess.run(['docker', 'inspect', identity], capture_output=True, text=True, check=True)
        labels = json.loads(inspect.stdout)[0]['Config']['Labels']
        assert labels.get('com.docker.compose.project') == 'partner-web-test'
        assert labels.get('com.docker.compose.service') == service
    for path in ['/conversations', '/memories', '/reminders']:
        assert api('GET', path) == [], 'Acceptance stack must be empty before this test'
    marker = 'TEST-OPS-' + dt.datetime.now().strftime('%Y%m%d%H%M%S')
    try:
        original = api('GET', '/admin/config')
        catalog = api('GET', '/admin/catalog')
        payload = {key: copy.deepcopy(original[key]) for key in ['revision', 'settings', 'runtime']}
        payload['secrets'] = {}
        payload['settings']['user_name'] = marker
        api('PUT', '/admin/config', payload)
        memory_id = api('POST', '/memories', {'content': marker, 'kind': 'fact'}, expected=201)['id']
        session = api('POST', '/auth/session', {'mode': 'device'})['token']
        compose('up', '-d', '--no-build', '--no-deps', '--force-recreate', 'partner')
        ready()
        assert api('GET', '/admin/config')['settings']['user_name'] == marker
        assert api('GET', '/admin/catalog') == catalog
        assert any(item['id'] == memory_id and item['content'] == marker for item in api('GET', '/memories', token=session))
        record('OPS-02 existing-image recreation', {'config': 'preserved', 'catalog': 'identical', 'memory': 'preserved', 'session': 'valid', 'new_image_build': 'not_run'})
        db_stopped = True
        compose('stop', 'db')
        try:
            api('GET', '/memories', token=session, expected=503)
            record('AUTH database outage', {'private_request': 503, 'not_misreported_as': 401})
        finally:
            compose('start', 'db')
            db_stopped = False
            ready()
        assert any(item['id'] == memory_id and item['content'] == marker for item in api('GET', '/memories', token=session))
        record('OPS database recovery', {'same_session': 'valid', 'memory': 'preserved'})
    except Exception as error:
        record('execution', {'status': 'failed', 'error_type': type(error).__name__, 'message': 'Check local Docker availability and the test stack; no credentials are included.'})
        raise
    finally:
        try:
            if db_stopped:
                compose('start', 'db')
            ready()
            if session:
                api('DELETE', '/auth/session', token=session, expected=204)
            if memory_id:
                memory = [item for item in api('GET', '/memories') if item['id'] == memory_id]
                assert len(memory) == 1 and memory[0]['content'] == marker
                api('DELETE', '/memories/' + memory_id, expected=204)
            if original:
                current = api('GET', '/admin/config')
                payload = {key: original[key] for key in ['settings', 'runtime']}
                payload.update(revision=current['revision'], secrets={})
                api('PUT', '/admin/config', payload)
                assert api('GET', '/admin/config')['settings'] == original['settings']
            record('cleanup', {'own_memory_removed': True, 'configuration_restored': True, 'containers': 'left_running'})
        finally:
            OUT.mkdir(parents=True, exist_ok=True)
            (OUT / 'results.json').write_text(json.dumps({'at': dt.datetime.now().astimezone().isoformat(), 'project': 'partner-web-test', 'checks': records}, ensure_ascii=False, indent=2) + '\n')


if __name__ == '__main__':
    main()
