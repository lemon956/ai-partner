#!/usr/bin/env python3
"""Local runtime-build checks. Does not build/start containers or use a database."""
import argparse
import datetime
import json
import os
from pathlib import Path
import subprocess
import tempfile


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument('--report', type=Path, help='Write a JSON result file')
    args = parser.parse_args()
    root = Path(__file__).resolve().parents[1]
    env = os.environ.copy()
    env['CGO_ENABLED'] = '0'
    env.pop('PARTNER_TEST_DATABASE_URL', None)
    env.pop('PARTNER_RUNTIME_IMAGE', None)
    results = []

    def run(command, *, cwd=root, extra_env=None):
        return subprocess.run(command, cwd=cwd, env={**env, **(extra_env or {})},
                              capture_output=True, text=True, timeout=120)

    def successful(command, **options):
        value = run(command, **options)
        if value.returncode:
            raise AssertionError(f'command exited {value.returncode}: {value.stderr[-3000:]}')
        return value

    def check(case_id, name, action):
        try:
            evidence = action()
            result = dict(id=case_id, name=name, status='passed', evidence=evidence)
        except Exception as error:
            result = dict(id=case_id, name=name, status='failed', error=str(error))
        results.append(result)
        print(f'{case_id} {result["status"]}: {name}', flush=True)

    with tempfile.TemporaryDirectory(prefix='partner-runtime-tests-') as folder:
        directory = Path(folder)
        binary = directory / 'partner'

        def compose():
            value = successful(['docker', 'compose', '--env-file', '.env.example',
                                'config', '--format', 'json'])
            runtime = json.loads(value.stdout)['services']['partner']['build']['args']['RUNTIME_IMAGE']
            assert runtime == 'scratch', runtime
            return {'default_runtime': runtime, 'daemon_access_needed': False}

        check('RT-01', 'Compose default runtime is scratch', compose)

        def build():
            command = ['go', 'build', '-buildvcs=false', '-trimpath', '-ldflags=-s -w',
                       '-o', str(binary), './cmd/partner']
            successful(command, cwd=root / 'backend')
            return {'CGO_ENABLED': '0', 'flags': ['-buildvcs=false', '-trimpath', '-ldflags=-s -w']}

        check('RT-02', 'Build with the production Go flags', build)

        def elf():
            value = successful(['readelf', '-l', '-d', str(binary)])
            assert 'INTERP' not in value.stdout, 'dynamic interpreter found'
            assert '(NEEDED)' not in value.stdout, 'shared library dependency found'
            return {'interpreter': False, 'shared_libraries': False}

        check('RT-03', 'ELF does not require a dynamic loader or shared libraries', elf)

        def embedded_timezone():
            assert b'time/tzdata.loadFromEmbeddedTZData' in binary.read_bytes()
            return {'embedded_timezone_loader_present': True,
                    'limit': 'Static inspection; an empty-container execution is still required.'}

        check('RT-04', 'The binary includes the embedded timezone loader', embedded_timezone)

        def native_probe():
            assert os.geteuid() != 0, 'Run local runtime checks as a non-root user'
            value = successful([str(binary), '--check-runtime'])
            data = json.loads(value.stdout)
            assert data['status'] == 'ok' and data['uid'] != 0
            assert data['trusted_ca_count'] > 0
            assert data['timezones'] == data['temporary_directory'] == 'ok'
            return data

        check('RT-05', 'Native runtime probe: user, CA, timezones and temporary writes', native_probe)

        def missing_ca():
            assert os.geteuid() != 0, 'Requires a non-root test user'
            value = run([str(binary), '--check-runtime'], extra_env={
                'SSL_CERT_FILE': str(directory / 'no-ca.pem'),
                'SSL_CERT_DIR': str(directory / 'no-ca-directory'),
            })
            assert value.returncode != 0 and 'no trusted CA certificates' in value.stderr
            return {'exit_code': value.returncode, 'missing_ca_rejected': True}

        check('RT-06', 'Reject a runtime with no trusted CA certificates', missing_ca)

        def missing_temporary_directory():
            assert os.geteuid() != 0, 'Requires a non-root test user'
            value = run([str(binary), '--check-runtime'], extra_env={
                'TMPDIR': str(directory / 'no-temporary-directory'),
            })
            assert value.returncode != 0 and 'temporary directory is not writable' in value.stderr
            return {'exit_code': value.returncode, 'invalid_tmpdir_rejected': True}

        check('RT-07', 'Reject an unusable temporary directory', missing_temporary_directory)

        def go_tests():
            value = successful(['go', 'test', '-json', './...'], cwd=root / 'backend')
            tests = {}
            for line in value.stdout.splitlines():
                event = json.loads(line)
                name = event.get('Test')
                if name and '/' not in name and event['Action'] in ('pass', 'fail', 'skip'):
                    tests[event['Package'] + '/' + name] = event['Action']
            return {'command': 'go test -json ./...', 'real_postgresql': False,
                    'top_level_passed': sum(v == 'pass' for v in tests.values()),
                    'top_level_skipped': sum(v == 'skip' for v in tests.values()),
                    'test_results': tests}

        check('RT-08', 'Existing Go tests, explicitly without PostgreSQL integration', go_tests)

    report = {'at': datetime.datetime.now(datetime.timezone(datetime.timedelta(hours=8))).isoformat(),
              'scope': 'Native checks only; no container execution, database or model requests.',
              'cases': results}
    if args.report:
        args.report.parent.mkdir(parents=True, exist_ok=True)
        args.report.write_text(json.dumps(report, ensure_ascii=False, indent=2) + '\n')
    return int(any(row['status'] != 'passed' for row in results))


if __name__ == '__main__':
    raise SystemExit(main())
