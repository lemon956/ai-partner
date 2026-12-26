#!/usr/bin/env python3
"""Configure this host's system Docker daemon to use its existing sing-box service."""

import argparse
import http.client
import json
import os
from pathlib import Path
import shutil
import socket
import subprocess
import sys
import tempfile
import time


ROOT = Path(__file__).resolve().parent.parent
BINARY = Path('/usr/local/bin/sing-box')
BASE = Path('/etc/sing-box/config.jsonc')
DATA = '/var/lib/sing-box'
DAEMON = Path('/etc/docker/daemon.json')
PROXY = 'http://127.0.0.1:18763'
FILES = {
    ROOT / 'deploy/singbox-docker-proxy.json': Path('/etc/sing-box/partner-docker-proxy.json'),
    ROOT / 'deploy/singbox-partner-proxy.conf': Path('/etc/systemd/system/sing-box.service.d/90-partner-proxy.conf'),
    ROOT / 'deploy/docker-partner-proxy.conf': Path('/etc/systemd/system/docker.service.d/90-partner-proxy.conf'),
}


def run(arguments, message):
    result = subprocess.run([str(value) for value in arguments], capture_output=True, text=True)
    if result.returncode:
        # Configuration diagnostics can contain private node addresses. Keep them out of stdout.
        raise RuntimeError(message)
    return result.stdout.strip()


# 写入代理前校验输入地址，避免把无效的连接配置交给 Docker 服务。
def validate():
    if not BINARY.is_file() or not BASE.is_file():
        raise RuntimeError('此脚本适用于 /usr/local/bin/sing-box 与 /etc/sing-box/config.jsonc。')
    for source in FILES:
        if not source.is_file():
            raise RuntimeError('部署模板缺失，请在完整项目目录中执行。')
    # Use sing-box's own JSONC parser and merge logic; never rewrite the original config.
    with tempfile.TemporaryDirectory(prefix='partner-proxy-check-') as directory:
        old, merged = Path(directory) / 'original.json', Path(directory) / 'merged.json'
        common = [BINARY, '-D', DATA, '-c', BASE]
        run([*common, 'merge', old], '无法解析当前 sing-box 配置。')
        run([*common, '-c', ROOT / 'deploy/singbox-docker-proxy.json', 'merge', merged], '附加代理配置合并失败。')
        before, after = json.loads(old.read_text()), json.loads(merged.read_text())
        expected = json.loads((ROOT / 'deploy/singbox-docker-proxy.json').read_text())['inbounds'][0]
        if after.get('outbounds') != before.get('outbounds'):
            raise RuntimeError('合并改变了出站配置，已停止。')
        entries = after.get('inbounds', [])
        if entries != [*before.get('inbounds', []), expected]:
            raise RuntimeError('合并结果不符合仅附加一个本机代理入口的预期，已停止。')
        run([*common, '-c', ROOT / 'deploy/singbox-docker-proxy.json', 'check'], 'sing-box 合并配置校验失败。')
    print('配置合并校验通过：保留现有入站和出站，增加 127.0.0.1:18763 mixed 入口。', flush=True)


def proxy_request(host, method, path, headers=None):
    connection = http.client.HTTPSConnection('127.0.0.1', 18763, timeout=15)
    connection.set_tunnel(host, 443)
    try:
        connection.request(method, path, headers=headers or {})
        response = connection.getresponse()
        return response.status, response.read(2 << 20)
    finally:
        connection.close()


# 通过待配置的代理访问镜像仓库，先核对连通性再进入服务配置步骤。
def verify_registry():
    deadline = time.monotonic() + 15
    while True:
        try:
            with socket.create_connection(('127.0.0.1', 18763), timeout=1):
                break
        except OSError:
            if time.monotonic() >= deadline:
                raise RuntimeError('sing-box 的本机代理端口未就绪。') from None
            time.sleep(0.2)
    # Each Docker Hub token is scoped to one repository. The runtime is scratch.
    for repo, tag in [('node', '24-alpine'), ('golang', '1.26-alpine')]:
        status, data = proxy_request('auth.docker.io', 'GET',
                                     f'/token?service=registry.docker.io&scope=repository:library/{repo}:pull')
        if status != 200:
            raise RuntimeError(f'代理无法获取 {repo} 的 Docker Hub 授权，请检查 sing-box 当前出站。')
        status, _ = proxy_request('registry-1.docker.io', 'HEAD', f'/v2/library/{repo}/manifests/{tag}', {
            'Authorization': 'Bearer ' + json.loads(data)['token'],
            'Accept': 'application/vnd.oci.image.index.v1+json, application/vnd.docker.distribution.manifest.list.v2+json',
        })
        if status != 200:
            raise RuntimeError(f'代理未能读取 {repo}:{tag} 镜像元数据（HTTP {status}），请检查 sing-box 当前出站。')
    print('代理连通性通过，Docker Hub 授权和默认 Node、Go 镜像元数据均可访问。', flush=True)


