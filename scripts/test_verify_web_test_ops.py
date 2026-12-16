"""Exercise the destructive-operation guards without Docker or a network."""
import contextlib
import importlib.util
import io
import json
from pathlib import Path
import tempfile
from types import SimpleNamespace
import unittest
from unittest.mock import patch
from urllib.parse import urlsplit

spec = importlib.util.spec_from_file_location('web_test_ops', Path(__file__).with_name('verify_web_test_ops.py'))
module = importlib.util.module_from_spec(spec)
spec.loader.exec_module(module)


class OpsGuards(unittest.TestCase):
    def run_fake(self, project='partner-web-test', existing=False, outage_status=503):
        commands = []
        state = {'revision': 1, 'settings': {'user_name': 'before'}, 'runtime': {}, 'db': True, 'memories': []}

        def docker(args, **kwargs):
            commands.append(args)
            if args[:2] == ['docker', 'inspect']:
                return SimpleNamespace(returncode=0, stdout=json.dumps([{'Config': {'Labels': {'com.docker.compose.project': project, 'com.docker.compose.service': args[2]}}}]))
            command = args[len(module.COMPOSE):]
            if command[:2] == ['ps', '-q']:
                return SimpleNamespace(returncode=0, stdout=command[-1])
            if command == ['stop', 'db']: state['db'] = False
            if command == ['start', 'db']: state['db'] = True
            return SimpleNamespace(returncode=0, stdout='')

        def urlopen(request, **kwargs):
            path = urlsplit(request.full_url).path.removeprefix('/api')
            data = json.loads(request.data) if request.data else None
            status = 200
            if not state['db']: status, value = outage_status, {'detail': 'unavailable'}
            elif path in ['/conversations', '/reminders']: value = [{'id': 'user-data'}] if existing else []
            elif path == '/admin/config':
                if request.method == 'PUT': state.update(revision=state['revision']+1, settings=data['settings'], runtime=data['runtime'])
                value = {k: state[k] for k in ['revision', 'settings', 'runtime']}
            elif path == '/admin/catalog': value = {'revision': 1, 'models': []}
            elif path == '/memories':
                if request.method == 'POST':
                    status = 201
                    state['memories'] = [{'id': 'owned', **data}]
                    value = state['memories'][0]
                else: value = state['memories']
            elif path == '/memories/owned': state['memories'] = []; status, value = 204, None
            elif path == '/auth/session':
                if request.method == 'POST': value = {'token': 'fake-device'}
                else: status, value = 204, None
            else: raise AssertionError(path)
            response = io.BytesIO(json.dumps(value).encode() if value is not None else b'')
            response.status = status
            return response

        with tempfile.TemporaryDirectory(prefix='partner-ops-script-') as directory:
            root = Path(directory)
            (root / '.env.web-test').write_text('PARTNER_TEST_ACCESS_TOKEN=fake-owner\n')
            with patch.object(module, 'ROOT', root), patch.object(module, 'OUT', root/'evidence'), patch.object(module.subprocess, 'run', docker), patch.object(module.urllib.request, 'urlopen', urlopen), contextlib.redirect_stdout(io.StringIO()):
                error = None
                try: module.main()
                except Exception as caught: error = caught
            evidence = json.loads((root/'evidence/results.json').read_text()) if (root/'evidence/results.json').exists() else None
        return commands, state, error, evidence

    def test_wrong_project_never_stops_or_recreates(self):
        commands, _, error, _ = self.run_fake(project='production')
        self.assertIsInstance(error, AssertionError)
        self.assertEqual(len(commands), 2)

    def test_existing_business_data_prevents_mutations(self):
        commands, _, error, _ = self.run_fake(existing=True)
        self.assertIsInstance(error, AssertionError)
        self.assertTrue(all(args[1] == 'inspect' or args[len(module.COMPOSE):][:2] == ['ps', '-q'] for args in commands))

    def test_success_preserves_and_restores_state_without_volume_commands(self):
        commands, state, error, evidence = self.run_fake()
        self.assertIsNone(error)
        self.assertTrue(state['db'])
        self.assertEqual(state['settings']['user_name'], 'before')
        self.assertEqual(state['memories'], [])
        self.assertFalse(any(word in ['down', 'prune', '--volumes', 'build'] for args in commands for word in args))
        self.assertEqual(evidence['checks'][-1]['check'], 'cleanup')

    def test_unexpected_auth_error_still_restarts_database_and_cleans_own_data(self):
        _, state, error, evidence = self.run_fake(outage_status=401)
        self.assertIsInstance(error, AssertionError)
        self.assertTrue(state['db'])
        self.assertEqual(state['memories'], [])
        self.assertEqual(state['settings']['user_name'], 'before')
        self.assertTrue(any(item['check'] == 'execution' and item['result']['status'] == 'failed' for item in evidence['checks']))


if __name__ == '__main__':
    unittest.main()
