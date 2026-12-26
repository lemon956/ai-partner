#!/usr/bin/env python3
"""Build a standalone scratch image context with cached Linux development tools."""

import os
from pathlib import Path
import shutil
import subprocess
import sys
import tempfile


ROOT = Path(__file__).resolve().parents[1]
OUTPUT = ROOT / '.build' / 'partner-offline'


# 离线运行目录只复制公开信任根、许可证与示例配置，避免把宿主机密钥或真实配置打入镜像。
def prepare_runtime(stage):
    # Copy only public trust roots, license and example files. Never copy the project
    # directory, .env, the active YAML, or the host's user database.
    bundle = next((p for p in map(Path, (
        '/etc/ssl/certs/ca-certificates.crt', '/etc/pki/tls/certs/ca-bundle.crt',
        '/etc/ssl/ca-bundle.pem', '/etc/ssl/cert.pem',
    )) if p.is_file()), None)
    if not bundle:
        raise RuntimeError('未找到系统 CA 证书包，请先安装 ca-certificates。')
    pem = bundle.read_bytes()
    if b'-----BEGIN CERTIFICATE-----' not in pem or b'PRIVATE KEY-----' in pem:
        raise RuntimeError('系统 CA 证书包格式异常。')
    etc = stage / 'runtime/etc'
    (etc / 'ssl/certs').mkdir(parents=True)
    (etc / 'ssl/certs/ca-certificates.crt').write_bytes(pem)
    (etc / 'passwd').write_text('nonroot:x:65532:65532:nonroot:/nonexistent:/sbin/nologin\n')
    (etc / 'group').write_text('nonroot:x:65532:\n')
    (etc / 'nsswitch.conf').write_text('hosts: files dns\n')
    tmp = stage / 'runtime/tmp'
    tmp.mkdir()
    tmp.chmod(0o1777)
    (stage / 'config').mkdir()
    shutil.copyfile(ROOT / 'config/partner.example.yaml', stage / 'config/partner.example.yaml')
    shutil.copyfile(ROOT / 'LICENSE', stage / 'LICENSE')
    shutil.copyfile(ROOT / 'deploy/offline/Dockerfile', stage / 'Dockerfile')


def build(stage):
    if sys.platform != 'linux':
        raise RuntimeError('请在与目标服务器架构相同的 Linux 上准备离线文件。')
    for app in ('frontend', 'admin'):
        if not (ROOT / app / 'node_modules/.bin/vite').is_file():
            raise RuntimeError(f'缺少 {app} 的本地依赖。请在联网环境执行 npm --prefix {app} ci。')
    prepare_runtime(stage)
    env = dict(os.environ, GOPROXY='off', GONOPROXY='none', GOTOOLCHAIN='local',
               CGO_ENABLED='0', GOOS='linux', GOWORK='off', npm_config_offline='true')
    env.pop('GOARCH', None)
    subprocess.run(['go', 'build', '-mod=readonly', '-buildvcs=false', '-trimpath',
                    '-ldflags=-s -w', '-o', stage / 'partner', './cmd/partner'],
                   cwd=ROOT / 'backend', env=env, check=True)
    for app in ('frontend', 'admin'):
        dist = stage / app / 'dist'
        subprocess.run(['npm', 'run', 'build', '--', '--outDir', dist, '--emptyOutDir'],
                       cwd=ROOT / app, env=env, check=True)
        if not (dist / 'index.html').is_file():
            raise RuntimeError(f'{app} 缺少网页入口。')
    if any(p.is_symlink() for p in stage.rglob('*')):
        raise RuntimeError('离线构建目录不能包含符号链接。')


# 先在临时目录组装编译结果及最小运行环境，完成后作为独立 Docker 构建上下文使用。
def main():
    os.umask(0o022)
    OUTPUT.parent.mkdir(parents=True, exist_ok=True)
    with tempfile.TemporaryDirectory(dir=OUTPUT.parent, prefix='offline-') as work:
        stage = Path(work) / 'context'
        stage.mkdir()
        build(stage)
        # Keep the last complete context available if compilation fails.
        if OUTPUT.exists():
            if OUTPUT.is_symlink() or not (OUTPUT / 'Dockerfile').is_file():
                raise RuntimeError(f'目标目录不是生成的构建目录，请检查 {OUTPUT}')
            OUTPUT.rename(Path(work) / 'previous')
        stage.rename(OUTPUT)
    print(f'已准备离线构建目录 {OUTPUT}')
    print('sudo docker compose -f compose.yaml -f deploy/compose.offline.yaml up -d --build --no-deps partner')


if __name__ == '__main__':
    try:
        main()
    except (OSError, RuntimeError, subprocess.CalledProcessError) as error:
        sys.exit(f'离线构建准备失败，未部署。{error}')
