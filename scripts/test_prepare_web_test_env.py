import importlib.util
from pathlib import Path
import stat
import tempfile
import unittest

spec = importlib.util.spec_from_file_location('prepare_web_test_env', Path(__file__).with_name('prepare_web_test_env.py'))
module = importlib.util.module_from_spec(spec)
spec.loader.exec_module(module)


def values(path):
    return dict(line.split('=', 1) for line in path.read_text().splitlines() if '=' in line and not line.startswith('#'))


class TestPrepareWebTestEnv(unittest.TestCase):
    def setUp(self):
        self.directory = tempfile.TemporaryDirectory(prefix='partner-web-test-env-')
        self.addCleanup(self.directory.cleanup)
        self.target = Path(self.directory.name) / '.env.web-test'

    def test_create_is_owner_only_and_repeated_default_preserves_bytes(self):
        self.assertEqual(module.prepare(self.target), 'created')
        original = self.target.read_bytes()
        self.assertEqual(stat.S_IMODE(self.target.stat().st_mode), 0o600)
        self.assertNotEqual(values(self.target)['PARTNER_TEST_DB_PASSWORD'], values(self.target)['PARTNER_TEST_ACCESS_TOKEN'])
        self.assertEqual(module.prepare(self.target), 'unchanged')
        self.assertEqual(self.target.read_bytes(), original)

    def test_explicit_source_update_preserves_credentials_and_custom_settings(self):
        module.prepare(self.target)
        with self.target.open('a') as stream:
            stream.write('# keep a custom test setting\nCUSTOM_TEST=value\n')
        before = values(self.target)
        self.assertEqual(module.prepare(self.target, 'china'), 'sources_updated')
        after = values(self.target)
        self.assertTrue(all(after[key] == value for key, value in before.items()))
        self.assertEqual(after['PARTNER_TEST_GOPROXY'], 'https://goproxy.cn,direct')
        self.assertEqual(after['PARTNER_TEST_NPM_REGISTRY'], 'https://registry.npmmirror.com')
        self.assertEqual(stat.S_IMODE(self.target.stat().st_mode), 0o600)
        self.assertIn('# keep a custom test setting', self.target.read_text())
        original = self.target.read_bytes()
        self.assertEqual(module.prepare(self.target, 'china'), 'unchanged')
        self.assertEqual(self.target.read_bytes(), original)
        self.assertEqual(list(self.target.parent.glob('.env.web-test-*')), [])

    def test_source_switch_replaces_duplicates_without_rotating_credentials(self):
        module.prepare(self.target, 'china')
        with self.target.open('a') as stream:
            stream.write('PARTNER_TEST_GOPROXY=https://old.invalid\n')
        before = values(self.target)
        self.assertEqual(module.prepare(self.target, 'official'), 'sources_updated')
        after = values(self.target)
        for key in ['PARTNER_TEST_DB_PASSWORD', 'PARTNER_TEST_ACCESS_TOKEN']:
            self.assertEqual(before[key], after[key])
        self.assertEqual(after['PARTNER_TEST_GOPROXY'], 'https://proxy.golang.org,direct')
        self.assertEqual(self.target.read_text().count('PARTNER_TEST_GOPROXY='), 1)

    def test_source_can_be_selected_when_creating_a_new_file(self):
        self.assertEqual(module.prepare(self.target, 'china'), 'created')
        self.assertEqual(values(self.target)['PARTNER_TEST_GOPROXY'], 'https://goproxy.cn,direct')

    def test_symlink_is_never_followed(self):
        other = self.target.parent / 'other.env'
        other.write_text('DO_NOT_CHANGE=original\n')
        self.target.symlink_to(other)
        with self.assertRaises(ValueError):
            module.prepare(self.target, 'china')
        self.assertEqual(other.read_text(), 'DO_NOT_CHANGE=original\n')


if __name__ == '__main__':
    unittest.main()
