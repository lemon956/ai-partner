#!/usr/bin/env python3
"""Create or verify a local HarmonyOS debug keystore and its certificate request."""
import os
from pathlib import Path
import secrets
import shutil
import string
import subprocess
import tempfile

ROOT = Path(__file__).resolve().parents[1]
SIGNING = ROOT / '.signing'
DEST = SIGNING / 'harmony'
ALIAS = 'partner_debug'
FILES = ('partner.p12', 'partner.password', 'partner.csr')
JDK = ROOT / '.build/android-toolchain/jdk17/bin/keytool'
KEYTOOL = str(JDK) if JDK.is_file() else shutil.which('keytool')


def run(*args, data=None):
    return subprocess.run(args, input=data, capture_output=True, check=True).stdout


def keytool(directory, operation, *args):
    return run(KEYTOOL, operation, '-storetype', 'PKCS12', '-keystore', str(directory / FILES[0]),
               '-alias', ALIAS, '-storepass:file', str(directory / FILES[1]), *args)


# 准备鸿蒙签名身份和证书申请所需材料，和构建应用模块的步骤分开执行。
def generate(directory):
    alphabet = string.ascii_letters + string.digits
    while True:
        password = ''.join(secrets.choice(alphabet) for _ in range(36))
        if all(any(check(c) for c in password) for check in (str.isupper, str.islower, str.isdigit)):
            break
    (directory / FILES[1]).write_text(password + '\n', encoding='ascii')
    keytool(directory, '-genkeypair', '-keyalg', 'EC', '-groupname', 'secp256r1',
            '-sigalg', 'SHA256withECDSA', '-validity', '9125', '-noprompt',
            '-dname', 'CN=Partner Debug,OU=Development,O=Partner')
    csr = keytool(directory, '-certreq', '-sigalg', 'SHA256withECDSA')
    # Use standard PEM boundaries for web upload.
    (directory / FILES[2]).write_bytes(csr.replace(b'NEW CERTIFICATE REQUEST', b'CERTIFICATE REQUEST'))


# 核对已生成的签名文件，避免重复运行时用一套新密钥替换原身份。
def verify(directory):
    csr = str(directory / FILES[2])
    run('openssl', 'req', '-in', csr, '-verify', '-noout')
    public_key = run('openssl', 'req', '-in', csr, '-noout', '-pubkey')
    cert = keytool(directory, '-exportcert', '-rfc')
    if public_key != run('openssl', 'x509', '-noout', '-pubkey', data=cert):
        raise SystemExit('证书请求与密钥库不匹配，请检查备份。')


def main():
    if not KEYTOOL or not shutil.which('openssl'):
        raise SystemExit('需要安装 JDK 17 和 OpenSSL。')
    os.umask(0o077)
    for directory in (SIGNING, DEST):
        if directory.is_symlink():
            raise SystemExit('签名目录不能是符号链接。')
        directory.mkdir(mode=0o700, exist_ok=True)
        if directory.stat().st_mode & 0o077:
            raise SystemExit(f'请先将目录权限设为 700，目录为 {directory}')
    paths = [DEST / name for name in FILES]
    if any(p.exists() or p.is_symlink() for p in paths):
        if any(p.is_symlink() or not p.is_file() or p.stat().st_mode & 0o077 for p in paths):
            raise SystemExit('已有文件缺失、含链接或权限过宽，请检查备份和文件权限（600）。未覆盖文件。')
        verify(DEST)
        print('已有的鸿蒙密钥库与 CSR 校验通过，保留原文件。')
    else:
        with tempfile.TemporaryDirectory(dir=DEST) as temp:
            generate(Path(temp))
            verify(Path(temp))
            for path in paths:
                os.link(Path(temp) / path.name, path)  # Never replace an existing key.
        print('已生成鸿蒙调试密钥库和 CSR，校验通过。')
    print(f'密钥别名为 {ALIAS}，请妥善保管本地密钥和密码。')
    print(f'向华为申请调试证书时只上传 {paths[2]}')


if __name__ == '__main__':
    try:
        main()
    except subprocess.CalledProcessError as exc:
        raise SystemExit(f'{Path(exc.cmd[0]).name} {exc.cmd[1]} 失败，请检查工具版本及签名材料。')
