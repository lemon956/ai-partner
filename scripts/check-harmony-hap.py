"""Validate the actual module before copying any release artifact."""
from hashlib import sha256
from pathlib import Path
import json
import shutil
import sys
import zipfile

source, output = map(Path, sys.argv[1:3])
mode = sys.argv[3]
with zipfile.ZipFile(source) as hap:
    if hap.testzip():
        raise SystemExit('HAP CRC mismatch')
    meta = json.loads(hap.read("module.json"))
    app, module = meta["app"], meta["module"]
    # 直接打开生成的 HAP 核对模块信息及资源，避免源码配置正确但最终包内缺少必要文件。
    def check(condition, description):
        if not condition:
            raise SystemExit("HAP 验证失败 " + description)
    project = json.loads((Path(__file__).resolve().parents[1] / "harmony/AppScope/app.json5").read_text())["app"]
    check(app["bundleName"] == project["bundleName"], "bundle name")
    check(app["minAPIVersion"] % 100 == 14, "compatible API")
    check(bool(app.get("debug", False)) == (mode == "debug"), "build mode")
    check(module["mainElement"] == "EntryAbility", "entry ability")
    check({"phone", "tablet"} <= set(module["deviceTypes"]), "devices")
    check(any(a["name"] == "SyncAbility" for a in module["extensionAbilities"]), "scheduled refresh")
    grants = {g["name"] for g in module["requestPermissions"]}
    check(all("ohos.permission." + p in grants for p in
              ("INTERNET", "READ_CALENDAR", "WRITE_CALENDAR", "APPROXIMATELY_LOCATION", "LOCATION", "MICROPHONE", "PUBLISH_AGENT_REMINDER", "VIBRATE")), "permissions")
    check("ohos.permission.READ_CONTACTS" not in grants, "contact picker")
    check(any("ohos.want.action.sendData" in a["actions"] for a in module["abilities"][0]["skills"]), "share target")
    check(hap.getinfo("ets/modules.abc").file_size > 10000, "compiled ArkTS")
    check(not any(s.startswith("libs/x86") for s in hap.namelist()), "ABI")
    for name in ("libsherpa_onnx.so", "libsherpa-onnx-c-api.so", "libonnxruntime.so"):
        check("libs/arm64-v8a/" + name in hap.namelist(), name)
    check(sha256(hap.read("resources/rawfile/campplus.onnx")).hexdigest() ==
          "53cab20ba8f2eb2f6e2d89ecc18e88ef3222169b61b4419cbc13666744a4574b", "voiceprint model")
    check(not any(s.endswith((".p12", ".p7b", ".env", ".keystore")) for s in hap.namelist()), "private files")
    version = app["versionName"]

output.mkdir(exist_ok=True, parents=True)
dest = output / f"partner-{version}-harmony-{mode}-unsigned.hap"
shutil.copyfile(source, dest)
digest = sha256(dest.read_bytes()).hexdigest()
dest.with_suffix(".hap.sha256").write_text(f"{digest}  {dest.name}\n", encoding="ascii")
print(f"{dest}  {dest.stat().st_size / (1024**2):.1f} MiB  SHA256 {digest}")
