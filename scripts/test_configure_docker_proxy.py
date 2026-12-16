"""Exercise the installer and rollback with temporary files and mocked system services."""

import contextlib
import io
import json
from pathlib import Path
import tempfile
import unittest
from unittest import mock

import configure_docker_proxy as helper


class InstallerTests(unittest.TestCase):
    def setUp(self):
        self.directory = tempfile.TemporaryDirectory(prefix='partner-proxy-install-test-')
        self.addCleanup(self.directory.cleanup)
        root = Path(self.directory.name)
        self.files = {source: root / str(index) / source.name for index, source in enumerate(helper.FILES)}
        self.calls = []
        self.stack = contextlib.ExitStack()
        self.addCleanup(self.stack.close)
        self.stack.enter_context(mock.patch.object(helper, 'FILES', self.files))
        self.stack.enter_context(mock.patch.object(helper, 'DAEMON', root / 'daemon.json'))
        self.stack.enter_context(mock.patch.object(helper.os, 'geteuid', return_value=0))
        self.stack.enter_context(mock.patch.object(helper, 'active', return_value=True))
        self.stack.enter_context(mock.patch.object(helper, 'run', side_effect=self.fake_command))
        self.stack.enter_context(mock.patch.object(helper.subprocess, 'run', return_value=mock.Mock(returncode=0)))
        self.stack.enter_context(contextlib.redirect_stdout(io.StringIO()))
        self.stack.enter_context(contextlib.redirect_stderr(io.StringIO()))

    def fake_command(self, args, message):
        self.calls.append(args)
        if 'ExecStart' in ' '.join(map(str, args)):
            return f'{helper.BINARY} -D {helper.DATA} -c {helper.BASE} run'
        if args[0] == 'docker':
            return json.dumps(helper.PROXY)
        return ''

    def test_apply_and_reapply_keep_templates(self):
        with mock.patch.object(helper, 'verify_registry'):
            helper.install()
            helper.install()
        for source, target in self.files.items():
            self.assertEqual(source.read_bytes(), target.read_bytes())
        self.assertIn(['systemctl', 'restart', 'sing-box'], self.calls)
        self.assertIn(['systemctl', 'restart', 'docker'], self.calls)

    def test_registry_checks_both_build_images_with_separate_tokens(self):
        with mock.patch.object(helper.socket, 'create_connection'), \
                mock.patch.object(helper, 'proxy_request', side_effect=[
                    (200, b'{"token":"node-only"}'), (200, b''),
                    (200, b'{"token":"go-only"}'), (200, b''),
                ]) as request:
            helper.verify_registry()
        self.assertEqual(request.call_count, 4)
        for i, repo, tag, token in [(0, 'node', '24-alpine', 'node-only'),
                                    (2, 'golang', '1.26-alpine', 'go-only')]:
            auth, manifest = request.call_args_list[i:i+2]
            self.assertIn('scope=repository:library/' + repo + ':pull', auth.args[2])
            self.assertEqual(manifest.args[:3], ('registry-1.docker.io', 'HEAD', f'/v2/library/{repo}/manifests/{tag}'))
            self.assertEqual(manifest.args[3]['Authorization'], 'Bearer ' + token)

    def test_missing_go_manifest_prevents_docker_restart(self):
        with mock.patch.object(helper.socket, 'create_connection'), \
                mock.patch.object(helper, 'proxy_request', side_effect=[
                    (200, b'{"token":"node"}'), (200, b''),
                    (200, b'{"token":"go"}'), (403, b''),
                ]):
            with self.assertRaisesRegex(RuntimeError, 'golang:1.26-alpine'):
                helper.install()
        self.assertNotIn(['systemctl', 'restart', 'docker'], self.calls)
        self.assertTrue(all(not target.exists() for target in self.files.values()))

    def test_unreachable_registry_removes_new_files_before_docker_restart(self):
        with mock.patch.object(helper, 'verify_registry', side_effect=RuntimeError('unreachable')):
            with self.assertRaisesRegex(RuntimeError, 'unreachable'):
                helper.install()
        self.assertTrue(all(not target.exists() for target in self.files.values()))
        self.assertNotIn(['systemctl', 'restart', 'docker'], self.calls)

    def test_unrelated_existing_file_is_preserved(self):
        target = next(iter(self.files.values()))
        target.parent.mkdir(parents=True)
        target.write_text('existing custom settings')
        with self.assertRaisesRegex(RuntimeError, '内容不同'):
            helper.install()
        self.assertEqual(target.read_text(), 'existing custom settings')
        self.assertEqual(len(self.calls), 1)

    def test_existing_daemon_proxy_is_preserved(self):
        helper.DAEMON.write_text('{"proxies":{"http-proxy":"http://existing.invalid:8080"}}')
        with self.assertRaisesRegex(RuntimeError, 'daemon.json'):
            helper.install()
        self.assertTrue(all(not target.exists() for target in self.files.values()))


if __name__ == '__main__':
    unittest.main()