def active(service):
    return subprocess.run(['systemctl', 'is-active', '--quiet', service], capture_output=True).returncode == 0


# 管理 Docker 服务的代理配置，修改前保留原有状态供后续错误处理。
def install():
    if os.geteuid() != 0:
        raise RuntimeError('应用系统配置需要 sudo：sudo python3 scripts/configure_docker_proxy.py')
    if not active('sing-box') or not active('docker'):
        raise RuntimeError('请先启动 sing-box 与 docker 系统服务，再执行此脚本。')
    command = run(['systemctl', 'show', 'sing-box', '--property=ExecStart', '--value'], '无法读取 sing-box 系统服务。')
    if not all(value in command for value in (str(BINARY), str(BASE), DATA)):
        raise RuntimeError('sing-box 服务启动路径与本机模板不一致，请先检查部署模板。')
    # daemon.json proxy settings take precedence over service environment variables.
    if DAEMON.exists() and json.loads(DAEMON.read_text()).get('proxies'):
        raise RuntimeError('daemon.json 已设置代理，请先核对其配置；本脚本不会覆盖。')
    previous = {}
    for source, target in FILES.items():
        if target.is_symlink():
            raise RuntimeError('目标配置是符号链接，请先手工核对：' + str(target))
        if target.exists():
            data = target.read_bytes()
            if data != source.read_bytes():
                raise RuntimeError('目标附加配置已存在且内容不同，请先核对：' + str(target))
            metadata = target.stat()
            previous[target] = (data, metadata.st_mode & 0o777, metadata.st_uid, metadata.st_gid)
        else:
            previous[target] = None
    sing_changed = docker_changed = False
    try:
        for source, target in FILES.items():
            target.parent.mkdir(mode=0o755, parents=True, exist_ok=True)
            shutil.copyfile(source, target)
            target.chmod(0o644)
        run(['systemctl', 'daemon-reload'], 'systemd 配置重载失败。')
        sing_changed = True
        run(['systemctl', 'restart', 'sing-box'], 'sing-box 重启失败。')
        verify_registry()
        docker_changed = True
        run(['systemctl', 'restart', 'docker'], 'Docker 重启失败。')
        loaded = run(['docker', 'info', '--format', '{{json .HTTPProxy}}'], '无法连接重启后的 Docker。')
        if json.loads(loaded) != PROXY:
            raise RuntimeError('Docker 实际代理与预期不同，请检查其他服务配置或启动参数。')
        print('Docker 已使用 ' + PROXY + '，可重新执行 docker compose up -d --build。')
    except BaseException:
        for target, snapshot in previous.items():
            if snapshot is None:
                target.unlink(missing_ok=True)
            else:
                data, mode, uid, gid = snapshot
                target.write_bytes(data)
                target.chmod(mode)
                os.chown(target, uid, gid)
        failures = []
        commands = [['systemctl', 'daemon-reload']]
        if sing_changed:
            commands.append(['systemctl', 'restart', 'sing-box'])
        if docker_changed:
            commands.append(['systemctl', 'restart', 'docker'])
        for arguments in commands:
            if subprocess.run(arguments, capture_output=True).returncode:
                failures.append(arguments[-1])
        if failures:
            print('配置文件已恢复，以下服务需手工检查：' + ', '.join(failures), file=sys.stderr)
        else:
            print('应用失败，已恢复原来的附加配置与服务状态。', file=sys.stderr)
        raise


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument('--check', action='store_true', help='只校验合并配置，不写入文件或重启服务')
    options = parser.parse_args()
    os.umask(0o077)
    try:
        validate()
        if not options.check:
            install()
    except KeyboardInterrupt:
        print('操作已中断。', file=sys.stderr)
        return 130
    except Exception as error:
        # Do not print upstream response bodies, node addresses, or authentication tokens.
        message = str(error) if isinstance(error, RuntimeError) else '系统操作或代理验证失败（' + type(error).__name__ + '）。'
        print(message, file=sys.stderr)
        return 1
    return 0


if __name__ == '__main__':
    raise SystemExit(main())
