#!/usr/bin/env python3
"""Create an isolated test environment; optionally update public download sources."""
import argparse
import os
from pathlib import Path
import secrets
import tempfile

DOWNLOAD_SOURCES = {
    'official': {
        'PARTNER_TEST_GOPROXY': 'https://proxy.golang.org,direct',
        'PARTNER_TEST_NPM_REGISTRY': 'https://registry.npmjs.org',
    },
    'china': {
        'PARTNER_TEST_GOPROXY': 'https://goproxy.cn,direct',
        'PARTNER_TEST_NPM_REGISTRY': 'https://registry.npmmirror.com',
    },
}


# 生成隔离的网页验收环境配置，已有部署仅在指定下载来源时更新镜像参数，保留原测试凭据。
def prepare(target: Path, download_source=None) -> str:
    if target.is_symlink():
        raise ValueError('测试配置不能是符号链接，请使用独立文件。')
    sources = DOWNLOAD_SOURCES[download_source] if download_source else {}
    body = '\n'.join([
        '# Isolated Web acceptance environment; contains no production model keys.',
        'PARTNER_TEST_DB_PASSWORD=' + secrets.token_hex(24),
        'PARTNER_TEST_ACCESS_TOKEN=' + secrets.token_hex(32),
        'PARTNER_TEST_HTTP_PORT=18080',
        'PARTNER_TEST_HTTPS_PORT=18443',
        'PARTNER_TEST_DB_PORT=15432',
        'PARTNER_TEST_BIND_ADDRESS=127.0.0.1',
        'PARTNER_TEST_HTTPS_HOST=localhost',
        *[f'{key}={value}' for key, value in sources.items()],
        '',
    ])
    try:
        descriptor = os.open(target, os.O_WRONLY | os.O_CREAT | os.O_EXCL, 0o600)
    except FileExistsError:
        if not sources:
            return 'unchanged'
    else:
        with os.fdopen(descriptor, 'w') as stream:
            stream.write(body)
        return 'created'

    # Only an explicit --download-source may change these two public keys.
    # Credentials and other settings are retained, without loading production .env.
    previous = target.read_text()
    lines = [line for line in previous.splitlines()
             if line.partition('=')[0].strip() not in sources]
    updated = '\n'.join([*lines, *[f'{key}={value}' for key, value in sources.items()], ''])
    if previous == updated:
        return 'unchanged'
    descriptor, name = tempfile.mkstemp(prefix='.env.web-test-', dir=target.parent)
    try:
        with os.fdopen(descriptor, 'w') as stream:
            stream.write(updated)
            stream.flush()
            os.fsync(stream.fileno())
        os.replace(name, target)
    finally:
        Path(name).unlink(missing_ok=True)
    return 'sources_updated'


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument('--download-source', choices=DOWNLOAD_SOURCES,
                        help='显式设置测试构建的 Go/npm 下载源；保留已有密码、令牌及其他配置')
    args = parser.parse_args()
    target = Path(__file__).resolve().parents[1] / '.env.web-test'
    result = prepare(target, args.download_source)
    messages = {
        'unchanged': '已存在，保持原值',
        'created': '已生成独立测试配置（0600，不显示凭据）',
        'sources_updated': '已更新测试 Go/npm 下载源（0600，保留密码、令牌和其他配置）',
    }
    print(f'{messages[result]}：{target}')


if __name__ == '__main__':
    main()
