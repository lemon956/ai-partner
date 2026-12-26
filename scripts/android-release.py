"""Publish only APKs reproduced byte-for-byte from a locally signed Android release."""
import argparse
import hashlib
import os
from pathlib import Path
import re
import subprocess
import tempfile
from zipfile import ZipFile

import apksigcopier

ROOT = Path(__file__).resolve().parents[1]
SDK = Path(os.environ["ANDROID_HOME"]) / "build-tools/35.0.0"
CERT = "97c5880f3fcf416addf0e7355cb6dce6afeee9e7546bac69f54f5d97692526ce"
BLOCK = {"APKSigningBlock", "APKSigningBlockOffset"}
OUTPUT = ROOT / ".build/android-release"
APK = "partner-android.apk"


def sha(path):
    with path.open("rb") as src:
        return hashlib.file_digest(src, "sha256").hexdigest()


# 检查形象资源、包名和版本，排除调试包，返回可以参与复现比对的版本信息。
def identity(path):
    with ZipFile(path) as apk:
        for asset in ("index.html", "portrait.js", "sprout.glb", "three-LICENSE", "fflate-LICENSE"):
            if not apk.getinfo("assets/portrait/" + asset).file_size:
                raise SystemExit("Empty call avatar asset: " + asset)
    info = subprocess.check_output([SDK / "aapt", "dump", "badging", path], text=True)
    match = re.match(r"package: name='io\.partner\.companion' versionCode='(\d+)' versionName='(\d+\.\d+\.\d+)'", info)
    if not match or "application-debuggable" in info:
        raise SystemExit("Expected a non-debug Partner release APK")
    return match.groups()


# 调用签名工具验证 APK，并将签名证书指纹与预期的正式发布身份核对。
def verify(path):
    report = subprocess.check_output([SDK / "apksigner", "verify", "--verbose", "--print-certs", path], text=True)
    if re.findall(r"^Signer #\d+ certificate SHA-256 digest: (\w+)$", report, re.M) != [CERT]:
        raise SystemExit("Unexpected Android signing certificate")
    print("Verified release certificate SHA-256:", CERT)


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("action", choices=["extract", "reproduce"])
    parser.add_argument("apk", type=Path)
    parser.add_argument("--tag")
    args = parser.parse_args()
    code, version = identity(args.apk)
    if args.tag is not None and args.tag != "android-v" + version:
        raise SystemExit("Android version and tag differ")
    metadata = ROOT / "android/signatures" / code
    if args.action == "extract":
        verify(args.apk)
        # Only export the public v2/v3 block. Never copy key stores or signing properties.
        with tempfile.TemporaryDirectory() as work:
            apksigcopier.do_extract(str(args.apk), work)
            files = list(Path(work).iterdir())
            if {f.name for f in files} != BLOCK:
                raise SystemExit("Expected only the APK signing block and offset")
            metadata.mkdir(parents=True, exist_ok=False)
            for file in files:
                (metadata / file.name).write_bytes(file.read_bytes())
            (metadata / "sha256").write_text(sha(args.apk) + "\n")
        print("Public metadata for", version, "in", metadata)
        return

    print("Unsigned APK SHA-256:", sha(args.apk), flush=True)
    if not metadata.exists() and args.tag is None:
        print("Build only. No signature for this version code.")
        return
    expected = (metadata / "sha256").read_text().strip()
    OUTPUT.mkdir(parents=True, exist_ok=True)
    with tempfile.TemporaryDirectory(dir=OUTPUT) as work:
        out = Path(work) / APK
        apksigcopier.do_patch(str(metadata), str(args.apk), str(out))
        if sha(out) != expected:
            raise SystemExit("APK differs from the signed build. Check source, JDK, SDK and dependency versions.")
        verify(out)
        if identity(out) != (code, version):
            raise SystemExit("Manifest changed")
        out.replace(OUTPUT / APK)
    (OUTPUT / (APK + ".sha256")).write_text(expected + "  " + APK + "\n")
    print("Reproduced", version, code, expected)


if __name__ == "__main__":
    main()
