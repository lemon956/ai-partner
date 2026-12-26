#!/usr/bin/env python3
"""Sign the current debug HAP locally, verify it and optionally install on one USB phone."""
import argparse
import hashlib
import json
import os
from pathlib import Path
import re
import shutil
import subprocess
import tempfile
import time
import zipfile

ROOT = Path(__file__).resolve().parents[1]
KEYS = ROOT / '.signing/harmony'
OUT = ROOT / '.build/harmony-native'
CLI = Path(os.getenv('HARMONY_CLI', ROOT / '.build/hmos/command-line-tools'))
TOOLS = Path(os.getenv('DEVECO_SDK_HOME', CLI / 'sdk')) / 'default/openharmony/toolchains'
JAVA = Path(os.getenv('JAVA_HOME', ROOT / '.build/android-toolchain/jdk17')) / 'bin/java'
JAR = TOOLS / 'lib/hap-sign-tool.jar'


def check(ok, message):
    if not ok:
        raise SystemExit(message)


def one(pattern):
    matches = list(KEYS.glob(pattern))
    check(len(matches) == 1, f'{KEYS} 应包含一份 {pattern} 文件，请将旧文件备份到其他目录')
    return matches[0]


def certificate_der(pem):
    return subprocess.check_output(['openssl', 'x509', '-outform', 'DER'], input=pem)


# 读取签名描述文件中的身份与授权信息，检查它是否适用于当前构建目标。
def profile_info(profile, cert, bundle):
    # Check the CMS signature locally. The phone evaluates the issuer trust chain.
    raw = subprocess.check_output(['openssl', 'cms', '-verify', '-noverify', '-inform', 'DER', '-in', profile])
    data = json.loads(raw)
    check(data['type'] == 'debug', '只支持调试 Profile')
    check(data['validity']['not-before'] <= time.time() < data['validity']['not-after'], 'Profile 未生效或已过期')
    info = data['bundle-info']
    check(info['bundle-name'] == bundle, 'Profile 包名与工程不匹配')
    chain = re.findall(rb'-----BEGIN CERTIFICATE-----.*?-----END CERTIFICATE-----', cert.read_bytes(), re.S)
    leaf = info['development-certificate'].encode()
    check(certificate_der(leaf) in [certificate_der(p) for p in chain], 'Profile 与调试证书不匹配')
    pub = subprocess.check_output(['openssl', 'x509', '-noout', '-pubkey'], input=leaf)
    csr = subprocess.check_output(['openssl', 'req', '-in', KEYS / 'partner.csr', '-noout', '-pubkey'])
    check(csr == pub, '证书与本机 CSR 不匹配')
    devices = data['debug-info']['device-ids']
    check(devices, 'Profile 未注册设备')
    return devices


# 将模块包与本次选择的签名材料配对，签名阶段使用独立输出，保留原始构建结果。
def sign(source, profile, cert, api):
    check(JAR.is_file(), '找不到 hap-sign-tool.jar，请设置 HARMONY_CLI 或 DEVECO_SDK_HOME')
    java = JAVA if JAVA.is_file() else shutil.which('java')
    check(java, '需要 JDK 17')
    password = (KEYS / 'partner.password').read_text().strip()
    check(re.fullmatch('[A-Za-z0-9]+', password), '请使用 generate-harmony-signing.py 生成的口令文件')
    dest = source.with_name(source.name.replace('-unsigned.hap', '-signed.hap'))
    with tempfile.TemporaryDirectory(dir=OUT) as sandbox:
        temp = Path(sandbox)
        signed = temp / 'debug.hap'
        # A private Java argument file keeps both passwords out of process arguments.
        args = ['-jar', JAR, 'sign-app', '-mode', 'localSign', '-keyAlias', 'partner_debug',
                '-keystoreFile', KEYS / 'partner.p12', '-keystorePwd', password, '-keyPwd', password,
                '-signAlg', 'SHA256withECDSA', '-appCertFile', cert, '-profileFile', profile,
                '-inFile', source, '-outFile', signed, '-compatibleVersion', str(api), '-signCode', '1']
        with tempfile.NamedTemporaryFile(mode='w', dir=KEYS) as argfile:
            argfile.write('\n'.join(json.dumps(str(arg), ensure_ascii=False) for arg in args))
            argfile.flush()
            proc = subprocess.run([java, '@' + argfile.name], capture_output=True, text=True)
        if proc.returncode or not signed.exists():
            raise SystemExit(('签名失败 ' + proc.stdout + proc.stderr).replace(password, '***')[-1200:])
        embedded = temp / 'embedded.p7b'
        result = subprocess.run([java, '-jar', JAR, 'verify-app', '-inFile', signed,
                                 '-outCertChain', temp / 'chain.cer', '-outProfile', embedded],
                                capture_output=True, text=True)
        check(result.returncode == 0 and embedded.exists(), 'HAP 验签失败 ' + (result.stdout + result.stderr)[-800:])
        check(embedded.read_bytes() == profile.read_bytes(), '验签提取的 Profile 与原文件不同')
        with zipfile.ZipFile(signed) as z:
            check(not z.testzip(), '签名包 CRC 检查失败')
        digest = hashlib.sha256(signed.read_bytes()).hexdigest()
        signed.replace(dest)
        dest.with_suffix('.hap.sha256').write_text(f'{digest}  {dest.name}\n')
    print(f'签名和验签通过 {dest}\nSHA256 {digest}', flush=True)
    return dest


