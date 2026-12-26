#!/usr/bin/env python3
"""Create a local release signing identity without logging passwords or replacing keys."""
import os
from pathlib import Path
import secrets
import subprocess

root = Path(__file__).resolve().parents[1]
directory = root / '.signing'
directory.mkdir(mode=0o700, exist_ok=True)
directory.chmod(0o700)
store, properties = directory / 'partner-release.p12', directory / 'signing.properties'
# 已存在密钥或配置时先核对完整性，避免生成新身份导致原有安装无法覆盖更新。
if store.exists() or properties.exists():
    if not (store.exists() and properties.exists()):
        raise SystemExit('签名文件不完整，已保留现有文件；请先恢复备份，不会覆盖已有密钥。')
    print('已有签名密钥，保留原文件：' + str(store))
    raise SystemExit(0)
password = secrets.token_urlsafe(36)
environment = dict(os.environ, PARTNER_GENERATED_STORE_PASSWORD=password)
command = ['keytool', '-genkeypair', '-noprompt', '-storetype', 'PKCS12', '-keystore', str(store),
           '-alias', 'partner-release', '-keyalg', 'RSA', '-keysize', '3072', '-sigalg', 'SHA256withRSA',
           '-validity', '36500', '-dname', 'CN=Partner Android, OU=Personal Companion, O=Partner Open Source',
           '-storepass:env', 'PARTNER_GENERATED_STORE_PASSWORD', '-keypass:env', 'PARTNER_GENERATED_STORE_PASSWORD']
# 将新建文件权限限制为当前用户，结束后恢复原始权限掩码。
previous = os.umask(0o077)
try:
    completed = subprocess.run(command, env=environment, capture_output=True)
    if completed.returncode:
        raise SystemExit('keytool生成签名失败；没有输出密码，请检查本机JDK和目录权限。')
    properties.write_text('storeFile=partner-release.p12\nstorePassword=' + password + '\nkeyAlias=partner-release\nkeyPassword=' + password + '\n')
    subprocess.run(['keytool', '-exportcert', '-rfc', '-keystore', str(store), '-alias', 'partner-release',
                    '-storepass:env', 'PARTNER_GENERATED_STORE_PASSWORD', '-file', str(directory / 'partner-release.pem')],
                   env=environment, capture_output=True, check=True)
    for file in directory.iterdir():
        if file.is_file(): file.chmod(0o600)
finally:
    os.umask(previous)
print('已免费生成RSA-3072签名密钥：' + str(store))
print('签名参数及随机密码仅保存于：' + str(properties))
print('请备份整个.signing目录；该目录不会进入Git、源码压缩包或Docker构建。')
