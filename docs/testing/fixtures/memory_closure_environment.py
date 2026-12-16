#!/usr/bin/env python3
"""Start an opt-in real-model closure fixture on private PostgreSQL schemas.

Reads only existing configured key references; never prints or exports keys.
Only TEST-MAP synthetic inputs may be entered into its browser applications.
"""
import argparse
import json
import os
from pathlib import Path
import subprocess
import time
import urllib.parse
import urllib.request
import yaml

ROOT = Path(__file__).resolve().parents[3]
RUN = Path('/tmp/partner-round1-memory-20261204')
OUT = ROOT / 'docs/testing/evidence/memory-closure-20261204'


def env_file(path):
    return dict((key.strip(), value.strip().strip('"').strip("'")) for key, value in
        (line.split('=', 1) for line in path.read_text().splitlines() if '=' in line and not line.lstrip().startswith('#')))


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument('action', choices=['start', 'stop', 'bridge', 'status', 'regression', 'live-tests', 'audit-db', 'audit-cleanup'])
    parser.add_argument('--name', choices=['a', 'b'], default='a')
    args = parser.parse_args()
    OUT.mkdir(exist_ok=True)
    if args.action in ['regression', 'live-tests', 'audit-db', 'audit-cleanup']:
        test = env_file(ROOT / '.env.web-test')
        env = dict(os.environ)
        env.update(PARTNER_TEST_DATABASE_URL='postgresql://partner_test:' + urllib.parse.quote(test['PARTNER_TEST_DB_PASSWORD'], safe='') + '@127.0.0.1:' + test.get('PARTNER_TEST_DB_PORT', '15432') + '/partner_test?sslmode=disable', GOMODCACHE='/tmp/partner-go-mod', GOCACHE='/tmp/partner-go-build')
        command = ['go', 'test', '-json', '-count=1']
        if args.action == 'regression':
            command += ['-race', '-tags=acceptance', './...']
            target = OUT / 'go-final-race.jsonl'
        elif args.action in ['audit-db', 'audit-cleanup']:
            env.update(PARTNER_ROUND1_FIXTURE_DIR=str(RUN), PARTNER_MEMORY_CLOSURE_AUDIT='cleanup' if args.action == 'audit-cleanup' else 'snapshot')
            command += ['-tags=closureaudit', '-run', '^TestMemoryClosureBrowserAudit$', './internal/companion']
            target = OUT / (args.action + '.jsonl')
        else:
            assert (RUN / 'live-settings.json').exists(), 'Start the isolated fixture first to capture public configured profiles'
            production = env_file(ROOT / '.env')
            secrets = (yaml.safe_load((ROOT / 'config/partner.yaml').read_text()) or {}).get('secrets', {})
            env.update({**production, **secrets, **os.environ})
            env.update(PARTNER_MEMORY_CLOSURE_PROXY='1', PARTNER_MEMORY_CLOSURE_DIRECT='1', PARTNER_MEMORY_CLOSURE_PROXY_SETTINGS=str(RUN / 'live-settings.json'), PARTNER_MEMORY_CLOSURE_LIVE_REPORT=str(OUT / 'live-current-code-results.jsonl'))
            command += ['-tags=acceptance,liveacceptance', '-run', '^TestMemoryClosureLive', './internal/companion']
            target = OUT / 'live-current-code-tests.jsonl'
            assert not target.exists(), 'Preserve previous live evidence before rerunning'
        with target.open('wb') as output:
            result = subprocess.run(command, cwd=ROOT / 'backend', env=env, stdout=output, stderr=subprocess.STDOUT)
        print(json.dumps({'action': args.action, 'exit_code': result.returncode, 'evidence': str(target.relative_to(ROOT))}))
        raise SystemExit(result.returncode)
    if args.action == 'start':
        assert not (RUN / 'fixture.pid').exists(), 'A previous fixture must be reviewed and stopped first'
        RUN.mkdir(mode=0o700, exist_ok=True)
        test = env_file(ROOT / '.env.web-test')
        production = env_file(ROOT / '.env')
        client = urllib.request.build_opener(urllib.request.ProxyHandler({}))
        source_url = os.environ.get('PARTNER_MEMORY_CLOSURE_SOURCE_URL', 'http://127.0.0.1:8000').rstrip('/')
        request = urllib.request.Request(source_url + '/api/settings', headers={'Authorization': 'Bearer ' + production['PARTNER_ACCESS_TOKEN']})
        with client.open(request, timeout=10) as response:
            settings = json.load(response)
        secrets = (yaml.safe_load((ROOT / 'config/partner.yaml').read_text()) or {}).get('secrets', {})
        key_values = {**production, **secrets, **os.environ}
        endpoints = {item['id']: item for item in settings.get('model_endpoints', settings.get('endpoints', []))}
        bindings = settings.get('model_bindings', {})
        profiles = {item['id']: item for item in settings['profiles']}
        env = dict(os.environ)
        roles = {}
        legacy = {'chat': 'chat_profile_id', 'memory': 'memory_profile_id', 'embedding': 'embedding_profile_id', 'summary': 'summary_profile_id'}
        for role in ['chat', 'memory', 'embedding', 'summary']:
            identity = bindings.get(role, {}).get('model_id') or settings.get(legacy[role]) or (roles.get('memory', {}).get('id') if role == 'summary' else None)
            profile = profiles[identity]
            endpoint = endpoints.get(profile.get('endpoint_id'), {})
            reference = profile.get('api_key_env') or endpoint.get('api_key_env')
            assert reference and key_values.get(reference), 'Configured ' + role + ' key reference unavailable locally'
            env[reference] = key_values[reference]
            roles[role] = {'id': identity, 'model': profile['model'], 'key_reference': reference}
        public_path = RUN / 'live-settings.json'
        fd = os.open(public_path, os.O_CREAT | os.O_EXCL | os.O_WRONLY, 0o600)
        with os.fdopen(fd, 'w') as stream:
            json.dump(settings, stream, ensure_ascii=False)
        env.update(PARTNER_MEMORY_CLOSURE_LIVE='1', PARTNER_MEMORY_CLOSURE_SETTINGS=str(public_path),
            PARTNER_ROUND1_FIXTURE_DIR=str(RUN),
            PARTNER_TEST_DATABASE_URL='postgresql://partner_test:' + urllib.parse.quote(test['PARTNER_TEST_DB_PASSWORD'], safe='') + '@127.0.0.1:' + test.get('PARTNER_TEST_DB_PORT', '15432') + '/partner_test?sslmode=disable',
            GOMODCACHE='/tmp/partner-go-mod', GOCACHE='/tmp/partner-go-build')
        env.pop('PARTNER_ROUND1_UPSTREAM_HOST', None)
        with (OUT / 'browser-fixture.log').open('wb') as log:
            process = subprocess.Popen(['go', 'test', '-v', '-tags=browserfixture', '-count=1', '-timeout=45m', '-run', '^TestRound1BrowserFixture$', './internal/companion'], cwd=ROOT / 'backend', env=env, stdout=log, stderr=subprocess.STDOUT, stdin=subprocess.DEVNULL, start_new_session=True)
        (RUN / 'fixture.pid').write_text(str(process.pid))
        for _ in range(120):
            if process.poll() is not None:
                raise RuntimeError('Fixture exited; see browser-fixture.log (no keys are logged)')
            if (RUN / 'browser-fixtures.json').exists():
                break
            time.sleep(.25)
        else:
            raise RuntimeError('Fixture did not become ready in 30 seconds')
        (OUT / 'live-model-configuration.json').write_text(json.dumps({'roles': roles, 'scope': 'Synthetic dialogue only; no production database', 'maximum_proxy_calls': 400}, ensure_ascii=False, indent=2) + '\n')
    elif args.action == 'stop':
        (RUN / 'stop-browser-fixture').touch()
        print('Stop requested for this fixture only; verify PASS and schema cleanup separately.')
        return
    fixtures = json.loads((RUN / 'browser-fixtures.json').read_text())
    if args.action == 'bridge':
        item = next(item for item in fixtures if item['name'] == args.name)
        request = urllib.request.Request(item['url'] + '/api/auth/bridge', method='POST', data=b'{}', headers={'Content-Type': 'application/json', 'Authorization': 'Bearer ' + item['owner_fixture']})
        with urllib.request.urlopen(request, timeout=5) as response:
            print(json.load(response)['ticket'])
    else:
        print(json.dumps([{'name': item['name'], 'url': item['url'], 'schema': item['schema']} for item in fixtures], ensure_ascii=False))


if __name__ == '__main__':
    main()
