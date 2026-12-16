"""Check the offline build contract without a daemon, registry, or database."""
import json
from pathlib import Path
import shutil
import subprocess
import tempfile
import unittest
from unittest import mock

import prepare_offline as offline


class OfflineBuildTests(unittest.TestCase):
    def test_standalone_runtime_and_public_config_only(self):
        with tempfile.TemporaryDirectory() as work:
            stage = Path(work)
            offline.prepare_runtime(stage)
            self.assertEqual([p.name for p in (stage / 'config').iterdir()], ['partner.example.yaml'])
            self.assertFalse((stage / '.env').exists())
            self.assertEqual((stage / 'runtime/tmp').stat().st_mode & 0o7777, 0o1777)
            self.assertFalse((stage / 'runtime/etc/ssl/certs/ca-certificates.crt').is_symlink())
            recipe = (stage / 'Dockerfile').read_text()
            self.assertEqual([line for line in recipe.splitlines() if line.startswith(('FROM ', 'RUN '))],
                             ['FROM scratch'])
            standard = (offline.ROOT / 'Dockerfile').read_text()
            self.assertEqual((stage / 'LICENSE').read_bytes(), (offline.ROOT / 'LICENSE').read_bytes())
            for dockerfile in (recipe, standard):
                self.assertIn('COPY LICENSE /app/LICENSE', dockerfile.splitlines())
                self.assertIn('LABEL org.opencontainers.image.licenses="MIT"', dockerfile.splitlines())
            self.assertEqual(recipe[recipe.index('ENV PARTNER_ADDR='):], standard[standard.index('ENV PARTNER_ADDR='):])

    def test_failed_build_preserves_previous_context(self):
        with tempfile.TemporaryDirectory() as work, mock.patch.object(offline, 'OUTPUT', Path(work) / 'result'), \
                mock.patch.object(offline, 'build', side_effect=RuntimeError('compile failed')):
            offline.OUTPUT.mkdir()
            (offline.OUTPUT / 'partner').write_bytes(b'previous')
            with self.assertRaisesRegex(RuntimeError, 'compile failed'):
                offline.main()
            self.assertEqual((offline.OUTPUT / 'partner').read_bytes(), b'previous')

    @unittest.skipUnless(shutil.which('docker'), 'requires Docker Compose CLI')
    def test_compose_only_changes_build(self):
        def config(*args):
            return json.loads(subprocess.check_output([
                'docker', 'compose', '--env-file', '.env.example', '-f', 'compose.yaml',
                *args, 'config', '--format', 'json',
            ], cwd=offline.ROOT))

        normal, merged = config(), config('-f', 'deploy/compose.offline.yaml')
        normal['services']['partner'].pop('build')
        build = merged['services']['partner'].pop('build')
        self.assertEqual(Path(build['context']), offline.OUTPUT)
        self.assertEqual(build['network'], 'none')
        self.assertEqual(normal, merged)