# 通过设备工具安装已签名模块，安装反馈与签名是否成功分开处理。
def install(hap, devices, bundle):
    def hdc(*args, timeout=20):
        result = subprocess.run([TOOLS / 'hdc', *args], stdout=subprocess.PIPE,
                                stderr=subprocess.STDOUT, text=True, timeout=timeout)
        return result.stdout.strip()

    check((TOOLS / 'hdc').is_file(), '找不到 hdc，请检查 SDK 目录')
    targets = [line.split()[0] for line in hdc('list', 'targets', '-v').splitlines()
               if 'USB' in line and 'Connected' in line]
    check(len(targets) == 1, '请通过 USB 只连接一台已授权的调试设备')
    target = targets[0]
    udid = hdc('-t', target, 'shell', 'bm', 'get', '--udid')
    check(any(device and device in udid for device in devices), '手机未授权或未登记在调试 Profile 中')
    previous = hdc('-t', target, 'shell', 'bm', 'dump', '-n', bundle)
    flags = ['-r'] if '"versionCode"' in previous else []
    message = hdc('-t', target, 'install', *flags, str(hap), timeout=150)
    print(message.replace(target, '[USB]'))
    if '9568276' in message:
        raise SystemExit(f'手机上已有同包名应用 {bundle}，请检查卓易通等兼容环境中的旧版本。未执行卸载。')
    check('success' in message.lower() and 'fail' not in message.lower(), '安装未成功，未执行卸载')
    result = hdc('-t', target, 'shell', 'aa', 'start', '-b', bundle, '-a', 'EntryAbility')
    print(result.replace(target, '[USB]'))
    check('success' in result.lower(), '已安装，请在手机上打开栖伴')
    time.sleep(3)
    check(hdc('-t', target, 'shell', 'pidof', bundle).isdigit(), '已安装，未确认启动进程，请在手机上检查')
    print('已确认栖伴进程正在运行')


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument('--install', action='store_true', help='覆盖安装至已绑定的 USB 手机并启动')
    options = parser.parse_args()
    os.umask(0o077)
    app = json.loads((ROOT / 'harmony/AppScope/app.json5').read_text())['app']
    source = OUT / f"partner-{app['versionName']}-harmony-debug-unsigned.hap"
    check(source.is_file(), '请先运行 env HARMONY_MODE=debug bash scripts/build-native-harmony.sh')
    with zipfile.ZipFile(source) as z:
        meta = json.loads(z.read('module.json'))['app']
    check(meta.get('debug') and all(meta[k] == app[k] for k in ('bundleName', 'versionCode', 'versionName')),
          '请重新编译当前工程的调试包')
    cert, profile = one('*.cer'), one('*.p7b')
    devices = profile_info(profile, cert, app['bundleName'])
    signed = sign(source, profile, cert, meta['minAPIVersion'] % 100)
    if options.install:
        install(signed, devices, app['bundleName'])


if __name__ == '__main__':
    main()
